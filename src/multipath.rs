//! A redundant grant owns exactly one UDP mapping and one sequence space.
//! Both authenticated legs may join this grant from different interfaces.
use crate::tunnel::{MAX_PACKET, Result};
use crate::grant::Kind;
use crate::order::{self,Playout};
use crate::{feedback::{self, Policy},health::History};
use std::sync::{OnceLock,atomic::{AtomicBool,AtomicU8,AtomicU64,Ordering}};
use ring::rand::{SecureRandom,SystemRandom};
use crate::ingress::{Budget, DATA_SLOTS, Queued};
use bytes::{BufMut, Bytes, BytesMut};
use quinn::Connection;
use std::{net::SocketAddr, sync::{Arc, Mutex}, time::Duration};
use tokio::{net::UdpSocket, sync::{Semaphore,mpsc}, time::timeout};

#[derive(Default)]
pub struct Window {
    high: Option<u64>,
    seen: u128,
}

impl Window {
    pub fn admit(&mut self, seq: u64) -> bool {
        let high = self.high.unwrap_or(seq);
        if seq > high {
            self.seen = if seq - high >= 128 {
                0
            } else {
                self.seen << (seq - high)
            };
        }
        let behind = high.saturating_sub(seq);
        if behind >= 128 || self.seen & (1 << behind) != 0 {
            return false;
        }
        self.high = Some(seq.max(high));
        self.seen |= 1 << behind;
        true
    }
    pub fn decode(&mut self, packet: Bytes) -> Option<Bytes> {
        self.numbered(packet).map(|(_,data)|data)
    }

    pub(crate) fn numbered(&mut self, packet:Bytes) -> Option<(u64,Bytes)> {
        if packet.len() > MAX_PACKET + 8 {
            return None;
        }
        let seq = u64::from_be_bytes(packet.get(..8)?.try_into().ok()?);
        self.admit(seq).then(|| (seq,packet.slice(8..)))
    }
}

pub fn frame(seq: u64, data: &[u8]) -> Result<Bytes> {
    if data.len() > MAX_PACKET {
        return Err("oversize".into());
    }
    let mut packet = BytesMut::with_capacity(data.len() + 8);
    packet.put_u64(seq);
    packet.extend_from_slice(data);
    Ok(packet.freeze())
}

// Registration is tied to the join future, including cancellation on expiry.
// Never hold this lock across I/O or an await.
#[derive(Clone,Default)]
struct Members(Arc<Mutex<Vec<Connection>>>);

struct Membership(Members,usize);
impl Drop for Membership {
    fn drop(&mut self) {
        if let Ok(mut live) = self.0.0.lock() {
            live.retain(|c| c.stable_id()!=self.1);
        }
    }
}

impl Members {
    fn register(&self, path:&Connection) -> Result<Membership> {
        let mut live=self.0.lock().map_err(|_|"membership unavailable")?;
        if live.iter().any(|c| c.remote_address().ip()==path.remote_address().ip()) {
            return Err("duplicate ingress".into());
        }
        live.push(path.clone());
        Ok(Membership(self.clone(),path.stable_id()))
    }
}

#[derive(Clone)]
pub struct Egress {
    tx: mpsc::Sender<(Connection, Queued, Arc<AtomicU64>)>,
    mapping: [u8;16],
    legs: Arc<Semaphore>,
    members: Option<Members>,
    policy: Option<Arc<OnceLock<Policy>>>,
}

impl Egress {
    pub async fn start(game: SocketAddr, adaptive: bool) -> Result<Self> {
        Self::for_grant(game,if adaptive {Kind::Adaptive} else {Kind::Redundant}).await
    }

    pub(crate) async fn for_grant(game: SocketAddr, kind: Kind) -> Result<Self> {
        let socket = UdpSocket::bind(if game.is_ipv4() {
            "0.0.0.0:0"
        } else {
            "[::]:0"
        })
        .await?;
        socket.connect(game).await?;
        // A new game socket, even for the same grant, is a different mapping.
        let mut mapping=[0;16];
        SystemRandom::new().fill(&mut mapping).map_err(|_|"mapping identity unavailable")?;
        let (tx, rx) = mpsc::channel(DATA_SLOTS);
        let members=matches!(kind,Kind::ExitActive | Kind::ExitPassive).then(Members::default);
        let registered=members.clone();
        let policy=(kind==Kind::Adaptive).then(||Arc::new(OnceLock::new()));
        let selected=policy.clone();
        tokio::spawn(async move {
            if forward(socket, rx, kind, registered, selected).await.is_err() {
                eprintln!("egress stopped");
            }
        });
        Ok(Self {tx, mapping, legs: Arc::new(Semaphore::new(2)), members, policy})
    }

