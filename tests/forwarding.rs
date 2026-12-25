use routerx_core::tunnel::{self, Result};
use std::{
    io::{BufRead, BufReader},
    net::SocketAddr,
    path::Path,
    process::{Child, Command, Stdio},
    time::{Duration, Instant},
};
use tokio::{
    io::{AsyncReadExt, AsyncWriteExt},
    net::{TcpListener, UdpSocket},
    time::timeout,
};

struct Relay(Child);
#[path = "forwarding/pressure.rs"]
mod pressure;
#[path = "forwarding/lifetime.rs"]
mod lifetime;
#[path = "forwarding/paired.rs"]
mod paired;
#[path = "forwarding/ordering.rs"]
mod ordering;
#[path = "forwarding/modes.rs"]
mod modes;
#[path = "forwarding/impairment.rs"]
mod impairment;
#[path = "forwarding/shield.rs"]
mod shield;
#[path = "forwarding/mobility.rs"]
mod mobility;
#[path = "forwarding/egress_loss.rs"]
mod egress_loss;
impl Drop for Relay {
    fn drop(&mut self) {
        if matches!(self.0.try_wait(),Ok(Some(_))) {return}
        let _ = Command::new("sudo")
            .args(["kill", "-TERM", &self.0.id().to_string()])
            .status();
        let _ = self.0.wait();
    }
}

fn launch(root: &Path, addr: SocketAddr, kind: &str, game: SocketAddr) -> Result<Relay> {
    let issued = Command::new(std::env::var("LAB_GRANT")?)
        .arg(root)
        .arg(kind)
        .arg(game.to_string())
        .status()?;
    assert!(issued.success());
    launch_signed(root,addr,kind)
}

fn launch_signed(root: &Path, addr: SocketAddr, kind: &str) -> Result<Relay> {
    let dir = root.join("server");
    let mut child = Relay(
        Command::new("sudo")
            .args([
                "-n",
                "ip",
                "netns",
                "exec",
                if kind.starts_with("exit-") {
                    "rxexit"
                } else if addr.ip() == std::net::Ipv4Addr::new(10,49,0,2) {
                    "rxsecond"
                } else {
                    "rxrelay"
                },
                "runuser",
                "-u",
                &std::env::var("USER")?,
                "--",
                env!("CARGO_BIN_EXE_routerx-relay"),
                &addr.to_string(),
            ])
            .arg(dir)
            .stderr(Stdio::piped())
            .spawn()?,
    );
    let mut line = String::new();
    let mut pipe = BufReader::new(child.0.stderr.take().unwrap());
    pipe.read_line(&mut line)?;
    std::thread::spawn(move || {
        for entry in pipe.lines().map_while(std::result::Result::ok) {
            eprintln!("{entry}");
        }
    });
    assert_eq!(line.trim(), "listening");
    Ok(child)
}

