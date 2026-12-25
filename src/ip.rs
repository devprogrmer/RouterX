//! Strict one-flow IPv4/UDP adapter for a per-application TUN.
//! No fragmentation or implicit forwarding of adjacent ports.
use crate::tunnel::MAX_PACKET;
use std::net::SocketAddrV4;

pub struct DatagramFlow {
    local: [u8; 4],
    remote: SocketAddrV4,
    source: Option<u16>,
}

fn checksum(bytes: &[u8], seed: u32) -> u16 {
    let mut sum = seed;
    for pair in bytes.chunks(2) {
        sum += u32::from(u16::from_be_bytes([
            pair[0],
            pair.get(1).copied().unwrap_or_default(),
        ]));
    }
    while sum > 65535 {
        sum = (sum & 65535) + (sum >> 16);
    }
    !(sum as u16)
}

fn pseudo(ip: &[u8]) -> u32 {
    u32::from(!checksum(&ip[12..20], 0)) + 17 + (ip.len() - 20) as u32
}

impl DatagramFlow {
    pub fn new(local: [u8; 4], remote: SocketAddrV4) -> Self {
        Self {
            local,
            remote,
            source: None,
        }
    }

    pub fn outbound<'a>(&mut self, ip: &'a [u8]) -> Option<&'a [u8]> {
        if !(28..=28 + MAX_PACKET).contains(&ip.len()) {
            return None;
        }
        let field = |at: usize| u16::from_be_bytes([ip[at], ip[at + 1]]);
        if ip[0] != 0x45
            || field(2) as usize != ip.len()
            || field(6) & 0xbfff != 0
            || ip[8] == 0
            || ip[9] != 17
            || ip[12..16] != self.local
            || ip[16..20] != self.remote.ip().octets()
            || field(20) == 0
            || field(22) != self.remote.port()
            || field(24) as usize != ip.len() - 20
            || checksum(&ip[..20], 0) != 0
            || (field(26) != 0 && checksum(&ip[20..], pseudo(ip)) != 0)
        {
            return None;
        }
        if *self.source.get_or_insert(field(20)) != field(20) {
            return None;
        }
        Some(&ip[28..])
    }

    pub fn inbound(&self, payload: &[u8]) -> Option<Vec<u8>> {
        let port = self.source?;
        if payload.len() > MAX_PACKET {
            return None;
        }
        let len = 28 + payload.len();
        let mut ip = vec![0; len];
        ip[0] = 0x45;
        ip[2..4].copy_from_slice(&(len as u16).to_be_bytes());
        ip[6] = 0x40;
        ip[8] = 64;
        ip[9] = 17;
        ip[12..16].copy_from_slice(&self.remote.ip().octets());
        ip[16..20].copy_from_slice(&self.local);
        ip[20..22].copy_from_slice(&self.remote.port().to_be_bytes());
        ip[22..24].copy_from_slice(&port.to_be_bytes());
        ip[24..26].copy_from_slice(&((len - 20) as u16).to_be_bytes());
        ip[28..].copy_from_slice(payload);
        let header = checksum(&ip[..20], 0);
        ip[10..12].copy_from_slice(&header.to_be_bytes());
        let udp = checksum(&ip[20..], pseudo(&ip));
        ip[26..28].copy_from_slice(&(if udp == 0 { 65535 } else { udp }).to_be_bytes());
        Some(ip)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn generated_frame_and_packet_round_trips() {
        use crate::multipath::{Window, frame};

        let mut seed = 22017_u64;
        for len in 0..=MAX_PACKET {
            let mut payload = vec![0; len];
            for byte in &mut payload {
                seed = seed.wrapping_mul(6364136223846793005).wrapping_add(1);
                *byte = (seed >> 56) as u8;
            }
            let mut window = Window::default();
            let wire = frame(seed, &payload).unwrap();
            assert_eq!(&wire[..8], &seed.to_be_bytes());
            assert!(window.decode(wire.slice(..7)).is_none());
            let data = window.decode(wire.clone()).unwrap();
            assert_eq!(&data[..], payload.as_slice(), "length {len}");
            assert!(window.decode(wire).is_none());

            let port = (seed as u16).max(1);
            let mut game = DatagramFlow::new([192, 0, 2, 1], "192.0.2.2:3000".parse().unwrap());
            game.source = Some(port);
            let mut client = DatagramFlow::new([192, 0, 2, 2], SocketAddrV4::new([192, 0, 2, 1].into(), port));
            let packet = game.inbound(&data).unwrap();
            assert_eq!(packet.len(), len + 28);
            assert!(client.outbound(&packet[..packet.len() - 1]).is_none());
            assert!(client.inbound(&data).is_none());
            assert_eq!(client.outbound(&packet), Some(payload.as_slice()));
            let reply = client.inbound(&data).unwrap();
            assert_eq!(game.outbound(&reply), Some(payload.as_slice()));
        }
    }

    #[test]
    fn exact_tuple_and_datagram_integrity() {
        let mut sender = DatagramFlow::new([192, 0, 2, 2], "10.90.0.1:3333".parse().unwrap());
        sender.source = Some(5000);
        let mut receiver = DatagramFlow::new([10, 90, 0, 1], "192.0.2.2:5000".parse().unwrap());
        assert!(receiver.inbound(b"early").is_none());
        for len in [0, 1, 7, 128, MAX_PACKET] {
            let payload = vec![123; len];
            let packet = sender.inbound(&payload).unwrap();
            assert_eq!(receiver.outbound(&packet), Some(payload.as_slice()));
            for end in 0..packet.len() {
                assert!(receiver.outbound(&packet[..end]).is_none());
            }
            let reply = receiver.inbound(&payload).unwrap();
            assert_eq!(sender.outbound(&reply), Some(payload.as_slice()));
        }
        let mut packet = sender.inbound(b"game").unwrap();
        packet[29] ^= 1;
        assert!(receiver.outbound(&packet).is_none());
        sender.remote.set_port(3334);
        assert!(
            receiver
                .outbound(&sender.inbound(b"other flow").unwrap())
                .is_none()
        );
        sender.source = Some(5001);
        assert!(
            receiver
                .outbound(&sender.inbound(b"wrong port").unwrap())
                .is_none()
        );
    }
}
