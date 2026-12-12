//! A redundant grant owns exactly one UDP mapping and one sequence space.
//! Both authenticated legs may join this grant from different interfaces.
use crate::tunnel::{MAX_PACKET, Result};
use bytes::{BufMut, Bytes, BytesMut};
use quinn::Connection;
use std::{net::SocketAddr, time::Duration};
use tokio::{net::UdpSocket, sync::mpsc, time::timeout};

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
        if packet.len() > MAX_PACKET + 8 {
            return None;
        }
        let seq = u64::from_be_bytes(packet.get(..8)?.try_into().ok()?);
        self.admit(seq).then(|| packet.slice(8..))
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

#[derive(Clone)]
pub struct Egress(mpsc::Sender<(Connection, Bytes)>);

impl Egress {
    pub async fn start(game: SocketAddr, adaptive: bool) -> Result<Self> {
        let socket = UdpSocket::bind(if game.is_ipv4() {
            "0.0.0.0:0"
        } else {
            "[::]:0"
        })
        .await?;
        socket.connect(game).await?;
        let (tx, rx) = mpsc::channel(128);
        tokio::spawn(async move {
            if forward(socket, rx, adaptive).await.is_err() {
                eprintln!("egress stopped");
            }
        });
        Ok(Self(tx))
    }

    pub async fn join(&self, path: &Connection) -> Result<()> {
        loop {
            let packet = timeout(Duration::from_secs(30), path.read_datagram()).await??;
            if !(8..=MAX_PACKET + 8).contains(&packet.len()) {
                return Err("invalid length".into());
            }
            self.0.try_send((path.clone(), packet))?;
        }
    }
}

async fn forward(
    socket: UdpSocket,
    mut rx: mpsc::Receiver<(Connection, Bytes)>,
    adaptive: bool,
) -> Result<()> {
    let mut seq = 0u64;
    let mut decoder = crate::fec::Decoder::default();
    let mut scheduler = crate::fec::Scheduler::default();
    let mut paths: Vec<Connection> = Vec::with_capacity(2);
    let mut window = Window::default();
    let mut reply = [0; MAX_PACKET + 1];
    loop {
        tokio::select! {
            msg=rx.recv()=>{
                let Some((path,packet))=msg else{return Ok(())};
                paths.retain(|p|p.close_reason().is_none());
                if !paths.iter().any(|p|p.stable_id()==path.stable_id()){
                    if paths.len()>=2 {path.close(1u8.into(),b"path limit");continue}
                    paths.push(path);
                }
                if adaptive{
                    for data in decoder.receive(packet,std::time::Instant::now()){socket.send(&data).await?;}
                }else if let Some(data)=window.decode(packet){socket.send(&data).await?;}
            }
            n=socket.recv(&mut reply)=>{
                let n=n?;
                if n>MAX_PACKET {continue}
                if adaptive{
                    paths.retain(|p|p.close_reason().is_none());
                    if paths.is_empty() || n>crate::fec::LIMIT {continue}
                    let legs=std::array::from_fn(|i|match paths.get(i){
                        None=>crate::fec::Leg{down:true,..Default::default()},
                        Some(c)=>{
                            let stats=c.stats().path;
                            crate::fec::Leg{
                                rtt_ms:stats.rtt.as_millis().min(60000) as u32,
                                loss_per_mille:(stats.lost_packets.saturating_mul(1000)/stats.sent_packets.max(1)).min(1000) as u32,
                                congested:c.datagram_send_buffer_space()<2*MAX_PACKET,
                                down:false,
                            }
                        }
                    });
                    // A distinct remote address is necessary but does not establish physical independence.
                    let distinct=paths.len()==2 && paths[0].remote_address().ip()!=paths[1].remote_address().ip();
                    let dispatch=scheduler.schedule(&reply[..n],legs,distinct,false)?;
                    if let Some(repair)=dispatch.repair{
                        let _=paths[1-dispatch.primary].send_datagram(repair);
                    }
                    if paths[dispatch.primary].send_datagram(dispatch.packet.clone()).is_err()&&paths.len()==2{
                        let _=paths[1-dispatch.primary].send_datagram(dispatch.packet);
                    }
                    continue;
                }
                let packet=frame(seq,&reply[..n])?;
                seq=seq.checked_add(1).ok_or("sequence exhausted")?;
                paths.retain(|p|p.send_datagram(packet.clone()).is_ok());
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
