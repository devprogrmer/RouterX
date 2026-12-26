//! Reliable TLS 1.3 fallback for signed TCP flows only.
use crate::{
    grant::{Grant, Kind},
    tunnel::{self, Result},
};
use std::{net::SocketAddr, path::Path, sync::Arc, time::Duration};
use tokio::{
    net::{TcpListener, TcpStream},
    io::{AsyncRead, AsyncReadExt, AsyncWrite, AsyncWriteExt},
    time::timeout,
};
use tokio_rustls::{TlsAcceptor, TlsConnector};

const ALPN: &[u8] = b"routerx/stream/1";
const SETUP: Duration = Duration::from_secs(5);
pub const STALL: Duration = Duration::from_secs(15);

// Each direction has its own deadline only while data or FIN is pending.
pub async fn pump(from: impl AsyncRead + Unpin, to: impl AsyncWrite + Unpin, stall:Duration)->std::io::Result<()>{
    measured(from,to,stall,|_|{}).await
}

pub(crate) async fn measured(
    mut from: impl AsyncRead + Unpin,
    mut to: impl AsyncWrite + Unpin,
    stall: Duration,
    count:fn(usize),
) -> std::io::Result<()> {
    let mut buffer = [0; 8192];
    loop {
        let n = from.read(&mut buffer).await?;
        if n == 0 {
            return timeout(stall, to.shutdown()).await?;
        }
        let mut pending = &buffer[..n];
        while !pending.is_empty() {
            let written = timeout(stall, to.write(pending)).await??;
            if written == 0 {
                return Err(std::io::ErrorKind::WriteZero.into());
            }
            count(written);
            pending = &pending[written..];
        }
        timeout(stall, to.flush()).await??;
    }
}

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
    connect_with(socket, addr, name, tunnel::client_tls(dir, ALPN)?).await
}

/// Android supplies its Keystore-backed identity and a protected socket.
pub async fn connect_with(
    socket: tokio::net::TcpSocket,
    addr: SocketAddr,
    name: &str,
    mut config: rustls::ClientConfig,
) -> Result<tokio_rustls::client::TlsStream<TcpStream>> {
    config.alpn_protocols = vec![ALPN.to_vec()];
    let connector = TlsConnector::from(Arc::new(config));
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
    let player = timeout(SETUP, acceptor.accept(tcp)).await??;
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
    let (reader, writer) = tokio::io::split(player);
    let (upstream, downstream) = origin.split();
    tokio::try_join!(measured(reader, downstream, STALL,crate::meter::upload), measured(upstream, writer, STALL,crate::meter::download))?;
    Ok(())
}

pub async fn serve(addr: SocketAddr, dir: &Path, grant: Arc<Grant>) -> Result<()> {
    let mut flows = accept_until(addr, dir, grant, async {
        let _ = tokio::signal::ctrl_c().await;
    }).await?;
    flows.shutdown().await;
    Ok(())
}

/// Close the listener before returning ownership of admitted sessions.
/// Workers still enforce grant expiry. Dropping the owner cancels them.
pub async fn accept_until(
    addr: SocketAddr,
    dir: &Path,
    grant: Arc<Grant>,
    stop: impl Future<Output = ()>,
) -> Result<crate::admission::Sessions> {
    if grant.kind != Kind::Tls {
        return Err("wrong grant".into());
    }
    let acceptor = TlsAcceptor::from(Arc::new(tunnel::server_tls(dir, ALPN)?));
    let listener = TcpListener::bind(addr).await?;
    let mut flows = crate::admission::Sessions::default();
    let expiry = grant.expired();
    tokio::pin!(expiry, stop);
    eprintln!("listening");
    loop {
        tokio::select! {
            _=&mut stop=>break,
            _=&mut expiry=>break,
            stream=listener.accept()=>{
                let Ok((tcp,_))=stream else {
                    tokio::time::sleep(Duration::from_millis(100)).await;
                    continue;
                };
                if !flows.available() {continue}
                let policy=grant.clone();
                let acceptor=acceptor.clone();
                flows.spawn(async move{
                    tokio::select! {
                        biased;
                        _=policy.expired()=>{},
                        _=session(tcp,acceptor,&policy)=>{},
                    }
                });
            }
        }
    }
    drop(listener);
    Ok(flows)
}

#[cfg(test)]
mod tests {
    use super::*;
    use tokio::io::duplex;

    #[tokio::test]
    async fn stalled_sink_releases_both_ends() {
        let (mut source, input) = duplex(16);
        let (output, mut sink) = duplex(1);
        source.write_all(b"ab").await.unwrap();
        let error = pump(input, output, Duration::from_millis(50)).await.unwrap_err();
        assert_eq!(error.kind(), std::io::ErrorKind::TimedOut);
        assert_eq!(sink.read_u8().await.unwrap(), b'a');
        assert_eq!(sink.read(&mut [0]).await.unwrap(), 0);
        assert!(source.write_all(b"x").await.is_err());
    }
}
