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
        io::{AsHandle, AsRawHandle, AsRawSocket, BorrowedHandle, FromRawHandle, RawHandle, RawSocket},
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
    fn rx_relay_path(address: *const u8, v6: bool, scope: u32, luid: *mut u64, source: *mut u8) -> bool;
    fn rx_driver_file() -> RawHandle;
    fn rx_redirect_process_current(process: RawHandle, game: u32) -> bool;
    fn rx_stage_redirect(engine: *mut c_void, process: RawHandle, file: RawHandle, path: *const u16,
                   targets: *const Target, count: u32, ids: *mut RedirectIds,
                   marker: *const u16) -> bool;
    fn rx_finish_redirect(engine: *mut c_void, ready: bool, marker: *const u16,
                          expires: u64, process: RawHandle, game: u32, ids: *mut RedirectIds) -> bool;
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

impl Socket {
    async fn bind(addr: SocketAddr, mode: routerx_core::grant::Kind) -> Result<Self> {
        use routerx_core::grant::Kind;
        match mode {
            Kind::Udp => Ok(Self::Udp(udp::Listener::bind(addr).await?)),
            Kind::Tls => Ok(Self::Tcp(TcpListener::bind(addr).await?)),
            _ => Err("unsupported redirect protocol".into()),
        }
    }
}

#[derive(Default, PartialEq)]
struct RelayPath {
    luid: u64,
    source: [u8; 16],
}

fn relay_path(addr: SocketAddr) -> Option<RelayPath> {
    let mut address = [0;16];
    let mut path = RelayPath::default();
    let scope = match addr {
        SocketAddr::V4(v) => { address[..4].copy_from_slice(&v.ip().octets()); 0 }
        SocketAddr::V6(v) => { address = v.ip().octets(); v.scope_id() }
    };
    // SAFETY: disjoint 16-byte buffers and the aligned LUID remain valid
    // for the synchronous lookup. No pointer is retained by the helper.
    unsafe { rx_relay_path(address.as_ptr(), addr.is_ipv6(), scope,
                           &mut path.luid, path.source.as_mut_ptr()) }.then_some(path)
}

fn relay_paths(relays: impl IntoIterator<Item = SocketAddr>) -> Option<Vec<(SocketAddr, RelayPath)>> {
    relays.into_iter().map(|addr| Some((addr, relay_path(addr)?))).collect()
}

struct Binding<G, F> {
    gate: G,
    target: Target,
    socket: F,
}

// Field order removes the dynamic filters before closing listeners and
// releasing the driver file. Nothing is published until the entire set binds.
pub(super) struct Batch<G = crate::wfp::Gate> {
    gates: Vec<G>,
    sockets: Vec<Socket>,
    image: File,
    targets: Vec<Target>,
    paths: Vec<(SocketAddr, RelayPath)>,
    ids: RedirectIds,
    marker: Vec<u16>,
}

impl<G> Batch<G> {
    fn paths_current(&self, lookup: impl Fn(SocketAddr) -> Option<RelayPath>) -> bool {
        !self.paths.is_empty() && self.paths.iter().all(|(addr, expected)| {
            lookup(*addr).as_ref() == Some(expected)
        })
    }

    // Acquire gates lazily. The batch owns even the gate whose bind is pending.
    async fn prepare<F: Future<Output = Result<Socket>>>(
        image: File, marker: Vec<u16>, bindings: impl Iterator<Item = Result<Binding<G, F>>>,
    ) -> Result<Self> {
        let mut batch = Self {
            gates: Vec::new(), sockets: Vec::new(), image, targets: Vec::new(), paths: Vec::new(),
            ids: RedirectIds::default(), marker,
        };
        for binding in bindings {
            let Binding { gate, mut target, socket } = binding?;
            batch.gates.push(gate);
            let socket = socket.await?;
            if matches!(socket, Socket::Udp(_)) {
                target.protocol = 17;
            }
            batch.targets.push(target);
            batch.sockets.push(socket);
        }
        Ok(batch)
    }

