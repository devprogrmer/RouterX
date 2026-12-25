//! Low-latency, systematic 4+1 XOR codes within authenticated datagrams.
//! Return numbered originals and single-erasure repairs to the flow's playout queue.
use crate::{
    multipath::{Window, frame},
    tunnel::{MAX_PACKET, Result},
};
use bytes::{Buf, BufMut, Bytes, BytesMut};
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
        // Replays and parity without a repair produce no output.
        let mut output = Vec::new();
        self.numbered(raw, now, now, |_, packet| {
            if output.is_empty() {
                output.reserve_exact(2);
            }
            output.push(packet);
        });
        output
    }

    pub(crate) fn numbered(&mut self, raw:Bytes, admitted:Instant, now:Instant, mut emit:impl FnMut(u64,Bytes)) {
        if !(8..=MAX_PACKET + 8).contains(&raw.len()) {
            return;
        }
        let id = u64::from_be_bytes(raw[..8].try_into().unwrap());
        let seq = id & !PARITY;
        let base = seq & !3;
        let is_parity = id & PARITY != 0;
        if is_parity {
            if seq != base || raw.len() < 10 || !self.parity.admit(base / COUNT) {
                return;
            }
        } else if raw.len() - 8 > LIMIT || !self.data.admit(seq) {
            return;
        }
        // Consume the owned header without another shared handle per frame.
        let mut payload = raw;
        payload.advance(8);
        if !is_parity {
            emit(seq,payload.clone());
        }
        let slot = &mut self.slots[(base / COUNT % 32) as usize];
        if slot.as_ref().is_some_and(|p| p.base > base) {
            return;
        }
        if slot.as_ref().is_none_or(|p| p.base != base) {
            *slot = Some(Pending {
                base,
                started: admitted,
                group: Group::default(),
            });
        }
        let p = slot.as_mut().unwrap();
        if now.saturating_duration_since(p.started) >= TTL {
            return;
        }
        let g = &mut p.group;
        if is_parity {
            g.parity = Some(payload)
        } else {
            g.data[(seq - base) as usize] = Some(payload)
        }
        if let Some(parity) = g.parity.as_ref()
            && g.data.iter().flatten().count() == 3
            && let Some(missing) = g.data.iter().position(Option::is_none)
            && let Some(recovered) = g.xor(Some(parity))
            && self.data.admit(base + missing as u64)
        {
            g.data[missing] = Some(recovered.clone());
            emit(base+missing as u64,recovered)
        }
    }
}

/// Approved flow category. No inspection of game payloads is needed.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum Traffic {
    #[default]
    Gameplay,
    Voice,
    Authentication,
    Matchmaking,
}

/// Stable profile numbers shared by the desktop and authenticated feedback stream.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
#[repr(u8)]
pub enum Optimization {
    #[default]
    Automatic = 0,
    LowData = 1,
    LowestLatency = 2,
    MaximumStability = 3,
    Competitive = 4,
    Balanced = 5,
}

impl Optimization {
    pub const ALL: [Self; 6] = [Self::Automatic, Self::LowData, Self::LowestLatency,
        Self::MaximumStability, Self::Competitive, Self::Balanced];

    /// Maximum duplicate plus parity bytes per 100 framed original bytes.
    pub const fn ceiling(self) -> u64 {
        match self {
            Self::LowestLatency => 5,
            Self::MaximumStability | Self::Automatic => 35,
            Self::Competitive => 25,
            Self::Balanced => 15,
            Self::LowData => 0,
        }
    }
}

#[derive(Clone, Copy, Debug, Default)]
pub struct Leg {
    pub rtt_ms: u32,
    /// Excess ingress feedback delay and variation over the recent median.
    pub tail_us: u32,
    /// Local UDP transmit rate, including QUIC overhead.
    pub wire_kbps: u32,
    pub loss_per_mille: u32,
    pub jitter_ms: u32,
    pub spike_ms: u32,
    /// Clustered losses in the latest measurement interval.
    pub burst: u8,
    /// Estimated unused congestion window per RTT, not a link speed guarantee.
    pub available_kbps: Option<u32>,
    /// Recent instability and relay queue occupancy, in percent.
    pub instability: u8,
    pub relay_load: u8,
    pub congested: bool,
    pub down: bool,
}
impl Leg {
    pub(crate) fn restricted(self) -> bool {
        self.congested || self.relay_load >= 95 || self.available_kbps.is_some_and(|v| v < 128)
    }

    fn cost(self, class: Traffic, mode: Optimization) -> u64 {
        let (jitter, loss) = match class {
            Traffic::Voice => (5, 1),
            Traffic::Gameplay => (3, 2),
            Traffic::Authentication => (1, 4),
            Traffic::Matchmaking => (1, 3),
        };
        let priority = match mode {
            Optimization::LowestLatency => 12 * u64::from(self.rtt_ms),
            Optimization::MaximumStability => 6 * u64::from(self.loss_per_mille)
                + 4 * u64::from(self.instability) + 32 * u64::from(self.burst),
            Optimization::Competitive => 6 * u64::from(self.jitter_ms) + 3 * u64::from(self.spike_ms),
            _ => 0,
        };
        priority + 16 + u64::from(self.rtt_ms)
            + u64::from(self.tail_us)/1000
            // Bound the busy-leg bias below the minimum voluntary switch margin.
            + u64::from((self.wire_kbps / 512).min(2))
            + u64::from(self.loss_per_mille) * loss
            + u64::from(self.jitter_ms) * jitter
            + u64::from(self.spike_ms)
            + u64::from(self.burst) * 12
            + u64::from(self.instability)
            + u64::from(self.relay_load.saturating_sub(60)) * 3
            + u64::from(1024u32.saturating_sub(self.available_kbps.unwrap_or(1024))) / 16
            + if self.restricted() { 500 } else { 0 }
    }
}

