//! V01. Inject a repeatable frame schedule above QUIC so ACKs, probes and
//! runner scheduling cannot change the identity of the affected game packets.
use super::*;
use routerx_core::multipath::{Window, frame};

const SIZE: usize = 256;
const SEED: u32 = 0x5601;
const COUNT: u8 = 80;

#[derive(Debug)]
struct Slot {
    id: u8,
    drop_primary: bool,
    duplicate: bool,
    delay_ms: u64,
}

fn trace() -> Vec<Slot> {
    let mut state = SEED;
    let mut queue_free = 0;
    let mut slots = Vec::new();
    for id in 0..COUNT {
        state = state.wrapping_mul(1664525).wrapping_add(1013904223);
        let mut slot = Slot { id, drop_primary: false, duplicate: false, delay_ms: 0 };
        match id {
            0..=15 => slot.drop_primary = state >> 30 == 0,
            16..=31 => slot.drop_primary = (19..=24).contains(&id),
            32..=39 => slot.duplicate = id & 1 == 0,
            48..=55 => slot.delay_ms = 8 + u64::from(state >> 29),
            56..=71 => {
                // Virtual FIFO, four packets including service. One arrival
                // per ms, one 256-byte payload served per 4 ms (512 kbit/s).
                let arrival = u64::from(id - 56);
                if queue_free > arrival + 12 {
                    slot.drop_primary = true;
                } else {
                    queue_free = queue_free.max(arrival) + 4;
                    slot.delay_ms = queue_free - arrival;
                }
            }
            72..=75 => slot.drop_primary = true,
            _ => {}
        }
        slots.push(slot);
    }
    for i in (40..48).step_by(2) {
        slots.swap(i, i + 1);
    }
    assert_eq!(slots[56..72].iter().filter(|s| s.drop_primary).count(), 9);
    assert!(slots[..16].iter().any(|s| s.drop_primary));
    slots
}