    // Consume the prepared batch so rejection releases every gate and listener.
    fn require_current<P: PartialEq>(self, expected: &P, reload: impl FnOnce() -> Option<P>,
                                     process: BorrowedHandle<'_>) -> Result<Self> {
        if reload().as_ref() != Some(expected) { return Err("route changed".into()); }
        self.check_process(process)?;
        Ok(self)
    }

    fn check_process(&self, process: BorrowedHandle<'_>) -> Result<()> {
        let target = self.targets.first().ok_or("empty redirect batch")?;
        // SAFETY: the retained process handle stays borrowed for the synchronous
        // PID check and zero-time wait. Never reopen the process by PID.
        if !unsafe { rx_redirect_process_current(process.as_raw_handle(), target.game) } {
            return Err("game process unavailable".into());
        }
        Ok(())
    }

    // A committed session must still be eligible when the last sibling arrives.
    // An error returns to coordinate(), which drops the other listener futures.
    async fn await_ready(&self, barrier: &tokio::sync::Barrier, process: BorrowedHandle<'_>,
                         policy_current: impl FnOnce() -> bool, live: impl FnOnce() -> bool) -> Result<()> {
        self.check_process(process)?;
        barrier.wait().await;
        if !policy_current() || !live() { return Err("route changed".into()); }
        self.check_process(process)
    }

    fn live(&self, registered: impl FnMut(&Target) -> bool) -> bool {
        !self.targets.is_empty() && self.targets.iter().all(registered)
    }
}

impl Batch {
    pub(super) async fn open(dir: &Path, primary: &Route, pid: u32,
                             process: &super::OwnedHandle, pin: [u8;32]) -> Result<Self> {
        let image = tokio::task::spawn_blocking(move || driver(pin)).await??;
        let marker = dir.join("device.revoked").as_os_str().encode_wide().chain([0]).collect();
        let routes = std::iter::once(primary).chain(&primary.companions);
        let paths = relay_paths(routes.clone().map(|r| r.remote)).ok_or("relay unavailable")?;
        let bindings = routes.enumerate().map(|(index, route)| {
            if index >= RedirectIds::default().filters.len() || route.driver != Some(pin) {
                return Err("invalid redirect bundle".into());
            }
            Ok(Binding {
                gate: crate::wfp::Gate::open(dir, route.listener.port(), pid)?,
                target: Target::new(pid, route.listener.port(), route.game),
                socket: Socket::bind(route.listener, route.mode),
            })
        });
        let batch = Self::prepare(image, marker, bindings).await?;
        let mut path: Vec<u16> = primary.identity.path.as_os_str().encode_wide().collect();
        path.push(0);
        let mut batch = batch.require_current(primary, || load(dir), process.as_handle())?;
        batch.paths = paths;
        // SAFETY: handles and both NUL-terminated paths live through the synchronous
        // call. Count is bounded by the filter array and the IDs are exclusively borrowed.
        let engine = batch.gates[0].engine;
        let mut committed = RedirectIds::default();
        super::with_staged_policy(primary, || load(dir), || unsafe {
            let mut ids = RedirectIds::default();
            rx_stage_redirect(engine, process.as_raw_handle(), batch.image.as_raw_handle(),
                path.as_ptr(), batch.targets.as_ptr(), batch.targets.len() as u32, &mut ids,
                batch.marker.as_ptr()).then_some(ids)
        }, |mut ids, current| {
            let current = current && batch.paths_current(relay_path);
            // SAFETY: finish once on the staging thread. The original process
            // handle and marker remain borrowed until commit or rollback.
            unsafe { rx_finish_redirect(engine, current, batch.marker.as_ptr(), primary.expires,
                                        process.as_raw_handle(), pid, &mut ids) }
                .then(|| committed = ids)
        }).ok_or("redirect admission denied")?;
        batch.ids = committed;
        Ok(batch)
    }
}

