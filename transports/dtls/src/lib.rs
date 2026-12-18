//! One provisioned DTLS 1.3 association per signed game flow.
//! The caller owns peer selection. A changed UDP tuple needs a new association.
use dimpl::{Config, Dtls, DtlsCertificate, Output};
use ring::digest::{SHA256, digest};
use routerx_core::{grant::{Grant, Kind}, multipath::Window, tunnel::MAX_PACKET};
use rustls::{RootCertStore, client::{WebPkiServerVerifier, danger::ServerCertVerifier},
             pki_types::{CertificateDer, ServerName, UnixTime}, server::WebPkiClientVerifier};
use std::{net::SocketAddr, sync::Arc, time::{Duration, Instant}};
use tokio::net::UdpSocket;
use std::sync::atomic::{AtomicU64, Ordering::Relaxed};

type Result<T> = std::result::Result<T, Box<dyn std::error::Error + Send + Sync>>;
const MTU: usize = 1232;
const HEADER: usize = 40;

pub struct Identity {
    pub leaf: Vec<u8>,
    pub key: Vec<u8>,
    pub peer_root: Vec<u8>,
}

pub struct Policy {
    pub game: SocketAddr,
    pub authority: [u8; 32],
    pub proof: Vec<u8>,
    pub counters: Arc<Counters>,
}

/// One counter set per managed association or fixed operator grouping.
/// No addresses, certificates, game labels or player identifiers.
#[derive(Default)]
pub struct Counters {
    pub connected: AtomicU64,
    pub sent: AtomicU64,
    pub delivered: AtomicU64,
    pub oversized: AtomicU64,
    pub duplicate_frames: AtomicU64,
    pub denied: AtomicU64,
}

enum Role {
    Client(ServerName<'static>),
    Relay,
}

struct Flow {
    dtls: Dtls,
    role: Role,
    roots: Arc<RootCertStore>,
    grant: Grant,
    game: SocketAddr,
    scope: [u8; 32],
    connected: bool,
    trusted: bool,
    seen: Window,
    next: u64,
    idle: Instant,
    counters: Arc<Counters>,
}

fn hash(data: &[u8]) -> [u8; 32] {
    digest(&SHA256, data).as_ref().try_into().expect("SHA256 length")
}

impl Flow {
    fn new(role: Role, id: Identity, policy: Policy) -> Result<Self> {
        let now = Grant::now();
        let grant = Grant::verify(&policy.proof, &policy.authority, now).ok_or("invalid game proof")?;
        let active = matches!(role, Role::Client(_));
        if grant.mode() != Kind::Dtls || (active && !grant.accepts(Kind::Dtls, policy.game, &hash(&id.leaf), now)) {
            return Err("wrong local game binding".into());
        }
        let mut roots = RootCertStore::empty();
        roots.add(CertificateDer::from(id.peer_root))?;
        let config = Config::builder().mtu(MTU).require_client_certificate(true)
            .handshake_timeout(Duration::from_secs(8)).build()?;
        let cert = DtlsCertificate { certificate: id.leaf, private_key: id.key };
        let mut dtls = Dtls::new_13(Arc::new(config), cert, Instant::now());
        dtls.set_active(active);
        Ok(Self {
            dtls, role, roots: Arc::new(roots), grant, game: policy.game,
            scope: hash(&policy.proof), trusted: false, connected: false,
            seen: Window::default(), next: 0,
            idle: Instant::now() + Duration::from_secs(8),
            counters: policy.counters,
        })
    }

    fn authenticate(&self, der: &[u8]) -> Result<()> {
        if self.trusted { return Err("duplicate identity".into()); }
        let leaf = CertificateDer::from(der);
        let now = UnixTime::now();
        let provider = Arc::new(rustls::crypto::aws_lc_rs::default_provider());
        match &self.role {
            Role::Client(name) => {
                WebPkiServerVerifier::builder_with_provider(self.roots.clone(), provider).build()?
                    .verify_server_cert(&leaf, &[], name, &[], now)?;
            }
            Role::Relay => {
                WebPkiClientVerifier::builder_with_provider(self.roots.clone(), provider).build()?
                    .verify_client_cert(&leaf, &[], now)?;
                if !self.grant.accepts(Kind::Dtls, self.game, &hash(der), Grant::now()) {
                    return Err("unauthorized game or client".into());
                }
            }
        }
        Ok(())
    }

    fn activity(&mut self) {
        self.idle = Instant::now() + Duration::from_secs(30);
    }

    fn live(&self) -> bool {
        self.connected && self.trusted && self.grant.remaining() > 0
    }

    fn send(&mut self, data: &[u8]) -> Result<()> {
        if !self.live() || data.len() > MAX_PACKET {
            return Err("unavailable game flow or oversize payload".into());
        }
        let mut frame = [0; HEADER + MAX_PACKET];
        frame[..32].copy_from_slice(&self.scope);
        frame[32..HEADER].copy_from_slice(&self.next.to_be_bytes());
        self.next = self.next.checked_add(1).ok_or("flow exhausted")?;
        let size = HEADER + data.len();
        frame[HEADER..size].copy_from_slice(data);
        if self.dtls.send_application_data(&frame[..size])? != size {
            return Err("incomplete record".into());
        }
        self.counters.sent.fetch_add(1,Relaxed);
        self.activity();
        Ok(())
    }

