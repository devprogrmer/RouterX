//! The scheduler, replay state and egress grant outlive either transport.
//! Only callers holding a verified game profile may supply these relay legs.
use crate::{fec::{Decoder,Leg,Scheduler},tunnel::{self,Result}};
use bytes::Bytes;
use std::sync::{Arc, atomic::{AtomicU64, Ordering}};
use crate::ingress::{Budget, DATA_SLOTS, Queued};
use crate::order::{self,Playout};
use crate::{feedback::{self, Load, Policy}, fec::{Optimization,Traffic}, health::History};
use quinn::{Connection,Endpoint};
use std::{net::SocketAddr,path::Path,time::{Duration,Instant}};
use tokio::{sync::mpsc,task::JoinSet};

type Link=(Endpoint,Connection);
pub use crate::shield::Protection;
use crate::shield::Shield;
use crate::feedback::Binding;

/// The original game flow cannot be resumed. Discard its pending inputs.
/// This says nothing about whether the relay or the access network failed.
#[derive(Debug)]
pub struct SessionLost;

impl std::fmt::Display for SessionLost {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str("game session lost")
    }
}

impl std::error::Error for SessionLost {}

// Give the existing workers time for a cold dial and a feedback exchange.
// Only an admitted leg with the original mapping can end the outage.
const REJOIN: Duration = Duration::from_secs(12);

#[derive(Default)]
enum Recovery {
    #[default]
    Starting,
    Live,
    Waiting(Instant),
    Lost,
}

impl Recovery {
    fn observe(&mut self, now: Instant, online: bool) -> std::result::Result<Option<Instant>, SessionLost> {
        match *self {
            Self::Lost => return Err(SessionLost),
            Self::Waiting(due) if now >= due => {
                *self = Self::Lost;
                return Err(SessionLost);
            }
            _ if online => *self = Self::Live,
            Self::Live => *self = Self::Waiting(now + REJOIN),
            _ => {}
        }
        Ok(match *self {
            Self::Waiting(due) => Some(due),
            _ => None,
        })
    }
}

#[test]
fn only_timely_readmission_resets_the_outage() {
    let mut state = Recovery::default();
    let now = Instant::now();
    assert_eq!(state.observe(now, false).unwrap(), None);
    state.observe(now, true).unwrap();
    let due = now + REJOIN;
    assert_eq!(state.observe(now, false).unwrap(), Some(due));
    let before = due - Duration::from_millis(1);
    assert_eq!(state.observe(before, false).unwrap(), Some(due));
    assert_eq!(state.observe(before, true).unwrap(), None);
    assert_eq!(state.observe(due, false).unwrap(), Some(due + REJOIN));
    assert!(state.observe(due + REJOIN, true).is_err());
    assert!(state.observe(due + REJOIN, false).is_err());
}

#[tokio::test]
async fn retirement_filters_queued_data_before_replay_admission() -> Result<()> {
    let (tx, rx) = mpsc::channel(DATA_SLOTS + 4);
    let mut client = Adaptive::empty(rx, false);
    let mut budget = Budget::new();
    for (slot, epoch, payload) in [(0, 0, "old"), (1, 0, "peer"), (0, 1, "new")] {
        let packet = crate::multipath::frame(epoch, payload.as_bytes())?;
        budget.offer(&tx, packet, |frame| Event::Data(slot, epoch, frame)).await?;
    }
    client.retire(0);
    assert!(client.next_event().await?.is_empty());
    assert_eq!(client.next_event().await?, [Bytes::from_static(b"peer")]);
    assert_eq!(client.next_event().await?, [Bytes::from_static(b"new")]);
    Ok(())
}

