//! Disposable Windows qualification only. No driver or redirect callout is loaded.
use super::{Batch, Binding, Socket, Target};
use crate::wfp::Gate;
use routerx_core::grant::Kind;
use std::{cell::Cell, fs::File, net::SocketAddr, path::PathBuf, process::Command};

#[path = "../../../examples/ports/mod.rs"]
mod ports;

fn check_inventory(count: usize) {
    // Observe BFE from a separate process while the production gates are held.
    let status = Command::new("pwsh.exe")
        .args(["-NoProfile", "-NonInteractive", "-Command",
            "$ErrorActionPreference='Stop'; . ../../desktop/network-state.ps1;
             $n=[int]$env:RX_GATE_COUNT; Assert-GameFilters ($n -gt 0) -GateCount $n"])
        .env("RX_GATE_COUNT", count.to_string())
        .status().unwrap();
    assert!(status.success(), "WFP inventory mismatch for {count} gates");
}

#[tokio::test]
#[ignore = "requires the signed hosted isolation fixture from qualify.ps1"]
async fn companion_gate_failure_cleans_dynamic_filters() {
    assert_eq!(std::env::var("RUNNER_ENVIRONMENT").unwrap(), "github-hosted");
    let root = PathBuf::from(std::env::var_os("ProgramFiles").unwrap()).join("RouterX-Lab");
    let pid: u32 = std::env::var("RX_GATE_FIXTURE_PID").unwrap().parse().unwrap();
    let base = ports::choose();
    assert!(ports::is_probe(base));
    let attempts = Cell::new(0);
    let setup = |fail: Option<usize>| {
        attempts.set(0);
        let attempts = &attempts;
        let root = &root;
        let bindings = (0..4).map(move |i| {
            let port = base + i as u16;
            let ip = if i < 2 { "127.0.0.1" } else { "::1" };
            let addr = SocketAddr::new(ip.parse().unwrap(), port);
            let mode = if i % 2 == 0 { Kind::Tls } else { Kind::Udp };
            attempts.set(i + 1);
            let owner = if fail == Some(i) {
                check_inventory(i);
                // This test executable cannot satisfy the signed fixture image.
                std::process::id()
            } else {
                pid
            };
            Ok(Binding {
                gate: Gate::open(root, port, owner)?,
                target: Target::new(pid, port, addr),
                socket: Socket::bind(addr, mode),
            })
        });
        let image = File::open(root.join("fixture.exe")).unwrap();
        Batch::prepare(image, vec![0], bindings)
    };

    check_inventory(0);
    for stop in 1..4 {
        let error = setup(Some(stop)).await.err().expect("mismatched image admitted");
        assert_eq!(attempts.get(), stop + 1);
        assert_eq!(error.downcast_ref::<std::io::Error>().unwrap().raw_os_error(), Some(5));
        check_inventory(0);
    }
    let retry = setup(None).await.unwrap();
    assert_eq!(retry.sockets.len(), 4);
    check_inventory(4);
    drop(retry);
    check_inventory(0);
    println!("W01 companion gate rejection and dynamic cleanup passed");
}
