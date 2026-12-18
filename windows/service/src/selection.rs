//! A route-scoped QUIC probe budget for signed dual-authorized TCP flows.
//! This never grants a transport or reroutes a stream. Only a QUIC setup
//! timeout can admit TLS. A completed error always fails the current flow.
use std::time::{Duration,Instant};

const FRESH:Duration=Duration::from_secs(30);
const MINIMUM:Duration=Duration::from_millis(250);

#[derive(Default)]
pub(super) struct SetupHistory {
    latest:u64,
    last:Option<(Instant,Duration)>,
    previous:Option<(Instant,Duration)>,
}

impl SetupHistory {
    pub(super) fn budget(&self,now:Instant,limit:Duration,occupied:usize)->Duration{
        let (Some((at,last)),Some((before,prior)))=(self.last,self.previous) else{return limit};
        let worst=last.max(prior);
        if at<before || now<at || now.duration_since(before)>=FRESH
            || worst>=limit/2 {
            return limit;
        }
        // Keep a full probe after slow TLS setup. Otherwise conserve setup
        // slots under pressure, leaving at least 3 observed TLS setup times.
        let share=if occupied>=2 {limit/4} else {limit/2};
        share.max(worst.saturating_mul(3)).max(MINIMUM).min(limit)
    }

    pub(super) fn observe(&mut self,id:u64,now:Instant,successful_fallback:Option<Duration>){
        // A slow, older handshake cannot undo a more recent recovery.
        if id<=self.latest {return}
        self.latest=id;
        self.previous=self.last;
        self.last=successful_fallback.map(|sample|(now,sample));
    }
}

#[cfg(test)]
mod tests{
    use super::*;
    #[test]
    fn bounded_hysteresis_expires_and_newer_recovery_wins(){
        let mut h=SetupHistory::default();
        let now=Instant::now();
        let ms=Duration::from_millis;
        let limit=ms(1200);
        h.observe(1,now,Some(ms(40)));
        assert_eq!(h.budget(now,limit,3),limit);
        h.observe(2,now,Some(ms(60)));
        assert_eq!(h.budget(now,limit,1),ms(600));
        assert_eq!(h.budget(now,limit,2),ms(300));
        assert_eq!(h.budget(now,ms(250),3),ms(250));
        assert_eq!(h.budget(now+FRESH,limit,3),limit);
        h.observe(4,now,None);
        h.observe(3,now,Some(ms(50)));
        assert_eq!(h.budget(now,limit,2),limit);
        h.observe(5,now,Some(ms(450)));
        h.observe(6,now,Some(ms(60)));
        assert_eq!(h.budget(now,limit,2),limit);
        h.observe(7,now,Some(ms(120)));
        assert_eq!(h.budget(now,limit,2),ms(360));
    }
    #[test]
    fn stale_or_nonmonotonic_evidence_does_not_accelerate_fallback(){
        let mut h=SetupHistory::default();
        let now=Instant::now();
        let limit=Duration::from_secs(1);
        h.observe(1,now,Some(Duration::from_millis(40)));
        h.observe(2,now+FRESH,Some(Duration::from_millis(40)));
        assert_eq!(h.budget(now+FRESH,limit,3),limit);
        h.observe(3,now+FRESH,Some(Duration::from_millis(40)));
        assert_eq!(h.budget(now,limit,3),limit);
    }
}
