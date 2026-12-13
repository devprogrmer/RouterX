//! The scheduler, replay state and egress grant outlive either transport.
//! Only callers holding a verified game profile may supply these relay legs.
use crate::{fec::{Decoder,Leg,Scheduler},tunnel::{self,MAX_PACKET,Result}};
use bytes::Bytes;
use quinn::{Connection,Endpoint};
use std::{net::SocketAddr,path::Path,time::{Duration,Instant}};
use tokio::{sync::mpsc,task::JoinSet};

type Link=(Endpoint,Connection);
enum Event { Up(usize,Connection), Data(Bytes),Lost }

pub struct Adaptive {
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
 pub fn start(addresses:[SocketAddr;2],name:&str,dir:&Path,low_data:bool)->Result<Self>{
 if addresses[0]==addresses[1]{return Err("duplicate path".into())}
 let(tx,rx)=mpsc::channel(128);
 let mut workers=JoinSet::new();
 for (index,addr) in addresses.into_iter().enumerate(){
 let dir=dir.to_owned();
 let name=name.to_owned();
 let tx=tx.clone();
 workers.spawn(async move{
 let mut delay=Duration::from_millis(250);
 loop{
 let since=Instant::now();
 if let Ok(link)=tunnel::connect_adaptive(addr,&name,&dir).await{
 if !listen(&tx,index,link).await {return}
 if tx.send(Event::Lost).await.is_err(){return}
 if since.elapsed()>Duration::from_secs(10){delay=Duration::from_millis(250)}
 }
 tokio::time::sleep(delay).await;
 delay=(delay*2).min(Duration::from_secs(8));
 }
 });
 }
 Ok(Self{paths:[None,None],diversity:Default::default(),initial:None,schedule:Scheduler::default(),decoder:Decoder::default(),rx,workers,low_data})
 }

 pub fn readings(&self)->[Option<[u64;4]>;2]{
 self.paths.each_ref().map(|p|p.as_ref().and_then(reading))
 }
 pub fn online(&self)->usize{
 self.paths.iter().flatten().filter(|c|c.close_reason().is_none()).count()
 }
 // Explicitly retire an interface after an OS address or route change.
 pub fn initial_preference(&mut self,preferred:Option<usize>){
 self.initial=preferred.map(|leg|(leg,Instant::now()));
 }
 pub fn retire(&mut self,slot:usize){
 if let Some(path)=self.paths.get_mut(slot).and_then(Option::take){path.close(0u8.into(),b"interface changed")}
 }
 pub async fn next_event(&mut self)->Result<Vec<Bytes>>{
 match self.rx.recv().await.ok_or("no workers")?{
 Event::Up(slot,c)=>{self.paths[slot]=Some(c);Ok(Vec::new())}
 Event::Lost=>Ok(Vec::new()),
 Event::Data(bytes)=>Ok(self.decoder.receive(bytes,Instant::now()))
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
async fn listen(tx:&mpsc::Sender<Event>,index:usize,(_ep,c):Link)->bool{
 if tx.send(Event::Up(index,c.clone())).await.is_err(){return false}
 while let Ok(packet)=c.read_datagram().await{
 if let Err(mpsc::error::TrySendError::Closed(_))=tx.try_send(Event::Data(packet)){return false}
 }
 true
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



