//! Reliable TLS 1.3 fallback for signed TCP flows only.
use crate::{
    grant::{Grant, Kind},
    tunnel::{self, Result},
};
use std::{net::SocketAddr, path::Path, sync::Arc, time::Duration};
use tokio::{
    net::{TcpListener, TcpStream},
    sync::Semaphore,
    time::timeout,
};
use tokio_rustls::{TlsAcceptor, TlsConnector};

const ALPN: &[u8] = b"routerx/stream/1";
const SETUP: Duration = Duration::from_secs(5);

pub async fn connect(
    addr: SocketAddr,
    name: &str,
    dir: &Path,
) -> Result<tokio_rustls::client::TlsStream<TcpStream>> {
    let socket = if addr.is_ipv4() {
        tokio::net::TcpSocket::new_v4()?
    } else {
        tokio::net::TcpSocket::new_v6()?
    };
    connect_on(socket, addr, name, dir).await
}

/// Take exclusive ownership of an unconnected per-flow socket. The caller
/// can apply platform-specific redirect records before any relay traffic.
pub async fn connect_on(
    socket: tokio::net::TcpSocket,
    addr: SocketAddr,
    name: &str,
    dir: &Path,
) -> Result<tokio_rustls::client::TlsStream<TcpStream>> {
    let connector = TlsConnector::from(Arc::new(tunnel::client_tls(dir, ALPN)?));
    let tcp = timeout(SETUP, socket.connect(addr)).await??;
    tcp.set_nodelay(true)?;
    let stream = timeout(SETUP, connector.connect(name.to_owned().try_into()?, tcp)).await??;
    if stream.get_ref().1.alpn_protocol() != Some(ALPN) {
        return Err("missing stream protocol".into());
    }
    Ok(stream)
}

async fn session(tcp: TcpStream, acceptor: TlsAcceptor, grant: &Grant) -> Result<()> {
    tcp.set_nodelay(true)?;
    let mut player = timeout(SETUP, acceptor.accept(tcp)).await??;
    let tls = player.get_ref().1;
    if tls.alpn_protocol() != Some(ALPN) {
        return Err("missing stream protocol".into());
    }
    let leaf = tls
        .peer_certificates()
        .and_then(|certs| certs.first())
        .ok_or("no client")?;
    let hash = ring::digest::digest(&ring::digest::SHA256, leaf);
    if !grant.accepts(
        Kind::Tls,
        grant.game,
        hash.as_ref().try_into()?,
        Grant::now(),
    ) {
        return Err("denied".into());
    }
    let mut origin = timeout(SETUP, TcpStream::connect(grant.game)).await??;
    origin.set_nodelay(true)?;
    tokio::io::copy_bidirectional(&mut player, &mut origin).await?;
    Ok(())
}

pub async fn serve(addr: SocketAddr, dir: &Path, grant: Arc<Grant>) -> Result<()> {
    if grant.kind != Kind::Tls {
        return Err("wrong grant".into());
    }
    let acceptor = TlsAcceptor::from(Arc::new(tunnel::server_tls(dir, ALPN)?));
    let listener = TcpListener::bind(addr).await?;
    let slots = Arc::new(Semaphore::new(64));
    let expiry = grant.expired();
    tokio::pin!(expiry);
    eprintln!("listening");
    loop {
        tokio::select! {
            _=tokio::signal::ctrl_c()=>return Ok(()),
            _=&mut expiry=>return Ok(()),
            stream=listener.accept()=>{
                let (tcp,_)=stream?;
                let Ok(permit)=slots.clone().try_acquire_owned() else{continue};
                let policy=grant.clone();
                let acceptor=acceptor.clone();
                tokio::spawn(async move{
                    let _permit=permit;
                    tokio::select! {
                        biased;
                        _=policy.expired()=>{},
                        _=session(tcp,acceptor,&policy)=>{},
                    }
                });
            }
        }
    }
}
