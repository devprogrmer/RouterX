//! Bounded workload for the disposable rxrelay namespace. No external peers.
use super::{launch, timeout, tunnel, Command, Duration, Instant, Path, Result, UdpSocket};
use quinn::Connection;

const ROUNDS: usize = 160;
const FLOWS: usize = 4;
const SIZE: usize = 384;

fn shape(rate: &str) -> Result<()> {
    let status = Command::new("sudo")
        .args(["-n", "ip", "netns", "exec", "rxrelay", "tc", "qdisc", "replace",
               "dev", "rbackup", "root", "netem", "limit", "32", "delay", "4ms", "rate", rate])
        .status()?;
    assert!(status.success());
    Ok(())
}

fn resources() -> Result<(u64, usize)> {
    let pids = Command::new("sudo").args(["-n","ip","netns","pids","rxrelay"]).output()?;
    assert!(pids.status.success());
    let mut peaks = Vec::new();
    for pid in std::str::from_utf8(&pids.stdout)?.split_whitespace() {
        let pid = pid.parse::<u32>()?;
        let Ok(status) = std::fs::read_to_string(format!("/proc/{pid}/status")) else {continue};
        if status.lines().next() != Some("Name:\trouterx-relay") {continue}
        let row = status.lines().find(|line|line.starts_with("VmHWM:")).ok_or("no peak")?;
        let files = Command::new("sudo").args(["-n", "ls", "-1", &format!("/proc/{pid}/fd")]).output()?;
        assert!(files.status.success());
        peaks.push((row.split_whitespace().nth(1).ok_or("no size")?.parse()?,
                    std::str::from_utf8(&files.stdout)?.lines().count()));
    }
    assert_eq!(peaks.len(),1);
    Ok(peaks[0])
}

fn peak_kib() -> Result<u64> {
    Ok(resources()?.0)
}

// Only the isolated, signed lab listener. Keep a healthy session through
// saturation and measure the same process after the handshakes drain.
pub(super) async fn lifecycle(root: &Path) -> Result<()> {
    use tokio::{io::{AsyncReadExt, AsyncWriteExt}, net::{TcpListener, TcpStream}};
    use routerx_core::stream;
    let addr = "198.51.100.2:39121".parse()?;
    let game = TcpListener::bind("203.0.113.1:0").await?;
    let _worker = launch(root, addr, "tls", game.local_addr()?)?;
    let name = "relay.routerx.test";
    let client = root.join("client");
    let mut player = stream::connect(addr, name, &client).await?;
    let (mut origin, _) = game.accept().await?;
    let (_, baseline) = resources()?;
    let mut pending = Vec::with_capacity(80);
    for _ in 0..80 {
        pending.push(TcpStream::connect(addr).await?);
    }
    tokio::time::sleep(Duration::from_millis(100)).await;
    let (_, loaded) = resources()?;
    assert_eq!(loaded, baseline + 63);
    player.write_all(b"g").await?;
    player.flush().await?;
    assert_eq!(origin.read_u8().await?, b'g');
    let mut refused = 0;
    for socket in &mut pending {
        match socket.try_read(&mut [0]) {
            Ok(0) => refused += 1,
            Err(error) if error.kind() == std::io::ErrorKind::WouldBlock => {},
            _ => panic!("unexpected handshake response"),
        }
    }
    assert_eq!(refused, 17);
    for mut socket in pending {
        assert_eq!(socket.read(&mut [0]).await?, 0);
    }
    for _ in 0..16 {
        let mut other = stream::connect(addr, name, &root.join("unrelated")).await?;
        assert!(!matches!(other.read(&mut [0]).await, Ok(1)));
    }
    assert!(timeout(Duration::from_millis(250), game.accept()).await.is_err());
    let (peak, drained) = resources()?;
    assert_eq!(baseline, drained);
    assert!(peak < 131072);
    let mut fresh = stream::connect(addr, name, &client).await?;
    let (mut recovered, _) = game.accept().await?;
    recovered.write_all(b"r").await?;
    assert_eq!(fresh.read_u8().await?, b'r');
    println!("X03 TLS fd={baseline}/{loaded}/{drained} refused={refused} expired=63 denied=16 peak_kib={peak} survivor=ok recovery=ok");
    Ok(())
}

