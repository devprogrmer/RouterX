//! Disposable Windows qualification only. No driver or redirect callout is loaded.
use super::{Batch, Binding, Socket, Target};
use crate::wfp::Gate;
use routerx_core::grant::Kind;
use std::{cell::{Cell, RefCell}, fs::File, net::SocketAddr,
          os::windows::{ffi::OsStrExt, io::{AsHandle, AsRawHandle}},
          path::PathBuf, process::{Child, Command}};

#[path = "../../../examples/ports/mod.rs"]
mod ports;

unsafe extern "system" {
    fn FwpmTransactionBegin0(engine: *mut std::ffi::c_void, flags: u32) -> u32;
}

// Keep the original process handle even after exit. Only reap children
// launched by this test, including when a qualification assertion panics.
struct Fixture(Child);

impl Drop for Fixture {
    fn drop(&mut self) {
        if !matches!(self.0.try_wait(), Ok(Some(_))) {
            let _ = self.0.kill();
            let _ = self.0.wait();
        }
    }
}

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
    let launch = || Fixture(Command::new(root.join("fixture.exe")).spawn().unwrap());
    let live = launch();
    let base = ports::choose();
    assert!(ports::is_probe(base));
    let attempts = Cell::new(0);
    let paused = tokio::sync::Notify::new();
    let endpoint = |i: usize| {
        let ip = if i < 2 { "127.0.0.1" } else { "::1" };
        let addr = SocketAddr::new(ip.parse().unwrap(), base + i as u16);
        let mode = if i.is_multiple_of(2) { Kind::Tls } else { Kind::Udp };
        (addr, mode)
    };
    let setup_for = |pid: u32, fail: Option<usize>, pause: Option<usize>| {
        attempts.set(0);
        let attempts = &attempts;
        let root = &root;
        let paused = &paused;
        let bindings = (0..4).map(move |i| {
            let (addr, mode) = endpoint(i);
            let port = addr.port();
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
                socket: async move {
                    if pause == Some(i) {
                        check_inventory(i + 1);
                        paused.notify_one();
                        std::future::pending::<()>().await;
                    }
                    Socket::bind(addr, mode).await
                },
            })
        });
        let image = File::open(root.join("fixture.exe")).unwrap();
        Batch::prepare(image, vec![0], bindings)
    };

    let setup = |fail, pause| setup_for(live.0.id(), fail, pause);
    check_inventory(0);
    for stop in 1..4 {
        let error = setup(Some(stop), None).await.err().expect("mismatched image admitted");
        assert_eq!(attempts.get(), stop + 1);
        assert_eq!(error.downcast_ref::<std::io::Error>().unwrap().raw_os_error(), Some(5));
        check_inventory(0);

        tokio::select! {
            _ = setup(None, Some(stop)) => panic!("setup finished before cancellation"),
            _ = paused.notified() => {},
        }
        assert_eq!(attempts.get(), stop + 1);
        check_inventory(0);

        let (addr, mode) = endpoint(stop);
        let blocker = Socket::bind(addr, mode).await.unwrap();
        let error = setup(None, None).await.err().expect("occupied port admitted");
        assert_eq!(attempts.get(), stop + 1);
        let io = error.downcast_ref::<std::io::Error>().unwrap();
        assert_eq!(io.kind(), std::io::ErrorKind::AddrInUse);
        check_inventory(0);
        assert!(Socket::bind(addr, mode).await.is_err(), "original listener lost");
        drop(blocker);
    }
    let (catalog, replacement) = crate::inventory::tests::signed_redirect_fixture();
    let signed = catalog.join("choices/1/route.signed");
    let current = || crate::bridge::fixture_route(&catalog);
    let approved = current().unwrap();
    let original = std::fs::read(&signed).unwrap();
    for (name, limit) in [("authority.pub", 32), ("image.signed", 4096)] {
        let path = catalog.join(name);
        let saved = std::fs::read(&path).unwrap();
        let mut oversized = saved.clone();
        oversized.resize(limit + 1, 0);
        let ready = setup(None, None).await.unwrap();
        check_inventory(4);
        std::fs::write(&path, oversized).unwrap();
        assert!(current().is_none());
        let error = ready.require_current(&approved, current, live.0.as_handle())
            .err().expect("oversized identity input admitted");
        assert_eq!(error.to_string(), "route changed");
        check_inventory(0);
        std::fs::write(&path, saved).unwrap();
        assert!(current().as_ref() == Some(&approved));
    }
    println!("W01 oversized authority and image rejected with four-gate cleanup and recovery");
    for policy in [replacement.as_slice(), b"truncated"] {
        let ready = setup(None, None).await.unwrap();
        assert_eq!(ready.sockets.len(), 4);
        check_inventory(4);
        std::fs::write(&signed, policy).unwrap();
        assert_eq!(current().is_some(), policy == replacement.as_slice());
        let error = ready.require_current(&approved, current, live.0.as_handle()).err().expect("stale policy admitted");
        assert_eq!(error.to_string(), "route changed");
        check_inventory(0);
        std::fs::write(&signed, &original).unwrap();
    }
    let mut exiting = launch();
    // Both children have the same signed image and logon. Only the handle
    // bound to this batch's PID may pass the pre-stage check.
    let other = setup(None, None).await.unwrap();
    let error = other.require_current(&approved, current, exiting.0.as_handle())
        .err().expect("different live process admitted");
    assert_eq!(error.to_string(), "game process unavailable");
    check_inventory(0);

    let ready = setup_for(exiting.0.id(), None, None).await.unwrap();
    assert_eq!(ready.sockets.len(), 4);
    check_inventory(4);
    let ready = ready.require_current(&approved, current, exiting.0.as_handle()).unwrap();
    exiting.0.kill().unwrap();
    exiting.0.wait().unwrap();
    check_inventory(4);
    let error = ready.require_current(&approved, current, exiting.0.as_handle())
        .err().expect("exited process admitted");
    assert_eq!(error.to_string(), "game process unavailable");
    check_inventory(0);

    for during_reload in [false, true] {
        let child = launch();
        let pid = child.0.id();
        let process = child.0.as_handle().try_clone_to_owned().unwrap();
        let batch = setup_for(pid, None, None).await.unwrap()
            .require_current(&approved, current, process.as_handle()).unwrap();
        assert_eq!(batch.sockets.len(), 4);
        check_inventory(4);
        let engine = batch.gates[0].engine;
        let marker: Vec<u16> = catalog.join("device.revoked").as_os_str()
            .encode_wide().chain([0]).collect();
        let mut ids = super::RedirectIds::default();
        // SAFETY: this thread owns the live gate engine, process and marker.
        // Commit an empty transaction on the already populated admission
        // session. Never activate redirect filters without a trusted driver.
        unsafe {
            assert_eq!(FwpmTransactionBegin0(engine, 0), 0);
            assert!(super::rx_finish_redirect(engine, true, marker.as_ptr(), u64::MAX,
                                             process.as_raw_handle(), pid, &mut ids));
        }
        let child = RefCell::new(child);
        let exit = || {
            let mut child = child.borrow_mut();
            child.0.kill().unwrap();
            child.0.wait().unwrap();
        };
        if !during_reload { exit(); }
        let barrier = tokio::sync::Barrier::new(4);
        let (tickets, _) = tokio::sync::watch::channel(());
        let entered = Cell::new(0);
        let published = Cell::new(false);
        let listener = async || {
            let _ticket = tickets.subscribe();
            entered.set(entered.get()+1);
            batch.await_ready(&barrier, process.as_handle(), || {
                assert!(during_reload);
                assert_eq!(tickets.receiver_count(), 4);
                exit();
                current().as_ref() == Some(&approved)
            }, || true).await?;
            published.set(true);
            Ok(())
        };
        let result = tokio::time::timeout(std::time::Duration::from_secs(10),
            super::super::coordinate(listener(), |_| listener())).await.unwrap();
        assert_eq!(result.unwrap_err().to_string(), "game process unavailable");
        assert_eq!(entered.get(), if during_reload { 4 } else { 1 });
        assert_eq!(tickets.receiver_count(), 0);
        assert!(!published.get());
        drop(batch);
        check_inventory(0);
    }

    // Use real Windows route lookups without changing the runner's adapters.
    // Inject a lost route, changed LUID or changed source after all four binds.
    let relays: [SocketAddr;2] = ["127.0.0.1:443".parse().unwrap(), "[::1]:443".parse().unwrap()];
    for (index, change) in [(0,0), (1,1), (0,2)] {
        let mut batch = setup(None, None).await.unwrap();
        batch.paths = super::relay_paths(relays).unwrap();
        assert!(batch.paths_current(super::relay_path));
        check_inventory(4);
        let barrier = tokio::sync::Barrier::new(4);
        let running = tokio::sync::Barrier::new(4);
        let published = Cell::new(0);
        let listener = async || {
            let changed = || {
                batch.paths_current(|addr| {
                    let mut path = super::relay_path(addr)?;
                    if addr == relays[index] {
                        match change {
                            0 => return None,
                            1 => path.luid ^= 1,
                            _ => path.source[0] ^= 1,
                        }
                    }
                    Some(path)
                })
            };
            batch.await_ready(&barrier, live.0.as_handle(), || true, || {
                if change == 0 { changed() } else { batch.paths_current(super::relay_path) }
            }).await?;
            published.set(published.get()+1);
            running.wait().await;
            if !changed() { return Err("redirect revoked".into()); }
            std::future::pending::<routerx_core::tunnel::Result<()>>().await
        };
        let result = tokio::time::timeout(std::time::Duration::from_secs(5),
            super::super::coordinate(listener(), |_| listener())).await.unwrap();
        assert_eq!(result.unwrap_err().to_string(), if change == 0 { "route changed" } else { "redirect revoked" });
        assert_eq!(published.get(), if change == 0 { 0 } else { 4 });
        drop(batch);
        check_inventory(0);
    }
    println!("W02 relay path loss, interface and source changes released all four gates");
    let retry = setup(None, None).await.unwrap().require_current(&approved, current, live.0.as_handle()).unwrap();
    assert_eq!(retry.sockets.len(), 4);
    check_inventory(4);
    retry.await_ready(&tokio::sync::Barrier::new(1), live.0.as_handle(),
                      || current().as_ref() == Some(&approved), || true).await.unwrap();
    drop(retry);
    check_inventory(0);
    std::fs::remove_dir_all(&catalog).unwrap();
    println!("W01 post-commit exit before readiness cancelled siblings and released four gates and listeners");
    println!("W01 pre-stage process exit released four gates and listeners and live retry passed");
    println!("W01 pre-stage signed replacement and truncation released four gates and listeners");
    println!("W01 companion gate rejection and dynamic cleanup passed including cancellation and occupied ports");
}