    async fn drain(&mut self, wire: &UdpSocket, plain: &UdpSocket) -> Result<Instant> {
        let mut out = [0; 4096];
        loop {
            match self.dtls.poll_output(&mut out) {
                Output::Timeout(deadline) => return Ok(deadline),
                Output::Packet(record) => {
                    if record.len() > MTU || wire.send(record).await? != record.len() {
                        return Err("invalid wire size".into());
                    }
                }
                Output::PeerCert(der) => {
                    self.authenticate(der).inspect_err(|_| {
                        self.counters.denied.fetch_add(1,Relaxed);
                    })?;
                    self.trusted = true;
                    if self.connected { self.counters.connected.fetch_add(1,Relaxed); }
                }
                Output::Connected => {
                    self.connected = true;
                    if self.trusted { self.counters.connected.fetch_add(1,Relaxed); }
                    self.activity();
                }
                Output::KeyingMaterial(..) => {}
                Output::ApplicationData(record) => {
                    if !self.live() || !(HEADER..=HEADER + MAX_PACKET).contains(&record.len())
                        || record[..32] != self.scope {
                        self.counters.denied.fetch_add(1,Relaxed);
                        return Err("unauthorized record".into());
                    }
                    let n = u64::from_be_bytes(record[32..HEADER].try_into()?);
                    if self.seen.admit(n) {
                        if plain.send(&record[HEADER..]).await? != record.len() - HEADER {
                            return Err("incomplete delivery".into());
                        }
                        self.counters.delivered.fetch_add(1,Relaxed);
                        self.activity();
                    } else {
                        self.counters.duplicate_frames.fetch_add(1,Relaxed);
                    }
                }
                _ => return Err("association ended".into()),
            }
        }
    }

    async fn pump(mut self, wire: UdpSocket, plain: UdpSocket) -> Result<()> {
        wire.peer_addr()?;
        let peer = plain.peer_addr()?;
        match self.role {
            Role::Relay if peer != self.game => return Err("wrong origin".into()),
            Role::Client(_) if !peer.ip().is_loopback() || !plain.local_addr()?.ip().is_loopback() =>
                return Err("non-local game ingress".into()),
            _ => {}
        }
        let mut incoming = [0; MTU + 1];
        let mut outgoing = [0; MAX_PACKET + 1];
        let mut deadline = self.drain(&wire, &plain).await?;
        loop {
            let input = tokio::select! {
                _ = tokio::time::sleep_until(self.idle.into()) => return Err("idle flow".into()),
                _ = tokio::time::sleep_until(deadline.into()) => None,
                n = wire.recv(&mut incoming) => Some((true, n?)),
                n = plain.recv(&mut outgoing), if self.live() => Some((false, n?)),
            };
            self.dtls.handle_timeout(Instant::now())?;
            deadline = self.drain(&wire, &plain).await?;
            match input {
                Some((true, n)) if n <= MTU => self.dtls.handle_packet(&incoming[..n])?,
                Some((false, n)) if n <= MAX_PACKET => self.send(&outgoing[..n])?,
                Some(_) => {
                    self.counters.oversized.fetch_add(1,Relaxed);
                    continue;
                }
                None => continue,
            }
            deadline = self.drain(&wire, &plain).await?;
        }
    }
}

fn admit(role: Role, id: Identity, policy: Policy) -> Result<Flow> {
    let counters = policy.counters.clone();
    Flow::new(role, id, policy).inspect_err(|_| {
        counters.denied.fetch_add(1,Relaxed);
    })
}

async fn run(flow: Flow, wire: UdpSocket, plain: UdpSocket) -> Result<()> {
    let end = flow.grant.expires_at();
    tokio::select! {
        biased;
        _ = routerx_core::grant::until_expiry(|| end) => Err("expired".into()),
        result = flow.pump(wire, plain) => result,
    }
}

/// Both sockets must already be connected. The local adapter must classify
/// and authorize the game process before supplying its private loopback pair.
pub async fn client(id: Identity, policy: Policy, name: String, wire: UdpSocket, local: UdpSocket) -> Result<()> {
    run(admit(Role::Client(ServerName::try_from(name)?), id, policy)?, wire, local).await
}

/// Neither the transport peer nor an incoming record selects an origin.
pub async fn relay(id: Identity, policy: Policy, wire: UdpSocket) -> Result<()> {
    let flow = admit(Role::Relay, id, policy)?;
    if flow.grant.dtls_target() != Some(flow.game) {
        flow.counters.denied.fetch_add(1,Relaxed);
        return Err("unauthorized game or client".into());
    }
    let bind = if flow.game.is_ipv4() { "0.0.0.0:0" } else { "[::]:0" };
    let origin = UdpSocket::bind(bind).await?;
    origin.connect(flow.game).await?;
    run(flow, wire, origin).await
}