async fn exercise(root: &Path, host: SocketAddr, mut addr: SocketAddr) -> Result<()> {
    tls_fallback(root, host, addr).await?;
    let game = UdpSocket::bind(host).await?;
    let _udp = launch(root, addr, "udp", game.local_addr()?)?;
    let name = "relay.routerx.test";
    let client = root.join("client");
    assert!(tunnel::connect(addr, "wrong.test", &client).await.is_err());
    assert!(tunnel::connect_open(addr, name, &client).await.is_err());
    let (_ep, other) = tunnel::connect(addr, name, &root.join("unrelated")).await?;
    let _ = other.send_datagram(b"not authorized".to_vec().into());
    let mut buf = [0; 2048];
    timeout(Duration::from_secs(2), other.closed()).await?;
    assert!(
        timeout(Duration::from_millis(200), game.recv_from(&mut buf))
            .await
            .is_err()
    );
    let (_ep, c) = tunnel::connect(addr, name, &client).await?;
    let mut latency = vec![];
    let mut source = None;
    for n in [0, 1, 1150].into_iter().chain(2..99) {
        // Force one key phase transition after a confirmed round trip.
        // All later datagrams must retain the same game socket.
        if n==48 {c.force_key_update();}
        let bytes = vec![n as u8; n];
        let start = Instant::now();
        c.send_datagram(bytes.clone().into())?;
        let (size, from) = game.recv_from(&mut buf).await?;
        assert_eq!(&buf[..size], &bytes);
        assert_eq!(from.ip(), addr.ip());
        assert_eq!(source.get_or_insert(from), &from);
        game.send_to(&buf[..size], from).await?;
        assert_eq!(c.read_datagram().await?.as_ref(), bytes);
        latency.push(start.elapsed().as_micros());
    }
    // The local path and the impaired relay target the same synthetic origin.
    use routerx_core::routing::{Candidate, Decision, Path as Route, Selector};
    let direct = UdpSocket::bind(host).await?;
    direct.connect(game.local_addr()?).await?;
    let mut baseline = [None; 100];
    for (index, sample) in baseline.iter_mut().enumerate() {
        let payload = index.to_be_bytes();
        let start = Instant::now();
        direct.send(&payload).await?;
        let (size, from) = game.recv_from(&mut buf).await?;
        assert_eq!(from, direct.local_addr()?);
        game.send_to(&buf[..size], from).await?;
        let count = direct.recv(&mut buf).await?;
        assert_eq!(&buf[..count], &payload);
        *sample = Some(start.elapsed().as_micros().try_into()?);
    }
    let raw = Candidate {
        path: Route::Direct,
        measured_at: 0,
        rtt_us: baseline,
        load_percent: 0,
        extra_bytes_percent: 0,
        compatible: true,
        warm: true,
    };
    let relayed = Candidate {
        path: Route::Relay {
            route: 1,
            egress: 1,
        },
        rtt_us: std::array::from_fn(|i| Some(latency[i] as u32)),
        ..raw
    };
    println!(
        "Measured direct {:?}, via QUIC {:?}",
        raw.metrics(),
        relayed.metrics()
    );
    assert_eq!(
        Selector::default().choose(0, &[relayed, raw], None, false, false),
        Decision::Use(Route::Direct)
    );
    let jitter = latency
        .windows(2)
        .map(|w| w[0].abs_diff(w[1]))
        .sum::<u128>()
        / 99;
    latency.sort_unstable();
    println!(
        "{addr}: UDP 100/100, us p50={} p95={} p99={} mean adjacent delta={jitter}",
        latency[49], latency[94], latency[98]
    );
    c.send_datagram(vec![0; 1151].into())?;
    timeout(Duration::from_secs(2), c.closed()).await?;
    assert!(
        timeout(Duration::from_millis(200), game.recv_from(&mut buf))
            .await
            .is_err()
    );

    addr.set_port(addr.port() + 1);
    let listener = TcpListener::bind(host).await?;
    let _tcp = launch(root, addr, "tcp", listener.local_addr()?)?;
    let (_ep, c) = tunnel::connect(addr, name, &client).await?;
    let (mut send, mut recv) = c.open_bi().await?;
    let bytes = vec![0xa7; 524288];
    let origin = async {
        let (mut stream, peer) = listener.accept().await?;
        assert_eq!(peer.ip(), addr.ip());
        let mut got = Vec::new();
        stream.read_to_end(&mut got).await?;
        assert_eq!(got, bytes);
        stream.write_all(&got).await?;
        stream.shutdown().await?;
        Ok::<(), std::io::Error>(())
    };
    let player = async {
        send.write_all(&bytes).await?;
        send.finish()?;
        assert_eq!(recv.read_to_end(bytes.len()).await?, bytes);
        Ok::<(), Box<dyn std::error::Error + Send + Sync>>(())
    };
    let (a, b) = tokio::join!(origin, player);
    a?;
    b?;
    println!("{addr}: TCP 512 KiB exact echo after FIN");
    let (_probe, probe) = tunnel::probe_tcp(addr, name, &client).await?;
    assert!(tunnel::explicit_open(&probe)?);
    probe.close(0u8.into(), b"preflight");
    let (_rejected, bad) = tunnel::connect_open(addr, name, &client).await?;
    let (mut invalid, _rx) = bad.open_bi().await?;
    invalid.write_all(&[2,1]).await?;
    timeout(Duration::from_secs(2), bad.closed()).await?;
    assert!(timeout(Duration::from_millis(250),listener.accept()).await.is_err());
    let (_game, link) = tunnel::connect_open(addr, name, &client).await?;
    let (mut send,mut recv) = tunnel::open_game_stream(&link).await?;
    let (mut game,peer) = listener.accept().await?;
    assert_eq!(peer.ip(),addr.ip());
    game.write_all(b"welcome").await?;
    let mut greeting=[0;7];
    recv.read_exact(&mut greeting).await?;
    assert_eq!(&greeting,b"welcome");
    link.force_key_update();
    send.write_all(&[1,0,255]).await?;
    send.finish()?;
    let mut reply=Vec::new();
    game.read_to_end(&mut reply).await?;
    assert_eq!(reply,[1,0,255]);
    game.write_all(b"after-fin").await?;
    game.shutdown().await?;
    assert_eq!(recv.read_to_end(9).await?,b"after-fin");
    let (_aborted,session)=tunnel::connect_open(addr,name,&client).await?;
    let (mut uplink,_downlink)=tunnel::open_game_stream(&session).await?;
    uplink.write_all(b"X").await?;
    let (mut abandoned,_)=listener.accept().await?;
    assert_eq!(abandoned.read_u8().await?,b'X');
    session.close(1u8.into(),b"abandoned");
    assert_origin_closed(&mut abandoned).await?;
    println!("{addr}: QUIC live key updates, stable UDP mapping, return data after FIN and abort cleanup passed");
    println!("{addr}: TCP server greeting, half-close, invalid command and UDP separation verified");
    Ok(())
}

