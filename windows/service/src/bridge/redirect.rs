//! Explicit signed transparent routes. No QUIC preflight or configured-mode
//! fallback is permitted before the original socket's records are checked.
use super::{FLOW_LIMIT, Group, Route, load};
use ring::digest::{Context, SHA256};
use routerx_core::{stream, tunnel::Result};
use std::{
    ffi::c_void,
    fs::File,
    io::{Read, Seek},
    net::{IpAddr, SocketAddr},
    os::windows::{
        ffi::OsStrExt,
        io::{AsRawHandle, AsRawSocket, FromRawHandle, RawHandle, RawSocket},
    },
    path::Path,
    ptr::NonNull,
    time::Duration,
};
use tokio::net::{TcpListener, TcpSocket, TcpStream};
use tokio::io::{AsyncRead, AsyncReadExt, AsyncWrite, AsyncWriteExt};
mod udp;

const IDLE: Duration = Duration::from_secs(120);

// Bound inactivity in both directions together. A one-way stream remains
// live and each half-close still reaches the remote peer independently.
async fn bridge_tcp<A, B>(a: A, b: B, idle: Duration) -> Result<()>
where
    A: AsyncRead + AsyncWrite,
    B: AsyncRead + AsyncWrite,
{
    use tokio::sync::watch;
    async fn copy(mut reader: impl AsyncRead + Unpin, mut writer: impl AsyncWrite + Unpin,
                  progress: &watch::Sender<()>) -> std::io::Result<()> {
        let mut buf = [0; 8192];
        loop {
            let n = reader.read(&mut buf).await?;
            if n == 0 { return writer.shutdown().await; }
            // A backpressured peer may consume a single buffer over many
            // idle intervals. Only successful writes extend the deadline.
            let mut pending = &buf[..n];
            while !pending.is_empty() {
                let written = writer.write(pending).await?;
                if written == 0 { return Err(std::io::ErrorKind::WriteZero.into()); }
                pending = &pending[written..];
                progress.send_replace(());
            }
        }
    }
    let (a_read, a_write) = tokio::io::split(a);
    let (b_read, b_write) = tokio::io::split(b);
    let (tx, mut rx) = watch::channel(());
    let transfer = async {
        tokio::try_join!(copy(a_read,b_write,&tx),copy(b_read,a_write,&tx))?;
        Ok::<(),std::io::Error>(())
    };
    tokio::pin!(transfer);
    loop {
        tokio::select! {
            result = &mut transfer => return Ok(result?),
            result = rx.changed() => result?,
            _ = tokio::time::sleep(idle) => return Err(std::io::Error::from(std::io::ErrorKind::TimedOut).into()),
        }
    }
}

#[repr(C)]
struct Target {
    address: [u8; 16],
    game: u32,
    port: u16,
    listener: u16,
    version: u8,
    protocol: u8,
    reserved: u16,
}
const _: () = assert!(size_of::<Target>() == 28);

#[repr(C)]
#[derive(Default)]
struct RedirectIds {
    filters: [u64; 4],
    callouts: [u32; 2],
    generation: [u8; 16],
}
const _: () = assert!(size_of::<RedirectIds>() == 56 && std::mem::offset_of!(RedirectIds, generation) == 40);

unsafe extern "C" {
    fn rx_driver_file() -> RawHandle;
    fn rx_stage_redirect(engine: *mut c_void, process: RawHandle, file: RawHandle, path: *const u16,
                   targets: *const Target, count: u32, ids: *mut RedirectIds,
                   marker: *const u16) -> bool;
    fn rx_finish_redirect(engine: *mut c_void, ready: bool, marker: *const u16,
                          expires: u64, ids: *mut RedirectIds) -> bool;
    fn rx_redirect_live(engine: *mut c_void, process: RawHandle, file: RawHandle, target: &Target,
                        ids: *const RedirectIds, marker: *const u16) -> bool;
    fn rx_transfer_tcp(accepted: RawSocket, outbound: RawSocket, filter: u64, target: &Target) -> bool;
}

pub(super) fn eligible(local: IpAddr, game: SocketAddr, relay: SocketAddr) -> bool {
    if game.port() == 0 || game.ip() == relay.ip() || local.is_ipv4() != game.is_ipv4()
        || game.ip().is_loopback() || game.ip().is_unspecified() || game.ip().is_multicast()
    {
        return false;
    }
    match game {
        SocketAddr::V4(v) => matches!(v.ip().octets()[0], 1..=223) && !v.ip().is_link_local(),
        SocketAddr::V6(v) => v.scope_id() == 0 && !v.ip().is_unicast_link_local()
            && v.ip().to_ipv4().is_none(),
    }
}

