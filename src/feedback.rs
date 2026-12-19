//! Optional request/response on the authenticated adaptive connection only.
//! Never forward these bytes to the game or wait on them to deliver datagrams.
use crate::{fec::{Optimization,Traffic}, tunnel::Result};
use quinn::Connection;
use std::{sync::{OnceLock,atomic::{AtomicBool,AtomicU8,AtomicU64,Ordering}}, time::{Duration,Instant}};
use tokio::{sync::watch,time::{sleep,timeout}};

const AGE: Duration = Duration::from_secs(2);
const PERIOD: Duration = Duration::from_millis(500);
pub(crate) type Sample = Option<(Instant,u8,u64)>;
pub(crate) type Load = watch::Receiver<Sample>;

#[derive(Default)]
pub(crate) struct Binding {
    mapping: OnceLock<[u8;16]>,
    pub rejected: AtomicU64,
}

#[derive(Clone,Copy,Default)]
pub(crate) struct Policy {
    pub class: Traffic,
    pub mode: Optimization,
}

impl Policy {
    fn encode(self) -> u8 {
        let code = match self.class {
            Traffic::Gameplay=>0, Traffic::Voice=>1,
            Traffic::Authentication=>2, Traffic::Matchmaking=>3,
        };
        code | ((self.mode as u8)<<2)
    }

    fn decode(value:u8) -> Option<Self> {
        let mode=*Optimization::ALL.get(usize::from(value >> 2))?;
        let class=match value & 3 {
            0=>Traffic::Gameplay, 1=>Traffic::Voice,
            2=>Traffic::Authentication, 3=>Traffic::Matchmaking,
            _=>return None,
        };
        Some(Self {class,mode})
    }
}

pub(crate) fn fresh(rx:&Load) -> Option<u8> {
    (*rx.borrow()).filter(|(at,..)|at.elapsed()<AGE).map(|(_,value,_)|value)
}

pub(crate) async fn request(c:&Connection, policy:Policy, report:watch::Sender<Sample>, binding:Option<&Binding>) -> Result<()> {
    let (mut send,mut recv)=c.open_bi().await?;
    let version=if binding.is_some(){3}else{2};
    send.write_all(&[b'R',b'X',version,policy.encode()]).await?;
    let mut mapping=[0;16];
    if binding.is_some(){timeout(AGE,recv.read_exact(&mut mapping)).await??;}
    loop {
        let mut load=[0];
        let mut receipt=[0;8];
        timeout(AGE,async {
            send.write_all(b"?").await?;
            recv.read_exact(&mut load).await?;
            if binding.is_some(){recv.read_exact(&mut receipt).await?;}
            Ok::<_,Box<dyn std::error::Error+Send+Sync>>(())
        }).await??;
        if load[0]>100 {return Err("invalid queue sample".into())}
        if let Some(lock)=binding && *lock.mapping.get_or_init(||mapping)!=mapping {
            lock.rejected.fetch_add(1,Ordering::Relaxed);
            return Err("different game mapping".into())
        }
        report.send_replace(Some((Instant::now(),load[0],u64::from_be_bytes(receipt))));
        sleep(PERIOD).await;
    }
}

pub(crate) async fn respond(c:&Connection, policy:&OnceLock<Policy>, peak:&AtomicU8, mapping:&[u8;16], receipt:&AtomicU64, warm:&AtomicBool) -> Result<()> {
    let (mut send,mut recv)=c.accept_bi().await?;
    let mut header=[0;4];
    timeout(AGE,recv.read_exact(&mut header)).await??;
    if header[..2]!=*b"RX" || !matches!(header[2],2|3) {return Err("invalid feedback version".into())}
    let requested=Policy::decode(header[3]).ok_or("invalid flow policy")?;
    // Both legs belong to one grant. Never let a reconnect reset its budget.
    if policy.get_or_init(||requested).encode()!=requested.encode(){
        return Err("conflicting flow policy".into())
    }
    let protected=header[2]==3;
    if protected {timeout(AGE,send.write_all(mapping)).await??;}
    loop {
        let mut request=[0];
        timeout(AGE,recv.read_exact(&mut request)).await??;
        if request!=*b"?" {return Err("invalid queue request".into())}
        let load=peak.swap(0,Ordering::Relaxed);
        let mut reply=[0;9];
        reply[0]=load;
        reply[1..].copy_from_slice(&receipt.load(Ordering::Relaxed).to_be_bytes());
        timeout(AGE,send.write_all(&reply[..if protected {9}else{1}])).await??;
        if protected {warm.store(true,Ordering::Relaxed);}
        sleep(PERIOD).await;
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn policy_bounds_and_staleness() {
        for value in 0..=u8::MAX {
            assert_eq!(Policy::decode(value).map(Policy::encode),(value<24).then_some(value));
        }
        let (tx,rx)=watch::channel(None);
        assert_eq!(fresh(&rx),None);
        tx.send_replace(Some((Instant::now(),98,0)));
        assert_eq!(fresh(&rx),Some(98));
        tx.send_replace(Some((Instant::now()-AGE,98,0)));
        assert_eq!(fresh(&rx),None);
    }
}