async fn assert_origin_closed(origin:&mut tokio::net::TcpStream) -> Result<()> {
    match timeout(Duration::from_secs(2),origin.read(&mut [0u8;1])).await? {
        Ok(0)=>Ok(()),
        Err(e) if e.kind()==std::io::ErrorKind::ConnectionReset=>Ok(()),
        Err(e)=>Err(e.into()),
        Ok(_)=>Err("unexpected data after session abort".into()),
    }
}

#[tokio::test]
async fn binary_forwarding() -> Result<()> {
    let dir = std::env::var("ROUTERX_FIXTURE")?;
    for (host, addr) in [
        ("192.0.2.1:0", "192.0.2.2:39000"),
        ("[fd42:7::1]:0", "[fd42:7::2]:39002"),
    ] {
        timeout(
            Duration::from_secs(25),
            exercise(Path::new(&dir), host.parse()?, addr.parse()?),
        )
        .await??;
    }
    timeout(Duration::from_secs(28),nat_handoff(Path::new(&dir))).await??;
    timeout(Duration::from_secs(52),mobility::exercise(Path::new(&dir))).await??;
    timeout(Duration::from_secs(20), pressure::competing(Path::new(&dir))).await??;
    timeout(Duration::from_secs(18), pressure::lifecycle(Path::new(&dir))).await??;
    for pass in 1..=2 {
        println!("IPv6 path change trial {pass}");
        timeout(Duration::from_secs(20),path_size(Path::new(&dir))).await??;
    }
    timeout(Duration::from_secs(15),wireguard_hop(Path::new(&dir))).await??;
    timeout(Duration::from_secs(15), two_hop(Path::new(&dir))).await??;
    timeout(Duration::from_secs(16),recover_both(Path::new(&dir))).await??;
    timeout(Duration::from_secs(10), parity_delivery(Path::new(&dir))).await??;
    timeout(Duration::from_secs(10), ordering::exercise(Path::new(&dir))).await??;
    timeout(Duration::from_secs(45), modes::exercise(Path::new(&dir))).await??;
    timeout(Duration::from_secs(40), shield::exercise(Path::new(&dir))).await??;
    timeout(Duration::from_secs(56), egress_loss::exercise(Path::new(&dir))).await??;
    timeout(Duration::from_secs(15), redundant(Path::new(&dir))).await??;
    timeout(Duration::from_secs(19),lifetime::restart_and_expire(Path::new(&dir))).await??;
    timeout(Duration::from_secs(48),lifetime::silent_peers(Path::new(&dir))).await??;
    timeout(Duration::from_secs(80),paired::exercise(Path::new(&dir))).await??;
    timeout(Duration::from_secs(45), impairment::exercise(Path::new(&dir))).await??;
    Ok(())
}
async fn redundant(root: &Path) -> Result<()> {
    use routerx_core::multipath::{Window, frame};
    let game = UdpSocket::bind("203.0.113.1:0").await?;
    let _relay = launch(
        root,
        "0.0.0.0:39010".parse()?,
        "redundant",
        game.local_addr()?,
    )?;
    let connect = |addr| async move {
        tunnel::connect(addr, "relay.routerx.test", &root.join("client")).await
    };
    let (_e1, a) = connect("192.0.2.2:39010".parse()?).await?;
    let (_e2, b) = connect("198.51.100.2:39010".parse()?).await?;
    let mut source = None;
    let mut buf = [0; 512];
    let mut replies = Window::default();
    for seq in 0..30u64 {
        if seq == 3 {
            // Both legitimate legs have already delivered traffic. A third
            // signed connection must be rejected before sending any data.
            let reason = match connect("198.51.100.2:39010".parse()?).await {
                Ok((_ep, extra)) => timeout(Duration::from_secs(2),extra.closed()).await?,
                Err(error) => *error.downcast::<quinn::ConnectionError>()?,
            };
            assert!(matches!(reason,quinn::ConnectionError::ApplicationClosed(ref close)
                if close.error_code==1u8.into() && close.reason.as_ref()==b"path limit"));
            println!("Third authenticated leg rejected before application data");
        }
        // Impair both directions of the primary QUIC link. The origin return link remains up.
        if seq == 10 || seq == 20 {
            let loss = if seq == 10 { "100%" } else { "0%" };
            assert!(
                Command::new("sudo")
                    .args([
                        "tc", "qdisc", "replace", "dev", "rxhost", "root", "netem", "loss", loss
                    ])
                    .status()?
                    .success()
            );
            assert!(
                Command::new("sudo")
                    .args([
                        "ip", "netns", "exec", "rxrelay", "tc", "qdisc", "replace", "dev",
                        "rxedge", "root", "netem", "loss", loss
                    ])
                    .status()?
                    .success()
            );
        }
        let payload = seq.to_be_bytes();
        let data = frame(seq, &payload)?;
        a.send_datagram(data.clone())?;
        if seq == 10 {
            assert!(
                timeout(Duration::from_millis(200), game.recv_from(&mut buf))
                    .await
                    .is_err()
            );
        }
        if seq != 0 && seq != 20 {
            b.send_datagram(data)?;
        }
        let (size, from) = timeout(Duration::from_secs(2), game.recv_from(&mut buf)).await??;
        assert_eq!(&buf[..size], &payload);
        assert_eq!(source.get_or_insert(from), &from);
        assert!(
            timeout(Duration::from_millis(25), game.recv_from(&mut buf))
                .await
                .is_err()
        );
        game.send_to(&payload, from).await?;
        let first = if seq == 0 {
            a.read_datagram().await?
        } else {
            b.read_datagram().await?
        };
        assert_eq!(replies.decode(first).unwrap().as_ref(), payload);
        if seq > 0 && !(10..20).contains(&seq) {
            let twin = a.read_datagram().await?;
            assert!(replies.decode(twin).is_none());
        }
    }
    println!(
        "Redundant UDP 30/30, 10 rounds of primary link failure, one egress, no repeated game deliveries"
    );
    Ok(())
}
async fn two_hop(root: &Path) -> Result<()> {
    let name = "relay.routerx.test";
    let client = root.join("client");
    let game = UdpSocket::bind("10.47.0.1:0").await?;
    let exit = "10.46.0.2:39100".parse()?;
    let entry = "192.0.2.2:39101".parse()?;
    let _out = launch(root, exit, "exit-udp", game.local_addr()?)?;
    let _in = launch(root, entry, "transit-udp", exit)?;
    let (_ep, conn) = tunnel::connect(entry, name, &client).await?;
    let mut buffer = [0; 512];
    let mut stable = None;
    for seq in 0..20u32 {
        let data = seq.to_be_bytes();
        conn.send_datagram(data.to_vec().into())?;
        let (n, from) = game.recv_from(&mut buffer).await?;
        assert_eq!(from.ip().to_string(), "10.47.0.2");
        assert_eq!(stable.get_or_insert(from), &from);
        assert_eq!(&buffer[..n], &data);
        game.send_to(&buffer[..n], from).await?;
        assert_eq!(conn.read_datagram().await?.as_ref(), data);
    }
    let origin = TcpListener::bind("10.47.0.1:0").await?;
    let exit = "10.46.0.2:39102".parse()?;
    let entry = "192.0.2.2:39103".parse()?;
    let _out_tcp = launch(root, exit, "exit-tcp", origin.local_addr()?)?;
    let _in_tcp = launch(root, entry, "transit-tcp", exit)?;
    let (_tcp_ep, conn) = tunnel::connect(entry, name, &client).await?;
    let (mut send, mut recv) = conn.open_bi().await?;
    send.write_all(b"two hops").await?;
    send.finish()?;
    let (mut socket, peer) = origin.accept().await?;
    assert_eq!(peer.ip().to_string(), "10.47.0.2");
    let mut got = Vec::new();
    socket.read_to_end(&mut got).await?;
    assert_eq!(got, b"two hops");
    socket.write_all(&got).await?;
    socket.shutdown().await?;
    assert_eq!(recv.read_to_end(64).await?, got);
    println!("Two-hop mTLS: UDP 20/20 and TCP FIN response arrived from isolated exit");
    Ok(())
}
async fn parity_delivery(root: &Path) -> Result<()> {
    use routerx_core::fec::{Leg, Scheduler};
    use std::collections::BTreeSet;
    let game = UdpSocket::bind("203.0.113.1:0").await?;
    let _relay = launch(
        root,
        "0.0.0.0:39120".parse()?,
        "adaptive",
        game.local_addr()?,
    )?;
    let client = root.join("client");
    let name = "relay.routerx.test";
    let entry = "192.0.2.2:39120".parse()?;
    assert!(tunnel::connect(entry, name, &client).await.is_err());
    let (_e1, a) = tunnel::connect_adaptive(entry, name, &client).await?;
    let (_e2, b) = tunnel::connect_adaptive("198.51.100.2:39120".parse()?, name, &client).await?;
    let mut scheduler = Scheduler::default();
    let mut buf = [0; 512];
    let mut endpoint = None;
    let mut totals = [0; 2];
    let mut overhead = 0;
    for block in 0..10u8 {
        let repair = block >= 5;
        let mut expected = BTreeSet::new();
        for index in 0..4 {
            let value = block * 4 + index;
            let data = [value; 64];
            let out = scheduler.schedule(
                &data,
                [Leg {
                    rtt_ms: 8,
                    loss_per_mille: 10,
                    ..Default::default()
                }; 2],
                true,
                !repair,
            )?;
            // Deterministically erase one original before QUIC on both trials.
            if index != block % 4 {
                a.send_datagram(out.packet)?;
            }
            if index != block % 4 || repair {
                expected.insert(value);
            }
            if let Some(extra) = out.repair {
                overhead += extra.len();
                b.send_datagram(extra)?;
            }
        }
        while !expected.is_empty() {
            let (n, from) = timeout(Duration::from_secs(1), game.recv_from(&mut buf)).await??;
            assert_eq!(endpoint.get_or_insert(from), &from);
            assert_eq!(&buf[..n], &[buf[0]; 64]);
            assert!(expected.remove(&buf[0]));
            totals[usize::from(repair)] += 1;
        }
    }
    assert!(
        timeout(Duration::from_millis(100), game.recv_from(&mut buf))
            .await
            .is_err()
    );
    assert_eq!(totals, [15, 20]);
    assert!(overhead * 100 <= 35 * 72 * 20);
    println!(
        "Equal erasures, no parity {}/20, parity {}/20, repair bytes {overhead}/1440",
        totals[0], totals[1]
    );
    Ok(())
}
fn game_mss(game:&TcpListener) -> Result<u16> {
    let info = Command::new("ss").args(["-nti6", "sport", "=", &format!(":{}",game.local_addr()?.port())]).output()?;
    assert!(info.status.success());
    let mss: u16 = std::str::from_utf8(&info.stdout)?.split_whitespace()
        .find_map(|field|field.strip_prefix("mss:")).ok_or("missing TCP MSS")?.parse()?;
    assert!((1..=1220).contains(&mss), "oversized IPv6 TCP segment {mss}");
    Ok(mss)
}

