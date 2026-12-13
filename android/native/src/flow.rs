//! One signed UDP tuple. No routing of extension headers or fragments.
use routerx_core::{ip::DatagramFlow, tunnel::MAX_PACKET};
use std::net::{Ipv6Addr, SocketAddr, SocketAddrV6};

const LOCAL: Ipv6Addr = Ipv6Addr::new(0xfd00, 0x90, 0, 0, 0, 0, 0, 1);

pub enum Flow {
    V4(DatagramFlow),
    V6(SocketAddrV6, Option<u16>),
}

fn checksum(ip: &[u8]) -> u16 {
    // IPv6 pseudo-header, then UDP header and payload. The length is
    // bounded by MAX_PACKET so its high 16 bits are zero.
    let mut sum = (ip.len() - 40) as u32 + 17;
    for pair in ip[8..].chunks(2) {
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

impl Flow {
    pub fn new(game: SocketAddr) -> Option<Self> {
        let ip = game.ip();
        if game.port() == 0 || ip.is_unspecified() || ip.is_loopback() || ip.is_multicast() {
            return None;
        }
        match game {
            SocketAddr::V4(v) => {
                if v.ip().is_broadcast() || v.ip().octets() == [10, 90, 0, 1] {
                    return None;
                }
                Some(Self::V4(DatagramFlow::new([10, 90, 0, 1], v)))
            }
            SocketAddr::V6(v) => {
                if v.scope_id() != 0
                    || v.ip().is_unicast_link_local()
                    || v.ip().to_ipv4().is_some()
                    || *v.ip() == LOCAL
                {
                    return None;
                }
                Some(Self::V6(v, None))
            }
        }
    }

    pub fn outbound<'a>(&mut self, ip: &'a [u8]) -> Option<&'a [u8]> {
        let (peer, source) = match self {
            Self::V4(v) => return v.outbound(ip),
            Self::V6(peer, source) => (peer, source),
        };
        if !(48..=48 + MAX_PACKET).contains(&ip.len()) {
            return None;
        }
        let word = |i: usize| u16::from_be_bytes([ip[i], ip[i + 1]]);
        if ip[0] >> 4 != 6
            || word(4) as usize != ip.len() - 40
            || ip[6] != 17
            || ip[7] == 0
            || ip[8..24] != LOCAL.octets()
            || ip[24..40] != peer.ip().octets()
            || word(40) == 0
            || word(42) != peer.port()
            || word(44) != word(4)
            || word(46) == 0
            || checksum(ip) != 0
        {
            return None;
        }
        if *source.get_or_insert(word(40)) != word(40) {
            return None;
        }
        Some(&ip[48..])
    }

    pub fn inbound(&self, payload: &[u8]) -> Option<Vec<u8>> {
        let (peer, port) = match self {
            Self::V4(v) => return v.inbound(payload),
            Self::V6(peer, port) => (peer, (*port)?),
        };
        if payload.len() > MAX_PACKET {
            return None;
        }
        let size = ((payload.len() + 8) as u16).to_be_bytes();
        let mut ip = vec![0; 48 + payload.len()];
        ip[0] = 0x60;
        ip[4..6].copy_from_slice(&size);
        ip[6] = 17;
        ip[7] = 64;
        ip[8..24].copy_from_slice(&peer.ip().octets());
        ip[24..40].copy_from_slice(&LOCAL.octets());
        ip[40..42].copy_from_slice(&peer.port().to_be_bytes());
        ip[42..44].copy_from_slice(&port.to_be_bytes());
        ip[44..46].copy_from_slice(&size);
        ip[48..].copy_from_slice(payload);
        let value = checksum(&ip);
        ip[46..48].copy_from_slice(&(if value == 0 { 65535 } else { value }).to_be_bytes());
        Some(ip)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn v6_rejects_invalid_peers() {
        for addr in [
            "[::]:7",
            "[::1]:7",
            "[fe80::2]:7",
            "[ff02::1]:7",
            "[::ffff:192.0.2.1]:7",
            "[fd00:90::1]:7",
            "[2001:db8::1]:0",
        ] {
            assert!(Flow::new(addr.parse().unwrap()).is_none());
        }
    }

    #[test]
    fn v6_requires_complete_checked_single_flow() {
        let mut flow = Flow::new("[2001:db8::1]:49100".parse().unwrap()).unwrap();
        assert!(flow.inbound(b"early").is_none());
        for len in [0, 1, 3, 32, MAX_PACKET] {
            let payload = vec![0xab; len];
            let Flow::V6(peer, _) = &flow else { panic!() };
            let mut ip = Flow::V6(*peer, Some(32500)).inbound(&payload).unwrap();
            assert_eq!(checksum(&ip), 0);
            ip[8..40].rotate_left(16);
            ip[40..44].rotate_left(2);
            for end in 0..ip.len() {
                assert!(flow.outbound(&ip[..end]).is_none());
            }
            for i in [0, 5, 6, 8, 24, 40, 42, 44, 46, ip.len() - 1] {
                ip[i] ^= 0x80;
                assert!(flow.outbound(&ip).is_none());
                ip[i] ^= 0x80;
            }
            assert_eq!(flow.outbound(&ip), Some(payload.as_slice()));
            assert_eq!(checksum(&flow.inbound(&payload).unwrap()), 0);
            ip[40..42].copy_from_slice(&32501u16.to_be_bytes());
            ip[46..48].fill(0);
            let sum = checksum(&ip);
            ip[46..48].copy_from_slice(&sum.to_be_bytes());
            assert!(flow.outbound(&ip).is_none());
        }
        assert!(flow.inbound(&vec![0; MAX_PACKET + 1]).is_none());
    }
}
