//! Low-latency, systematic 4+1 XOR codes within authenticated datagrams.
//! Deliver originals immediately. Only synthesize a packet if a single shard is missing.
use crate::{
    multipath::{Window, frame},
    tunnel::{MAX_PACKET, Result},
};
use bytes::{BufMut, Bytes, BytesMut};
use std::time::{Duration, Instant};

const PARITY: u64 = 1 << 63;
const COUNT: u64 = 4;
const TTL: Duration = Duration::from_millis(100);
pub const LIMIT: usize = MAX_PACKET - 2;

#[derive(Default)]
struct Group {
    data: [Option<Bytes>; 4],
    parity: Option<Bytes>,
}
impl Group {
    fn xor(&self, seed: Option<&Bytes>) -> Option<Bytes> {
        let mut size = 0u16;
        let mut bytes = [0; LIMIT];
        let mut max = 0;
        if let Some(s) = seed {
            size = u16::from_be_bytes(s.get(..2)?.try_into().ok()?);
            max = s.len() - 2;
            if max > LIMIT {
                return None;
            }
            bytes[..max].copy_from_slice(&s[2..]);
        }
        for d in self.data.iter().flatten() {
            if d.len() > LIMIT || (seed.is_some() && d.len() > max) {
                return None;
            }
            size ^= d.len() as u16;
            max = max.max(d.len());
            for (dst, src) in bytes.iter_mut().zip(d) {
                *dst ^= src
            }
        }
        if seed.is_some() {
            if usize::from(size) > max || bytes[usize::from(size)..max].iter().any(|b| *b != 0) {
                return None;
            }
            return Some(Bytes::copy_from_slice(&bytes[..usize::from(size)]));
        }
        let mut out = BytesMut::with_capacity(max + 2);
        out.put_u16(size);
        out.extend_from_slice(&bytes[..max]);
        Some(out.freeze())
    }
}

struct Pending {
    base: u64,
    started: Instant,
    group: Group,
}

#[derive(Default)]
pub struct Decoder {
    slots: [Option<Pending>; 32],
    data: Window,
    parity: Window,
}
impl Decoder {
    pub fn receive(&mut self, raw: Bytes, now: Instant) -> Vec<Bytes> {
        let mut output = Vec::with_capacity(2);
        if !(8..=MAX_PACKET + 8).contains(&raw.len()) {
            return output;
        }
        let id = u64::from_be_bytes(raw[..8].try_into().unwrap());
        let seq = id & !PARITY;
        let base = seq & !3;
        let payload = raw.slice(8..);
        let is_parity = id & PARITY != 0;
        if is_parity {
            if seq != base || payload.len() < 2 || !self.parity.admit(base / COUNT) {
                return output;
            }
        } else {
            if payload.len() > LIMIT || !self.data.admit(seq) {
                return output;
            }
            output.push(payload.clone());
        }
        let slot = &mut self.slots[(base / COUNT % 32) as usize];
        if slot.as_ref().is_some_and(|p| p.base > base) {
            return output;
        }
        if slot.as_ref().is_none_or(|p| p.base != base) {
            *slot = Some(Pending {
                base,
                started: now,
                group: Group::default(),
            });
        }
        let p = slot.as_mut().unwrap();
        if now.saturating_duration_since(p.started) > TTL {
            return output;
        }
        let g = &mut p.group;
        if is_parity {
            g.parity = Some(payload)
        } else {
            g.data[(seq - base) as usize] = Some(payload)
        }
        if g.data.iter().flatten().count() == 3
            && let Some(parity) = g.parity.as_ref()
            && let Some(missing) = g.data.iter().position(Option::is_none)
            && let Some(recovered) = g.xor(Some(parity))
            && self.data.admit(base + missing as u64)
        {
            g.data[missing] = Some(recovered.clone());
            output.push(recovered)
        }
        output
    }
}

#[derive(Clone, Copy, Debug, Default)]
pub struct Leg {
    pub rtt_ms: u32,
    pub loss_per_mille: u32,
    pub congested: bool,
    pub down: bool,
}
impl Leg {
    fn cost(self) -> u64 {
        u64::from(self.rtt_ms)
            + u64::from(self.loss_per_mille) * 2
            + if self.congested { 500 } else { 0 }
    }
}

pub struct Dispatch {
    pub primary: usize,
    pub packet: Bytes,
    pub repair: Option<Bytes>,
}

