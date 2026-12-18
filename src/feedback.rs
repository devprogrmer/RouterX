//! Optional request/response on the authenticated adaptive connection only.
//! Never forward these bytes to the game or wait on them to deliver datagrams.
use crate::{fec::{Optimization,Traffic}, tunnel::Result};
use quinn::Connection;
use std::{sync::{OnceLock,atomic::{AtomicU8,Ordering}}, time::{Duration,Instant}};
use tokio::{sync::watch,time::{sleep,timeout}};

const AGE: Duration = Duration::from_secs(2);
const PERIOD: Duration = Duration::from_millis(500);
pub(crate) type Load = watch::Receiver<Option<(Instant,u8)>>;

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
    (*rx.borrow()).filter(|(at,_)|at.elapsed()<AGE).map(|(_,value)|value)
}

pub(crate) async fn request(c:&Connection, policy:Policy, report:watch::Sender<Option<(Instant,u8)>>) -> Result<()> {
    let (mut send,mut recv)=c.open_bi().await?;
    send.write_all(&[b'R',b'X',2,policy.encode()]).await?;
    loop {
        let mut load=[0];
        timeout(AGE,async {
            send.write_all(b"?").await?;
            recv.read_exact(&mut load).await?;
            Ok::<_,Box<dyn std::error::Error+Send+Sync>>(())
        }).await??;
        if load[0]>100 {return Err("invalid queue sample".into())}
        report.send_replace(Some((Instant::now(),load[0])));
        sleep(PERIOD).await;
    }
}

pub(crate) async fn respond(c:&Connection, policy:&OnceLock<Policy>, peak:&AtomicU8) -> Result<()> {
    let (mut send,mut recv)=c.accept_bi().await?;
    let mut header=[0;4];
    timeout(AGE,recv.read_exact(&mut header)).await??;
    if header[..3]!=[b'R',b'X',2] {return Err("invalid feedback version".into())}
    let requested=Policy::decode(header[3]).ok_or("invalid flow policy")?;
    // Both legs belong to one grant. Never let a reconnect reset its budget.
    if policy.get_or_init(||requested).encode()!=requested.encode(){
        return Err("conflicting flow policy".into())
    }
    loop {
        let mut request=[0];
        timeout(AGE,recv.read_exact(&mut request)).await??;
        if request!=*b"?" {return Err("invalid queue request".into())}
        let load=peak.swap(0,Ordering::Relaxed);
        timeout(AGE,send.write_all(&[load])).await??;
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
        tx.send_replace(Some((Instant::now(),98)));
        assert_eq!(fresh(&rx),Some(98));
        tx.send_replace(Some((Instant::now()-AGE,98)));
        assert_eq!(fresh(&rx),None);
    }
}