#[tokio::test]
async fn client_releases_silent_gaps_and_rejects_late_replies() -> Result<()> {
    for paired in [false,true] {
        let (tx,rx)=mpsc::channel(DATA_SLOTS+4);
        let mut client=Adaptive::empty(rx,false);
        if paired {
            client.pair=Some(Pair{mode:Delivery::ActivePassive,sequence:0,
                replies:Default::default(),traffic:[[0;2];2]});
        }
        let mut budget=Budget::new();
        let offer=|seq:u8|crate::multipath::frame(u64::from(seq),&[seq]);
        budget.offer(&tx,offer(1)?,|f|Event::Data(1,0,f)).await?;
        assert!(client.next_event().await?.is_empty());
        let ready=tokio::time::timeout(Duration::from_secs(1),client.next_event()).await??;
        assert_eq!(ready,[Bytes::from_static(&[1])]);
        for id in [0,1,3,2] {
            budget.offer(&tx,offer(id)?,|f|Event::Data(0,0,f)).await?;
            let batch=client.next_event().await?;
            if id==2 {assert_eq!(batch,[Bytes::from_static(&[2]),Bytes::from_static(&[3])]);}
            else {assert!(batch.is_empty());}
        }
    }
    Ok(())
}

enum Event { Up(usize,u64,SocketAddr,Connection,Load), Data(usize,u64,Queued),Lost }

/// Signed two-hop profiles. Neither mode falls back to a direct game route.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum Delivery {
    ActiveActive,
    ActivePassive,
}

struct Pair {
    mode: Delivery,
    sequence: u64,
    replies: crate::multipath::Window,
    traffic: [[u64;2];2],
}

// Per-leg only. A timeout is a hint, not proof of NAT expiry. Adjust the
// next dial without interrupting an active session or sending game probes.
struct Cadence { low_data:bool, pressure:u8 }
impl Cadence {
 fn interval(&self)->Duration{
    let seconds=match (self.low_data,self.pressure){
       (true,0)=>18,(true,1)|(false,0)=>12,(true,_)|(false,1)=>9,(false,_)=>6
    };
    Duration::from_secs(seconds)
 }
 fn observed(&mut self,timeout:bool,uptime:Duration){
    if timeout && uptime<Duration::from_secs(120){
       self.pressure=(self.pressure+1).min(2);
    }else if uptime>=Duration::from_secs(120){
       self.pressure=self.pressure.saturating_sub(1);
    }
 }
}

#[test]
fn keepalive_adapts_per_leg_with_a_low_data_floor(){
 for (low_data,expected) in [(true,[18,12,9]),(false,[12,9,6])]{
    let mut policy=Cadence{low_data,pressure:0};
    for delay in expected {
        assert_eq!(policy.interval(),Duration::from_secs(delay));
        policy.observed(false,Duration::from_secs(1));
        assert_eq!(policy.interval(),Duration::from_secs(delay));
        policy.observed(true,Duration::from_secs(30));
    }
    assert_eq!(policy.interval().as_secs(),expected[2]);
    for _ in 0..3{policy.observed(false,Duration::from_secs(120));}
    assert_eq!(policy.interval().as_secs(),expected[0]);
 }
}

/// Restrict the original signed slot order before dialing. Region labels are
/// supplied by the approved game profile and never inferred from an address.
#[derive(Clone,Copy,Debug,PartialEq,Eq)]
pub struct Regions([bool;2]);

impl Regions {
    pub const BOTH: Self=Self([true,true]);
    pub fn matching(game:&str,served:[&str;2])->Option<Self>{
        for token in [game,served[0],served[1]] {
            if token.is_empty() || token.len()>63 || !token.as_bytes()[0].is_ascii_alphanumeric()
                || !token.bytes().all(|b|b.is_ascii_lowercase() || b.is_ascii_digit() || b"._-".contains(&b)) {
                return None;
            }
        }
        let allowed=served.map(|region|region==game);
        allowed.contains(&true).then_some(Self(allowed))
    }
}

