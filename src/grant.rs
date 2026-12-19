//! Offline signed game binding. No target address is accepted on the wire.
use ring::signature::{ED25519, UnparsedPublicKey};
use std::net::SocketAddr;
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{Duration, SystemTime, UNIX_EPOCH};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Kind {
    Tcp,
    Tls,
    Udp,
    Dtls,
    Redundant,
    Adaptive,
    TransitActive,
    TransitPassive,
    ExitActive,
    ExitPassive,
    TransitUdp,
    TransitTcp,
    ExitUdp,
    ExitTcp,
}

#[derive(Debug)]
pub struct Grant {
    pub(crate) kind: Kind,
    preferred: Option<usize>,
    policy: Option<(u32,i64)>,
    pub(crate) game: SocketAddr,
    expires: AtomicU64,
    pub(crate) peer: [u8; 32],
}

// Wall time includes suspend on platforms where monotonic timers pause.
// A backwards clock adjustment must never give a session extra lifetime.
fn advance(previous:Duration,elapsed:Duration,wall:Duration)->Duration {
    previous.saturating_add(elapsed).max(wall)
}

pub async fn until_expiry(deadline:impl Fn()->u64) {
    let wall=||SystemTime::now().duration_since(UNIX_EPOCH).unwrap_or(Duration::MAX);
    let mut last=std::time::Instant::now();
    let mut current=wall();
    loop {
        let remaining=Duration::from_secs(deadline()).saturating_sub(current);
        if remaining.is_zero(){return}
        tokio::time::sleep(remaining.min(Duration::from_secs(1))).await;
        let observed=std::time::Instant::now();
        current=advance(current,observed.duration_since(last),wall());
        last=observed;
    }
}

#[test]
fn sleep_is_charged_and_rollback_cannot_extend_a_grant(){
    let before=Duration::from_millis(100_800);
    let resumed=advance(before,Duration::from_millis(25),Duration::from_millis(120_100));
    assert!(resumed>Duration::from_secs(120));
    assert_eq!(advance(resumed,Duration::from_millis(200),before),Duration::from_millis(120_300));
}

impl Grant {
    pub fn preference(&self) -> Option<usize> { self.preferred }
    pub fn mode(&self) -> Kind {
        self.kind
    }

    /// Only a live, signed native grant may select a DTLS origin.
    pub fn dtls_target(&self) -> Option<SocketAddr> {
        (self.kind == Kind::Dtls && self.remaining() > 0).then_some(self.game)
    }
    pub fn remaining(&self) -> u64 {
        self.expires_at().saturating_sub(Self::now())
    }
    pub fn expires_at(&self) -> u64 {
        self.expires.load(Ordering::Acquire)
    }

    // Only the managed worker reads new proofs. Re-verify them under the
    // original authority before touching the deadline shared by live flows.
    pub fn extend_udp(&self, blob: &[u8], authority: &[u8; 32], now: u64) -> bool {
        self.kind==Kind::Udp && self.extend_game(blob,authority,now)
    }

    pub fn same_game_scope(&self,next:&Self)->bool {
        matches!(self.kind,Kind::Udp|Kind::Tcp|Kind::Tls|Kind::Adaptive|Kind::Redundant)
            && self.kind==next.kind && self.game==next.game && self.peer==next.peer
            && self.policy==next.policy
    }

    pub fn extend_game(&self, blob: &[u8], authority: &[u8; 32], now: u64) -> bool {
        let Some(next) = Self::verify(blob, authority, now) else { return false };
        if !self.same_game_scope(&next) {
            return false;
        }
        let end = next.expires_at();
        self.expires.fetch_update(Ordering::AcqRel, Ordering::Acquire, |old| {
            (now < old && end > old).then_some(end)
        }).is_ok()
    }