async fn compare(root: &Path, legs: usize, slots: &[Slot]) -> Result<()> {
    let target = lookup(false).await?.ok_or("missing synthetic A record")?;
    assert_eq!(target, std::net::Ipv4Addr::new(203, 0, 113, 1));
    let game = UdpSocket::bind((target, 0)).await?;
    let direct = UdpSocket::bind("203.0.113.1:0").await?;
    direct.connect(game.local_addr()?).await?;
    let _relay = if legs > 0 {
        Some(launch(root, "0.0.0.0:39261".parse()?, "redundant", game.local_addr()?)?)
    } else {
        None
    };
    let mut links = Vec::new();
    for addr in ["192.0.2.2:39261", "198.51.100.2:39261"].into_iter().take(legs) {
        links.push(tunnel::connect(addr.parse()?, "relay.routerx.test", &root.join("client")).await?);
    }
    let mut replies = Window::default();
    let mut source = None;
    let mut buf = [0; SIZE + 1];
    let mut times = Vec::new();
    let mut delivered = [false; COUNT as usize];
    let mut active_us = 0u128;
    let mut copies = 0;
    let mut duplicates = 0;
    // Register the return paths individually before measuring.
    for slot in [Slot { id: 250, drop_primary: false, duplicate: false, delay_ms: 0 },
                 Slot { id: 251, drop_primary: false, duplicate: false, delay_ms: 0 }]
        .iter().chain(slots)
    {
        let warm = slot.id >= COUNT;
        let seq = if warm { slot.id - 250 } else { slot.id + 2 };
        let payload = [slot.id; SIZE];
        let start = Instant::now();
        if slot.delay_ms != 0 {
            tokio::time::sleep(Duration::from_millis(slot.delay_ms)).await;
        }
        if slot.drop_primary && legs < 2 {
            continue;
        }
        let repeat = 1 + usize::from(slot.duplicate);
        if legs == 0 {
            for _ in 0..repeat {
                direct.send(&payload).await?;
            }
        } else {
            let packet = frame(u64::from(seq), &payload)?;
            for (index, (_, link)) in links.iter().enumerate() {
                if (warm && index != usize::from(seq) % legs)
                    || (index == 0 && slot.drop_primary) {
                    continue;
                }
                let sends = if index == 0 { repeat } else { 1 };
                for _ in 0..sends {
                    link.send_datagram(packet.clone())?;
                }
            }
        }
        if !warm {
            copies += usize::from(legs == 2) + if slot.drop_primary { 0 } else { repeat };
        }
        // Submit both frames before reading. Direct UDP exposes wire order,
        // redundant grants must restore the original sequence at the game.
        if legs > 0 && (40..48).contains(&slot.id) && slot.id & 1 == 1 {
            active_us += start.elapsed().as_micros();
            continue;
        }
        let count = if legs > 0 && (40..48).contains(&slot.id) { 2 } else { 1 };
        for offset in 0..count {
            let id = slot.id + offset;
            let payload = [id; SIZE];
            let (n, peer) = game.recv_from(&mut buf).await?;
            assert_eq!(&buf[..n], payload);
            assert_eq!(*source.get_or_insert(peer), peer);
            if legs == 0 && slot.duplicate {
                let (n, other) = game.recv_from(&mut buf).await?;
                assert_eq!(other, peer);
                assert_eq!(&buf[..n], payload);
                duplicates += 1;
            }
            game.send_to(&payload, peer).await?;
            if legs == 0 {
                let n = direct.recv(&mut buf).await?;
                assert_eq!(&buf[..n], payload);
            } else {
                for (index, (_, link)) in links.iter().enumerate() {
                    if warm && seq == 0 && index == 1 {
                        continue;
                    }
                    let reply = link.read_datagram().await?;
                    assert_eq!(reply.get(8..), Some(payload.as_slice()));
                    assert_eq!(replies.decode(reply).is_some(), index == 0);
                }
            }
            if !warm {
                assert!(!std::mem::replace(&mut delivered[usize::from(id)], true));
                times.push(start.elapsed().as_micros());
            }
        }
        if !warm { active_us += start.elapsed().as_micros(); }
    }
    assert!(timeout(Duration::from_millis(100), game.recv_from(&mut buf)).await.is_err());
    for slot in slots {
        assert_eq!(delivered[usize::from(slot.id)], legs == 2 || !slot.drop_primary);
    }
    let jitter = times.windows(2).map(|p| p[0].abs_diff(p[1])).sum::<u128>()
        / (times.len() - 1) as u128;
    let kbps = times.len() as u128 * SIZE as u128 * 8000 / active_us.max(1);
    times.sort_unstable();
    let percentile = |p: usize| times[(times.len() * p).div_ceil(100) - 1];
    println!("V01 seed={SEED} legs={legs} unique={}/{COUNT} copies={copies} origin_duplicates={duplicates} recovery=4/4 completion_us_p50_p95_p99={}/{}/{} mean_abs_delta_us={jitter} active_payload_kbps={kbps}",
             times.len(), percentile(50), percentile(95), percentile(99));
    Ok(())
}

// A fixed A query and disposable loopback DNS responder. Never consult the
// runner resolver. A failed lookup must not supply a game destination.
async fn lookup(fail: bool) -> Result<Option<std::net::Ipv4Addr>> {
    let stub = UdpSocket::bind("127.0.0.1:0").await?;
    let client = UdpSocket::bind("127.0.0.1:0").await?;
    client.connect(stub.local_addr()?).await?;
    stub.connect(client.local_addr()?).await?;
    let query = b"\x56\x01\x01\x00\x00\x01\x00\x00\x00\x00\x00\x00\x04game\x04test\x00\x00\x01\x00\x01";
    client.send(query).await?;
    let mut buf = [0; 128];
    let len = stub.recv(&mut buf).await?;
    assert_eq!(&buf[..len], query);
    let mut response = query.to_vec();
    response[2] = 0x81;
    response[3] = if fail { 0x82 } else { 0x80 };
    if !fail {
        response[7] = 1;
        response.extend_from_slice(b"\xc0\x0c\x00\x01\x00\x01\x00\x00\x00\x01\x00\x04\xcb\x00\x71\x01");
    }
    stub.send(&response).await?;
    let n = client.recv(&mut buf).await?;
    assert_eq!(&buf[..n], response);
    if buf[3] & 15 == 2 {
        assert_eq!(buf[7], 0);
        return Ok(None);
    }
    assert_eq!(buf[3] & 15, 0);
    assert_eq!(buf[7], 1);
    Ok(Some(std::net::Ipv4Addr::from(<[u8; 4]>::try_from(&buf[n - 4..n])?)))
}

