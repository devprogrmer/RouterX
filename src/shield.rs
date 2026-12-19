//! One approved game session. Admission pins the mapping before either leg
//! can carry gameplay. The first input starts the live route lock.
use crate::{fec::Leg, feedback::Sample, routing::{Path,Selector}};
use std::time::{Duration,Instant};

const DEADLINE:Duration=Duration::from_secs(2);

/// Per-session diagnostics. No addresses, mapping identifiers or payloads.
#[derive(Clone,Copy,Debug,Default)]
pub struct Protection {
    pub active:Option<usize>,
    pub trial:Option<usize>,
    pub sent:[u64;2],
    pub rollbacks:u64,
    pub rejected:u64,
}

struct Trial {
    slot:usize,
    receipt:u64,
    started:Instant,
}

pub(crate) struct Shield {
    start:Instant,
    selector:Selector,
    trial:Option<Trial>,
    pub state:Protection,
}

impl Shield {
    pub fn new()->Self {
        Self {start:Instant::now(),selector:Selector::default(),trial:None,state:Protection::default()}
    }

    fn seconds(&self,at:Instant)->u64 {at.saturating_duration_since(self.start).as_secs()}

    pub fn invalidate(&mut self,slot:usize,now:Instant) {
        self.selector.clear_pending();
        if self.state.trial==Some(slot) {
            self.trial=None;
            self.state.trial=None;
            self.state.rollbacks=self.state.rollbacks.saturating_add(1);
            self.selector.settle(self.seconds(now));
        }
    }

    // The returned flag reserves one original for a trial and keeps subsequent
    // originals on the incumbent until the trial leg reports that sequence.
    pub fn plan(&mut self,now:Instant,legs:[Leg;2],scores:[u64;2],samples:[Sample;2],
                preference:Option<usize>,seq:u64)->(usize,bool) {
        let t=self.seconds(now);
        let Some(old)=self.state.active else {
            let mut first=preference.filter(|&i|i<2).unwrap_or(usize::from(scores[1]<scores[0]));
            if legs[first].down || (legs[first].restricted() && !legs[1-first].down && !legs[1-first].restricted()){
                first=1-first;
            }
            self.state.active=Some(first);
            return (first,true)
        };
        let other=1-old;
        if legs[old].down || (legs[old].restricted() && !legs[other].down && !legs[other].restricted()) {
            self.state.active=Some(other);
            self.state.trial=None;
            self.trial=None;
            self.selector.settle(t);
            return (other,true)
        }
        let fresh=samples.map(|s|s.filter(|(at,..)|now.checked_duration_since(*at).is_some_and(|age|age<DEADLINE)));
        if let Some(trial)=&self.trial {
            if legs[other].down || legs[other].restricted() || now.duration_since(trial.started)>=DEADLINE
                || scores[other]>=scores[old] {
                self.invalidate(other,now);
            } else if fresh[trial.slot].is_some_and(|(at,_,ack)| at>=trial.started && ack>=trial.receipt) {
                self.trial=None;
                self.state.trial=None;
                self.state.active=Some(other);
                self.selector.settle(t);
                return (other,true)
            }
            return (old,true)
        }
        // Paths here are local slots inside one authenticated mapping. Never
        // interpret a remote identifier or an RTT sample as egress authority.
        let path=|i:usize| Path::Relay{route:i as u32,egress:0};
        if let [Some((a,..)),Some((b,..))]=fresh && !legs[other].down && !legs[other].restricted() {
            if self.selector.challenge(t,path(old),path(other),self.seconds(a.min(b)),scores[old],scores[other]) {
                self.trial=Some(Trial{slot:other,started:now,receipt:seq+1});
                self.state.trial=Some(other);
                return (other,true)
            }
        } else {self.selector.clear_pending();}
        (old,false)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn fresh_wins_receipt_deadline_and_cooldown() {
        for confirm in [false,true] {
            let mut s=Shield::new();
            let start=s.start;
            let mut step=|t:u64,at:u64,ack:u64,scores:[u64;2]| {
                let stamp=start+Duration::from_secs(at);
                s.plan(start+Duration::from_secs(t),[Leg::default();2],scores,
                    [Some((stamp,0,ack));2],Some(0),100+t)
            };
            let win=[60_000,20_000];
            assert_eq!(step(0,0,0,win),(0,true));
            for t in 1..=4 {assert_eq!(step(t,t,0,[60_000,54_000]),(0,false));}
            for _ in 0..50 {assert_eq!(step(5,5,0,win),(0,false));}
            assert_eq!(step(7,5,0,win),(0,false));
            for t in 8..10 {assert_eq!(step(t,t,0,win),(0,false));}
            assert_eq!(step(10,10,0,win),(1,true));
            assert_eq!(step(11,11,110,win),(0,true));
            let decision=if confirm {11}else{12};
            let expected=usize::from(confirm);
            assert_eq!(step(decision,decision,111,win),(expected,true));
            let reverse=if confirm {[20_000,60_000]}else{win};
            for t in 13..26 {assert_eq!(step(t,t,111,reverse),(expected,false));}
            assert_eq!(s.state.rollbacks,u64::from(!confirm));
            assert_eq!(s.state.trial,None);
        }
    }

    #[test]
    fn active_match_cannot_trade_exit_for_a_marginal_gain() {
        use crate::routing::{Candidate,Decision};
        let old=Path::Relay{route:0,egress:7};
        let other=Path::Relay{route:1,egress:8};
        let mut selector=Selector::default();
        for now in 0..30 {
            let route=|path,rtt| Candidate{path,measured_at:now,rtt_us:[Some(rtt);100],
                load_percent:0,extra_bytes_percent:0,compatible:true,warm:true};
            let alternate=route(other,49_000);
            assert_eq!(selector.choose(now,&[route(old,50_000),alternate],Some(old),true,false),Decision::Hold(old));
            assert_eq!(selector.choose(now,&[alternate],Some(old),true,false),Decision::Interrupted);
        }
    }
}