#[derive(Default)]
pub struct Scheduler {
    group: Group,
    next: u64,
    credit: u64,
    primary: usize,
}
impl Scheduler {
    pub(crate) fn seed(&mut self, preference:usize){
        if preference<2 {self.primary=preference;}
    }
    // At most 35 extra application framing bytes per 100 original bytes.
    // One-frame credit cap prevents long idle periods accumulating a burst.
    pub fn schedule(
        &mut self,
        payload: &[u8],
        legs: [Leg; 2],
        diverse: bool,
        low_data: bool,
    ) -> Result<Dispatch> {
        if self.next >= PARITY || payload.len() > LIMIT || legs.iter().all(|l| l.down) {
            return Err("no eligible transmission".into());
        }
        let mut i = self.primary;
        let j = 1 - i;
        if legs[i].down || (!legs[j].down && legs[j].cost() + 8 < legs[i].cost()) {
            i = j
        }
        self.primary = i;
        let seq = self.next;
        self.next += 1;
        let packet = frame(seq, payload)?;
        let slot = (seq % COUNT) as usize;
        if slot == 0 {
            self.group = Group::default()
        }
        self.group.data[slot] = Some(packet.slice(8..));
        let mut repair = None;
        let other = legs[1 - i];
        if low_data || !diverse || other.down || other.congested {
            self.credit = 0;
        } else {
            self.credit =
                (self.credit + 35 * packet.len() as u64).min(100 * (MAX_PACKET + 8) as u64);
            let loss = legs[i].loss_per_mille;
            let candidate = if loss >= 80 {
                Some(packet.clone())
            } else if loss >= 5 && slot == 3 {
                let xor = self.group.xor(None).ok_or("parity encoding")?;
                Some(frame(PARITY | (seq - 3), &xor)?)
            } else {
                None
            };
            if let Some(extra) = candidate {
                let cost = 100 * extra.len() as u64;
                if cost <= self.credit {
                    self.credit -= cost;
                    repair = Some(extra)
                }
            }
        }
        Ok(Dispatch {
            primary: i,
            packet,
            repair,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn signed_preference_yields_to_local_health() {
        let mut scheduler=Scheduler::default();
        scheduler.seed(1);
        assert_eq!(scheduler.schedule(b"x",legs(),true,false).unwrap().primary,1);
        let mut degraded=legs();
        degraded[1].congested=true;
        assert_eq!(scheduler.schedule(b"x",degraded,true,false).unwrap().primary,0);
    }
    fn legs() -> [Leg; 2] {
        [Leg {
            loss_per_mille: 10,
            ..Leg::default()
        }; 2]
    }
    #[test]
    fn reorder_recovery_duplicate_and_expiry() {
        let mut scheduler = Scheduler::default();
        let data = [b"aaa".as_slice(), b"bb", b"cccc", b"d"];
        let sent = data.map(|d| scheduler.schedule(d, legs(), true, false).unwrap());
        let parity = sent[3].repair.clone().unwrap();
        for missing in 0..4 {
            let now = Instant::now();
            let mut d = Decoder::default();
            let mut got = d.receive(parity.clone(), now);
            for (i, p) in sent.iter().enumerate().rev() {
                if i != missing {
                    got.extend(d.receive(p.packet.clone(), now));
                }
            }
            assert_eq!(got.len(), 4);
            for item in data {
                assert!(got.iter().any(|x| x.as_ref() == item))
            }
            assert!(d.receive(sent[missing].packet.clone(), now).is_empty());
            assert!(d.receive(parity.clone(), now).is_empty());
        }
        let mut d = Decoder::default();
        let now = Instant::now();
        for p in &sent[..2] {
            d.receive(p.packet.clone(), now);
        }
        assert!(d.receive(parity, now).is_empty());
        assert_eq!(
            d.receive(sent[2].packet.clone(), now + Duration::from_secs(1))
                .len(),
            1
        );
    }
    #[test]
    fn budget_and_outage() {
        let mut s = Scheduler::default();
        let mut paths = legs();
        paths[0].loss_per_mille = 100;
        paths[1].loss_per_mille = 100;
        let mut total = 0;
        let mut repair = 0;
        for i in 0..100 {
            let p = s.schedule(&vec![1; i * 5], paths, true, false).unwrap();
            total += p.packet.len();
            repair += p.repair.map_or(0, |x| x.len());
            assert!(100 * repair <= 35 * total);
        }
        assert!(repair > 0);
        paths[0].down = true;
        let p = s.schedule(b"go", paths, true, false).unwrap();
        assert_eq!(p.primary, 1);
        assert!(p.repair.is_none());
        for _ in 0..10 {
            assert!(
                s.schedule(b"go", legs(), true, true)
                    .unwrap()
                    .repair
                    .is_none()
            )
        }
    }
}

