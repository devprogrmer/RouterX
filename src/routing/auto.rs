//! AUTO3 pre-play advice only. No assignment, booking, or traffic authority.
use super::probe::{Round, evaluate};
use std::{net::SocketAddr, time::{Duration, Instant}};

/// Trusted snapshot of one complete route in the enclosing policy revision.
/// Ceiling and spare capacity must cover both legs. Bytes include all overhead
/// for the same play interval. Domain identifies correlated ingress paths.
#[derive(Clone, Copy)]
pub struct Qualified {
    pub scope: [u8;32],
    pub ingress: SocketAddr,
    pub route: u32,
    pub egress: u32,
    pub domain: u32,
    pub allowed: bool,
    pub client: bool,
    pub pair: bool,
    pub since: Instant,
    pub until: Instant,
    pub ceiling: u16,
    pub load_percent: u8,
    pub confidence: u8,
    pub bytes: u64,
    pub overhead_percent: u16,
}

/// Supplied by trusted policy after consent and qualification. Replace on
/// network, game, workload, entitlement, build or assignment change.
#[derive(Clone, Copy)]
pub struct Policy {
    pub scope: [u8;32],
    pub game: SocketAddr,
    pub payload: u16,
    pub max_us: u32,
    pub min_confidence: u8,
    pub remaining_bytes: u64,
    pub low_data: bool,
    pub paths: [Option<Qualified>;2],
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Reason {
    MeasuredGain, NoGain, InsufficientEvidence, Stale, Mismatch, NoEligiblePath,
    Denied, Unqualified, Payload, Capacity, Confidence, Budget, Latency, Correlated,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Score {
    pub worst_direct_us: u32,
    pub worst_route_us: u32,
    pub minimum_gain_us: u32,
    pub confidence: u8,
}

/// None offers direct play to the user. It never switches a live session.
/// Scores include jitter and tail penalties and are not game ping.
#[derive(Debug)]
#[must_use]
pub struct Advice {
    pub primary: Option<u32>,
    pub standby: Option<u32>,
    pub reason: Reason,
    pub paths: [Result<Score,Reason>;2],
}

impl Policy {
    fn assess(&self, now: Instant, rounds: &[Round;3], a: Qualified) -> Result<Score,Reason> {
        use Reason::*;
        if a.scope!=self.scope { return Err(Mismatch) }
        if !a.allowed { return Err(Denied) }
        if !a.client || !a.pair || a.route==0 || a.egress==0 || a.domain==0 { return Err(Unqualified) }
        if a.until<=now || a.since>rounds[0].started { return Err(Stale) }
        if self.payload==0 || a.ceiling<self.payload { return Err(Payload) }
        if a.load_percent>=95 { return Err(Capacity) }
        if self.min_confidence==0 || a.confidence>100 || a.confidence<self.min_confidence { return Err(Confidence) }
        if a.bytes==0 || a.bytes>self.remaining_bytes || (self.low_data && a.overhead_percent>25) {
            return Err(Budget)
        }
        let mut score=Score{worst_direct_us:0,worst_route_us:0,minimum_gain_us:u32::MAX,confidence:a.confidence};
        let slot=rounds[0].ingress.iter().position(|v|*v==Some(a.ingress)).ok_or(Mismatch)?;
        for r in rounds {
            if r.ingress[slot]!=Some(a.ingress) { return Err(Mismatch) }
            let samples=r.samples[slot+1];
            if samples.iter().any(|v|v.is_none_or(|us|us==0)) { return Err(InsufficientEvidence) }
            if samples.iter().flatten().any(|&us|us>self.max_us) || (slot==0 && r.passive>self.max_us) {
                return Err(Latency)
            }
        }
        for r in rounds {
            let (report,costs)=evaluate(r.samples,r.passive);
            if report[slot+2]<0 { return Err(InsufficientEvidence) }
            let cost=costs[slot+1];
            if cost==u32::MAX { return Err(NoGain) }
            score.worst_direct_us=score.worst_direct_us.max(costs[0]);
            score.worst_route_us=score.worst_route_us.max(cost);
            score.minimum_gain_us=score.minimum_gain_us.min(costs[0]-cost);
        }
        Ok(score)
    }

    /// Three consecutive, independently collected R01 windows. A standby is
    /// an alternative, never simultaneous traffic or an automatic failover.
    pub fn choose(&self, now:Instant, rounds:&[Round]) -> Advice {
        use Reason::*;
        let direct=|reason|Advice{primary:None,standby:None,reason,paths:[Err(reason);2]};
        let Ok(rounds):Result<&[Round;3],_> = rounds.try_into() else { return direct(InsufficientEvidence) };
        for (i,r) in rounds.iter().enumerate() {
            if r.scope!=self.scope || r.game!=self.game { return direct(Mismatch) }
            if r.ended>now || r.started>=r.ended || now.duration_since(r.started)>Duration::from_secs(10)
                || (i>0 && r.started<rounds[i-1].ended) { return direct(Stale) }
            if !(1..=250_000).contains(&r.passive) ||
                r.samples[0].iter().any(|us|us.is_none_or(|v|!(1..=250_000).contains(&v))) {
                return direct(InsufficientEvidence)
            }
        }
        if let [Some(a),Some(b)]=self.paths && (a.route==b.route || a.ingress==b.ingress) {
            return direct(Mismatch)
        }
        let mut paths=self.paths.map(|a|a.ok_or(NoEligiblePath).and_then(|v|self.assess(now,rounds,v)));
        let rank=|i:usize| {
            let a=self.paths[i]?;
            let score=paths[i].ok()?;
            Some((score.worst_route_us, std::cmp::Reverse(score.minimum_gain_us),
                a.load_percent, a.overhead_percent, std::cmp::Reverse(a.confidence), a.bytes, a.route))
        };
        let (first,second)=match (rank(0),rank(1)) {
            (None,None)=>{
                let reason=if paths.contains(&Err(NoGain)){NoGain}
                    else if paths.contains(&Err(InsufficientEvidence)){InsufficientEvidence}
                    else {NoEligiblePath};
                return Advice{primary:None,standby:None,reason,paths}
            }
            (None,Some(_))=>(1,0),
            (Some(a),Some(b)) if b<a=>(1,0),
            _=>(0,1),
        };
        let primary=self.paths[first].expect("ranked path");
        let standby=self.paths[second].filter(|_|paths[second].is_ok()).and_then(|other|{
            if other.domain==primary.domain {
                paths[second]=Err(Correlated);
                None
            } else {Some(other.route)}
        });
        Advice{primary:Some(primary.route),standby,reason:MeasuredGain,paths}
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::time::Duration;

    fn fixture() -> (Policy, [Round; 3], Instant) {
        let start = Instant::now();
        let now = start + Duration::from_secs(6);
        let game = "127.0.0.1:99".parse().unwrap();
        let endpoints = [90, 91].map(|port| SocketAddr::from(([127,0,0,1],port)));
        let policy = Policy {
            scope: [1;32], game, payload: 1200, max_us: 90_000, min_confidence: 90,
            remaining_bytes: 500, low_data: true,
            paths: endpoints.map(|ingress| Some(Qualified {
                scope:[1;32], ingress, route: u32::from(ingress.port()), egress: 1,
                domain: u32::from(ingress.port()), allowed: true, client: true, pair: true,
                since: start, until: now + Duration::from_secs(1), ceiling: 1200,
                load_percent: 70, confidence: 90, bytes: 500, overhead_percent: 25,
            })),
        };
        let rounds = [0,2,4].map(|offset| Round {
            attempted:[true;3],
            scope: policy.scope, game, ingress: endpoints.map(Some),
            started: start + Duration::from_secs(offset),
            ended: start + Duration::from_secs(offset+1),
            samples: [50_000,25_000,30_000].map(|us| [Some(us);8]), passive: 25_000,
        });
        (policy, rounds, now)
    }

    #[test]
    fn matched_choices() {
        let (mut p,mut rounds,now)=fixture();
        let check=|p:&Policy,r:&[Round;3],expected,backup,reason|{
            let advice=p.choose(now,r);
            println!("AUTO3 {advice:?}");
            assert_eq!((advice.primary,advice.standby,advice.reason),(expected,backup,reason));
        };
        use Reason::*;
        check(&p,&rounds,Some(90),Some(91),MeasuredGain);
        p.paths.swap(0,1);
        for r in &mut rounds { r.samples[2]=r.samples[1]; }
        check(&p,&rounds,Some(90),Some(91),MeasuredGain);
        for r in &mut rounds {
            r.samples.swap(1,2);
            r.ingress.swap(0,1);
        }
        check(&p,&rounds,Some(90),Some(91),MeasuredGain);
        for r in &mut rounds { r.samples[1]=[10_000,80_000,10_000,80_000,10_000,80_000,10_000,10_000].map(Some); }
        check(&p,&rounds,Some(90),None,MeasuredGain);
        for r in &mut rounds { r.samples[0]=[Some(15_000);8]; }
        check(&p,&rounds,None,None,NoGain);
        rounds[1].samples[0][0]=None;
        check(&p,&rounds,None,None,InsufficientEvidence);
        p.paths=[None,None];
        rounds[1].samples[0][0]=Some(15_000);
        check(&p,&rounds,None,None,NoEligiblePath);
    }

    #[test]
    fn independent_gates() {
        let (p, rounds, now)=fixture();
        use Reason::*;
        assert_eq!(p.choose(now,&rounds[..2]).reason,InsufficientEvidence);
        let expired=p.choose(now+Duration::from_secs(5),&rounds);
        println!("AUTO3 expired {expired:?}");
        assert_eq!(expired.reason,Stale);
        let mut full=p;
        for a in full.paths.iter_mut().flatten(){a.load_percent=100}
        let exhausted=full.choose(now,&rounds);
        println!("AUTO3 full {exhausted:?}");
        assert_eq!(exhausted.paths,[Err(Capacity);2]);
        assert_eq!(exhausted.primary,None);
        let mut single=p;
        single.paths[1]=None;
        let gate=|change:fn(&mut Qualified),reason|{
            let mut candidate=single;
            change(candidate.paths[0].as_mut().unwrap());
            let decision=candidate.choose(now,&rounds);
            println!("AUTO3 {decision:?}");
            assert_eq!(decision.paths[0],Err(reason));
            assert_eq!((decision.primary,decision.standby),(None,None));
        };
        gate(|a|a.scope=[3;32],Mismatch);
        gate(|a|a.allowed=false,Denied);
        gate(|a|a.client=false,Unqualified);
        gate(|a|a.pair=false,Unqualified);
        gate(|a|a.ceiling-=1,Payload);
        gate(|a|a.load_percent=95,Capacity);
        gate(|a|a.confidence-=1,Confidence);
        gate(|a|a.bytes+=1,Budget);
        gate(|a|a.overhead_percent+=1,Budget);
        gate(|a|a.until=a.since,Stale);
        gate(|a|a.ingress.set_port(88),Mismatch);
        let mut shared=p;
        shared.paths[1].as_mut().unwrap().domain=90;
        assert_eq!(shared.choose(now,&rounds).standby,None);
        shared.paths[1]=shared.paths[0];
        assert_eq!(shared.choose(now,&rounds).primary,None);
        for (index,round) in rounds.iter().enumerate() {
            for (i,_) in round.samples[1].iter().enumerate() {
                let mut r=rounds;
                r[index].samples[1][i]=None;
                let result=p.choose(now,&r);
                assert_eq!((result.primary,result.standby),(Some(91),None));
                r[index].samples[1][i]=Some(90_001);
                assert_eq!(p.choose(now,&r).paths[0],Err(Latency));
            }
        }
        for (change,reason) in [
            ( (|r:&mut Round|r.scope=[2;32]) as fn(&mut Round), Mismatch),
            (|r|r.game.set_port(98),Mismatch),
            (|r|r.passive=0,InsufficientEvidence),
            (|r|r.ended+=Duration::from_secs(12),Stale),
        ] {
            let mut r=rounds;
            change(&mut r[0]);
            let decision=p.choose(now,&r);
            println!("AUTO3 {decision:?}");
            assert_eq!(decision.reason,reason);
            assert_eq!(decision.primary,None);
        }
        let mut noisy=rounds;
        noisy[2].samples[1]=[Some(45_000);8];
        assert_eq!(p.choose(now,&noisy).primary,Some(91));
        assert_eq!(p.choose(now,&noisy).standby,None);
        let mut replay=rounds;
        replay[1]=replay[0];
        assert_eq!(p.choose(now,&replay).reason,Stale);
    }
}
