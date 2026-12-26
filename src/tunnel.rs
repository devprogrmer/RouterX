//! One QUIC connection owns one signed game flow.
use crate::{grant::{Grant, Kind}, stream::{pump, STALL}};
use bytes::Bytes;
use quinn::{
    Connection, Endpoint, TransportConfig,
    crypto::rustls::{QuicClientConfig, QuicServerConfig},
};
use rustls::{
    RootCertStore,
    pki_types::{CertificateDer, PrivateKeyDer},
    server::WebPkiClientVerifier,
};
use std::{fs, net::SocketAddr, path::Path, sync::Arc, time::Duration};
use tokio::{
    net::{TcpStream, UdpSocket},
    time::timeout,
};

pub type Result<T> = std::result::Result<T, Box<dyn std::error::Error + Send + Sync>>;
const ADAPTIVE: &[u8] = b"routerx/adaptive/1";
const ACTIVE: &[u8] = b"routerx/pair-aa/1";
const PASSIVE: &[u8] = b"routerx/pair-ap/1";
const EXIT_ACTIVE: &[u8] = b"routerx/exit-aa/1";
const EXIT_PASSIVE: &[u8] = b"routerx/exit-ap/1";
const TCP_OPEN: &[u8] = b"routerx/tcp-open/1";
const ALPN: &[u8] = b"routerx/1";
pub const MAX_PACKET: usize = 1150;
// Keep the newest game state when Quinn's pacer is waiting for capacity.
// Allow a burst of 12 full frames plus headroom for multipath framing.
// This is a byte budget per connection, independent of the stream window.
const SEND_BACKLOG: usize = 16 * 1024;
const SETUP: Duration = Duration::from_secs(5);

struct Identity {
    roots: RootCertStore,
    cert: Vec<CertificateDer<'static>>,
    key: PrivateKeyDer<'static>,
}

fn identity(dir: &Path) -> Result<Identity> {
    let mut roots = RootCertStore::empty();
    roots.add(CertificateDer::from(fs::read(dir.join("trust.der"))?))?;
    let cert = vec![CertificateDer::from(fs::read(dir.join("leaf.der"))?)];
    let key = PrivateKeyDer::try_from(fs::read(dir.join("key.der"))?)?;
    Ok(Identity { roots, cert, key })
}

fn transport_for(keepalive: Option<Duration>) -> Arc<TransportConfig> {
    let mut c = TransportConfig::default();
    // UDP payload sizes exclude IP and UDP headers. Leave room for IPv6
    // even on the first flight. Keep the game frame cap independent of probes.
    let mut mtu = quinn::MtuDiscoveryConfig::default();
    mtu.upper_bound(1400)
        .interval(Duration::from_secs(120))
        .black_hole_cooldown(Duration::from_secs(6));
    c.initial_mtu(1200)
        .min_mtu(1200)
        .mtu_discovery_config(Some(mtu))
        .max_concurrent_bidi_streams(1u8.into())
        .max_concurrent_uni_streams(0u8.into())
        .max_idle_timeout(Some(Duration::from_secs(30).try_into().unwrap()))
        .receive_window(262144u32.into())
        .send_window(262144)
        .datagram_receive_buffer_size(Some(65536))
        .datagram_send_buffer_size(SEND_BACKLOG);
    // The phone VPN and configured Windows sessions keep quiet lobbies alive.
    // QUIC PING is consumed by the relay. The signed grant still expires.
    c.keep_alive_interval(keepalive);
    Arc::new(c)
}

fn transport() -> Arc<TransportConfig> {
    transport_for(None)
}

pub fn server(bind: SocketAddr, dir: &Path, grant: &Grant) -> Result<Endpoint> {
    let alpn = match grant.kind {
        Kind::Dtls => return Err("native DTLS requires its own endpoint".into()),
        Kind::ExitUdp => EXIT_UDP,
        Kind::ExitTcp => EXIT_TCP,
        Kind::Adaptive => ADAPTIVE,
        Kind::TransitActive => ACTIVE,
        Kind::TransitPassive => PASSIVE,
        Kind::ExitActive => EXIT_ACTIVE,
        Kind::ExitPassive => EXIT_PASSIVE,
        _ => ALPN,
    };
    let mut tls = server_tls(dir, alpn)?;
    if grant.kind == Kind::Tcp {
        tls.alpn_protocols.insert(0, TCP_OPEN.to_vec());
    }
    let mut config = quinn::ServerConfig::with_crypto(Arc::new(QuicServerConfig::try_from(tls)?));
    // Bound pre-accept storage separately from authenticated flow windows.
    config.max_incoming(64)
        .incoming_buffer_size(16 * 1024)
        .incoming_buffer_size_total(1024 * 1024)
        .transport_config(transport());
    Ok(Endpoint::server(config, bind)?)
}

