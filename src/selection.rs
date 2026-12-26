//! A route-scoped QUIC probe budget for signed dual-authorized TCP flows.
//! This never grants a transport or reroutes a stream. Only a QUIC setup
//! timeout can admit TLS. A completed error always fails the current flow.
use std::time::{Duration,Instant};

const FRESH:Duration=Duration::from_secs(30);
const MINIMUM:Duration=Duration::from_millis(250);

#[derive(Default)]
pub struct SetupHistory {
    latest:u64,
    last:Option<(Instant,Duration)>,
    previous:Option<(Instant,Duration)>,
}

impl SetupHistory {
    pub fn budget(&self,now:Instant,limit:Duration,occupied:usize)->Duration{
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

    fn observe(&mut self,id:u64,now:Instant,successful_fallback:Option<Duration>){
        // A slow, older handshake cannot undo a more recent recovery.
        if id<=self.latest {return}
        self.latest=id;
        self.previous=self.last;
        self.last=successful_fallback.map(|sample|(now,sample));
    }
}

use crate::tunnel::Result;
pub type History = std::sync::Arc<std::sync::Mutex<SetupHistory>>;

#[derive(Debug)]
pub enum Selected<Q,T> {
    Quic(Q),
    Tls(T),
}

/// Both grants and game scope must already be checked by the native loader.
/// The first future performs authentication only. Opening a game stream
/// belongs after this decision, outside the retry boundary.
pub async fn select<Q,T>(
    history:&History, id:u64, budget:Duration,
    quic:impl Future<Output=Result<Q>>, tls:impl Future<Output=Result<T>>,
) -> Result<Selected<Q,T>> {
    if !(MINIMUM..=Duration::from_secs(3)).contains(&budget) {
        return Err("invalid signed setup budget".into());
    }
    let (result,sample)=match tokio::time::timeout(budget,quic).await {
        Ok(done)=>(done.map(Selected::Quic),None),
        Err(_)=>{
            let start=Instant::now();
            let alternate=tls.await;
            let sample=alternate.as_ref().ok().map(|_|start.elapsed());
            (alternate.map(Selected::Tls).map_err(|e| -> Box<dyn std::error::Error+Send+Sync> {
                format!("QUIC setup timed out, TLS setup failed: {e}").into()
            }),sample)
        }
    };
    history.lock().map_err(|_|"setup history unavailable")?.observe(id,Instant::now(),sample);
    result
}

#[cfg(test)]
mod tests{
    use super::*;
    #[tokio::test]
    async fn only_elapsed_pre_open_budget_can_start_alternate(){
        let history=History::default();
        let limit=Duration::from_millis(250);
        let error=select::<(),()>(&history,1,limit,async {Err("refused".into())},
            async {panic!("downgrade")}).await;
        assert_eq!(error.err().unwrap().to_string(),"refused");
        let result=select(&history,2,limit,std::future::pending::<Result<()>>(),
            async {Ok(42)}).await.unwrap();
        assert!(matches!(result,Selected::Tls(42)));
        let result=select(&history,3,limit,async {Ok(7)},async {Ok(42)}).await.unwrap();
        assert!(matches!(result,Selected::Quic(7)));
        assert!(history.lock().unwrap().last.is_none());
        let failed=select::<(),()>(&history,4,limit,std::future::pending(),
            async {Err("refused".into())}).await.unwrap_err();
        assert_eq!(failed.to_string(),"QUIC setup timed out, TLS setup failed: refused");
        assert!(select::<(),()>(&history,5,Duration::ZERO,async {panic!()},async {panic!()}).await.is_err());
    }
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
