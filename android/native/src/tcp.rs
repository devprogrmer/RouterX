//! Terminate only the signed TCP tuple on the app side of the TUN.
//! Each accepted socket owns one bounded pipe and one authenticated stream.
use super::{tunnel, Result, SLOTS};
use routerx_core::selection::{select, History, Selected};
use smoltcp::{
    iface::{Config, Interface, SocketSet},
    phy::{self, Device, DeviceCapabilities, Medium},
    socket::tcp::{Socket, SocketBuffer, State},
    time::Instant as Stamp,
    wire::{HardwareAddress, IpCidr},
};
use std::{
    fs::File,
    io::{Read, Write},
    net::SocketAddr,
    os::fd::AsRawFd,
    pin::Pin,
    sync::Arc,
    task::{Context, Poll, Wake, Waker},
    time::{Duration, Instant},
};
use tokio::{
    io::{unix::AsyncFd, AsyncRead, AsyncWrite, DuplexStream, ReadBuf},
    task::JoinHandle,
    time::timeout,
};

const WINDOW: usize = 32768;
const SETUP: Duration = Duration::from_secs(6);
const IDLE: Duration = Duration::from_secs(120);

struct Tun {
    file: AsyncFd<File>,
    input: Option<Vec<u8>>,
    mtu: usize,
    failed: bool,
}

struct Rx(Vec<u8>);
struct Tx<'a>(&'a mut Tun);

impl phy::RxToken for Rx {
    fn consume<R, F: FnOnce(&[u8]) -> R>(self, f: F) -> R {
        f(&self.0)
    }
}

impl phy::TxToken for Tx<'_> {
    fn consume<R, F: FnOnce(&mut [u8]) -> R>(self, len: usize, f: F) -> R {
        let mut bytes = vec![0; len];
        let result = f(&mut bytes);
        match self.0.file.get_ref().write(&bytes) {
            Ok(n) if n == len => {}
            // TCP handles a dropped frame through retransmission. Never queue
            // another unbounded copy behind a blocked VPN file descriptor.
            Err(e) if e.kind() == std::io::ErrorKind::WouldBlock => {}
            _ => self.0.failed = true,
        }
        result
    }
}

impl Device for Tun {
    type RxToken<'a> = Rx;
    type TxToken<'a> = Tx<'a>;

    fn receive(&mut self, _: Stamp) -> Option<(Rx, Tx<'_>)> {
        Some((Rx(self.input.take()?), Tx(self)))
    }

    fn transmit(&mut self, _: Stamp) -> Option<Tx<'_>> {
        Some(Tx(self))
    }

    fn capabilities(&self) -> DeviceCapabilities {
        let mut caps = DeviceCapabilities::default();
        caps.medium = Medium::Ip;
        caps.max_transmission_unit = self.mtu;
        caps
    }
}

// Reject fragments, extension headers and other protocols before the stack.
// smoltcp also validates IP and TCP checksums, lengths and sequence numbers.
pub(super) fn allowed(packet: &[u8], game: SocketAddr) -> bool {
    let offset = match game {
        SocketAddr::V4(v)
            if packet.len() >= 40
                && packet[0] == 0x45
                && packet[9] == 6
                && packet[6] & 0xbf == 0
                && packet[7] == 0
                && packet[12..16] == [10, 90, 0, 1]
                && packet[16..20] == v.ip().octets() =>
        {
            20
        }
        SocketAddr::V6(v)
            if packet.len() >= 60
                && packet[0] >> 4 == 6
                && packet[6] == 6
                && packet[8..24] == [0xfd, 0, 0, 0x90, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1]
                && packet[24..40] == v.ip().octets() =>
        {
            40
        }
        _ => return false,
    };
    packet[offset..offset + 2] != [0, 0]
        && packet[offset + 2..offset + 4] == game.port().to_be_bytes()
}