fn admin(args: &[&str]) -> Result<String> {
    let out = Command::new("sudo").arg("-n").args(args).output()?;
    if !out.status.success() {
        return Err(String::from_utf8_lossy(&out.stderr).into_owned().into());
    }
    Ok(String::from_utf8(out.stdout)?)
}

// Last operation in the disposable forwarding topology. Host sends via
// rxhost, relay returns through rbackup. Only the return link is shaped.
async fn asymmetric(root: &Path) -> Result<()> {
    admin(&["ip", "-6", "addr", "add", "fd42:8::1/64", "dev", "hbackup", "nodad"])?;
    admin(&["ip", "-n", "rxrelay", "-6", "addr", "add", "fd42:8::2/64", "dev", "rbackup", "nodad"])?;
    admin(&["ip", "-n", "rxrelay", "-6", "route", "add", "fd42:7::1/128", "via", "fd42:8::1", "dev", "rbackup"])?;
    assert!(admin(&["ip", "-6", "route", "get", "fd42:7::2"])?.contains("dev rxhost"));
    assert!(admin(&["ip", "-n", "rxrelay", "-6", "route", "get", "fd42:7::1"])?.contains("dev rbackup"));
    admin(&["ip", "netns", "exec", "rxrelay", "tc", "qdisc", "replace", "dev", "rbackup",
            "root", "tbf", "rate", "512kbit", "burst", "2048", "latency", "250ms"])?;
    let addr = "[fd42:7::2]:39262".parse()?;
    let game = UdpSocket::bind("[fd42:7::1]:0").await?;
    let _relay = launch(root, addr, "udp", game.local_addr()?)?;
    let (_ep, link) = tunnel::connect(addr, "relay.routerx.test", &root.join("client")).await?;
    let mut buf = [0; 1025];
    let mut origin = None;
    let start = Instant::now();
    for id in 0..32u8 {
        let data = [id; 1024];
        link.send_datagram(data.to_vec().into())?;
        let (n, peer) = game.recv_from(&mut buf).await?;
        assert_eq!(*origin.get_or_insert(peer), peer);
        assert_eq!(&buf[..n], data);
        game.send_to(&data, peer).await?;
        assert_eq!(link.read_datagram().await?.as_ref(), data);
    }
    let elapsed = start.elapsed().as_millis();
    assert!(elapsed >= 450);
    let stats = admin(&["ip", "netns", "exec", "rxrelay", "tc", "-s", "qdisc", "show", "dev", "rbackup"])?;
    assert!(stats.contains("qdisc tbf"));
    println!("V01 IPv6 rxhost/rbackup 32/32 elapsed_ms={elapsed} payload_kbps={} {stats}", 32 * 1024 * 8 / elapsed);
    Ok(())
}

pub(super) async fn exercise(root: &Path) -> Result<()> {
    assert_eq!(std::env::var("RUNNER_ENVIRONMENT")?, "github-hosted");
    assert_eq!(std::env::var("GITHUB_ACTIONS")?, "true");
    assert_eq!(lookup(true).await?, None);
    assert_eq!(lookup(false).await?, Some(std::net::Ipv4Addr::new(203, 0, 113, 1)));
    println!("V01 local DNS SERVFAIL then game.test A restored");
    let slots = trace();
    println!("V01 primary drops {:?}", slots.iter().filter(|s| s.drop_primary).map(|s| s.id).collect::<Vec<_>>());
    for legs in 0..=2 {
        compare(root, legs, &slots).await?;
    }
    asymmetric(root).await
}