pub(super) async fn serve(dir: &Path, route: &Route, batch: &Batch, group: &Group<'_>) -> Result<()> {
    let index = batch.targets.iter().position(|t| t.listener==route.listener.port())
        .ok_or("missing redirect listener")?;
    let target = &batch.targets[index];
    let filter = batch.ids.filters[index];
    // SAFETY: the worker owns the handles, target and NUL-terminated marker path.
    let live = || batch.paths_current(relay_path) && batch.live(|required| unsafe {
        rx_redirect_live(batch.gates[0].engine,group.process.as_raw_handle(),
                         batch.image.as_raw_handle(),required,&batch.ids,batch.marker.as_ptr())
    });
    batch.await_ready(&group.ready, group.process.as_handle(),
                      || load(dir).as_ref() == Some(group.primary), live).await?;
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
#[path = "redirect/gate_test.rs"]
mod gate_test;

#[cfg(test)]
mod tests {
    use super::*;
    use routerx_core::grant::Kind;

    async fn partial_setup(stop: usize, cancel: bool, rotation: usize) {
        let mut endpoints = Vec::new();
        let mut reservations = Vec::new();
        for addr in ["127.0.0.1:0", "[::1]:0"] {
            for mode in [Kind::Tls, Kind::Udp] {
                let socket = Socket::bind(addr.parse().unwrap(), mode).await.unwrap();
                let local = match &socket {
                    Socket::Tcp(tcp) => tcp.local_addr().unwrap(),
                    Socket::Udp(udp) => udp.bound_address(),
                };
                endpoints.push((local, mode));
                reservations.push(socket);
            }
        }
        endpoints.rotate_left(rotation);
        reservations.rotate_left(rotation);
        let blocker = (!cancel).then(|| reservations.remove(stop));
        drop(reservations);

        let (gates, _) = tokio::sync::watch::channel(());
        let opened = std::cell::Cell::new(0);
        let paused = tokio::sync::Notify::new();
        let setup = |pause: Option<usize>| {
            let paused = &paused;
            let gates = &gates;
            let opened = &opened;
            let bindings = endpoints.iter().copied().enumerate().map(move |(i, (addr, mode))| {
                opened.set(opened.get() + 1);
                Ok(Binding {
                    gate: gates.subscribe(),
                    target: Target::new(1, addr.port(), addr),
                    socket: async move {
                        if pause == Some(i) {
                            assert_eq!(gates.receiver_count(), i + 1);
                            paused.notify_one();
                            std::future::pending::<()>().await;
                        }
                        Socket::bind(addr, mode).await
                    },
                })
            });
            let image = File::open(std::env::current_exe().unwrap()).unwrap();
            Batch::prepare(image, vec![0], bindings)
        };
        if cancel {
            tokio::select! {
                _ = setup(Some(stop)) => panic!("setup finished before cancellation"),
                _ = paused.notified() => {},
            }
        } else {
            let error = setup(None).await.err().expect("occupied companion must fail");
            let io = error.downcast_ref::<std::io::Error>().unwrap();
            assert_eq!(io.kind(), std::io::ErrorKind::AddrInUse);
            let (addr, mode) = endpoints[stop];
            assert!(Socket::bind(addr, mode).await.is_err(), "unrelated owner lost its port");
        }
        assert_eq!(opened.get(), stop + 1);
        assert_eq!(gates.receiver_count(), 0);
        drop(blocker);
        let retry = setup(None).await.unwrap();
        assert_eq!(retry.sockets.len(), 4);
        assert_eq!(gates.receiver_count(), 4);
        drop(retry);
        assert_eq!(gates.receiver_count(), 0);
    }

    #[tokio::test]
    async fn cancelling_each_pending_companion_releases_partial_setup() {
        for stop in 1..4 {
            tokio::time::timeout(Duration::from_secs(5), partial_setup(stop, true, 0)).await.unwrap();
        }
    }

    #[tokio::test]
    async fn occupied_companion_preserves_owner_and_releases_partial_setup() {
        for rotation in 0..4 {
            partial_setup(3, false, rotation).await;
        }
        for stop in 1..3 {
            partial_setup(stop, false, 0).await;
        }
    }

    #[tokio::test]
    async fn registration_loss_or_worker_cancellation_releases_mixed_listeners() {
        for lost in [Some(4), Some(6), None] {
            let mut batch: Batch = Batch {
                gates: vec![], sockets: vec![], targets: vec![], marker: vec![0], paths: vec![],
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