async fn tls_fallback(root: &Path, host: SocketAddr, mut addr: SocketAddr) -> Result<()> {
    use routerx_core::stream;
    addr.set_port(addr.port() + 100);
    let origin_addr = if host.is_ipv6() { "[fd42:7::3]:0".parse()? } else {host};
    let listener = TcpListener::bind(origin_addr).await?;
    let _relay = launch(root, addr, "tls", listener.local_addr()?)?;
    let name = "relay.routerx.test";
    assert!(
        stream::connect(addr, "wrong.test", &root.join("client"))
            .await
            .is_err()
    );
    let mut other = stream::connect(addr, name, &root.join("unrelated")).await?;
    let _ = other.write_all(b"denied").await;
    assert!(
        timeout(Duration::from_millis(250), listener.accept())
            .await
            .is_err()
    );
    let mut player = stream::connect(addr, name, &root.join("client")).await?;
    player.write_all(b"game").await?;
    player.flush().await?;
    let (mut game, from) = listener.accept().await?;
    if host.is_ipv6() {
        println!("TLS terminated with independent game MSS {}",game_mss(&listener)?);
    }
    assert_eq!(from.ip(), addr.ip());
    let mut prefix=[0;4];
    game.read_exact(&mut prefix).await?;
    assert_eq!(&prefix,b"game");
    game.write_all(b"ack").await?;
    let mut ack=[0;3];
    player.read_exact(&mut ack).await?;
    assert_eq!(&ack,b"ack");
    player.get_mut().1.refresh_traffic_keys()?;
    player.write_all(b"play").await?;
    player.flush().await?;
    // Let the server's KeyUpdate and application reply reach the client
    // before close_notify. A successful call alone would not prove delivery.
    game.read_exact(&mut prefix).await?;
    assert_eq!(&prefix,b"play");
    game.write_all(b"new").await?;
    player.read_exact(&mut ack).await?;
    assert_eq!(&ack,b"new");
    player.write_all(b"gameplay").await?;
    player.shutdown().await?;
    let mut data = Vec::new();
    game.read_to_end(&mut data).await?;
    assert_eq!(data, b"gameplay");
    game.write_all(b"confirmed").await?;
    game.shutdown().await?;
    let mut answer = Vec::new();
    player.read_to_end(&mut answer).await?;
    assert_eq!(answer, b"confirmed");
    let mut abrupt=stream::connect(addr,name,&root.join("client")).await?;
    abrupt.write_all(b"X").await?;
    abrupt.flush().await?;
    let (mut abandoned,_)=listener.accept().await?;
    assert_eq!(abandoned.read_u8().await?,b'X');
    drop(abrupt);
    assert_origin_closed(&mut abandoned).await?;
    println!("{addr}: TLS 1.3 key refresh, bidirectional delivery, half-close and abrupt disconnect passed");
    println!("TLS TCP fallback {addr} half-close and negative authorization passed");
    Ok(())
}
async fn wireguard_hop(root: &Path) -> Result<()> {
    let name = "relay.routerx.test";
    let client = root.join("client");
    let game = UdpSocket::bind("10.47.0.1:0").await?;
    let exit = "10.48.0.2:39100".parse()?;
    let entry = "192.0.2.2:39195".parse()?;
    let _out = launch(root, exit, "exit-udp", game.local_addr()?)?;
    let _in = launch(root, entry, "transit-udp", exit)?;
    let (_ep, conn) = tunnel::connect(entry, name, &client).await?;
    let mut buffer = [0; 512];
    let mut stable = None;
    for seq in 0..20u32 {
        let data = seq.to_be_bytes();
        conn.send_datagram(data.to_vec().into())?;
        let (n, from) = game.recv_from(&mut buffer).await?;
        assert_eq!(from.ip().to_string(), "10.47.0.2");
        assert_eq!(stable.get_or_insert(from), &from);
        assert_eq!(&buffer[..n], &data);
        game.send_to(&buffer[..n], from).await?;
        assert_eq!(conn.read_datagram().await?.as_ref(), data);
    }
    println!("WireGuard Fabric exit UDP 20/20"); Ok(()) }