#[test]
fn tuple_filter_rejects_truncation_and_scope_changes() {
    let game = "192.0.2.1:49100".parse().unwrap();
    let mut packet = [0; 40];
    packet[0] = 0x45;
    packet[9] = 6;
    packet[12..20].copy_from_slice(&[10, 90, 0, 1, 192, 0, 2, 1]);
    packet[20..24].copy_from_slice(&[1, 2, 191, 204]);
    assert!(allowed(&packet, game));
    for end in 0..packet.len() {
        assert!(!allowed(&packet[..end], game));
    }
    for index in [0, 6, 7, 9, 12, 16, 22, 23] {
        packet[index] ^= 1;
        assert!(!allowed(&packet, game));
        packet[index] ^= 1;
    }
    let remote = "[2001:db8::1]:49100".parse().unwrap();
    let mut v6 = [0; 60];
    v6[0] = 0x60;
    v6[6] = 6;
    let client: std::net::Ipv6Addr = "fd00:90::1".parse().unwrap();
    let server: std::net::Ipv6Addr = "2001:db8::1".parse().unwrap();
    v6[8..24].copy_from_slice(&client.octets());
    v6[24..40].copy_from_slice(&server.octets());
    v6[40..44].copy_from_slice(&packet[20..24]);
    assert!(allowed(&v6, remote));
    assert!(!allowed(&v6, game));
    v6[6] = 44;
    assert!(!allowed(&v6, remote));
}

struct Fallback {
    socket: tokio::net::TcpSocket,
    config: rustls::ClientConfig,
    history: History,
    id: u64,
    budget: Duration,
}

async fn bridge(
    ep: quinn::Endpoint,
    relay: SocketAddr,
    name: String,
    pipe: DuplexStream,
    fallback: Option<Fallback>,
) -> Result<()> {
    let deadline = tokio::time::Instant::now() + SETUP;
    let connect = async { Ok(ep.connect(relay, &name)?.await?) };
    let conn = if let Some(plan) = fallback {
        let tls = routerx_core::stream::connect_with(plan.socket, relay, &name, plan.config);
        let alternate = async { tokio::time::timeout_at(deadline, tls).await? };
        match select(&plan.history, plan.id, plan.budget, connect, alternate).await? {
            Selected::Quic(conn) => conn,
            Selected::Tls(stream) => {
                let (read, write) = tokio::io::split(pipe);
                let (rx, tx) = tokio::io::split(stream);
                let stall = routerx_core::stream::STALL;
                tokio::try_join!(
                    routerx_core::stream::pump(read, tx, stall),
                    routerx_core::stream::pump(rx, write, stall)
                )?;
                return Ok(());
            }
        }
    } else {
        tokio::time::timeout_at(deadline, connect).await??
    };
    let open = tunnel::open_game_stream(&conn);
    let (mut send, recv) = tokio::time::timeout_at(deadline, open).await??;
    let (read, write) = tokio::io::split(pipe);
    let up = async {
        routerx_core::stream::pump(read, &mut send, routerx_core::stream::STALL).await?;
        if timeout(routerx_core::stream::STALL, send.stopped())
            .await?
            .map_err(std::io::Error::other)?
            .is_some()
        {
            return Err(std::io::Error::other("upload reset"));
        }
        Ok::<_, std::io::Error>(())
    };
    tokio::try_join!(
        up,
        routerx_core::stream::pump(recv, write, routerx_core::stream::STALL)
    )?;
    drop(conn);
    Ok(())
}

struct Ready(tokio::sync::Notify);

impl Wake for Ready {
    fn wake(self: Arc<Self>) {
        self.0.notify_one();
    }
}

struct Link {
    pipe: DuplexStream,
    worker: JoinHandle<Result<()>>,
    fin: bool,
    eof: bool,
    done: bool,
    last: Instant,
}

impl Drop for Link {
    fn drop(&mut self) {
        self.worker.abort();
    }
}

