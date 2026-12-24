use super::{FLOW_LIMIT, Result, Route, Target};
use routerx_core::tunnel::{MAX_PACKET, redirect::{self, AsyncUdpSocket, RecvMeta, Transmit, UdpPoller}};
use std::{
    collections::HashMap,
    ffi::c_void,
    fmt, io::{self, IoSliceMut},
    net::SocketAddr,
    os::windows::io::{AsRawSocket, RawSocket},
    path::Path,
    pin::Pin,
    sync::{Arc, atomic::{AtomicBool, Ordering}},
    task::{Context, Poll, ready},
    time::Duration,
};
use tokio::{io::{Interest, ReadBuf}, net::UdpSocket, sync::mpsc, task::JoinSet};

const RECORD_LIMIT: usize = 16384;
#[repr(C)]
struct Packet {
    payload: [u8; MAX_PACKET],
    records: [u8; RECORD_LIMIT],
    length: u16,
    used: u16,
    port: u16,
}
const _: () = assert!(size_of::<Packet>() == 17540);

unsafe extern "C" {
    fn rx_udp_reader(socket: RawSocket) -> *mut c_void;
    fn rx_udp_read(socket: RawSocket, reader: *mut c_void, filter: u64,
                   target: &Target, packet: &mut Packet) -> i32;
    fn rx_udp_send(socket: RawSocket, relay: &Target, records: *const u8, used: u32,
                   payload: *const u8, length: u32) -> i32;
}

pub(super) struct Listener {
    socket: UdpSocket,
    reader: *mut c_void,
}

impl Listener {
    #[cfg(test)]
    pub(super) fn bound_address(&self) -> SocketAddr {
        self.socket.local_addr().unwrap()
    }

    pub(super) async fn bind(addr: SocketAddr) -> Result<Self> {
        let socket = UdpSocket::bind(addr).await?;
        // SAFETY: this provider function belongs to the socket kept here.
        let reader = unsafe { rx_udp_reader(socket.as_raw_socket()) };
        if reader.is_null() { return Err("WSARecvMsg unavailable".into()); }
        Ok(Self { socket, reader })
    }

    async fn receive(&self, filter: u64, target: &Target, packet: &mut Packet) -> io::Result<bool> {
        self.socket.async_io(Interest::READABLE, || {
            // SAFETY: provider and live socket are paired. The synchronous
            // call fills the fixed C layout and never retains these pointers.
            let status = unsafe { rx_udp_read(self.socket.as_raw_socket(), self.reader, filter, target, packet) };
            match status {
                0 => Ok(packet.used > 0 && usize::from(packet.used) <= RECORD_LIMIT
                     && usize::from(packet.length) <= MAX_PACKET && packet.port != 0),
                10013 | 10040 | 10054 => Ok(false), // unproven, oversized or peer closed
                e => Err(io::Error::from_raw_os_error(e)),
            }
        }).await
    }
}

// One socket per original peer and record set. Never include opaque records
// in debug output, telemetry, the application payload or another endpoint.
struct Relay {
    socket: UdpSocket,
    address: SocketAddr,
    destination: Target,
    records: Arc<[u8]>,
    active: Arc<AtomicBool>,
}

impl fmt::Debug for Relay {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result { f.write_str("WFP UDP relay") }
}

struct Writable {
    socket: Arc<Relay>,
    wait: Option<WriteReady>,
}
type WriteReady = Pin<Box<dyn Future<Output = io::Result<()>> + Send + Sync>>;
impl fmt::Debug for Writable {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result { f.write_str("UDP readiness") }
}
impl UdpPoller for Writable {
    fn poll_writable(mut self: Pin<&mut Self>, cx: &mut Context<'_>) -> Poll<io::Result<()>> {
        let this = &mut *self;
        let wait = this.wait.get_or_insert_with(|| {
            let socket = this.socket.clone();
            Box::pin(async move { socket.socket.writable().await })
        });
        let result = ready!(wait.as_mut().poll(cx));
        this.wait = None;
        Poll::Ready(result)
    }
}