async fn recover_both(root:&Path)->Result<()> {
 use routerx_core::continuity::Adaptive;
 let game=UdpSocket::bind("203.0.113.1:0").await?;
 let _relay=launch(root,"0.0.0.0:39122".parse()?,"adaptive",game.local_addr()?)?;
 let paths=["192.0.2.2:39122".parse()?,"198.51.100.2:39122".parse()?];
 let mut client=Adaptive::classified(paths,"relay.routerx.test",&root.join("client"),false,
     routerx_core::fec::Traffic::Voice)?;
 let pubkey=std::fs::read(root.join("server/authority.pub"))?;
 let proof=std::fs::read(root.join("server/game.grant"))?;
 use routerx_core::grant::Grant;
 let policy=Grant::verify(&proof,pubkey.as_slice().try_into()?,Grant::now()).ok_or("unsigned routing policy")?;
 assert!(policy.preference().is_some());
 client.initial_preference(policy.preference());
 let mut egress=None;
 let mut buf=[0;512];
 for seq in 0..24u8 {
 if seq==0 || seq==8 || seq==16{
 while client.online()<2 {assert!(client.next_event().await?.is_empty())}
 timeout(Duration::from_secs(3),async {
    while client.relay_load().contains(&None) {
        tokio::time::sleep(Duration::from_millis(10)).await;
    }
 }).await?;
 assert!(client.relay_load().iter().all(|v|matches!(v,Some(0..=100))));
 println!("M02 authenticated relay queue feedback on both legs at input {seq}");
 }
 if seq==4{
 client.retire(0);
 assert_eq!(client.online(),1);
 assert_eq!(client.relay_load()[0],None);
 }
 if seq==12{
 client.retire(0);
 client.retire(1);
 assert_eq!(client.online(),0);
 assert!(!client.send(b"stale input")?);
 // There should be no output, including old duplicate packets.
 assert!(timeout(Duration::from_millis(100),game.recv_from(&mut buf)).await.is_err());
 while client.online()<2 {assert!(client.next_event().await?.is_empty())}
 }
 let payload=[seq;96];
 assert!(client.send(&payload)?);
 let (n,from)=timeout(Duration::from_secs(2),game.recv_from(&mut buf)).await??;
 assert_eq!(&buf[..n],payload);
 assert_eq!(*egress.get_or_insert(from),from);
 game.send_to(&payload,from).await?;
 loop{
 let packets=client.next_event().await?;
 if !packets.is_empty(){assert_eq!(packets.len(),1);assert_eq!(packets[0].as_ref(),payload);break}
 }
 }
 assert!(timeout(Duration::from_millis(120),game.recv_from(&mut buf)).await.is_err());
 println!("Adaptive reconnect 24/24 over single and dual transport replacement with stable origin mapping and no stale inputs");
 Ok(())
}
// Exercise a real signed stream. The fixture has a 1280-byte game route and a
// separate 1500-byte outer route. No ICMP error is returned for the size drop.
async fn path_size(root: &Path) -> Result<()> {
    let addr = "[fd42:7::2]:39071".parse()?;
    let game = TcpListener::bind("[fd42:7::3]:0").await?;
    let _relay = launch(root, addr, "tcp", game.local_addr()?)?;
    let (_ep, c) = tunnel::connect_open(addr, "relay.routerx.test", &root.join("client")).await?;
    let (mut send, mut recv) = tunnel::open_game_stream(&c).await?;
    let (mut origin, peer) = game.accept().await?;
    assert_eq!(peer.ip(), addr.ip());
    let mss = game_mss(&game)?;
    while c.stats().path.current_mtu < 1370 {
        tokio::time::sleep(Duration::from_millis(20)).await;
    }
    let initial = c.stats().path;
    println!("IPv6 game MSS {mss}, QUIC path before drop {}",initial.current_mtu);
    let nft = |args: &[&str]| -> Result<()> {
        let status=Command::new("sudo").args(["-n","ip","netns","exec","rxrelay","nft"]).args(args).status()?;
        if !status.success(){return Err("path fixture rule failed".into())}
        Ok(())
    };
    nft(&["add", "table", "ip6", "rx_path"])?;
    nft(&["add", "chain", "ip6", "rx_path", "ingress", "{ type filter hook input priority -5; policy accept; }"])?;
    nft(&["add","rule","ip6","rx_path","ingress","udp","dport","39071","udp","length",">","1240","counter","drop"])?;
    // Keep room in the congestion window for small, independently
    // acknowledgeable writes. Repeated large writes can fill the window
    // before loss recovery emits a single small packet. Space the larger
    // writes apart so lost and acknowledged packets remain distinguishable.
    let mut expected = vec![0x9d;1300];
    send.write_all(&expected).await?;
    let started = Instant::now();
    for index in 0..1200u16 {
        let current=c.stats().path;
        if current.black_holes_detected > initial.black_holes_detected
            || started.elapsed()>=Duration::from_secs(7) {break}
        tokio::time::sleep(Duration::from_millis(4)).await;
        let frame=vec![index as u8;if index%80==79 {1300} else {32}];
        send.write_all(&frame).await?;
        expected.extend_from_slice(&frame);
    }
    let reduced = c.stats().path;
    let counters=Command::new("sudo").args(["-n","ip","netns","exec","rxrelay","nft",
        "list","chain","ip6","rx_path","ingress"]).output()?;
    assert!(counters.status.success());
    let table=std::str::from_utf8(&counters.stdout)?;
    let drops=table.split_once("counter packets ").ok_or("missing drop counter")?.1
        .split_whitespace().next().ok_or("missing packet count")?.parse::<u64>()?;
    println!("IPv6 reduced MTU {}, detections {}, drops {drops}, sent {}, lost {}, elapsed_ms {}",
        reduced.current_mtu,reduced.black_holes_detected,reduced.sent_packets-initial.sent_packets,
        reduced.lost_packets-initial.lost_packets,started.elapsed().as_millis());
    assert!(drops>0,"the outer path never rejected an oversized packet");
    assert!(reduced.black_holes_detected > initial.black_holes_detected);
    assert!((1200..=1232).contains(&reduced.current_mtu));
    let mut reconstructed=vec![0;expected.len()];
    origin.read_exact(&mut reconstructed).await?;
    assert_eq!(reconstructed,expected);
    println!("IPv6 recovered {} bytes before sustained load",expected.len());
    // Keep the original cadence as well as the volume while the drop
    // rule is enforced. Check delivery incrementally so the game socket
    // cannot backpressure the relay while we're still offering writes.
    for index in 0..80u8 {
        for len in [1300,96] {
            let frame=vec![index;len];
            send.write_all(&frame).await?;
            expected.extend_from_slice(&frame);
            tokio::time::sleep(Duration::from_millis(14)).await;
        }
        let mut pair=[0;1396];
        origin.read_exact(&mut pair).await?;
        assert_eq!(pair,[index;1396]);
        if index%20==19 {println!("IPv6 reduced-path pairs delivered {}",index+1)}
    }
    let loaded=c.stats().path;
    println!("IPv6 sustained transfer MTU {}, probes {}, lost {}, elapsed_ms {}",
        loaded.current_mtu,loaded.sent_plpmtud_probes-reduced.sent_plpmtud_probes,
        loaded.lost_packets-reduced.lost_packets,started.elapsed().as_millis());
    nft(&["list","table","ip6","rx_path"])?;
    nft(&["delete","table","ip6","rx_path"])?;
    while c.stats().path.current_mtu < 1370 {
        send.write_all(&[0x5a]).await?;
        assert_eq!(origin.read_u8().await?,0x5a);
        tokio::time::sleep(Duration::from_millis(80)).await;
    }
    assert!(c.stats().path.sent_plpmtud_probes > loaded.sent_plpmtud_probes);
    println!("IPv6 reprobe reached {} after {} ms",c.stats().path.current_mtu,started.elapsed().as_millis());
    send.finish()?;
    assert_eq!(origin.read(&mut [0;1]).await?,0);
    let echo = async {
        origin.write_all(&expected).await?;
        origin.shutdown().await
    };
    let (sent,received)=tokio::join!(echo,recv.read_to_end(expected.len()));
    sent?;
    assert_eq!(received?,expected);
    assert!(timeout(Duration::from_millis(150), game.accept()).await.is_err());
    println!("IPv6 black-hole recovery and reprobe on one authenticated stream passed at {}",c.stats().path.current_mtu);
    Ok(())
}