#[test]
fn region_scope_is_exact_and_preserves_signed_slots(){
    assert_eq!(Regions::matching("eu-1",["eu-10","eu-1"]),Some(Regions([false,true])));
    assert_eq!(Regions::matching("eu-1",["eu-1","eu-1"]),Some(Regions([true,true])));
    assert_eq!(Regions::matching("eu-1",["eu-10","eu"]),None);
    for bad in ["","EU","-eu","eu/1","eu 1",&"a".repeat(64)]{
        assert_eq!(Regions::matching("eu",["eu",bad]),None);
    }
}

pub struct Adaptive {
 recovery:Recovery,
 shield:Option<Shield>,
 binding:Option<Arc<Binding>>,
 playout:Playout,
 history:[History;2],
 loads:[Option<Load>;2],
 pair: Option<Pair>,
 local: [Option<SocketAddr>;2],
 epochs:[Arc<AtomicU64>;2],
 paths:[Option<Connection>;2],
 diversity:crate::diversity::Diversity,
 initial:Option<(usize,Instant)>,
 schedule:Scheduler,
 decoder:Decoder,
 rx:mpsc::Receiver<Event>,
 workers:JoinSet<()>,
 low_data:bool,
}

impl Adaptive {
 fn empty(rx:mpsc::Receiver<Event>,low_data:bool)->Self{
 Self{recovery:Recovery::default(),shield:None,binding:None,playout:Playout::default(),history:Default::default(),loads:Default::default(),pair:None,local:[None,None],epochs:Default::default(),paths:[None,None],diversity:Default::default(),initial:None,schedule:Scheduler::default(),decoder:Decoder::default(),rx,workers:JoinSet::new(),low_data}
 }
 pub fn start(addresses:[SocketAddr;2],name:&str,dir:&Path,low_data:bool)->Result<Self>{
 Self::classified(addresses,name,dir,low_data,Traffic::Gameplay)
 }

 /// Traffic class changes scheduling only. The signed destination is unchanged.
 pub fn classified(addresses:[SocketAddr;2],name:&str,dir:&Path,low_data:bool,class:Traffic)->Result<Self>{
 let mode=if low_data {Optimization::LowData} else {Optimization::Automatic};
 Self::spawn(addresses,name,dir,Policy{class,mode},None,None)
 }

 /// Require the relay to confirm this grant's immutable profile before first use.
 pub fn optimized(addresses:[SocketAddr;2],name:&str,dir:&Path,class:Traffic,mode:Optimization)->Result<Self>{
 Self::regional(addresses,name,dir,class,mode,Regions::BOTH)
 }

 pub fn regional(addresses:[SocketAddr;2],name:&str,dir:&Path,class:Traffic,mode:Optimization,regions:Regions)->Result<Self>{
 Self::spawn(addresses,name,dir,Policy{class,mode},None,Some(regions))
 }

 /// Use the two authenticated ingress addresses of one approved game flow.
 /// Slot zero is preferred in active-passive mode and resumes after admission.
 pub fn paired(addresses:[SocketAddr;2],name:&str,dir:&Path,mode:Delivery)->Result<Self>{
 if addresses[0].ip().to_canonical()==addresses[1].ip().to_canonical(){
 return Err("distinct ingress addresses required".into())
 }
 Self::spawn(addresses,name,dir,Policy::default(),Some(mode),None)
 }

