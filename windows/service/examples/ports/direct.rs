//! Hosted service fixture. The same binary under the unapproved path must
//! use the game socket directly, even with four live configured flows.
use std::{
    io::{Read, Write},
    net::{SocketAddr, TcpStream, UdpSocket},
    path::Path,
    process::{Child, Command, Stdio},
    time::Duration,
};
use tokio::io::{AsyncReadExt, AsyncWriteExt};

const LIMIT: Duration = Duration::from_secs(5);

pub(super) fn other() {
    let mut args = std::env::args().skip(2);
    let game: SocketAddr = args.next().unwrap().parse().unwrap();
    let port = game.port();
    assert!(matches!(game.ip().to_string().as_str(), "127.0.0.1" | "::1"));
    assert!(port > 2 && super::ports::is_probe(port-2) && super::ports::is_probe(port-1));
    let private = SocketAddr::new(game.ip(), port+2);
    let mut reply = [0; 6];
    match args.next().as_deref() {
        Some(phase @ ("active" | "stopped")) => {
            let (udp,tcp)=download_client(game,phase=="active");
            println!("{udp} {tcp}");
            return;
        }
        Some("udp") => {
            let blocked=UdpSocket::bind(SocketAddr::new(game.ip(),0)).unwrap();
            if let Err(err)=blocked.connect(private).and_then(|_|blocked.send(b"forbidden")) {
                assert_eq!(err.raw_os_error(),Some(10013));
            }
            let socket = UdpSocket::bind(SocketAddr::new(game.ip(),0)).unwrap();
            socket.set_read_timeout(Some(LIMIT)).unwrap();
            socket.connect(game).unwrap();
            socket.send(b"direct").unwrap();
            assert_eq!(socket.recv(&mut reply).unwrap(),6);
            println!("{}",socket.local_addr().unwrap());
        }
        Some("tcp") => {
            let denied = TcpStream::connect_timeout(&private,LIMIT).unwrap_err();
            assert_eq!(denied.raw_os_error(),Some(10013));
            let mut socket = TcpStream::connect_timeout(&game,LIMIT).unwrap();
            socket.set_read_timeout(Some(LIMIT)).unwrap();
            socket.write_all(b"direct").unwrap();
            socket.read_exact(&mut reply).unwrap();
            println!("{}",socket.local_addr().unwrap());
        }
        _ => panic!("unexpected fixture mode"),
    }
    assert_eq!(&reply,b"origin");
}

fn launch(dir:&Path, game:SocketAddr, kind:&str)->Child {
    Command::new(dir.join("other/fixture.exe"))
        .args(["direct",&game.to_string(),kind])
        .stdout(Stdio::piped())
        .spawn().unwrap()
}

// Keep both origins on the game IP but outside the approved listener.
// The two phases use distinct ports so a previous TCP close cannot
// interfere with binding the next origin on Windows.
fn asset_origin(game:SocketAddr,active:bool)->SocketAddr {
    SocketAddr::new(game.ip(),game.port()+if active {4}else{6})
}

fn download_client(game:SocketAddr,active:bool)->(SocketAddr,SocketAddr) {
    let remote=asset_origin(game,active);
    let udp=UdpSocket::bind(SocketAddr::new(game.ip(),0)).unwrap();
    udp.set_read_timeout(Some(LIMIT)).unwrap();
    udp.connect(remote).unwrap();
    udp.send(b"update").unwrap();
    let mut reply=[0;32];
    let n=udp.recv(&mut reply).unwrap();
    assert_eq!(&reply[..n],b"manifest");
    let mut tcp=TcpStream::connect_timeout(&remote,LIMIT).unwrap();
    tcp.set_read_timeout(Some(LIMIT)).unwrap();
    tcp.set_write_timeout(Some(LIMIT)).unwrap();
    tcp.write_all(b"bulk").unwrap();
    let mut body=vec![0;65536];
    tcp.read_exact(&mut body).unwrap();
    assert!(body.iter().all(|&b|b==0x5a));
    (udp.local_addr().unwrap(),tcp.local_addr().unwrap())
}

pub(super) async fn downloads(dir:&Path,game:SocketAddr,active:bool) {
    let remote=asset_origin(game,active);
    let udp=tokio::net::UdpSocket::bind(remote).await.unwrap();
    let tcp=tokio::net::TcpListener::bind(remote).await.unwrap();
    let phase=if active {"active"}else{"stopped"};
    for excluded in [false,true] {
        let child=excluded.then(||launch(dir,game,phase));
        let source=tokio::task::spawn_blocking(move || {
            let Some(child)=child else {return download_client(game,active)};
            let result=child.wait_with_output().unwrap();
            assert!(result.status.success());
            let (a,b)=std::str::from_utf8(&result.stdout).unwrap().trim().split_once(' ').unwrap();
            (a.parse().unwrap(),b.parse().unwrap())
        });
        let mut request=[0;32];
        let (n,peer)=udp.recv_from(&mut request).await.unwrap();
        assert_eq!(&request[..n],b"update");
        udp.send_to(b"manifest",peer).await.unwrap();
        let (mut stream,bulk_peer)=tcp.accept().await.unwrap();
        stream.read_exact(&mut request[..4]).await.unwrap();
        assert_eq!(&request[..4],b"bulk");
        stream.write_all(&vec![0x5a;65536]).await.unwrap();
        assert_eq!(source.await.unwrap(),(peer,bulk_peer));
    }
    println!("{phase} game and excluded image retained direct UDP updates and 64 KiB TCP downloads on {remote}");
}

async fn confirm(child:Child, peer:SocketAddr) {
    let result=tokio::task::spawn_blocking(move || child.wait_with_output()).await.unwrap().unwrap();
    assert!(result.status.success());
    // A reply alone could have crossed a relay. Require the exact socket
    // bound by the other process to be the one seen by the origin.
    let source=std::str::from_utf8(&result.stdout).unwrap().trim().parse::<SocketAddr>().unwrap();
    assert_eq!(peer,source);
    println!("Unapproved image retained direct same-endpoint access on {peer}");
}

pub(super) async fn udp(dir:&Path, game:&tokio::net::UdpSocket) {
    let child=launch(dir,game.local_addr().unwrap(),"udp");
    let mut request=[0;32];
    let (n,peer)=game.recv_from(&mut request).await.unwrap();
    assert_eq!(&request[..n],b"direct");
    game.send_to(b"origin",peer).await.unwrap();
    confirm(child,peer).await;
}

pub(super) async fn tcp(dir:&Path, game:&tokio::net::TcpListener) {
    let child=launch(dir,game.local_addr().unwrap(),"tcp");
    let (mut socket,peer)=game.accept().await.unwrap();
    let mut request=[0;6];
    socket.read_exact(&mut request).await.unwrap();
    assert_eq!(&request,b"direct");
    socket.write_all(b"origin").await.unwrap();
    confirm(child,peer).await;
}
