//! Kill the actual egress after admission. The replacement holds the same
//! signed grant and TLS identity, but cannot inherit the original game socket.
use super::*;
use routerx_core::{
    continuity::{Adaptive, SessionLost},
    fec::{Optimization, Traffic},
    mobility::{Session, Transport},
};

fn access() -> Result<[std::net::UdpSocket; 2]> {
    Ok([
        std::net::UdpSocket::bind("192.0.2.1:0")?,
        std::net::UdpSocket::bind("198.51.100.1:0")?,
    ])
}

pub(super) async fn exercise(root: &Path) -> Result<()> {
    let dir = root.join("client");
    let name = "relay.routerx.test";
    let listener = TcpListener::bind("203.0.113.1:0").await?;
    let game = UdpSocket::bind("203.0.113.1:0").await?;
    let tcp_addr = "192.0.2.2:39133".parse()?;
    let udp_addr = "192.0.2.2:39134".parse()?;
    let tcp_relay = launch(root, tcp_addr, "tcp", listener.local_addr()?)?;
    let udp_relay = launch(root, udp_addr, "udp", game.local_addr()?)?;
    let tcp = Session::connect(tcp_addr, name, &dir, access()?, Transport::Tcp).await?;
    let udp = Session::connect(udp_addr, name, &dir, access()?, Transport::Udp).await?;
    let (mut send, mut recv) = tunnel::open_game_stream(tcp.connection()).await?;
    let (mut origin, _) = listener.accept().await?;
    let mut buf = [0; 128];
    send.write_all(b"tcp").await?;
    origin.read_exact(&mut buf[..3]).await?;
    assert_eq!(&buf[..3], b"tcp");
    origin.write_all(b"ack").await?;
    recv.read_exact(&mut buf[..3]).await?;
    assert_eq!(&buf[..3], b"ack");
    udp.connection().send_datagram(b"udp".to_vec().into())?;
    let (n, from) = game.recv_from(&mut buf).await?;
    assert_eq!(&buf[..n], b"udp");
    game.send_to(b"reply", from).await?;
    assert_eq!(udp.connection().read_datagram().await?.as_ref(), b"reply");

    let target = UdpSocket::bind("203.0.113.1:0").await?;
    let bind = "0.0.0.0:39135".parse()?;
    let paths = ["192.0.2.2:39135".parse()?, "198.51.100.2:39135".parse()?];
    let relay = launch(root, bind, "adaptive", target.local_addr()?)?;
    let connect = || Adaptive::optimized(paths, name, &dir, Traffic::Gameplay, Optimization::Automatic);
    let mut flow = connect()?;
    while flow.online() < 2 { flow.next_event().await?; }
    let mut peer = None;
    shield::echo(&mut flow, &target, &mut peer, 1).await?;
    flow.retire(0);
    flow.retire(1);
    assert!(!flow.send(b"discard offline")?);
    while flow.online() < 2 { flow.next_event().await?; }
    shield::echo(&mut flow, &target, &mut peer, 2).await?;

    let start = Instant::now();
    drop(tcp_relay);
    drop(udp_relay);
    drop(relay);
    assert_origin_closed(&mut origin).await?;
    let _replacement = launch_signed(root, bind, "adaptive")?;
    let mobile = async {
        tokio::join!(tcp.connection().closed(), udp.connection().closed());
        for session in [&tcp, &udp] {
            assert!(session.network_changed(1).unwrap_err().is::<SessionLost>());
        }
        assert!(recv.read_exact(&mut buf[..1]).await.is_err());
        assert!(send.write_all(b"late").await.is_err());
        assert!(udp.connection().send_datagram(b"late".to_vec().into()).is_err());
        println!("S03 TCP and UDP closed after {} ms", start.elapsed().as_millis());
    };
    let adaptive = async {
        loop {
            match flow.next_event().await {
                Ok(batch) => assert!(batch.is_empty()),
                Err(error) => {
                    assert!(error.is::<SessionLost>(), "{error}");
                    break;
                }
            }
        }
        assert_eq!(flow.online(), 0);
        assert!(flow.protection().rejected > 0);
        assert!(flow.send(b"late").unwrap_err().is::<SessionLost>());
        assert!(flow.next_event().await.unwrap_err().is::<SessionLost>());
        println!("S03 terminal loss after {} ms, rejected {} changed mappings",
            start.elapsed().as_millis(), flow.protection().rejected);
    };
    timeout(Duration::from_secs(48), async { tokio::join!(mobile, adaptive); }).await?;
    let mut unexpected = [0; 128];
    tokio::select! {
        _ = listener.accept() => panic!("unexpected TCP redial"),
        _ = game.recv_from(&mut buf) => panic!("unexpected UDP replay"),
        _ = target.recv_from(&mut unexpected) => panic!("unexpected mapping migration"),
        _ = tokio::time::sleep(Duration::from_millis(250)) => {}
    }
    // Only an explicit new session can use the replacement.
    let mut fresh = connect()?;
    while fresh.online() < 2 { fresh.next_event().await?; }
    shield::echo(&mut fresh, &target, &mut None, 3).await?;
    println!("S03 same-mapping reconnect and explicit fresh session passed");
    Ok(())
}