impl Link {
    // Poll only space already reserved in the receiving buffer. A full
    // direction leaves the other direction and all other slots runnable.
    fn transfer(&mut self, socket: &mut Socket<'_>, waker: &Waker) -> Result<bool> {
        let mut cx = Context::from_waker(waker);
        if !self.done {
            if let Poll::Ready(result) =
                std::future::Future::poll(Pin::new(&mut self.worker), &mut cx)
            {
                result??;
                self.done = true;
            }
        }
        let mut reply = false;
        if socket.can_recv() {
            socket.recv(
                |bytes| match Pin::new(&mut self.pipe).poll_write(&mut cx, bytes) {
                    Poll::Ready(Ok(n)) if n > 0 => {
                        self.last = Instant::now();
                        (n, Ok(()))
                    }
                    Poll::Pending => (0, Ok(())),
                    _ => (0, Err("pipe closed")),
                },
            )??;
        } else if !socket.may_recv() && !self.fin {
            if let Poll::Ready(r) = Pin::new(&mut self.pipe).poll_shutdown(&mut cx) {
                r?;
                self.fin = true;
            }
        }
        if !self.eof && socket.can_send() {
            let eof = socket.send(|space| {
                let mut buf = ReadBuf::new(space);
                match Pin::new(&mut self.pipe).poll_read(&mut cx, &mut buf) {
                    Poll::Ready(Ok(())) => {
                        let n = buf.filled().len();
                        if n > 0 {
                            reply = true;
                            self.last = Instant::now();
                        }
                        (n, Ok(n == 0))
                    }
                    Poll::Pending => (0, Ok(false)),
                    Poll::Ready(Err(e)) => (0, Err(e)),
                }
            })??;
            if eof {
                self.eof = true;
                socket.close();
            }
        }
        if self.last.elapsed() >= IDLE {
            return Err("idle stream".into());
        }
        Ok(reply)
    }
}