async fn probe(link: &Connection, tag: u8) -> Result<()> {
    link.send_datagram(vec![tag].into())?;
    assert_eq!(timeout(Duration::from_secs(1),link.read_datagram()).await??.as_ref(), &[tag]);
    Ok(())
}

// Bound both the run duration and the number of submitted game packets.
// The first flow offers twelve times the traffic of each other flow.
struct Delivery {
    flow: usize,
    count: usize,
    last_quarter: usize,
}

// Only compare identical offered loads. The saturated producer is measured
// separately so excessive demand cannot make the peers look more equitable.
fn fairness(counts: &[usize]) -> f64 {
    let sum = counts.iter().sum::<usize>() as f64;
    let squares = counts.iter().map(|&v| (v as f64).powi(2)).sum::<f64>();
    if squares == 0.0 {return 0.0}
    sum * sum / (counts.len() as f64 * squares)
}

#[test]
fn fairness_distinguishes_silence_from_equal_delivery() {
    assert_eq!(fairness(&[0,0,0]),0.0);
    assert_eq!(fairness(&[100,100,100]),1.0);
    assert!(fairness(&[0,100,100])<0.7);
    assert!(fairness(&[143,145,141])>0.99);
}

async fn measure(id: u8, link: Connection) -> Result<Delivery> {
    let burst = if id==0 {12} else {1};
    let total = ROUNDS*burst;
    let mut arrivals=vec![None;total];
    let mut submitted=vec![None;total];
    let capacity=link.datagram_send_buffer_space();
    // Pinned quinn-proto reserves one Datagram (a Bytes handle) even when
    // idle. Its API reports room for payload after this reservation.
    let reservation=std::mem::size_of::<bytes::Bytes>();
    assert_eq!(capacity+reservation,16*1024,"unexpected game send budget");
    let mut min_space=capacity;
    let mut timer=tokio::time::interval(Duration::from_millis(5));
    timer.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Delay);
    let mut sent=0;
    let start=Instant::now();
    let mut finish=tokio::time::Instant::now()+Duration::from_secs(4);
    loop {
        tokio::select! {
            _=timer.tick(), if sent<total=>{
                for _ in 0..burst {
                    let mut packet=[id;SIZE];
                    packet[1..3].copy_from_slice(&(sent as u16).to_be_bytes());
                    submitted[sent]=Some(Instant::now());
                    link.send_datagram(packet.to_vec().into())?;
                    min_space=min_space.min(link.datagram_send_buffer_space());
                    sent+=1;
                }
                if sent==total {finish=tokio::time::Instant::now()+Duration::from_millis(500)}
            }
            data=link.read_datagram()=>{
                let data=data?;
                assert_eq!(data.len(),SIZE);
                assert_eq!(data[0],id);
                assert!(data[3..].iter().all(|byte|*byte==id));
                let sequence=usize::from(u16::from_be_bytes([data[1],data[2]]));
                let elapsed=submitted[sequence].expect("unsent reply").elapsed().as_micros();
                assert!(arrivals[sequence].replace(elapsed).is_none());
            }
            _=tokio::time::sleep_until(finish)=>break,
        }
    }
    assert_eq!(sent,total);
    // Measure the tail of the submission sequence. A delayed packet from
    // the slow phase cannot count as a successful post-recovery write.
    let last_quarter=arrivals[total*3/4..].iter().flatten().count();
    let variation:Vec<_>=arrivals.windows(2).filter_map(|pair| {
        Some(pair[0]?.abs_diff(pair[1]?))
    }).collect();
    let mut delays:Vec<_>=arrivals.into_iter().flatten().collect();
    delays.sort_unstable();
    let count=delays.len();
    assert!(count>0,"flow {id} starved");
    let percentile=|p:usize|delays[(count*p).div_ceil(100)-1];
    let bps=(count*SIZE*8) as f64/start.elapsed().as_secs_f64();
    println!("flow={id} client_payload_capacity_bytes={capacity} reservation_bytes={reservation} sampled_peak_queued_bytes={}",capacity-min_space);
    println!("competing flow={id} sent={total} received={count} lost={} payload_bps={bps:.0} p50_us={} p95_us={} p99_us={} congestion_events={}",
        total-count,percentile(50),percentile(95),percentile(99),link.stats().path.congestion_events);
    if !variation.is_empty() {
        println!("flow={id} consecutive_pairs={} mean_adjacent_rtt_delta_us={} late_submissions_delivered={last_quarter}",
            variation.len(),variation.iter().sum::<u128>()/variation.len() as u128);
    }
    Ok(Delivery {flow:usize::from(id),count,last_quarter})
}