impl AsyncUdpSocket for Relay {
    fn create_io_poller(self: Arc<Self>) -> Pin<Box<dyn UdpPoller>> {
        Box::pin(Writable { socket: self, wait: None })
    }

    fn try_send(&self, tx: &Transmit<'_>) -> io::Result<()> {
        if tx.destination != self.address || tx.segment_size.is_some() ||
            !self.active.load(Ordering::Acquire) || tx.contents.len() > 65535 {
            return Err(io::ErrorKind::PermissionDenied.into());
        }
        self.socket.try_io(Interest::WRITABLE, || {
            // SAFETY: the two bounded slices, destination and unconnected
            // socket live through this non-overlapped WSASendMsg call.
            let status = unsafe {
                rx_udp_send(self.socket.as_raw_socket(), &self.destination, self.records.as_ptr(),
                            self.records.len() as u32, tx.contents.as_ptr(), tx.contents.len() as u32)
            };
            if status == 0 { Ok(()) } else { Err(io::Error::from_raw_os_error(status)) }
        })
    }

    fn poll_recv(&self, cx: &mut Context<'_>, bufs: &mut [IoSliceMut<'_>],
                 meta: &mut [RecvMeta]) -> Poll<io::Result<usize>> {
        let mut buf = ReadBuf::new(&mut bufs[0]);
        let addr = ready!(self.socket.poll_recv_from(cx, &mut buf))?;
        let len = buf.filled().len();
        meta[0] = RecvMeta { addr, len, stride: len.max(1), ecn: None, dst_ip: None };
        Poll::Ready(Ok(1))
    }

    fn local_addr(&self) -> io::Result<SocketAddr> { self.socket.local_addr() }
}

struct Flow {
    records: Arc<[u8]>,
    active: Arc<AtomicBool>,
    sender: mpsc::Sender<Vec<u8>>,
    cancel: Arc<tokio::sync::Notify>,
}
impl Flow {
    fn enqueue(&self, proof: &[u8], payload: &[u8]) {
        if self.records.as_ref() != proof {
            // A validated new redirect now owns this port. Invalidate queued
            // replies before waking the old worker, even during its handshake.
            // Leave the slot occupied until join_next reaps that worker.
            self.active.store(false, Ordering::Release);
            self.cancel.notify_one();
        } else if self.active.load(Ordering::Acquire) {
            let _ = self.sender.try_send(payload.to_vec());
        }
    }
}
impl Drop for Flow {
    fn drop(&mut self) { self.active.store(false, Ordering::Release); }
}

struct Reply {
    peer: SocketAddr,
    active: Arc<AtomicBool>,
    bytes: Vec<u8>,
}

impl Reply {
    fn deliver(self, socket: &UdpSocket) -> io::Result<()> {
        if !self.active.load(Ordering::Acquire) { return Ok(()); }
        match socket.try_send_to(&self.bytes,self.peer) {
            Ok(_) => Ok(()),
            // Readiness can be stale. Drop the datagram like a full queue.
            Err(e) if e.kind()==io::ErrorKind::WouldBlock => Ok(()),
            Err(e) => Err(e),
        }
    }
}