pub async fn connect(addr: SocketAddr, name: &str, dir: &Path) -> Result<(Endpoint, Connection)> {
    dial(addr, name, dir, ALPN, None).await
}
/// Negotiate server-first capability without starting an origin connection.
/// Only direct TCP relays advertise the explicit open protocol.
pub async fn probe_tcp(addr: SocketAddr, name: &str, dir: &Path) -> Result<(Endpoint, Connection)> {
    let mut tls = client_tls(dir, TCP_OPEN)?;
    tls.alpn_protocols.push(ALPN.to_vec());
    dial_tls(addr, name, tls, None, None).await
}

pub fn explicit_open(c: &Connection) -> Result<bool> {
    let data = c.handshake_data()
        .and_then(|v| v.downcast::<quinn::crypto::rustls::HandshakeData>().ok())
        .ok_or("missing TLS handshake")?;
    match data.protocol.as_deref() {
        Some(TCP_OPEN) => Ok(true),
        Some(ALPN | EXIT_TCP) => Ok(false),
        _ => Err("unexpected TCP protocol".into()),
    }
}

/// A changed relay must not silently downgrade an already negotiated flow.
pub async fn connect_open(addr: SocketAddr, name: &str, dir: &Path) -> Result<(Endpoint, Connection)> {
    connect_open_on(addr, name, dir, std::net::UdpSocket::bind(wildcard(addr))?).await
}

pub(crate) async fn connect_open_on(addr:SocketAddr,name:&str,dir:&Path,socket:std::net::UdpSocket)->Result<(Endpoint,Connection)> {
    dial(addr, name, dir, TCP_OPEN, Some(socket)).await
}

pub async fn open_game_stream(c: &Connection) -> Result<(quinn::SendStream, quinn::RecvStream)> {
    let (mut send, recv) = c.open_bi().await?;
    if explicit_open(c)? {
        send.write_all(&[1]).await?;
    }
    Ok((send, recv))
}

pub async fn connect_protected(
    addr: SocketAddr,
    name: &str,
    dir: &Path,
    socket: std::net::UdpSocket,
) -> Result<(Endpoint, Connection)> {
    dial(addr, name, dir, ALPN, Some(socket)).await
}

/// Windows redirect adapters must preserve the opaque WFP records on every
/// outbound packet, including the first QUIC handshake and retransmissions.
#[cfg(windows)]
pub mod redirect {
    use super::*;
    pub use quinn::{AsyncUdpSocket, UdpPoller, udp::{RecvMeta, Transmit}};

    pub async fn connect(
        addr: SocketAddr,
        name: &str,
        dir: &Path,
        socket: Arc<dyn AsyncUdpSocket>,
    ) -> Result<(Endpoint, Connection)> {
        let tls = client_tls(dir, ALPN)?;
        let mut config = quinn::ClientConfig::new(Arc::new(QuicClientConfig::try_from(tls)?));
        config.transport_config(transport_for(Some(Duration::from_secs(12))));
        let mut endpoint = Endpoint::new_with_abstract_socket(
            Default::default(), None, socket, Arc::new(quinn::TokioRuntime),
        )?;
        endpoint.set_default_client_config(config);
        let conn = timeout(SETUP, endpoint.connect(addr, name)?).await??;
        Ok((endpoint, conn))
    }
}
pub async fn connect_adaptive(
    addr: SocketAddr,
    name: &str,
    dir: &Path,
) -> Result<(Endpoint, Connection)> {
    connect_leg(addr,name,dir,Duration::from_secs(12)).await
}

pub(crate) async fn connect_leg(
    addr: SocketAddr,
    name: &str,
    dir: &Path,
    cadence: Duration,
) -> Result<(Endpoint, Connection)> {
    let tls=client_tls(dir, ADAPTIVE)?;
    dial_tls(addr,name,tls,None,Some(cadence)).await
}
// Each leg has its own endpoint, short failure detector and authenticated
// readiness signal. A TLS handshake alone cannot prove exit admission.
pub(crate) async fn paired_leg(
    addr: SocketAddr, name: &str, dir: &Path, mode: crate::continuity::Delivery,
) -> Result<(Endpoint, Connection)> {
    let protocol = match mode {
        crate::continuity::Delivery::ActiveActive => ACTIVE,
        crate::continuity::Delivery::ActivePassive => PASSIVE,
    };
    paired_dial(addr, name, dir, protocol).await
}

