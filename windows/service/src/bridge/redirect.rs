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

unsafe extern "C" {
    fn rx_driver_file() -> RawHandle;
    fn rx_redirect(engine: *mut c_void, process: RawHandle, file: RawHandle, path: *const u16, target: &Target) -> u64;
    fn rx_redirect_live(engine: *mut c_void, process: RawHandle, file: RawHandle, target: &Target) -> bool;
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

pub(super) async fn serve(dir: &Path, route: &Route, pid: u32, pin: [u8; 32], group: &Group<'_>) -> Result<()> {
    let image = tokio::task::spawn_blocking(move || driver(pin)).await??;
    let admission = crate::wfp::Gate::open(dir, route.listener.port(), pid)?;
    let listener = TcpListener::bind(route.listener).await?;
    let gate = admission; // Drop dynamic filters before releasing the listener.
    let mut path: Vec<u16> = route.identity.path.as_os_str().encode_wide().collect();
    path.push(0);
    let target = Target::new(pid, route.listener.port(), route.game);
    let process = group.process.as_raw_handle();
    if load(dir).as_ref() != Some(group.primary) { return Err("route changed".into()); }
    // SAFETY: gate and process remain live on this worker. The path is NUL
    // terminated, and BFE copies the filter data within the transaction.
    let filter = unsafe { rx_redirect(gate.engine, process, image.as_raw_handle(), path.as_ptr(), &target) };
    if filter == 0 { return Err("redirect admission denied".into()); }
    // SAFETY: these are borrowed synchronous queries on the same live handles.
    let live = || unsafe { rx_redirect_live(gate.engine, process, image.as_raw_handle(), &target) };
    group.ready.wait().await;
    if !live() || load(dir).as_ref() != Some(group.primary) { return Err("route changed".into()); }
    if route.traffic == super::Traffic::Gameplay {
        std::fs::write(dir.join("state/endpoint"), "ready")?;
    }
    let mut flows = tokio::task::JoinSet::<Result<()>>::new();
    let mut health = tokio::time::interval(Duration::from_millis(500));
    health.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
    loop {
        tokio::select! {
            biased;
            _ = health.tick() => if !live() { return Err("redirect revoked".into()); },
            Some(_) = flows.join_next(), if !flows.is_empty() => {},
            item = listener.accept() => {
                let (mut client, peer) = item?;
                if !peer.ip().is_loopback() || flows.len() >= FLOW_LIMIT { continue; }
                let relay = route.remote;
                let Ok(socket) = target.outbound(&client, filter, relay) else { continue };
                if !live() { return Err("game or driver stopped".into()); }
                let name = route.tls_name.clone();
                let keys = dir.join("client");
                flows.spawn(async move {
                    client.set_nodelay(true)?;
                    let mut tls = stream::connect_on(socket, relay, &name, &keys).await?;
                    tokio::io::copy_bidirectional(&mut client, &mut tls).await?;
                    Ok(())
                });
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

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
