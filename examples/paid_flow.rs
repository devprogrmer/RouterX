//! Installed platform to installed relay acceptance on a disposable hosted VM.
use routerx_core::tunnel::{self, Result};
use std::path::PathBuf;
use std::time::Duration;
use tokio::net::UdpSocket;
use tokio::time::timeout;

#[tokio::main(worker_threads = 2)]
async fn main() -> Result<()> {
    if std::env::var("RUNNER_ENVIRONMENT")? != "github-hosted" {
        return Err("hosted qualification only".into());
    }
    let dir = PathBuf::from(std::env::args_os().nth(1).ok_or("missing fixture")?);
    let game = UdpSocket::bind("192.0.2.1:49100").await?;
    let relay = "127.0.0.1:39501".parse()?;
    let name = "relay.routerx.test";
    let mut buffer = [0; 128];
    let (_wrong, other) = tunnel::connect(relay, name, &dir.join("unrelated")).await?;
    let _ = other.send_datagram(b"not authorized".to_vec().into());
    timeout(Duration::from_secs(2), other.closed()).await?;
    assert!(timeout(Duration::from_millis(200), game.recv_from(&mut buffer)).await.is_err());
    let (_endpoint, player) = tunnel::connect(relay, name, &dir.join("client")).await?;
    let mut source = None;
    for sequence in 0..32_u8 {
        let payload = vec![sequence; 96];
        player.send_datagram(payload.clone().into())?;
        let (n, from) = timeout(Duration::from_secs(2), game.recv_from(&mut buffer)).await??;
        assert_eq!(&buffer[..n], payload);
        assert_eq!(*source.get_or_insert(from), from);
        game.send_to(&buffer[..n], from).await?;
        assert_eq!(timeout(Duration::from_secs(2), player.read_datagram()).await??.as_ref(), payload);
    }
    println!("Installed paid path 32/32 with one egress mapping. Wrong certificate delivered zero packets.");
    Ok(())
}