async fn paired_dial(addr: SocketAddr, name: &str, dir: &Path, protocol: &[u8])
    -> Result<(Endpoint, Connection)> {
    let tls = client_tls(dir, protocol)?;
    let link = dial_tls(addr,name,tls,None,Some(Duration::from_millis(750))).await?;
    timeout(SETUP, async {
        let (_,mut rx) = link.1.accept_bi().await?;
        if rx.read_to_end(1).await? != [1] { return Err("invalid path admission".into()) }
        Ok::<(),Box<dyn std::error::Error + Send + Sync>>(())
    }).await??;
    Ok(link)
}

pub(crate) async fn ready(c: &Connection) -> Result<()> {
    let (mut tx,_) = timeout(SETUP, c.open_bi()).await??;
    timeout(SETUP, tx.write_all(&[1])).await??;
    tx.finish()?;
    Ok(())
}

async fn dial(
    addr: SocketAddr,
    name: &str,
    dir: &Path,
    alpn: &[u8],
    socket: Option<std::net::UdpSocket>,
) -> Result<(Endpoint, Connection)> {
    let tls = client_tls(dir, alpn)?;
    let keepalive=socket.as_ref().map(|_|Duration::from_secs(12));
    dial_tls(addr, name, tls, socket, keepalive).await
}

/// A protected phone socket can authenticate with a non-exportable signing
/// key. The relay transport parameters and application protocol stay fixed.
pub async fn connect_signed(
    addr: SocketAddr,
    name: &str,
    mut tls: rustls::ClientConfig,
    socket: std::net::UdpSocket,
) -> Result<(Endpoint, Connection)> {
    tls.alpn_protocols = vec![ALPN.to_vec()];
    dial_tls(addr, name, tls, Some(socket),Some(Duration::from_secs(12))).await
}

/// Android supplies its Keystore identity and a VpnService-protected socket.
/// Require the explicit stream-open protocol even for server-first games.
pub fn mobile_tcp_endpoint(mut tls: rustls::ClientConfig, socket: std::net::UdpSocket) -> Result<Endpoint> {
    tls.alpn_protocols = vec![TCP_OPEN.to_vec()];
    let addr = socket.local_addr()?;
    client_endpoint(addr, tls, Some(socket), Some(Duration::from_secs(12)))
}

async fn dial_tls(
    addr: SocketAddr,
    name: &str,
    tls: rustls::ClientConfig,
    socket: Option<std::net::UdpSocket>,
    keepalive: Option<Duration>,
) -> Result<(Endpoint, Connection)> {
    let ep = client_endpoint(addr,tls,socket,keepalive)?;
    let conn = timeout(SETUP, ep.connect(addr, name)?).await??;
    Ok((ep, conn))
}

fn client_endpoint(addr: SocketAddr, tls: rustls::ClientConfig, socket: Option<std::net::UdpSocket>,
                   keepalive: Option<Duration>) -> Result<Endpoint> {
    let mut transport = transport_for(keepalive);
    if matches!(tls.alpn_protocols.first().map(Vec::as_slice),
                Some(ACTIVE | PASSIVE | EXIT_ACTIVE | EXIT_PASSIVE)) {
        Arc::get_mut(&mut transport).ok_or("shared transport")?
            .max_idle_timeout(Some(Duration::from_secs(3).try_into()?));
    }
    let mut config = quinn::ClientConfig::new(Arc::new(QuicClientConfig::try_from(tls)?));
    config.transport_config(transport);
    let mut ep = match socket {
        Some(s) => {
            s.set_nonblocking(true)?;
            Endpoint::new(Default::default(), None, s, Arc::new(quinn::TokioRuntime))?
        }
        None => Endpoint::client(wildcard(addr))?,
    };
    ep.set_default_client_config(config);
    Ok(ep)
}

fn wildcard(addr: SocketAddr) -> SocketAddr {
    if addr.is_ipv4() {
        SocketAddr::from(([0; 4], 0))
    } else {
        SocketAddr::from(([0; 16], 0))
    }
}