pub(super) async fn serve(listener: &Listener, target: &Target, filter: u64, route: &Route,
                          dir: &Path, live: impl Fn() -> bool) -> Result<()> {
    let mut packet = Box::new(Packet {
        payload:[0;MAX_PACKET], records:[0;RECORD_LIMIT], length:0, used:0, port:0,
    });
    let mut peers = HashMap::<u16, Flow>::new();
    let mut flows = JoinSet::new();
    let (send, mut replies) = mpsc::channel::<Reply>(super::super::QUEUE * FLOW_LIMIT);
    let mut pending: Option<Reply> = None;
    let mut health = tokio::time::interval(Duration::from_millis(500));
    health.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
    loop {
        tokio::select! {
            biased;
            _ = health.tick() => if !live() { return Err("redirect revoked".into()); },
            Some(result) = flows.join_next(), if !flows.is_empty() => {
                peers.remove(&result?);
            }
            // Keep health checks and flow expiry runnable during backpressure.
            ready = listener.socket.writable(), if pending.is_some() => {
                ready?;
                if let Some(reply) = pending.take() { reply.deliver(&listener.socket)?; }
            }
            Some(reply) = replies.recv(), if pending.is_none() => pending = Some(reply),
            received = listener.receive(filter,target,&mut packet) => {
                if !received? { continue; }
                let port = packet.port;
                let proof = &packet.records[..usize::from(packet.used)];
                let payload = &packet.payload[..usize::from(packet.length)];
                if let Some(flow) = peers.get(&port) {
                    flow.enqueue(proof, payload);
                    continue;
                }
                if flows.len() >= FLOW_LIMIT { continue; }
                if !live() { return Err("game or driver stopped".into()); }
                let address = route.remote;
                let socket = UdpSocket::bind(if address.is_ipv4() {"0.0.0.0:0"}else{"[::]:0"}).await?;
                let records: Arc<[u8]> = proof.into();
                let active = Arc::new(AtomicBool::new(true));
                let mut destination = Target::new(target.game, target.listener, address);
                destination.protocol = 17;
                let relay = Arc::new(Relay {
                    socket, address, destination, records:records.clone(), active:active.clone(),
                });
                let (sender,mut queue) = mpsc::channel::<Vec<u8>>(super::super::QUEUE);
                sender.try_send(payload.to_vec())?;
                let cancel = Arc::new(tokio::sync::Notify::new());
                peers.insert(port,Flow { records, active:active.clone(), sender, cancel:cancel.clone() });
                let keys = dir.join("client");
                let name = route.tls_name.clone();
                let send = send.clone();
                let peer = SocketAddr::new(route.listener.ip(),port);
                flows.spawn(async move {
                    let forward = async {
                        let (_endpoint,conn) = redirect::connect(address,&name,&keys,relay).await?;
                        loop {
                            tokio::select! {
                                _ = tokio::time::sleep(super::IDLE) => break,
                                data = queue.recv() => match data {
                                    Some(bytes) => conn.send_datagram(bytes.into())?,
                                    None => break,
                                },
                                data = conn.read_datagram() => {
                                    let data = data?;
                                    if data.len() <= MAX_PACKET {
                                        let _ = send.try_send(Reply { peer, active:active.clone(), bytes:data.to_vec() });
                                    }
                                }
                            }
                        }
                        Ok::<(),Box<dyn std::error::Error + Send + Sync>>(())
                    };
                    tokio::select! {
                        biased;
                        _ = cancel.notified() => {}
                        _ = forward => {}
                    }
                    active.store(false, Ordering::Release);
                    port
                });
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[tokio::test]
    async fn changed_proof_retires_live_flow_before_reusing_port() {
        for addr in ["127.0.0.1:0","[::1]:0"] {
            let socket = UdpSocket::bind(addr).await.unwrap();
            let receiver = UdpSocket::bind(addr).await.unwrap();
            let peer = receiver.local_addr().unwrap();
            let (sender,mut queue) = mpsc::channel(1);
            let flow = Flow { records: Arc::from([1u8;8]), active: Arc::new(AtomicBool::new(true)),
                              sender, cancel: Arc::default() };
            flow.enqueue(&[1;8], b"valid");
            assert_eq!(queue.try_recv().unwrap(), b"valid");
            let stale = Reply { peer, active: flow.active.clone(), bytes: b"old".to_vec() };
            flow.enqueue(&[2;8], b"new proof");
            flow.enqueue(&[1;8], b"retired");
            assert!(queue.try_recv().is_err());
            assert!(!flow.active.load(Ordering::Acquire));
            tokio::time::timeout(Duration::from_secs(2),flow.cancel.notified()).await.unwrap();
            drop(receiver);
            let receiver = UdpSocket::bind(peer).await.unwrap();
            socket.writable().await.unwrap();
            stale.deliver(&socket).unwrap();
            assert_eq!(receiver.try_recv(&mut [0;16]).unwrap_err().kind(),io::ErrorKind::WouldBlock);
        }
    }
    #[tokio::test]
    async fn revoked_queued_reply_cannot_reach_a_reused_port() {
        for addr in ["127.0.0.1:0","[::1]:0"] {
            let socket = UdpSocket::bind(addr).await.unwrap();
            let receiver = UdpSocket::bind(addr).await.unwrap();
            let peer = receiver.local_addr().unwrap();
            let (sender,_queue) = mpsc::channel(1);
            let flow = Flow { records: Arc::from([1u8;8]), active: Arc::new(AtomicBool::new(true)), sender, cancel: Arc::default() };
            let stale = Reply { peer, active: flow.active.clone(), bytes: b"old".to_vec() };
            drop(flow);
            drop(receiver);
            let receiver = UdpSocket::bind(peer).await.unwrap();
            socket.writable().await.unwrap();
            stale.deliver(&socket).unwrap();
            Reply { peer, active: Arc::new(AtomicBool::new(true)), bytes: b"new".to_vec() }
                .deliver(&socket).unwrap();
            let mut buf = [0;16];
            let n = tokio::time::timeout(Duration::from_secs(3),receiver.recv(&mut buf)).await.unwrap().unwrap();
            assert_eq!(&buf[..n],b"new");
        }
    }
    #[tokio::test]
    async fn ordinary_udp_has_no_redirect_context() {
        for (addr,origin) in [("127.0.0.1:0","192.0.2.1:53"),("[::1]:0","[2001:db8::1]:53")] {
            let listener = Listener::bind(addr.parse().unwrap()).await.unwrap();
            let local = listener.socket.local_addr().unwrap();
            let mut target = Target::new(std::process::id()+4,local.port(),origin.parse().unwrap());
            target.protocol = 17;
            let source = UdpSocket::bind(addr).await.unwrap();
            source.send_to(b"ordinary",local).await.unwrap();
            let mut packet = Packet {payload:[0;MAX_PACKET],records:[0;RECORD_LIMIT],length:0,used:0,port:0};
            let accepted = tokio::time::timeout(Duration::from_secs(3),
                listener.receive(73,&target,&mut packet)).await.unwrap().unwrap();
            assert!(!accepted);
            drop(listener);
            let _free = UdpSocket::bind(local).await.unwrap();
        }
    }

    #[tokio::test]
    async fn revoked_udp_flow_cannot_send_or_change_relay() {
        let destination = UdpSocket::bind("127.0.0.1:0").await.unwrap();
        let address = destination.local_addr().unwrap();
        let active = Arc::new(AtomicBool::new(true));
        let (sender, _queue) = mpsc::channel(1);
        let flow = Flow { records: Arc::from([1u8; 8]), active: active.clone(), sender, cancel: Arc::default() };
        let relay = Relay {
            socket: UdpSocket::bind("127.0.0.1:0").await.unwrap(),
            address, destination: Target::new(std::process::id()+4, 4300, address),
            records: flow.records.clone(), active,
        };
        let mut tx = Transmit { destination: "127.0.0.1:1".parse().unwrap(),
            ecn: None, contents: b"test", segment_size: None, src_ip: None };
        assert_eq!(relay.try_send(&tx).unwrap_err().kind(),io::ErrorKind::PermissionDenied);
        drop(flow);
        tx.destination = address;
        assert_eq!(relay.try_send(&tx).unwrap_err().kind(),io::ErrorKind::PermissionDenied);
        assert_eq!(destination.try_recv(&mut [0;16]).unwrap_err().kind(),io::ErrorKind::WouldBlock);
    }
}