pub(super) async fn run(
    file: File,
    ep: &quinn::Endpoint,
    (game, relay): (SocketAddr, SocketAddr),
    name: &str,
    fallback: Option<rustls::ClientConfig>,
    mut ingress: Option<tokio::sync::mpsc::Receiver<Vec<u8>>>,
    mut live: impl FnMut(bool, Option<i32>) -> Result<bool>,
) -> Result<()> {
    use ring::rand::{SecureRandom, SystemRandom};
    let mut device = Tun {
        file: AsyncFd::new(file)?,
        input: None,
        mtu: if game.is_ipv4() { 1178 } else { 1280 },
        failed: false,
    };
    let mut config = Config::new(HardwareAddress::Ip);
    let mut seed = [0; 8];
    SystemRandom::new()
        .fill(&mut seed)
        .map_err(|_| "random seed")?;
    config.random_seed = u64::from_ne_bytes(seed);
    let mut iface = Interface::new(config, &mut device, Stamp::from_millis(0));
    iface.update_ip_addrs(|ips| {
        ips.push(IpCidr::new(game.ip().into(), 0)).unwrap();
    });
    let mut sockets = SocketSet::new(vec![]);
    let handles = std::array::from_fn::<_, SLOTS, _>(|_| {
        let buffer = || SocketBuffer::new(vec![0; WINDOW]);
        let mut socket = Socket::new(buffer(), buffer());
        socket.set_timeout(Some(smoltcp::time::Duration::from_secs(20)));
        socket.set_nagle_enabled(false);
        sockets.add(socket)
    });
    let mut links: [Option<Link>; SLOTS] = std::array::from_fn(|_| None);
    let history = History::default();
    let mut id = 0u64;
    let start = Instant::now();
    let mut checked = None;
    let mut confirmed = false;
    let mut report = false;
    let mut packet = [0; 1501];
    let ready = Arc::new(Ready(tokio::sync::Notify::new()));
    let waker = Waker::from(ready.clone());
    loop {
        if report || checked.is_none_or(|t: Instant| t.elapsed() >= Duration::from_millis(100)) {
            if !live(report, None)? {
                return Ok(());
            }
            checked = Some(Instant::now());
            report = false;
        }
        let now = Stamp::from_millis(start.elapsed().as_millis() as i64);
        iface.poll(now, &mut device, &mut sockets);
        for (i, h) in handles.iter().enumerate() {
            let s = sockets.get_mut::<Socket>(*h);
            let occupied = links.iter().flatten().count();
            let slot = &mut links[i];
            match s.state() {
                State::Closed => {
                    *slot = None;
                    s.listen(game.port())?;
                }
                State::Listen => {}
                // The peer's final data and FIN may arrive together after
                // our FIN. Drain that data and finish QUIC before releasing.
                State::TimeWait if slot.as_ref().is_none_or(|link| link.done) => {
                    *slot = None;
                }
                State::SynReceived | State::SynSent => {}
                _ => {
                    if slot.is_none() {
                        let plan = if let Some(config) = &fallback {
                            let socket = if relay.is_ipv4() {
                                tokio::net::TcpSocket::new_v4()
                            } else {
                                tokio::net::TcpSocket::new_v6()
                            };
                            let Ok(socket) = socket else {
                                s.abort();
                                continue;
                            };
                            if !live(false, Some(socket.as_raw_fd()))? {
                                s.abort();
                                continue;
                            }
                            id = id.checked_add(1).ok_or("setup sequence")?;
                            let limit = Duration::from_millis(1200);
                            let budget = history
                                .lock()
                                .map_err(|_| "setup history unavailable")?
                                .budget(Instant::now(), limit, occupied);
                            Some(Fallback {
                                socket,
                                config: config.clone(),
                                history: history.clone(),
                                id,
                                budget,
                            })
                        } else {
                            None
                        };
                        let (pipe, remote) = tokio::io::duplex(WINDOW);
                        *slot = Some(Link {
                            pipe,
                            worker: tokio::spawn(bridge(
                                ep.clone(),
                                relay,
                                name.to_owned(),
                                remote,
                                plan,
                            )),
                            fin: false,
                            eof: false,
                            done: false,
                            last: Instant::now(),
                        });
                    }
                    let link = slot.as_mut().ok_or("missing TCP slot")?;
                    match link.transfer(s, &waker) {
                        Ok(true) if !confirmed => {
                            confirmed = true;
                            report = true;
                        }
                        Ok(_) => {}
                        Err(_) => {
                            s.abort();
                            *slot = None;
                        }
                    }
                }
            }
        }
        iface.poll(now, &mut device, &mut sockets);
        if device.failed {
            return Err("tun write".into());
        }
        // Wake on pipe readiness or TCP timers, with a service liveness ceiling.
        let delay = iface
            .poll_delay(now, &sockets)
            .map_or(100, |d| d.total_millis().min(100));
        tokio::select! {
            _ = ready.0.notified() => {}
            _ = tokio::time::sleep(Duration::from_millis(delay)) => {}
            frame = async { ingress.as_mut()?.recv().await }, if ingress.is_some() => {
                let frame = frame.ok_or("mixed ingress closed")?;
                if frame.len() <= device.mtu && allowed(&frame, game) {
                    device.input = Some(frame);
                }
            }
            ready = device.file.readable(), if ingress.is_none() => {
                let mut guard = ready?;
                let Ok(n) = guard.try_io(|d| d.get_ref().read(&mut packet)) else {continue};
                let n = n?;
                if n == 0 {return Err("tun closed".into());}
                if n <= device.mtu && allowed(&packet[..n], game) {
                    device.input = Some(packet[..n].to_vec());
                }
            }
        }
    }
}

#[tokio::test]
async fn idle_and_cancellation_release_a_saturated_pipe() {
    use tokio::io::AsyncWriteExt;
    let (mut pipe, remote) = tokio::io::duplex(WINDOW);
    pipe.write_all(&vec![1; WINDOW]).await.unwrap();
    assert!(timeout(Duration::from_millis(20), pipe.write_all(&[2]))
        .await
        .is_err());
    let (dropped, observed) = tokio::sync::oneshot::channel::<()>();
    let worker = tokio::spawn(async move {
        let _owned = (remote, dropped);
        std::future::pending::<Result<()>>().await
    });
    let mut link = Link {
        pipe,
        worker,
        fin: true,
        eof: true,
        done: false,
        last: Instant::now() - IDLE,
    };
    let buffer = || SocketBuffer::new(vec![0; WINDOW]);
    let mut socket = Socket::new(buffer(), buffer());
    assert_eq!(
        link.transfer(&mut socket, Waker::noop())
            .unwrap_err()
            .to_string(),
        "idle stream"
    );
    drop(link);
    assert!(timeout(Duration::from_secs(1), observed)
        .await
        .unwrap()
        .is_err());
}