pub struct Dispatch {
    pub primary: usize,
    pub packet: Bytes,
    pub repair: Option<Bytes>,
}

#[derive(Default)]
pub struct Scheduler {
    anchor: Option<usize>,
    mode: Optimization,
    group: Group,
    next: u64,
    credit: u64,
    primary: usize,
    class: Traffic,
    balance: i32,
    seeded: bool,
    group_loss: u32,
}
impl Scheduler {
    pub(crate) fn anchor(&mut self, leg:usize){ self.anchor=Some(leg); }

    pub(crate) fn scores(&self, legs:[Leg;2])->[u64;2] {
        legs.map(|p|p.cost(self.class,self.mode)*1000)
    }

    pub(crate) fn next_id(&self)->u64 { self.next }

    pub fn new(mode: Optimization, class: Traffic) -> Self {
        Self { mode, class, ..Self::default() }
    }

    pub(crate) fn configure(&mut self, mode: Optimization, class: Traffic) {
        if self.mode != mode {
            self.mode = mode;
            self.credit = 0;
            self.balance = 0;
        }
        self.set_traffic(class);
    }

    pub fn set_traffic(&mut self, class: Traffic) {
        if self.class != class {
            self.class = class;
            self.credit = 0;
            self.balance = 0;
        }
    }

    pub(crate) fn seed(&mut self, preference:usize){
        if preference<2 {self.primary=preference; self.seeded=true;}
    }

    fn choose(&mut self, legs: [Leg;2], split: bool) -> usize {
        let cost = legs.map(|p| p.cost(self.class, self.mode));
        let preferred = self.primary;
        let peer = 1-preferred;
        let seeded = std::mem::take(&mut self.seeded);
        if legs[0].down || legs[1].down {
            self.balance = 0;
            return usize::from(legs[0].down);
        }
        if legs[0].restricted() != legs[1].restricted() {
            self.balance = 0;
            return usize::from(legs[0].restricted());
        }
        let best = if cost[peer]+8 < cost[preferred] {peer} else {preferred};
        // Avoid striping across severe asymmetry or shared impairment. Otherwise
        // distribute originals by inverse cost, carrying fractional packet debt.
        if !split || seeded || cost[0].max(cost[1]) > cost[0].min(cost[1])*4 {
            self.balance = 0;
            return self.anchor.unwrap_or(best);
        }
        self.balance += ((1000 * cost[1]) / (cost[0]+cost[1])) as i32;
        if self.balance >= 500 {
            self.balance -= 1000;
            0
        } else { 1 }
    }

    fn repair_rate(&self, legs:[Leg;2], urgent:bool) -> u64 {
        if legs.iter().any(|p|p.restricted()) { return 0; }
        let mut rate = match self.class {
            Traffic::Gameplay => 35,
            Traffic::Voice => 20,
            Traffic::Authentication => 15,
            Traffic::Matchmaking => 10,
        };
        rate = rate.min(self.mode.ceiling());
        if self.mode != Optimization::MaximumStability && !urgent && legs.iter().all(|p|p.loss_per_mille < 10) { rate /= 2; }
        if legs.iter().any(|p|p.available_kbps.is_some_and(|v|v<512)) { rate /= 2; }
        if legs.iter().any(|p|p.relay_load>=75) { rate /= 2; }
        rate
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
        let split = matches!(self.mode, Optimization::Automatic | Optimization::Balanced | Optimization::MaximumStability);
        let i = self.choose(legs, split && diverse && !low_data);
        self.primary = i;
        let seq = self.next;
        self.next += 1;
        let packet = frame(seq, payload)?;
        let slot = (seq % COUNT) as usize;
        if slot == 0 {
            self.group = Group::default();
            self.group_loss = 0;
        }
        self.group.data[slot] = Some(packet.slice(8..));
        let mut repair = None;
        // A healthy final shard must not hide a lossy earlier leg.
        let current = legs[i].loss_per_mille;
        if current < 80 { self.group_loss = self.group_loss.max(current); }
        let loss = self.group_loss;
        let urgent = current >= 80 || legs[i].burst >= 2 ||
            (legs[i].spike_ms >= 50 && matches!(self.class, Traffic::Voice | Traffic::Gameplay));
        let parity = match self.mode {
            Optimization::MaximumStability => true,
            Optimization::LowestLatency | Optimization::Competitive => false,
            _ => loss >= 5,
        };
        let rate = if low_data || !diverse || legs[1-i].down || (!urgent && !parity) {
            0
        } else { self.repair_rate(legs,urgent) };
        if rate == 0 {
            self.credit = 0;
        } else {
            self.credit =
                (self.credit + rate * packet.len() as u64).min(100 * (MAX_PACKET + 8) as u64);
            let candidate = if urgent {
                Some(packet.clone())
            } else if parity && slot == 3 {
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
    fn sequence_exhaustion_cannot_enter_the_parity_namespace() {
        let mut sender=Scheduler {next:PARITY-1,..Scheduler::default()};
        let last=sender.schedule(b"last",legs(),true,true).unwrap();
        assert_eq!(&last.packet[..8],&(PARITY-1).to_be_bytes());
        assert!(sender.schedule(b"wrap",legs(),true,true).is_err());
    }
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

