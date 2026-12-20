// Disposable hosted test ports only. Do not modify Windows reservations
// or relax any isolation assertions if the runner has occupied a range.
use std::net::{TcpListener, UdpSocket};

const BLOCKS: [u16; 5] = [32120, 28280, 30550, 26130, 35320];

pub fn is_probe(port: u16) -> bool {
    BLOCKS.iter().any(|base| port == *base || port == *base + 1)
}

pub fn choose() -> u16 {
    for base in BLOCKS {
        // Six gameplay ports followed by three companion triples.
        let sockets: std::io::Result<Vec<_>> = (base..base+15)
            .map(|port| {
                Ok((
                    TcpListener::bind(("127.0.0.1",port))?,
                    UdpSocket::bind(("127.0.0.1",port))?,
                    TcpListener::bind(("::1",port))?,
                    UdpSocket::bind(("::1",port))?,
                ))
            })
            .collect();
        if sockets.is_ok() {
            return base;
        }
    }
    panic!("no available dual-stack loopback fixture block");
}