    pub async fn expired(&self) {
        until_expiry(||self.expires_at()).await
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
        let version=f.next()?;
        if !matches!(version,"routerx/game/1"|"routerx/game/2") {
            return None;
        }
        let kind = match f.next()? {
            "tcp" => Kind::Tcp,
            "tls" => Kind::Tls,
            "udp" => Kind::Udp,
            "dtls" => Kind::Dtls,
            "transit-udp" => Kind::TransitUdp,
            "transit-tcp" => Kind::TransitTcp,
            "exit-udp" => Kind::ExitUdp,
            "exit-tcp" => Kind::ExitTcp,
            "redundant" => Kind::Redundant,
            "adaptive" => Kind::Adaptive,
            "transit-aa" => Kind::TransitActive,
            "transit-ap" => Kind::TransitPassive,
            "exit-aa" => Kind::ExitActive,
            "exit-ap" => Kind::ExitPassive,
            _ => return None,
        };
        let game: SocketAddr = f.next()?.parse().ok()?;
        let expires: u64 = f.next()?.parse().ok()?;
        let mut policy=None;
        let preferred=if version=="routerx/game/2"{
            let weight=f.next()?.parse::<u32>().ok()?;
            let revision=f.next()?.parse::<i64>().ok()?;
            if kind!=Kind::Adaptive || !(20..=80).contains(&weight) || revision<=0{return None}
            policy=Some((weight,revision));
            // A stable certificate cohort. This ordering is a starting hint only.
            let cohort=u32::from_be_bytes(peer[..4].try_into().ok()?)%100;
            Some(usize::from(cohort>=weight))
        }else{None};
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
            expires: AtomicU64::new(expires),
            preferred,
            policy,
            peer: peer.try_into().ok()?,
        })
    }

    pub fn accepts(&self, kind: Kind, game: SocketAddr, peer: &[u8; 32], now: u64) -> bool {
        self.kind == kind && self.game == game && self.peer == *peer && self.expires_at() > now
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
    fn renewal_preserves_mode_and_exact_adaptive_policy(){
        let key=Ed25519KeyPair::from_seed_unchecked(&[9;32]).unwrap();
        let authority=key.public_key().as_ref().try_into().unwrap();
        let sign=|text:&str|{
            let mut proof=vec![7;32];
            proof.extend_from_slice(text.as_bytes());
            proof.extend_from_slice(key.sign(&proof).as_ref());
            proof
        };
        for mode in ["udp","tcp","tls","adaptive","redundant","dtls","exit-tcp","transit-udp"]{
            let make=|end|sign(&format!("routerx/game/1 {mode} [::1]:99 {end}"));
            let grant=Grant::verify(&make(200),&authority,100).unwrap();
            let eligible=matches!(mode,"udp"|"tcp"|"tls"|"adaptive"|"redundant");
            assert!(!grant.extend_game(&make(300),&authority,200));
            assert_eq!(grant.extend_game(&make(300),&authority,199),eligible);
            assert!(!grant.extend_game(&make(250),&authority,199));
        }
        let adaptive=Grant::verify(&sign("routerx/game/2 adaptive [::1]:99 200 65 9"),&authority,100).unwrap();
        for suffix in ["66 9","65 10","65 8"]{
            assert!(!adaptive.extend_game(&sign(&format!("routerx/game/2 adaptive [::1]:99 300 {suffix}")),&authority,150));
        }
        assert!(adaptive.extend_game(&sign("routerx/game/2 adaptive [::1]:99 300 65 9"),&authority,150));
    }

    #[test]
    fn only_a_live_identical_udp_binding_can_be_extended() {
        let key = Ed25519KeyPair::from_seed_unchecked(&[7; 32]).unwrap();
        let authority = key.public_key().as_ref().try_into().unwrap();
        let sign = |peer: u8, transport: &str, port: u16, end: u64| {
            let mut proof = vec![peer; 32];
            proof.extend_from_slice(format!("routerx/game/1 {transport} [::1]:{port} {end}").as_bytes());
            proof.extend_from_slice(key.sign(&proof).as_ref());
            proof
        };
        let grant = Grant::verify(&sign(1, "udp", 123, 200), &authority, 100).unwrap();
        let native = Grant::verify(&sign(1, "dtls", 123, 200), &authority, 100).unwrap();
        assert!(!native.accepts(Kind::Udp, grant.game, &[1;32], 100));
        assert!(!grant.accepts(Kind::Dtls, native.game, &[1;32], 100));
        assert!(!native.extend_udp(&sign(1,"udp",123,300), &authority,100));
        assert!(!grant.extend_udp(&sign(1,"dtls",123,300), &authority,100));
        let next = sign(1, "udp", 123, 300);
        assert!(!grant.extend_udp(&next, &authority, 200));
        assert!(!grant.extend_udp(&next, &[0;32], 190));
        assert!(!grant.extend_udp(&sign(2, "udp", 123, 300), &authority, 190));
        assert!(!grant.extend_udp(&sign(1, "udp", 124, 300), &authority, 190));
        assert!(!grant.extend_udp(&sign(1, "tcp", 123, 300), &authority, 190));
        assert_eq!(grant.expires_at(), 200);
        assert!(grant.extend_udp(&next, &authority, 190));
        assert!(!grant.extend_udp(&next, &authority, 190));
        assert!(!grant.extend_udp(&sign(1, "udp", 123, 299), &authority, 190));
        assert_eq!(grant.expires_at(), 300);
    }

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

    #[test]
    fn only_signed_bounded_adaptive_policies_can_seed_sessions(){
        let rng=ring::rand::SystemRandom::new();
        let pk=Ed25519KeyPair::generate_pkcs8(&rng).unwrap();
        let k=Ed25519KeyPair::from_pkcs8(pk.as_ref()).unwrap();
        let authority=k.public_key().as_ref().try_into().unwrap();
        let signed=|bucket:u8,kind:&str,policy:&str|{
            let mut raw=vec![0u8;32];
            raw[3]=bucket;
            raw.extend_from_slice(format!("routerx/game/2 {kind} 192.0.2.1:5000 222 {policy}").as_bytes());
            raw.extend_from_slice(k.sign(&raw).as_ref());
            Grant::verify(&raw,&authority,1)
        };
        assert_eq!(signed(64,"adaptive","65 9").unwrap().preference(),Some(0));
        assert_eq!(signed(65,"adaptive","65 9").unwrap().preference(),Some(1));
        for v in ["19 1","81 3","50 0","50 -1","65 9 extra","50"]{
            assert!(signed(1,"adaptive",v).is_none());
        }
        assert!(signed(1,"tcp","60 4").is_none());
    }
}