impl Target {
    fn new(game: u32, listener: u16, origin: SocketAddr) -> Self {
        let mut address = [0; 16];
        match origin.ip() {
            IpAddr::V4(ip) => address[..4].copy_from_slice(&ip.octets()),
            IpAddr::V6(ip) => address = ip.octets(),
        }
        Self {
            address, game, port: origin.port(), listener,
            version: if origin.is_ipv4() { 4 } else { 6 },
            protocol: 6, reserved: 0,
        }
    }

    fn outbound(&self, accepted: &TcpStream, filter: u64, relay: SocketAddr) -> Result<TcpSocket> {
        let socket = if relay.is_ipv4() { TcpSocket::new_v4()? } else { TcpSocket::new_v6()? };
        // SAFETY: both distinct sockets stay open for these synchronous IOCTLs.
        // Neither the sockets nor the target are retained by the native helper.
        if !unsafe { rx_transfer_tcp(accepted.as_raw_socket(), socket.as_raw_socket(), filter, self) } {
            return Err("unverified redirect".into());
        }
        Ok(socket)
    }
}

fn driver(pin: [u8; 32]) -> Result<File> {
    // SAFETY: the native verifier returns null or transfers a single open,
    // read-only file handle. Keep it locked throughout the dynamic session.
    let handle = NonNull::new(unsafe { rx_driver_file() }).ok_or("driver unavailable")?;
    // SAFETY: this is the only owner of the valid handle returned above.
    let image = unsafe { File::from_raw_handle(handle.as_ptr()) };
    pinned_file(image, pin)
}

fn pinned_file(mut image: File, pin: [u8; 32]) -> Result<File> {
    image.rewind()?;
    let mut hash = Context::new(&SHA256);
    let mut buf = [0; 16384];
    loop {
        let n = image.read(&mut buf)?;
        if n == 0 { break; }
        hash.update(&buf[..n]);
    }
    if hash.finish().as_ref() != pin { return Err("driver mismatch".into()); }
    Ok(image)
}

enum Socket {
    Tcp(TcpListener),
    Udp(udp::Listener),
}

// Field order removes the dynamic filters before closing listeners and
// releasing the driver file. Nothing is published until the entire set binds.
pub(super) struct Batch {
    gates: Vec<crate::wfp::Gate>,
    sockets: Vec<Socket>,
    image: File,
    targets: Vec<Target>,
    ids: RedirectIds,
    marker: Vec<u16>,
}

impl Batch {
    fn live(&self, registered: impl FnMut(&Target) -> bool) -> bool {
        !self.targets.is_empty() && self.targets.iter().all(registered)
    }

    pub(super) async fn open(dir: &Path, primary: &Route, pid: u32,
                             process: &super::OwnedHandle, pin: [u8;32]) -> Result<Self> {
        let image = tokio::task::spawn_blocking(move || driver(pin)).await??;
        let mut batch = Self {
            gates: Vec::new(), sockets: Vec::new(), image, targets: Vec::new(), ids:RedirectIds::default(),
            marker: dir.join("device.revoked").as_os_str().encode_wide().chain([0]).collect(),
        };
        for route in std::iter::once(primary).chain(&primary.companions) {
            if batch.targets.len() == batch.ids.filters.len() || route.driver != Some(pin) {
                return Err("invalid redirect bundle".into());
            }
            batch.gates.push(crate::wfp::Gate::open(dir, route.listener.port(), pid)?);
            let mut target = Target::new(pid, route.listener.port(), route.game);
            let socket = match route.mode {
                routerx_core::grant::Kind::Udp => {
                    target.protocol = 17;
                    Socket::Udp(udp::Listener::bind(route.listener).await?)
                }
                routerx_core::grant::Kind::Tls => Socket::Tcp(TcpListener::bind(route.listener).await?),
                _ => return Err("unsupported redirect protocol".into()),
            };
            batch.targets.push(target);
            batch.sockets.push(socket);
        }
        let mut path: Vec<u16> = primary.identity.path.as_os_str().encode_wide().collect();
        path.push(0);
        if load(dir).as_ref() != Some(primary) { return Err("route changed".into()); }
        // SAFETY: handles and both NUL-terminated paths live through the synchronous
        // call. Count is bounded by the filter array and the IDs are exclusively borrowed.
        let engine = batch.gates[0].engine;
        super::with_staged_policy(primary, || load(dir), || unsafe {
            let mut ids = RedirectIds::default();
            rx_stage_redirect(engine, process.as_raw_handle(), batch.image.as_raw_handle(),
                path.as_ptr(), batch.targets.as_ptr(), batch.targets.len() as u32, &mut ids,
                batch.marker.as_ptr()).then_some(ids)
        }, |mut ids, current| {
            // SAFETY: exactly one finish for this engine and its staged ID set.
            unsafe { rx_finish_redirect(engine, current, batch.marker.as_ptr(), primary.expires, &mut ids) }
                .then(|| batch.ids = ids)
        }).ok_or("redirect admission denied")?;
        Ok(batch)
    }
}