// No payload probes. Observe Linux state for the single disposable tuple,
// then check the authenticated relay still owns exactly one origin socket.
async fn nat_handoff(root:&Path)->Result<()> {
    fn gateway(args:&[&str])->Result<String>{
        let out=Command::new("sudo").args(["-n","ip","netns","exec","rxnat"]).args(args).output()?;
        if !out.status.success(){return Err("NAT fixture operation failed".into())}
        Ok(String::from_utf8(out.stdout)?)
    }
    fn bindings()->Result<String>{
        gateway(&["conntrack","-L","-p","udp","--dport","39091"])
    }
    fn translate(to:&str)->Result<()>{
        // A single transaction avoids a translation gap during rebinding.
        gateway(&["nft","flush","chain","ip","test_nat","post",";",
            "add","rule","ip","test_nat","post","oifname","external",
            "udp","dport","39091","snat","to",to])?;
        Ok(())
    }
    let game=UdpSocket::bind("203.0.113.1:0").await?;
    let relay="198.18.92.10:39091".parse()?;
    let _worker=launch(root,relay,"udp",game.local_addr()?)?;
    let socket=std::net::UdpSocket::bind("198.18.92.1:0")?;
    let (endpoint,connection)=tunnel::connect_protected(relay,"relay.routerx.test",&root.join("client"),socket).await?;
    let mut origin=None;
    let mut data=[0;512];
    for sequence in 0..3u8{
        if sequence==1{
            // The mapping must really expire before QUIC control traffic
            // creates a fresh one. An old port or a game packet fails.
            timeout(Duration::from_secs(8),async{
                while !bindings()?.trim().is_empty(){tokio::time::sleep(Duration::from_millis(150)).await}
                Ok::<(),Box<dyn std::error::Error+Send+Sync>>(())
            }).await??;
            translate("198.18.92.9:42002")?;
            while !bindings()?.contains("dport=42002"){
                tokio::time::sleep(Duration::from_millis(150)).await;
            }
            assert!(timeout(Duration::from_millis(150),game.recv_from(&mut data)).await.is_err());
        }else if sequence==2{
            translate("198.18.92.9:42003")?;
            let changed=Command::new("sudo").args(["-n","ip","route","replace","198.18.92.10/32",
                "via","198.18.92.6","dev","rxlan5"]).status()?;
            assert!(changed.success());
            let next=std::net::UdpSocket::bind("198.18.92.5:0")?;
            next.set_nonblocking(true)?;
            endpoint.rebind(next)?;
        }
        let payload=[sequence;96];
        connection.send_datagram(payload.to_vec().into())?;
        let (size,from)=timeout(Duration::from_secs(3),game.recv_from(&mut data)).await??;
        assert_eq!(&data[..size],&payload);
        assert_eq!(from.ip().to_string(),"203.0.113.2");
        assert_eq!(origin.get_or_insert(from),&from);
        game.send_to(&payload,from).await?;
        assert_eq!(timeout(Duration::from_secs(3),connection.read_datagram()).await??.as_ref(),payload);
        let port=format!("dport={}",42001+u16::from(sequence));
        let client=if sequence==2{"src=198.18.92.5"}else{"src=198.18.92.1"};
        assert!(bindings()?.lines().any(|line|line.contains(client)&&line.contains(&port)));
    }
    assert!(timeout(Duration::from_millis(150),game.recv_from(&mut data)).await.is_err());
    println!("NAT mapping expiry, QUIC keepalive recovery, interface change and stable game origin passed");
    Ok(())
}
