//! One authenticated game flow through two access networks to a single relay.
//! The caller supplies approved, already bound and OS-protected UDP sockets.
//! Changing access never redials the game or changes the relay destination.
use crate::tunnel::{self,Result};
use quinn::{Connection,Endpoint};
use std::{net::{SocketAddr,UdpSocket},path::Path,sync::{Arc,Mutex},time::{Duration,Instant}};
use tokio::task::JoinHandle;

pub enum Transport { Tcp, Udp }

const SAMPLE:Duration=Duration::from_millis(50);
const MIN_SILENCE:Duration=Duration::from_millis(200);
const RETRY:Duration=Duration::from_secs(3);

#[derive(Default)]
struct Detector {
    previous:Option<(u64,u64)>,
    pending:Option<(Instant,Instant)>,
    switched:Option<Instant>,
}

impl Detector {
    fn stalled(&mut self,now:Instant,tx:u64,rx:u64,rtt:Duration)->bool {
        let Some((sent,received))=self.previous.replace((tx,rx)) else {return false};
        if rx!=received || tx<sent {
            self.pending=None;
            return false;
        }
        // A trailing ACK or isolated keepalive needs no response. Only
        // continuing traffic in distinct intervals can signal failure.
        if tx==sent {return false}
        let limit=rtt.saturating_mul(4).clamp(MIN_SILENCE,RETRY);
        let (start,last)=self.pending.get_or_insert((now,now));
        if now.duration_since(*last)>limit*2 {*start=now;}
        *last=now;
        now.duration_since(*start)>=limit
            && self.switched.is_none_or(|at|now.duration_since(at)>=RETRY)
    }

    fn reset(&mut self,now:Instant) {
        *self=Self{switched:Some(now),..Self::default()};
    }
}

struct Paths {
    endpoint:Endpoint,
    sockets:[UdpSocket;2],
    current:usize,
    switches:u64,
    detector:Detector,
}

impl Paths {
    fn select(&mut self,slot:usize)->Result<()> {
        if slot==self.current {return Ok(())}
        let socket=self.sockets.get(slot).ok_or("invalid access slot")?.try_clone()?;
        self.endpoint.rebind(socket)?;
        self.current=slot;
        self.switches=self.switches.saturating_add(1);
        self.detector.reset(Instant::now());
        Ok(())
    }
}

pub struct Session {
    connection:Connection,
    paths:Arc<Mutex<Paths>>,
    monitor:JoinHandle<()>,
}

impl Session {
    /// Use one session per signed game flow. TCP requires explicit stream
    /// opening support so no data or origin connection is created by a probe.
    pub async fn connect(relay:SocketAddr,name:&str,dir:&Path,sockets:[UdpSocket;2],transport:Transport)->Result<Self>{
        let first=sockets[0].local_addr()?.ip();
        if first==sockets[1].local_addr()?.ip(){return Err("duplicate access network".into())}
        for socket in &sockets {
            let ip=socket.local_addr()?.ip();
            if ip.is_unspecified() || ip.is_ipv4()!=relay.is_ipv4() || socket.peer_addr().is_ok() {
                return Err("invalid access socket".into())
            }
            socket.set_nonblocking(true)?;
        }
        let socket=sockets[0].try_clone()?;
        let (endpoint,connection)=match transport {
            Transport::Tcp=>tunnel::connect_open_on(relay,name,dir,socket).await?,
            Transport::Udp=>tunnel::connect_protected(relay,name,dir,socket).await?,
        };
        let paths=Arc::new(Mutex::new(Paths{endpoint,sockets,current:0,switches:0,detector:Detector::default()}));
        let state=paths.clone();
        let live=connection.clone();
        let monitor=tokio::spawn(async move {
            let mut clock=tokio::time::interval(SAMPLE);
            clock.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
            loop {
                tokio::select! {
                    _=live.closed()=>break,
                    _=clock.tick()=>{}
                }
                let Ok(mut p)=state.lock() else {break};
                let stats=live.stats();
                let now=Instant::now();
                if p.detector.stalled(now,stats.udp_tx.bytes,stats.udp_rx.bytes,stats.path.rtt) {
                    let other=1-p.current;
                    if p.select(other).is_err(){
                        // Retain the incumbent and bound retries on OS errors.
                        p.detector.reset(now);
                    }
                }
            }
        });
        Ok(Self{connection,paths,monitor})
    }

    pub fn connection(&self)->&Connection {&self.connection}

    /// An explicit OS change bypasses the passive silence timer.
    pub fn network_changed(&self,slot:usize)->Result<()> {
        if self.connection.close_reason().is_some(){return Err(crate::continuity::SessionLost.into())}
        self.paths.lock().map_err(|_|"path state unavailable")?.select(slot)
    }

    pub fn active(&self)->usize {self.paths.lock().unwrap_or_else(|e|e.into_inner()).current}
    pub fn switches(&self)->u64 {self.paths.lock().unwrap_or_else(|e|e.into_inner()).switches}
}

impl Drop for Session {
    fn drop(&mut self){
        self.monitor.abort();
        self.connection.close(0u8.into(),b"routerx/disconnect");
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn trailing_ack_and_idle_time_are_not_outages() {
        let mut d=Detector::default();
        let start=Instant::now();
        let mut sample=|ms,tx,rx|d.stalled(start+Duration::from_millis(ms),tx,rx,Duration::from_millis(10));
        assert!(!sample(0,0,0));
        assert!(!sample(50,1,0));
        assert!(!sample(5000,1,0));
        assert!(!sample(12000,2,0));
        assert!(!sample(12050,2,1));
        assert!(!sample(12100,3,1));
        assert!(!sample(12299,4,1));
        assert!(sample(12300,5,1));
    }

    #[test]
    fn silence_requires_a_send_and_obeys_rtt_and_retry() {
        let mut d=Detector::default();
        let start=Instant::now();
        let at=|ms|start+Duration::from_millis(ms);
        let rtt=Duration::from_millis(250);
        assert!(!d.stalled(start,0,0,rtt));
        assert!(!d.stalled(at(60000),0,0,rtt));
        assert!(!d.stalled(at(60001),1,0,rtt));
        assert!(!d.stalled(at(61000),2,0,rtt));
        assert!(d.stalled(at(61001),3,0,rtt));
        d.reset(at(61001));
        assert!(!d.stalled(at(61100),4,0,rtt));
        assert!(!d.stalled(at(61200),5,0,rtt));
        assert!(!d.stalled(at(63000),6,0,rtt));
        assert!(!d.stalled(at(64000),7,0,rtt));
        assert!(d.stalled(at(64001),8,0,rtt));
        assert!(!d.stalled(at(64100),9,1,rtt));
        assert!(!d.stalled(at(70000),9,1,rtt));
    }
}