 fn spawn(addresses:[SocketAddr;2],name:&str,dir:&Path,policy:Policy,mode:Option<Delivery>,regions:Option<Regions>)->Result<Self>{
 let low_data=policy.mode==Optimization::LowData;
 if addresses[0]==addresses[1]{return Err("duplicate path".into())}
 // Reserve room for one loss and replacement notification on each leg.
 let(tx,rx)=mpsc::channel(DATA_SLOTS+4);
 let mut client=Self::empty(rx,low_data);
 client.schedule=Scheduler::new(policy.mode,policy.class);
 if regions.is_some() {
    client.binding=Some(Arc::new(Binding::default()));
    if policy.class==Traffic::Gameplay {client.shield=Some(Shield::new());}
 }
 client.pair=mode.map(|mode|Pair{mode,sequence:0,replies:Default::default(),traffic:[[0;2];2]});
 for (index,addr) in addresses.into_iter().enumerate(){
 if regions.is_some_and(|allowed|!allowed.0[index]) {continue}
 let dir=dir.to_owned();
 let name=name.to_owned();
 let tx=tx.clone();
 let generation=client.epochs[index].clone();
 let binding=client.binding.clone();
 client.workers.spawn(async move{
 let mut cadence=Cadence{low_data,pressure:0};
 let mut budget=Budget::new();
 let mut delay=Duration::from_millis(250);
 loop{
 let since=Instant::now();
 // Capture before dialing. A route change can race the handshake or a queued Up.
 let epoch=generation.load(Ordering::Relaxed);
 let attempt=match mode{
 Some(mode)=>tunnel::paired_leg(addr,&name,&dir,mode).await,
 None=>tunnel::connect_leg(addr,&name,&dir,cadence.interval()).await,
 };
 if let Ok(link)=attempt{
 let started=Instant::now();
 let Some(timeout)=listen(&tx,index,epoch,link,&mut budget,mode.is_none().then_some((policy,binding.as_deref()))).await else{return};
 cadence.observed(timeout,started.elapsed());
 if tx.send(Event::Lost).await.is_err(){return}
 if since.elapsed()>Duration::from_secs(10){delay=Duration::from_millis(250)}
 }
 tokio::time::sleep(delay).await;
 delay=(delay*2).min(Duration::from_secs(8));
 }
 });
 }
 Ok(client)
 }

 /// Local UDP binding and authenticated remote endpoint. Never export to telemetry.
 pub fn sockets(&self)->[Option<(SocketAddr,SocketAddr)>;2]{
 std::array::from_fn(|i|{
 let c=self.paths[i].as_ref().filter(|c|c.close_reason().is_none())?;
 Some((self.local[i]?,c.remote_address()))
 })
 }

 /// Paired application frames queued and received per leg, before deduplication.
 pub fn traffic(&self)->[[u64;2];2]{
 self.pair.as_ref().map_or([[0;2];2],|pair|pair.traffic)
 }

 /// Peak relay queue occupancy by leg. Missing or expired reports stay unknown.
 pub fn relay_load(&self)->[Option<u8>;2]{
 std::array::from_fn(|i|{
 self.paths[i].as_ref().filter(|c|c.close_reason().is_none())?;
 feedback::fresh(self.loads[i].as_ref()?)
 })
 }
 pub fn readings(&self)->[Option<[u64;4]>;2]{
 self.paths.each_ref().map(|p|p.as_ref().and_then(reading))
 }
 pub fn online(&self)->usize{
 self.paths.iter().flatten().filter(|c|c.close_reason().is_none()).count()
 }
 pub fn initial_preference(&mut self,preferred:Option<usize>){
 self.initial=preferred.map(|leg|(leg,Instant::now()));
 }
 pub fn protection(&self)->Protection {
    let mut status=self.shield.as_ref().map_or_else(Protection::default,|s|s.state);
    if let Some(binding)=&self.binding {status.rejected=binding.rejected.load(Ordering::Relaxed);}
    status
 }
 pub fn retire(&mut self,slot:usize){
 // Invalidate queued events even if the handshake has not yet been consumed.
 let Some(epoch)=self.epochs.get(slot) else{return};
 if let Some(shield)=&mut self.shield {shield.invalidate(Instant::now());}
 epoch.fetch_add(1,Ordering::Relaxed);
 if let Some(path)=self.paths.get_mut(slot).and_then(Option::take){path.close(0u8.into(),b"interface changed")}
 // Record the start even if the caller stops polling while it changes networks.
 let _ = self.rejoin_deadline();
 }
 // Keep the deadline on the flow. A caller may cancel next_event each time
 // its game socket becomes readable, including during a complete outage.
 fn rejoin_deadline(&mut self) -> Result<Option<Instant>> {
    if self.shield.is_none() { return Ok(None); }
    if matches!(self.recovery, Recovery::Lost) { return Err(SessionLost.into()); }
    let online = self.paths.iter().flatten().any(|c| c.close_reason().is_none());
    match self.recovery.observe(Instant::now(), online) {
        Ok(due) => Ok(due),
        Err(lost) => {
            self.workers.abort_all();
            self.rx.close();
            while self.rx.try_recv().is_ok() {}
            self.playout = Playout::default();
            self.paths = [None, None];
            self.loads = [None, None];
            if let Some(shield) = &mut self.shield {
                shield.state.active = None;
                shield.state.trial = None;
            }
            Err(lost.into())
        }
    }
 }

