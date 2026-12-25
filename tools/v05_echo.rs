//! Same hosted-only driver copied into both locked source trees.
use bytes::Bytes;
use routerx_core::tunnel::{self, Result};
use std::net::{SocketAddr, UdpSocket as StdUdp};
use std::path::Path;
use std::time::{Duration, Instant};
use tokio::net::UdpSocket;
use tokio::time::{sleep, timeout};

const COUNT: usize = 120_000;
const LIMIT: Duration = Duration::from_secs(2);

async fn echo(
    connection: &quinn::Connection,
    game: &UdpSocket,
    sequence: usize,
) -> Result<SocketAddr> {
    let len = [64, 256, 1148][sequence % 3];
    let mut payload = vec![0x5a; len];
    payload[..8].copy_from_slice(&(sequence as u64).to_be_bytes());
    let packet = Bytes::from(payload);
    connection.send_datagram(packet.clone())?;
    let mut buf = [0; 1151];
    let (n, source) = game.recv_from(&mut buf).await?;
    assert_eq!(&buf[..n], packet.as_ref());
    assert_eq!(game.send_to(&buf[..n], source).await?, n);
    assert_eq!(connection.read_datagram().await?, packet);
    Ok(source)
}

fn distribution(name: &str, samples: &mut [u128]) {
    samples.sort_unstable();
    for p in [50, 95, 99] {
        let rank = (samples.len() * p).div_ceil(100);
        println!("{name}_p{p}_ns {}", samples[rank - 1]);
    }
    println!("{name}_count {}", samples.len());
    println!("{name}_max_ns {}", samples.last().unwrap());
}

fn relay_cost(pid: u32) -> Result<(u64, u64)> {
    let stat = std::fs::read_to_string(format!("/proc/{pid}/stat"))?;
    let fields: Vec<_> = stat.rsplit_once(')').ok_or("stat")?.1.split_whitespace().collect();
    let ticks = fields[11].parse::<u64>()? + fields[12].parse::<u64>()?;
    let status = std::fs::read_to_string(format!("/proc/{pid}/status"))?;
    let rss = status.lines().find(|line| line.starts_with("VmRSS:"))
        .and_then(|line| line.split_whitespace().nth(1)).ok_or("RSS")?.parse()?;
    Ok((ticks, rss))
}

#[tokio::main(flavor = "current_thread")]
async fn main() -> Result<()> {
    let args: Vec<_> = std::env::args().collect();
    let pid = args[2].parse()?;
    let client = Path::new(&args[1]);
    let relay = "127.0.0.1:49101".parse()?;
    let game = UdpSocket::bind("192.0.2.1:49100").await?;
    let mut setup = Vec::new();
    let mut recovery = Vec::new();
    let mut cleanup = Vec::new();
    for i in 0..20 {
        let start = Instant::now();
        let (endpoint, c) = tunnel::connect_protected(relay, "relay.routerx.test", client,
            StdUdp::bind("127.0.0.1:0")?).await?;
        let source = timeout(LIMIT, echo(&c, &game, 2 * i)).await??;
        setup.push(start.elapsed().as_nanos());
        let start = Instant::now();
        let other = StdUdp::bind("127.0.0.2:0")?;
        other.set_nonblocking(true)?;
        endpoint.rebind(other)?;
        assert_eq!(timeout(LIMIT, echo(&c, &game, 2 * i + 1)).await??, source);
        recovery.push(start.elapsed().as_nanos());
        let start = Instant::now();
        c.close(0u8.into(), b"routerx/disconnect");
        timeout(LIMIT, endpoint.wait_idle()).await?;
        cleanup.push(start.elapsed().as_nanos());
    }
    distribution("setup", &mut setup);
    distribution("rebind", &mut recovery);
    distribution("cleanup", &mut cleanup);

    let (endpoint, c) = tunnel::connect(relay, "relay.routerx.test", client).await?;
    let mut mapping = None;
    for i in 0..2000 {
        let source = timeout(LIMIT, echo(&c, &game, i + 40)).await??;
        assert_eq!(*mapping.get_or_insert(source), source);
    }
    let idle = relay_cost(pid)?;
    sleep(Duration::from_secs(1)).await;
    let (ticks, rss) = relay_cost(pid)?;
    println!("idle_ticks {}", ticks - idle.0);
    println!("rss_0 {rss}");
    let mut times = Vec::with_capacity(COUNT);
    let initial = c.stats();
    let start = Instant::now();
    for i in 0..COUNT {
        let sent = Instant::now();
        let source = timeout(LIMIT, echo(&c, &game, i + 2040)).await??;
        times.push(sent.elapsed().as_nanos());
        assert_eq!(Some(source), mapping);
        if (i + 1) % 20 == 0 {
            sleep(Duration::from_millis(1)).await;
        }
        if (i + 1) % 10000 == 0 {
            println!("rss_{} {}", i + 1, relay_cost(pid)?.1);
        }
    }
    println!("elapsed_ns {}", start.elapsed().as_nanos());
    println!("ticks {}", relay_cost(pid)?.0 - ticks);
    let end = c.stats();
    println!("wire_bytes {}", (end.udp_tx.bytes - initial.udp_tx.bytes)
        + (end.udp_rx.bytes - initial.udp_rx.bytes));
    println!("payload_bytes {}", 2 * (64 + 256 + 1148) * (COUNT / 3));
    println!("lost_packets {}", end.path.lost_packets - initial.path.lost_packets);
    distribution("echo", &mut times);
    let mut extra = [0; 1151];
    assert!(timeout(Duration::from_millis(50), game.recv_from(&mut extra)).await.is_err());
    assert!(timeout(Duration::from_millis(50), c.read_datagram()).await.is_err());
    c.close(0u8.into(), b"routerx/disconnect");
    timeout(LIMIT, endpoint.wait_idle()).await?;
    Ok(())
}
