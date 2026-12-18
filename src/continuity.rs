//! The scheduler, replay state and egress grant outlive either transport.
//! Only callers holding a verified game profile may supply these relay legs.
use crate::{fec::{Decoder,Leg,Scheduler},tunnel::{self,MAX_PACKET,Result}};
use bytes::Bytes;
use std::sync::{Arc, atomic::{AtomicU64, Ordering}};
use crate::ingress::{Budget, DATA_SLOTS, Queued};
use quinn::{Connection,Endpoint};
use std::{net::SocketAddr,path::Path,time::{Duration,Instant}};
use tokio::{sync::mpsc,task::JoinSet};

type Link=(Endpoint,Connection);

#[tokio::test]
async fn retirement_filters_queued_data_before_replay_admission() -> Result<()> {
    let (tx, rx) = mpsc::channel(DATA_SLOTS + 4);
    let mut client = Adaptive::empty(rx, false);
    let mut budget = Budget::new();
    for (slot, epoch, payload) in [(0, 0, "old"), (1, 0, "peer"), (0, 1, "new")] {
        let seq = if epoch == 0 { 7 } else { 8 };
        let packet = crate::multipath::frame(seq, payload.as_bytes())?;
        budget.offer(&tx, packet, |frame| Event::Data(slot, epoch, frame)).await?;
    }
    client.retire(0);
    assert!(client.next_event().await?.is_empty());
    assert_eq!(client.next_event().await?, [Bytes::from_static(b"peer")]);
    assert_eq!(client.next_event().await?, [Bytes::from_static(b"new")]);
    Ok(())
}

enum Event { Up(usize,u64,Connection), Data(usize,u64,Queued),Lost }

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

pub struct Adaptive {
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
 Self{epochs:Default::default(),paths:[None,None],diversity:Default::default(),initial:None,schedule:Scheduler::default(),decoder:Decoder::default(),rx,workers:JoinSet::new(),low_data}
 }
 pub fn start(addresses:[SocketAddr;2],name:&str,dir:&Path,low_data:bool)->Result<Self>{
 if addresses[0]==addresses[1]{return Err("duplicate path".into())}
 // Reserve room for one loss and replacement notification on each leg.
 let(tx,rx)=mpsc::channel(DATA_SLOTS+4);
 let mut client=Self::empty(rx,low_data);
 for (index,addr) in addresses.into_iter().enumerate(){
 let dir=dir.to_owned();
 let name=name.to_owned();
 let tx=tx.clone();
 let generation=client.epochs[index].clone();
 client.workers.spawn(async move{
 let mut cadence=Cadence{low_data,pressure:0};
 let mut budget=Budget::new();
 let mut delay=Duration::from_millis(250);
 loop{
 let since=Instant::now();
 // Capture before dialing. A route change can race the handshake or a queued Up.
 let epoch=generation.load(Ordering::Relaxed);
 if let Ok(link)=tunnel::connect_leg(addr,&name,&dir,cadence.interval()).await{
 let started=Instant::now();
 let Some(timeout)=listen(&tx,index,epoch,link,&mut budget).await else{return};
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

 pub fn readings(&self)->[Option<[u64;4]>;2]{
 self.paths.each_ref().map(|p|p.as_ref().and_then(reading))
 }
 pub fn online(&self)->usize{
 self.paths.iter().flatten().filter(|c|c.close_reason().is_none()).count()
 }
 pub fn initial_preference(&mut self,preferred:Option<usize>){
 self.initial=preferred.map(|leg|(leg,Instant::now()));
 }
 pub fn retire(&mut self,slot:usize){
 // Invalidate queued events even if the handshake has not yet been consumed.
 let Some(epoch)=self.epochs.get(slot) else{return};
 epoch.fetch_add(1,Ordering::Relaxed);
 if let Some(path)=self.paths.get_mut(slot).and_then(Option::take){path.close(0u8.into(),b"interface changed")}
 }
 pub async fn next_event(&mut self)->Result<Vec<Bytes>>{
 match self.rx.recv().await.ok_or("no workers")?{
 Event::Up(slot,epoch,c)=>{
 if epoch==self.epochs[slot].load(Ordering::Relaxed){
 self.paths[slot]=Some(c);
 }else{c.close(0u8.into(),b"interface changed")}
 Ok(Vec::new())
 }
 Event::Lost=>Ok(Vec::new()),
 Event::Data(slot,epoch,frame)=>{
 if epoch!=self.epochs[slot].load(Ordering::Relaxed){return Ok(Vec::new())}
 Ok(self.decoder.receive(frame.packet,Instant::now()))
 }
 }
 }

 // Never queue a burst of old game inputs while offline.
 pub fn send(&mut self,payload:&[u8])->Result<bool>{
 if self.online()==0{return Ok(false)}
 let legs:[Leg;2]=std::array::from_fn(|i|measure(self.paths[i].as_ref()));
 if legs.iter().all(|l|l.down){return Ok(false)}
 if let Some((leg,t))=self.initial {
 if t.elapsed()>Duration::from_secs(2){self.initial=None}
 else if legs.iter().all(|l| !l.down && !l.congested){
 self.schedule.seed(leg);
 self.initial=None;
 }
 }
 let diverse=self.diversity.eligible([self.paths[0].as_ref(),self.paths[1].as_ref()]);
 let out=self.schedule.schedule(payload,legs,diverse,self.low_data)?;
 let other=1-out.primary;
 let send=|i:usize,data| self.paths[i].as_ref().is_some_and(|c|c.send_datagram(data).is_ok());
 if !send(out.primary,out.packet.clone()){return Ok(send(other,out.packet))}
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
async fn listen(tx:&mpsc::Sender<Event>,index:usize,epoch:u64,(_ep,c):Link,budget:&mut Budget)->Option<bool>{
 tx.send(Event::Up(index,epoch,c.clone())).await.ok()?;
 while let Ok(packet)=c.read_datagram().await{
 if budget.offer(tx,packet,|frame|Event::Data(index,epoch,frame)).await.is_err(){
    if tx.is_closed(){return None}
    c.close(1u8.into(),b"invalid frame");
    return Some(false)
 }
 }
 Some(matches!(c.close_reason(),Some(quinn::ConnectionError::TimedOut)))
}
/// Local identity, relay RTT in microseconds, sent and lost QUIC packets.
pub fn reading(c:&Connection)->Option<[u64;4]>{
 if c.close_reason().is_some(){return None}
 let path=c.stats().path;
 if path.sent_packets==0{return None}
 Some([c.stable_id() as u64,path.rtt.as_micros().min(60_000_000) as u64,path.sent_packets,path.lost_packets])
}
pub(crate) fn measure(path:Option<&Connection>)->Leg{
 let Some(c)=path.filter(|c|c.close_reason().is_none()) else{return Leg{down:true,..Default::default()}};
 let stats=c.stats().path;
 Leg{
 rtt_ms:stats.rtt.as_millis().min(60000) as u32,
 loss_per_mille:(stats.lost_packets.saturating_mul(1000)/stats.sent_packets.max(1)).min(1000) as u32,
 congested:c.datagram_send_buffer_space()<2*MAX_PACKET,
 down:false,
 }
}