 /// Optimized gameplay returns a terminal SessionLost if no original
 /// mapping rejoins within 12 seconds of observing the last leg close.
 pub async fn next_event(&mut self)->Result<Vec<Bytes>>{
 let due = self.rejoin_deadline()?;
 let event=tokio::select! {
 biased;
 _=order::wait(due)=>{self.rejoin_deadline()?; return Ok(Vec::new())},
 _=order::wait(self.playout.deadline())=>{
    self.rejoin_deadline()?;
    return Ok(self.playout.flush(Instant::now()))
 },
 event=self.rx.recv()=>event.ok_or("no workers")?,
 };
 self.rejoin_deadline()?;
 match event{
 Event::Up(slot,epoch,local,c,load)=>{
 if epoch==self.epochs[slot].load(Ordering::Relaxed){
 if let Some(shield)=&mut self.shield {shield.invalidate(Instant::now());}
 self.local[slot]=Some(local);
 self.history[slot]=History::default();
 self.loads[slot]=Some(load);
 self.paths[slot]=Some(c);
 self.rejoin_deadline()?;
 }else{c.close(0u8.into(),b"interface changed")}
 Ok(Vec::new())
 }
 Event::Lost=>Ok(Vec::new()),
 Event::Data(slot,epoch,frame)=>{
 if epoch!=self.epochs[slot].load(Ordering::Relaxed){return Ok(Vec::new())}
 if let Some(pair)=&mut self.pair{
 pair.traffic[slot][1]=pair.traffic[slot][1].saturating_add(1);
 let Some((id,body))=pair.replies.numbered(frame.packet) else {return Ok(Vec::new())};
 return Ok(self.playout.plain(id,body,frame.admitted,Instant::now()))
 }
 Ok(self.playout.adaptive(&mut self.decoder,frame.packet,frame.admitted,Instant::now()))
 }
 }
 }