use crate::multipath::Egress;
pub async fn shared(grant: &Grant) -> Result<Option<Egress>> {
    if matches!(grant.kind, Kind::Redundant | Kind::Adaptive | Kind::ExitActive | Kind::ExitPassive) {
        Ok(Some(
            Egress::for_grant(grant.game, grant.kind).await?,
        ))
    } else {
        Ok(None)
    }
}
pub async fn serve(
    incoming: quinn::Incoming,
    grant: Arc<Grant>,
    shared: Option<Egress>,
    hop: std::path::PathBuf,
) -> Result<()> {
    let c = timeout(SETUP, incoming).await??;
    let certs = c
        .peer_identity()
        .and_then(|v| v.downcast::<Vec<CertificateDer<'static>>>().ok())
        .ok_or("identity missing")?;
    let hash = ring::digest::digest(&ring::digest::SHA256, certs.first().ok_or("leaf missing")?);
    if hash.as_ref() != grant.peer {
        return Err("unauthorized peer".into());
    }
    if grant.remaining() == 0 {
        return Err("expired".into());
    }
    let forward = async {
        match grant.kind {
            Kind::Tls | Kind::Dtls => Err("wrong transport".into()),
            Kind::Redundant | Kind::Adaptive | Kind::ExitActive | Kind::ExitPassive =>
                shared.ok_or("no egress")?.join(&c).await,
            Kind::TransitActive | Kind::TransitPassive => {
                let protocol = if grant.kind == Kind::TransitActive { EXIT_ACTIVE } else { EXIT_PASSIVE };
                let name = fs::read_to_string(hop.join("server-name"))?;
                let (endpoint,exit) = paired_dial(grant.game,name.trim(),&hop,protocol).await?;
                ready(&c).await?;
                let result = forward_datagrams(&c,&exit,&endpoint,MAX_PACKET+8).await;
                exit.close(0u8.into(),b"ingress ended");
                c.close(0u8.into(),b"path ended");
                result
            }
            Kind::TransitUdp | Kind::TransitTcp => {
                bridge(&c, grant.game, &hop, grant.kind == Kind::TransitTcp).await
            }
            Kind::Udp | Kind::ExitUdp => udp(&c, grant.game).await,
            Kind::Tcp | Kind::ExitTcp => tcp(&c, grant.game).await,
        }
    };
    tokio::select! {
        biased;
        _ = grant.expired() => Err("expired".into()),
        result = forward => result,
    }
}

async fn udp(c: &Connection, game: SocketAddr) -> Result<()> {
    let socket = UdpSocket::bind(wildcard(game)).await?;
    socket.connect(game).await?;
    let mut buf = [0u8; MAX_PACKET + 1];
    loop {
        tokio::select! {
            packet=c.read_datagram()=>{
                let packet=match packet {
                    Ok(bytes)=>bytes,
                    Err(quinn::ConnectionError::ApplicationClosed(close))
                        if close.error_code==0u8.into() && close.reason.as_ref()==b"routerx/disconnect"=>{
                            // The authenticated peer explicitly ended this session.
                            drop(socket);
                            #[cfg(debug_assertions)]
                            eprintln!("authenticated UDP disconnect");
                            return Ok(());
                        }
                    Err(error)=>return Err(error.into()),
                };
                if packet.len()>MAX_PACKET {return Err("oversize datagram".into())}
                crate::meter::upload(socket.send(&packet).await?);
            }
            len=socket.recv(&mut buf)=>{
                let n=len?;
                if n>MAX_PACKET {return Err("oversize reply".into())}
                c.send_datagram(Bytes::copy_from_slice(&buf[..n]))?;
                crate::meter::download(n);
            }
        }
    }
}

async fn tcp(c: &Connection, game: SocketAddr) -> Result<()> {
    let (mut send, recv) = timeout(SETUP, async {
        let (send, mut recv) = c.accept_bi().await?;
        if explicit_open(c)? {
            let mut command = [0];
            recv.read_exact(&mut command).await?;
            if command != [1] {
                return Err("invalid stream open".into());
            }
        }
        Ok::<_, Box<dyn std::error::Error + Send + Sync>>((send, recv))
    }).await??;
    let mut socket = timeout(SETUP, TcpStream::connect(game)).await??;
    socket.set_nodelay(true)?;
    let (upstream, downstream) = socket.split();
    let upload = crate::stream::measured(recv, downstream, STALL,crate::meter::upload);
    let download = async {
        crate::stream::measured(upstream, &mut send, STALL,crate::meter::download).await?;
        if timeout(STALL, send.stopped())
            .await?
            .map_err(std::io::Error::other)?
            .is_some()
        {
            return Err(std::io::Error::other("stream reset"));
        }
        Ok::<(), std::io::Error>(())
    };
    tokio::try_join!(upload, download)?;
    Ok(())
}

// Transit only dials the signed next endpoint. Dedicated exit ALPN prevents
// an ingress being used as the next ingress and forming a forwarding loop.
const EXIT_UDP: &[u8] = b"routerx/exit-udp/1";
const EXIT_TCP: &[u8] = b"routerx/exit-tcp/1";

async fn bridge(client: &Connection, target: SocketAddr, dir: &Path, is_tcp: bool) -> Result<()> {
    let name = fs::read_to_string(dir.join("server-name"))?;
    let alpn = if is_tcp { EXIT_TCP } else { EXIT_UDP };
    // The client's QUIC PING terminates at the entry. Maintain the UDP
    // leg to the exit independently during a quiet lobby. Both grants
    // still expire independently and no probe reaches the game socket.
    let keepalive = (!is_tcp).then_some(Duration::from_secs(12));
    let tls = client_tls(dir, alpn)?;
    let (endpoint, exit) = dial_tls(target, name.trim(), tls, None, keepalive).await?;
    if is_tcp {
        let (toward_player, from_player) = timeout(SETUP, client.accept_bi()).await??;
        let (toward_game, from_game) = timeout(SETUP, exit.open_bi()).await??;
        tokio::try_join!(
            pipe(from_player, toward_game),
            pipe(from_game, toward_player)
        )?;
        return Ok(());
    }
    forward_datagrams(client,&exit,&endpoint,MAX_PACKET).await
}

async fn forward_datagrams(client:&Connection, exit:&Connection, endpoint:&Endpoint, limit:usize) -> Result<()> {
    loop {
        let (data, dest) = tokio::select! {
            data=client.read_datagram()=>match data {
                Err(quinn::ConnectionError::ApplicationClosed(close))
                    if close.error_code==0u8.into() && close.reason.as_ref()==b"routerx/disconnect"=>{
                    exit.close(0u8.into(), b"routerx/disconnect");
                    // This endpoint belongs to this one transit flow. Retain
                    // the driver briefly so the authenticated close can leave.
                    let _ = timeout(Duration::from_secs(1),endpoint.wait_idle()).await;
                    #[cfg(debug_assertions)]
                    eprintln!("authenticated transit disconnect");
                    return Ok(());
                }
                result=>(result?,exit),
            },
            data=exit.read_datagram()=>(data?,client),
        };
        if data.len() > limit {
            return Err("oversize transit datagram".into());
        }
        dest.send_datagram(data)?;
    }
}

async fn pipe(from: quinn::RecvStream, mut to: quinn::SendStream) -> Result<()> {
    pump(from, &mut to, STALL).await?;
    if timeout(STALL, to.stopped()).await??.is_some() {
        return Err("upstream reset".into());
    }
    Ok(())
}

pub(crate) fn server_tls(dir: &Path, alpn: &[u8]) -> Result<rustls::ServerConfig> {
    let Identity { roots, cert, key } = identity(dir)?;
    let verifier = WebPkiClientVerifier::builder_with_provider(
        Arc::new(roots),
        Arc::new(rustls::crypto::aws_lc_rs::default_provider()),
    )
    .build()?;
    let mut tls = rustls::ServerConfig::builder_with_provider(Arc::new(
        rustls::crypto::aws_lc_rs::default_provider(),
    ))
    .with_protocol_versions(&[&rustls::version::TLS13])?
    .with_client_cert_verifier(verifier)
    .with_single_cert(cert, key)?;
    tls.alpn_protocols = vec![alpn.to_vec()];
    Ok(tls)
}
// The Windows service installs its OS-backed identity before starting SCM.
// A provider error must never fall back to a file-based private key.
#[cfg(windows)]
type WindowsIdentity = fn(&Path) -> Result<rustls::ClientConfig>;
#[cfg(windows)]
static WINDOWS_IDENTITY: std::sync::OnceLock<WindowsIdentity> = std::sync::OnceLock::new();

#[cfg(windows)]
pub fn install_windows_identity(provider: WindowsIdentity) -> Result<()> {
    WINDOWS_IDENTITY.set(provider).map_err(|_| "device identity already configured".into())
}

pub(crate) fn client_tls(dir: &Path, alpn: &[u8]) -> Result<rustls::ClientConfig> {
    #[cfg(windows)]
    if let Some(provider) = WINDOWS_IDENTITY.get() {
        let mut tls = provider(dir)?;
        tls.alpn_protocols = vec![alpn.to_vec()];
        return Ok(tls);
    }
    let Identity { roots, cert, key } = identity(dir)?;
    let mut tls = rustls::ClientConfig::builder_with_provider(Arc::new(
        rustls::crypto::aws_lc_rs::default_provider(),
    ))
    .with_protocol_versions(&[&rustls::version::TLS13])?
    .with_root_certificates(roots)
    .with_client_auth_cert(cert, key)?;
    tls.alpn_protocols = vec![alpn.to_vec()];
    Ok(tls)
}
