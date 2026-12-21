//! Loopback-only NAT change for the installed game. Forward opaque datagrams
//! between one service peer and one fixture relay. No packet recording.
use std::{net::SocketAddr, sync::Arc};
use tokio::{net::UdpSocket, task::JoinHandle};

pub struct Access {
    front: Arc<UdpSocket>,
    relay: SocketAddr,
    port: u16,
    worker: JoinHandle<()>,
}

async fn uplink(relay: SocketAddr) -> UdpSocket {
    assert!(relay.ip().is_loopback());
    let socket = UdpSocket::bind("127.0.0.1:0").await.unwrap();
    socket.connect(relay).await.unwrap();
    socket
}

async fn forward(front: Arc<UdpSocket>, back: UdpSocket) {
    let mut outbound = vec![0; 65536];
    let mut inbound = vec![0; 65536];
    if front.peer_addr().is_err() {
        let (n, peer) = front.recv_from(&mut outbound).await.unwrap();
        assert!(peer.ip().is_loopback());
        front.connect(peer).await.unwrap();
        back.send(&outbound[..n]).await.unwrap();
    }
    loop {
        tokio::select! {
            n=front.recv(&mut outbound)=>{back.send(&outbound[..n.unwrap()]).await.unwrap();}
            n=back.recv(&mut inbound)=>{front.send(&inbound[..n.unwrap()]).await.unwrap();}
        }
    }
}

impl Access {
    pub async fn start(entry: SocketAddr, relay: SocketAddr) -> Self {
        assert!(entry.ip().is_loopback());
        let front = Arc::new(UdpSocket::bind(entry).await.unwrap());
        let back = uplink(relay).await;
        let port = back.local_addr().unwrap().port();
        let worker = tokio::spawn(forward(front.clone(), back));
        Self { front, relay, port, worker }
    }

    pub async fn interrupt(&mut self, game: &UdpSocket, origin: &UdpSocket) {
        // Reserve the successor while the first mapping still exists.
        let next = uplink(self.relay).await;
        assert_ne!(next.local_addr().unwrap().port(), self.port);
        self.worker.abort();
        assert!((&mut self.worker).await.unwrap_err().is_cancelled());
        game.send(&[0xfe; 256]).await.unwrap();
        let mut packet = [0; 2048];
        let mut unexpected = [0; 512];
        let mut observed = false;
        let outage = tokio::time::sleep(std::time::Duration::from_millis(400));
        tokio::pin!(outage);
        loop {
            tokio::select! {
                _=&mut outage=>break,
                n=self.front.recv(&mut packet)=>{observed |= n.unwrap() >= 256;}
                _=origin.recv_from(&mut unexpected)=>panic!("traffic reached game during access loss"),
            }
        }
        assert!(observed, "no game-sized datagram crossed the failed access link");
        self.worker = tokio::spawn(forward(self.front.clone(), next));
    }
}

impl Drop for Access {
    fn drop(&mut self) {
        self.worker.abort();
    }
}
