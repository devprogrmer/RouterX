mod ports;
#[path = "../src/wfp.rs"]
mod wfp;
use std::{
    net::{TcpListener, UdpSocket},
    path::Path,
    process::Command,
    time::Duration,
};

fn probe(program: &Path, allow: bool, port: u16) {
    for ip in ["127.0.0.1", "::1"] {
        let addr = std::net::SocketAddr::new(ip.parse().unwrap(), port);
        let tcp = TcpListener::bind(addr).unwrap();
        let udp = UdpSocket::bind(addr).unwrap();
        udp.set_read_timeout(Some(Duration::from_millis(700)))
            .unwrap();
        tcp.set_nonblocking(true).unwrap();
        let result = Command::new(program)
            .args(["probe", &addr.to_string()])
            .status()
            .unwrap();
        assert_eq!(
            result.code(),
            Some(if allow { 0 } else { 21 }),
            "unexpected socket result {addr}"
        );
        let mut b = [0; 32];
        let data = udp.recv(&mut b);
        assert_eq!(data.is_ok(), allow, "UDP isolation {addr}");
        if let Ok(n) = data {
            assert_eq!(&b[..n], b"fixture")
        }
        assert_eq!(tcp.accept().is_ok(), allow, "TCP isolation {addr}");
        println!("{addr} approved={allow} TCP and UDP verified");
    }
}
fn main() {
    let arg = std::env::args_os().nth(1).unwrap();
    let dir = Path::new(&arg);
    let port = ports::choose();
    assert!(ports::is_probe(port) && ports::is_probe(port+1));
    let approved = dir.join("fixture.exe");
    let other = dir.join("other/fixture.exe");
    probe(&other, true, port);
    assert!(wfp::Gate::open(dir, port, std::process::id()).is_err());
    let mut game = Command::new(&approved).spawn().unwrap();
    let gate = wfp::Gate::open(dir, port, game.id()).unwrap();
    probe(&approved, true, port);
    probe(&other, false, port);
    probe(&other, true, port + 1);
    drop(gate);
    game.kill().unwrap();
    game.wait().unwrap();
    probe(&other, true, port);
}