pub(super) async fn serve(dir: &Path, route: &Route, batch: &Batch, group: &Group<'_>) -> Result<()> {
    let index = batch.targets.iter().position(|t| t.listener==route.listener.port())
        .ok_or("missing redirect listener")?;
    let target = &batch.targets[index];
    let filter = batch.ids.filters[index];
    // SAFETY: the worker owns the handles, target and NUL-terminated marker path.
    let live = || batch.live(|required| unsafe {
        rx_redirect_live(batch.gates[0].engine,group.process.as_raw_handle(),
                         batch.image.as_raw_handle(),required,&batch.ids,batch.marker.as_ptr())
    });
    group.ready.wait().await;
    if !live() || load(dir).as_ref() != Some(group.primary) { return Err("route changed".into()); }
    if route.traffic == super::Traffic::Gameplay {
        std::fs::write(dir.join("state/endpoint"), "ready")?;
    }
    let listener = match &batch.sockets[index] {
        Socket::Udp(socket) => return udp::serve(socket, target, filter, route, dir, live).await,
        Socket::Tcp(listener) => listener,
    };
    let mut flows = tokio::task::JoinSet::<Result<()>>::new();
    let mut health = tokio::time::interval(Duration::from_millis(500));
    health.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
    loop {
        tokio::select! {
            biased;
            _ = health.tick() => if !live() { return Err("redirect revoked".into()); },
            Some(_) = flows.join_next(), if !flows.is_empty() => {},
            item = listener.accept() => {
                let (client, peer) = item?;
                if !peer.ip().is_loopback() || flows.len() >= FLOW_LIMIT { continue; }
                let relay = route.remote;
                let Ok(socket) = target.outbound(&client, filter, relay) else { continue };
                if !live() { return Err("game or driver stopped".into()); }
                let name = route.tls_name.clone();
                let keys = dir.join("client");
                flows.spawn(async move {
                    client.set_nodelay(true)?;
                    let tls = stream::connect_on(socket, relay, &name, &keys).await?;
                    bridge_tcp(client, tls, IDLE).await
                });
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn registration_loss_or_worker_cancellation_releases_mixed_listeners() {
        for lost in [Some(4), Some(6), None] {
            let mut batch = Batch {
                gates: vec![], sockets: vec![], targets: vec![], marker: vec![0],
                image: File::open(std::env::current_exe().unwrap()).unwrap(),
                ids: RedirectIds::default(),
            };
            let mut addresses = Vec::new();
            for addr in ["127.0.0.1:0", "[::1]:0"] {
                let socket = TcpListener::bind(addr).await.unwrap();
                let local = socket.local_addr().unwrap();
                addresses.push((local, false));
                batch.targets.push(Target::new(1, local.port(), local));
                batch.sockets.push(Socket::Tcp(socket));
                let udp = udp::Listener::bind(addr.parse().unwrap()).await.unwrap();
                let local = udp.bound_address();
                addresses.push((local, true));
                let mut target = Target::new(1, local.port(), local);
                target.protocol = 17;
                batch.targets.push(target);
                batch.sockets.push(Socket::Udp(udp));
            }
            assert!(batch.live(|_| true));
            let (tickets, _) = tokio::sync::watch::channel(());
            let started = tokio::sync::Notify::new();
            let ready = tokio::sync::Barrier::new(4);
            let session = async {
                let listener = async |index: usize| {
                    let _ticket = tickets.subscribe();
                    if ready.wait().await.is_leader() {
                        assert_eq!(tickets.receiver_count(), 4);
                        started.notify_one();
                    }
                    // Fail the primary for IPv4 and the last companion for IPv6.
                    if matches!((lost,index), (Some(4),0) | (Some(6),3))
                        && !batch.live(|t| Some(t.version) != lost)
                    {
                        return Err("redirect revoked".into());
                    }
                    std::future::pending::<Result<()>>().await
                };
                let result = super::super::coordinate(listener(0), |i| listener(i+1)).await;
                drop(batch);
                result
            };
            tokio::time::timeout(Duration::from_secs(2), async {
                tokio::select! {
                    result = session => {
                        assert!(lost.is_some());
                        assert_eq!(result.unwrap_err().to_string(), "redirect revoked");
                    }
                    _ = started.notified(), if lost.is_none() => {}
                }
            }).await.unwrap();
            assert_eq!(tickets.receiver_count(), 0);
            for (addr, datagram) in addresses {
                if datagram {
                    udp::Listener::bind(addr).await.unwrap();
                } else {
                    TcpListener::bind(addr).await.unwrap();
                }
            }
        }
    }

    #[tokio::test(start_paused = true)]
    async fn partial_writes_extend_idle_until_the_reader_stalls() {
        let (mut client,a) = tokio::io::duplex(64);
        let (mut origin,b) = tokio::io::duplex(1);
        client.write_all(b"abcdef").await.unwrap();
        let worker = tokio::spawn(bridge_tcp(a,b,Duration::from_secs(3)));
        for expected in b"abc" {
            tokio::time::sleep(Duration::from_secs(2)).await;
            assert_eq!(origin.read_u8().await.unwrap(), *expected);
        }
        let err = tokio::time::timeout(Duration::from_secs(5),worker).await.unwrap().unwrap().unwrap_err();
        assert_eq!(err.downcast_ref::<std::io::Error>().unwrap().kind(),std::io::ErrorKind::TimedOut);
    }

    #[tokio::test]
    async fn idle_timeout_and_half_close_are_independent() {
        let (mut client,a) = tokio::io::duplex(64);
        let (mut origin,b) = tokio::io::duplex(64);
        let worker = tokio::spawn(bridge_tcp(a,b,Duration::from_secs(3)));
        client.write_all(b"game").await.unwrap();
        client.shutdown().await.unwrap();
        let mut request = Vec::new();
        origin.read_to_end(&mut request).await.unwrap();
        assert_eq!(request,b"game");
        origin.write_all(b"reply").await.unwrap();
        origin.shutdown().await.unwrap();
        let mut reply = Vec::new();
        client.read_to_end(&mut reply).await.unwrap();
        assert_eq!(reply,b"reply");
        worker.await.unwrap().unwrap();
        let (_client,a) = tokio::io::duplex(64);
        let (_origin,b) = tokio::io::duplex(64);
        let error = bridge_tcp(a,b,Duration::from_millis(25)).await.unwrap_err();
        assert_eq!(error.downcast_ref::<std::io::Error>().unwrap().kind(),std::io::ErrorKind::TimedOut);
    }

    #[tokio::test]
    async fn ordinary_connections_have_no_redirect_proof() {
        for (addr, origin) in [("127.0.0.1:0","192.0.2.1:443"),("[::1]:0","[2001:db8::1]:443")] {
            let listener = TcpListener::bind(addr).await.unwrap();
            let local = listener.local_addr().unwrap();
            let _plain = TcpStream::connect(local).await.unwrap();
            let (accepted, _) = listener.accept().await.unwrap();
            let game = origin.parse().unwrap();
            assert!(eligible(local.ip(), game, local));
            let target = Target::new(std::process::id()+4, local.port(), game);
            assert!(target.outbound(&accepted, 73, local).is_err());
        }
    }

    #[test]
    fn digest_covers_the_entire_open_image_even_after_a_prior_read() {
        let path = std::env::current_exe().unwrap();
        let mut pin = routerx_service::hash(&path).unwrap();
        let mut image = File::open(path).unwrap();
        image.read_exact(&mut [0;64]).unwrap();
        let image = pinned_file(image, pin).unwrap();
        pin[31] ^= 1;
        assert!(pinned_file(image, pin).is_err());
    }

    #[test]
    fn missing_driver_and_unsafe_targets_are_denied() {
        assert!(driver([3;32]).is_err());
        let relay = "192.0.2.2:443".parse().unwrap();
        for address in ["0.0.0.0:1","127.0.0.1:1","192.0.2.2:1","224.0.0.1:1","192.0.2.3:0",
                        "[::1]:1","[fe80::1]:1","[::ffff:192.0.2.1]:1","[ff02::1]:1"] {
            let game: SocketAddr = address.parse().unwrap();
            assert!(!eligible(game.ip(),game,relay));
        }
    }
}