    pub async fn join(&self, path: &Connection) -> Result<()> {
        // Enforce the existing two-leg limit before queue admission.
        // An extra authenticated connection cannot spend either leg's share.
        let Ok(_active) = self.legs.try_acquire() else {
            path.close(1u8.into(),b"path limit");
            return Err("path limit".into());
        };
        let mut budget = Budget::new();
        let membership=self.members.as_ref().map(|m|m.register(path)).transpose()?;
        if membership.is_some() { crate::tunnel::ready(path).await?; }
        let peak=AtomicU8::new(0);
        let receipt=Arc::new(AtomicU64::new(0));
        let warm=AtomicBool::new(false);
        let receive=async {
        loop {
            // A warm standby sends no gameplay. QUIC liveness and signed grant
            // expiry still bound the session even when the game is silent.
            let packet = if membership.is_some() { path.read_datagram().await? }
                else { match timeout(Duration::from_secs(30), path.read_datagram()).await {
                    Ok(packet)=>packet?,
                    Err(_) if warm.swap(false,Ordering::Relaxed)=>continue,
                    Err(e)=>return Err(e.into()),
                }};
            budget.offer(&self.tx, packet, |frame| (path.clone(), frame,receipt.clone())).await?;
            if self.policy.is_some() {
                let shared=100*(DATA_SLOTS-self.tx.capacity())/DATA_SLOTS;
                peak.fetch_max(budget.load().max(shared as u8),Ordering::Relaxed);
            }
        }
        };
        tokio::pin!(receive);
        if let Some(policy)=&self.policy {
            tokio::select! {
                result=&mut receive=>return result,
                _=feedback::respond(path,policy,&peak,&self.mapping,&receipt,&warm)=>warm.store(false,Ordering::Relaxed),
            }
        }
        receive.await
    }
}

async fn forward(
    socket: UdpSocket,
    mut rx: mpsc::Receiver<(Connection, Queued, Arc<AtomicU64>)>,
    kind: Kind,
    members: Option<Members>,
    policy: Option<Arc<OnceLock<Policy>>>,
) -> Result<()> {
    let mut history:[History;2]=Default::default();
    let adaptive = kind == Kind::Adaptive;
    let mut seq = 0u64;
    let mut decoder = crate::fec::Decoder::default();
    let mut scheduler = crate::fec::Scheduler::default();
 let mut diversity=crate::diversity::Diversity::default();
    let mut paths: Vec<Connection> = Vec::with_capacity(2);
    let mut window = Window::default();
    let mut playout = Playout::default();
    let mut reply = [0; MAX_PACKET + 1];
    loop {
        let due=playout.deadline();
        if due.is_some_and(|at|at<=std::time::Instant::now()) {
            for data in playout.flush(std::time::Instant::now()) { crate::meter::upload(socket.send(&data).await?); }
            continue;
        }
        tokio::select! {
            _=order::wait(due)=>continue,
            msg=rx.recv()=>{
                let Some((path,frame,receipt))=msg else{return Ok(())};
                if path.close_reason().is_some(){continue}
                let packet=frame.packet;
                let now=std::time::Instant::now();
                paths.retain(|p|p.close_reason().is_none());
                if members.is_none() && !paths.iter().any(|p|p.stable_id()==path.stable_id()){
                    if paths.len()>=2 {path.close(1u8.into(),b"path limit");continue}
                    paths.push(path.clone());
                }
                let ready=if adaptive {
                    // Report per-leg ingress, never game delivery. Zero means no original yet.
                    let id=u64::from_be_bytes(packet[..8].try_into().unwrap());
                    if id < 1<<63 && packet.len()<=crate::fec::LIMIT+8 {
                        receipt.fetch_max(id+1,Ordering::Relaxed);
                    }
                    playout.adaptive(&mut decoder,packet,frame.admitted,now)
                }else{
                    let old=window.high;
                    let Some((id,data))=window.numbered(packet) else {continue};
                    // Reordered arrivals must never steer replies back to the old primary.
                    if kind==Kind::ExitPassive && window.high!=old {
                        paths.clear();
                        paths.push(path);
                    }
                    playout.plain(id,data,frame.admitted,now)
                };
                for data in ready {crate::meter::upload(socket.send(&data).await?);}
            }
            n=socket.recv(&mut reply)=>{
                let n=n?;
                if n>MAX_PACKET {continue}
                if adaptive{
                    paths.retain(|p|p.close_reason().is_none());
                    if paths.is_empty() || n>crate::fec::LIMIT {continue}
                    let load=(100*rx.len()/DATA_SLOTS) as u8;
                    let legs=std::array::from_fn(|i|history[i].measure(paths.get(i),load));
                    // A distinct remote address is necessary but does not establish physical independence.
                    let distinct=diversity.eligible([paths.first(),paths.get(1)]);
                    let flow=policy.as_ref().and_then(|p|p.get()).copied().unwrap_or_default();
                    scheduler.configure(flow.mode,flow.class);
                    let dispatch=scheduler.schedule(&reply[..n],legs,distinct,false)?;
                    if paths[dispatch.primary].send_datagram(dispatch.packet.clone()).is_err(){
                        if paths.len()==2 && paths[1-dispatch.primary].send_datagram(dispatch.packet).is_ok(){crate::meter::download(n);}
                    } else {
                        crate::meter::download(n);
                        if let Some(repair)=dispatch.repair{let _=paths[1-dispatch.primary].send_datagram(repair);}
                    }
                    continue;
                }
                let packet=frame(seq,&reply[..n])?;
                seq=seq.checked_add(1).ok_or("sequence exhausted")?;
                if kind==Kind::ExitActive {
                    let live=members.as_ref().ok_or("missing membership")?.0.lock()
                        .map_err(|_|"membership unavailable")?;
                    paths.clone_from(&live);
                }
                paths.retain(|p|p.send_datagram(packet.clone()).is_ok());
                if !paths.is_empty(){crate::meter::download(n);}
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn reorder_replay_and_overflow() {
        let mut w = Window::default();
        assert!(w.decode(Bytes::from_static(b"short")).is_none());
        for i in [3, 0, 1, 2, 129, 4, u64::MAX] {
            assert!(w.admit(i));
            assert!(!w.admit(i));
        }
        assert!(!w.admit(0));
        assert!(frame(0, &[0; MAX_PACKET + 1]).is_err());
    }
}


