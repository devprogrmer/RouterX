//! A route-scoped QUIC probe budget for signed dual-authorized TCP flows.
//! This never grants a transport or reroutes a stream. Only a QUIC setup
//! timeout can admit TLS. A completed error always fails the current flow.
use crate::tunnel::Result;
use std::io::Write;
use std::time::{Duration,Instant};

const FRESH:Duration=Duration::from_secs(30);
const MINIMUM:Duration=Duration::from_millis(250);

#[derive(Default)]
pub struct SetupHistory {
    latest:u64,
    last:Option<(Instant,Duration)>,
    previous:Option<(Instant,Duration)>,
    outcome:Option<&'static str>,
    reports:u8,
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

    // Keep diagnostics independent of traffic volume. No peer, game, OS
    // error text or certificate material goes to the local diagnostic sink.
    fn record(&mut self,id:u64,sample:Option<Duration>,code:&'static str)->bool {
        if id<=self.latest {return false}
        self.observe(id,Instant::now(),sample);
        let changed=self.outcome.replace(code)!=Some(code);
        if !changed || self.reports>=8 {return false}
        self.reports+=1;
        true
    }
}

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
    let (result,sample,code)=match tokio::time::timeout(budget,quic).await {
        Ok(Ok(stream))=>(Ok(Selected::Quic(stream)),None,"quic_ready"),
        Ok(Err(_))=>(Err("QUIC setup failed"),None,"quic_failed"),
        Err(_)=>{
            let start=Instant::now();
            match tls.await {
                Ok(stream)=>(Ok(Selected::Tls(stream)),Some(start.elapsed()),"quic_timeout_tls_ready"),
                Err(_)=>(Err("QUIC setup timed out, TLS setup failed"),None,"quic_timeout_tls_failed"),
            }
        }
    };
    let report=history.lock().map_err(|_|"setup history unavailable")?.record(id,sample,code);
    if report {
        let _=writeln!(std::io::stderr(),"routerx stream setup {code}");
    }
    result.map_err(Into::into)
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
        assert_eq!(error.unwrap_err().to_string(),"QUIC setup failed");
        assert_eq!(history.lock().unwrap().outcome,Some("quic_failed"));
        let result=select(&history,2,limit,std::future::pending::<Result<()>>(),
            async {Ok(42)}).await.unwrap();
        assert!(matches!(result,Selected::Tls(42)));
        let result=select(&history,3,limit,async {Ok(7)},async {Ok(42)}).await.unwrap();
        assert!(matches!(result,Selected::Quic(7)));
        assert!(history.lock().unwrap().last.is_none());
        let failed=select::<(),()>(&history,4,limit,std::future::pending(),
            async {Err("private fixture detail".into())}).await.unwrap_err();
        assert_eq!(failed.to_string(),"QUIC setup timed out, TLS setup failed");
        assert_eq!(history.lock().unwrap().outcome,Some("quic_timeout_tls_failed"));
        assert!(select::<(),()>(&history,5,Duration::ZERO,async {panic!()},async {panic!()}).await.is_err());
    }
    #[test]
    fn reports_are_bounded_and_do_not_override_newer_recovery(){
        let mut h=SetupHistory::default();
        assert!(h.record(2,None,"quic_ready"));
        assert!(!h.record(1,None,"quic_failed"));
        assert!(!h.record(3,None,"quic_ready"));
        for id in 4..100 {
            let code=if id%2==0 {"quic_failed"}else{"quic_ready"};
            assert_eq!(h.record(id,None,code),id<11);
        }
        assert_eq!(h.outcome,Some("quic_ready"));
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
