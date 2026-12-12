//! Offline signed game binding. No target address is accepted on the wire.
use ring::signature::{ED25519, UnparsedPublicKey};
use std::net::SocketAddr;
use std::time::{SystemTime, UNIX_EPOCH};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Kind {
    Tcp,
    Tls,
    Udp,
    Redundant,
    Adaptive,
    TransitUdp,
    TransitTcp,
    ExitUdp,
    ExitTcp,
}

#[derive(Debug)]
pub struct Grant {
    pub(crate) kind: Kind,
    pub(crate) game: SocketAddr,
    pub(crate) expires: u64,
    pub(crate) peer: [u8; 32],
}

impl Grant {
    pub fn mode(&self) -> Kind {
        self.kind
    }
    pub fn remaining(&self) -> u64 {
        self.expires.saturating_sub(Self::now())
    }
    pub fn verify(blob: &[u8], authority: &[u8; 32], now: u64) -> Option<Self> {
        if !(65..=384).contains(&blob.len()) {
            return None;
        }
        let (body, sig) = blob.split_at(blob.len() - 64);
        UnparsedPublicKey::new(&ED25519, authority)
            .verify(body, sig)
            .ok()?;
        let (peer, fields) = body.split_at_checked(32)?;
        let mut f = std::str::from_utf8(fields).ok()?.split(' ');
        if f.next()? != "routerx/game/1" {
            return None;
        }
        let kind = match f.next()? {
            "tcp" => Kind::Tcp,
            "tls" => Kind::Tls,
            "udp" => Kind::Udp,
            "transit-udp" => Kind::TransitUdp,
            "transit-tcp" => Kind::TransitTcp,
            "exit-udp" => Kind::ExitUdp,
            "exit-tcp" => Kind::ExitTcp,
            "redundant" => Kind::Redundant,
            "adaptive" => Kind::Adaptive,
            _ => return None,
        };
        let game: SocketAddr = f.next()?.parse().ok()?;
        let expires: u64 = f.next()?.parse().ok()?;
        if f.next().is_some()
            || game.port() == 0
            || game.ip().is_unspecified()
            || game.ip().is_multicast()
            || expires <= now
            || expires - now > 3600
        {
            return None;
        }
        Some(Self {
            kind,
            game,
            expires,
            peer: peer.try_into().ok()?,
        })
    }

    pub fn accepts(&self, kind: Kind, game: SocketAddr, peer: &[u8; 32], now: u64) -> bool {
        self.kind == kind && self.game == game && self.peer == *peer && self.expires > now
    }

    pub fn now() -> u64 {
        SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map_or(u64::MAX, |t| t.as_secs())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use ring::signature::{Ed25519KeyPair, KeyPair};

    #[test]
    fn rejects_tamper_expiry_and_unrelated_traffic() {
        let key = Ed25519KeyPair::from_seed_unchecked(&[7; 32]).unwrap();
        let authority = key.public_key().as_ref().try_into().unwrap();
        let mut body = [&[5u8; 32][..], b"routerx/game/1 udp [::1]:4500 222"].concat();
        body.extend_from_slice(key.sign(&body).as_ref());
        let grant = Grant::verify(&body, &authority, 1).unwrap();
        let game = "[::1]:4500".parse().unwrap();
        assert!(grant.accepts(Kind::Udp, game, &[5; 32], 221));
        assert!(!grant.accepts(Kind::Tcp, game, &[5; 32], 2));
        assert!(!grant.accepts(Kind::Udp, game, &[6; 32], 2));
        assert!(!grant.accepts(Kind::Udp, "[::1]:4501".parse().unwrap(), &[5; 32], 2));
        assert!(Grant::verify(&body, &authority, 222).is_none());
        body[1] ^= 1;
        assert!(Grant::verify(&body, &authority, 1).is_none());
        for len in 0..=body.len() {
            assert!(Grant::verify(&body[..len], &authority, 1).is_none());
        }
    }
}