pub(super) async fn competing(root: &Path) -> Result<()> {
    let game=UdpSocket::bind("203.0.113.1:0").await?;
    let relay="198.51.100.2:39120".parse()?;
    let _worker=launch(root,relay,"udp",game.local_addr()?)?;
    let client=root.join("client");
    let dial=||tunnel::connect(relay,"relay.routerx.test",&client);
    let echo=tokio::spawn(async move {
        let mut data=[0;SIZE+1];
        loop {
            let (n,from)=game.recv_from(&mut data).await.unwrap();
            assert!(n==SIZE || n==1);
            assert_eq!(game.send_to(&data[..n],from).await.unwrap(),n);
        }
    });
    let before=peak_kib()?;
    let mut slots=Vec::with_capacity(64);
    for _ in 0..64 {slots.push(dial().await?)}
    for (_,link) in &slots {probe(link,42).await?}
    let Err(error)=timeout(Duration::from_secs(2),dial()).await? else {panic!("slot 65 admitted")};
    assert!(matches!(error.downcast_ref::<quinn::ConnectionError>(),
        Some(quinn::ConnectionError::ConnectionClosed(close))
            if close.error_code==quinn::TransportErrorCode::CONNECTION_REFUSED),"{error}");
    shape("2mbit")?;
    let mut tasks=tokio::task::JoinSet::new();
    for (index,(_,link)) in slots.iter().take(FLOWS).enumerate() {
        tasks.spawn(measure(index as u8,link.clone()));
    }
    tokio::time::sleep(Duration::from_millis(400)).await;
    shape("15mbit")?;
    let mut delivered=[0;FLOWS];
    let mut recovered=[0;FLOWS];
    while let Some(result)=tasks.join_next().await {
        let report=result??;
        delivered[report.flow]=report.count;
        recovered[report.flow]=report.last_quarter;
    }
    let score=fairness(&delivered[1..]);
    println!("competing received={delivered:?} final_quarter={recovered:?} equal_load_jain={score:.4}");
    assert!(score>=0.95, "uneven service among equal demands");
    for i in 1..FLOWS {
        assert!(delivered[i]>=ROUNDS/2, "insufficient quiet flow delivery {i}");
        assert!(recovered[i]>=ROUNDS/8, "quiet flow did not recover {i}");
    }
    assert!(recovered[0]>=ROUNDS/4, "busy flow did not recover");
    let peak=peak_kib()?;
    assert!(peak<131072,"relay peak exceeded 128 MiB");
    let (_,last)=slots.last().unwrap();
    last.close(0u8.into(),b"routerx/disconnect");
    timeout(Duration::from_secs(2),last.closed()).await?;
    tokio::time::sleep(Duration::from_millis(200)).await;
    let (_endpoint,new)=dial().await?;
    probe(&new,7).await?;
    // Check every original surviving connection, including the idle ones.
    for (i,(_,link)) in slots[..63].iter().enumerate() {probe(link,8+i as u8).await?}
    echo.abort();
    assert!(echo.await.unwrap_err().is_cancelled());
    assert!(Command::new("sudo").args(["-n","ip","netns","exec","rxrelay","tc",
        "qdisc","del","dev","rbackup","root"]).status()?.success());
    println!("competing slots=64 refused=1 reclaimed=1 peak_before_kib={before} peak_loaded_kib={peak}");
    Ok(())
}