 // Never queue a burst of old game inputs while offline.
 pub fn send(&mut self,payload:&[u8])->Result<bool>{
 if self.rejoin_deadline()?.is_some() || self.online()==0{return Ok(false)}
 if let Some(pair)=&mut self.pair{
 let packet=crate::multipath::frame(pair.sequence,payload)?;
 pair.sequence=pair.sequence.checked_add(1).ok_or("sequence exhausted")?;
 let mut sent=false;
 for (slot,path) in self.paths.iter().enumerate(){
 if let Some(c)=path && c.close_reason().is_none() && c.send_datagram(packet.clone()).is_ok(){
 pair.traffic[slot][0]=pair.traffic[slot][0].saturating_add(1);
 sent=true;
 if pair.mode==Delivery::ActivePassive{break}
 }
 }
 return Ok(sent)
 }
 if payload.len()>crate::fec::LIMIT{return Err("oversize adaptive input".into())}
 let snapshot=self.loads.each_ref().map(|rx|rx.as_ref().and_then(|r|*r.borrow()));
 let now=Instant::now();
 let samples=snapshot.map(|s|feedback::recent(s,now));
 let mut legs:[Leg;2]=std::array::from_fn(|i|self.history[i].measure(self.paths[i].as_ref(),samples[i].map_or(0,|s|s.1)));
 if let Some(shield)=&mut self.shield {shield.prepare(now,&mut legs,samples);}
 if legs.iter().all(|l|l.down){return Ok(false)}
 let mut diverse=self.diversity.eligible([self.paths[0].as_ref(),self.paths[1].as_ref()]);
 if let Some(shield)=&mut self.shield {
    let hint=self.initial.take().filter(|(_,t)|t.elapsed()<=Duration::from_secs(2)).map(|(i,_)|i);
    let (anchor,reserved)=shield.plan(now,legs,self.schedule.scores(legs),samples,hint,self.schedule.next_id());
    self.schedule.anchor(anchor);
    diverse &= !reserved && samples.iter().all(Option::is_some);
 } else if let Some((leg,t))=self.initial {
 if t.elapsed()>Duration::from_secs(2){self.initial=None}
 else if legs.iter().all(|l| !l.down && !l.congested){
 self.schedule.seed(leg);
 self.initial=None;
 }
 }
 let out=self.schedule.schedule(payload,legs,diverse,self.low_data)?;
 let other=1-out.primary;
 let send=|i:usize,data| !legs[i].down && self.paths[i].as_ref().is_some_and(|c|c.send_datagram(data).is_ok());
 let sent=if send(out.primary,out.packet.clone()){out.primary}else{
    if let Some(shield)=&mut self.shield {shield.invalidate(Instant::now());}
    if !send(other,out.packet){return Ok(false)}
    other
 };
 if let Some(shield)=&mut self.shield {
    shield.state.sent[sent]=shield.state.sent[sent].saturating_add(1);
 }
 if sent!=out.primary {return Ok(true)}
 if let Some(extra)=out.repair{send(other,extra);}
 Ok(true)
 }
}

impl Drop for Adaptive {
 fn drop(&mut self){
 self.workers.abort_all();
 for path in self.paths.iter().flatten(){path.close(0u8.into(),b"end")}
 }
}
async fn listen(tx:&mpsc::Sender<Event>,index:usize,epoch:u64,(ep,c):Link,budget:&mut Budget,policy:Option<(Policy,Option<&Binding>)>)->Option<bool>{
 let (report,mut load)=tokio::sync::watch::channel(None);
 let feedback=async {
    if let Some((profile,binding))=policy {let _=feedback::request(&c,profile,report,binding).await;}
    else {std::future::pending::<()>().await;}
 };
 tokio::pin!(feedback);
 if matches!(policy,Some((_,Some(_)))) {
    // The first sample follows the server's successful grant-wide policy check.
    tokio::select! {
        _=&mut feedback=>return Some(false),
        result=load.changed()=>if result.is_err(){return Some(false)},
        _=tokio::time::sleep(Duration::from_secs(5))=>return Some(true),
    }
 }
 tx.send(Event::Up(index,epoch,ep.local_addr().ok()?,c.clone(),load)).await.ok()?;
 let receive=async {
 while let Ok(packet)=c.read_datagram().await{
 if budget.offer(tx,packet,|frame|Event::Data(index,epoch,frame)).await.is_err(){
    if tx.is_closed(){return None}
    c.close(1u8.into(),b"invalid frame");
    return Some(false)
 }
 }
 Some(matches!(c.close_reason(),Some(quinn::ConnectionError::TimedOut)))
 };
 tokio::pin!(receive);
 tokio::select! {
 result=&mut receive=>return result,
 _=&mut feedback=>{}
 }
 receive.await
}
/// Local identity, relay RTT in microseconds, sent and lost QUIC packets.
pub fn reading(c:&Connection)->Option<[u64;4]>{
 if c.close_reason().is_some(){return None}
 let path=c.stats().path;
 if path.sent_packets==0{return None}
 Some([c.stable_id() as u64,path.rtt.as_micros().min(60_000_000) as u64,path.sent_packets,path.lost_packets])
}
