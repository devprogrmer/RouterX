//! One bounded measurement window per QUIC connection. No active probes.
use crate::{fec::Leg, tunnel::MAX_PACKET};
use quinn::Connection;
use std::time::{Duration, Instant};

#[derive(Clone, Copy)]
struct Sample {
    id: usize,
    at: Instant,
    rtt: u32,
    sent: u64,
    lost: u64,
    bytes: u64,
    window: u64,
    congestion: u64,
}

#[derive(Default)]
pub(crate) struct History {
    previous: Option<Sample>,
    baseline: u32,
    latest: Leg,
}

impl History {
    pub(crate) fn measure(&mut self, path: Option<&Connection>, load: u8) -> Leg {
        let Some(c) = path.filter(|c| c.close_reason().is_none()) else {
            *self = Self::default();
            return Leg { down: true, ..Leg::default() };
        };
        let now = Instant::now();
        if self.previous.is_none_or(|s| s.id != c.stable_id()
            || now.duration_since(s.at) >= Duration::from_millis(200)) {
            let stats = c.stats();
            self.observe(Sample {
                id: c.stable_id(), at: now,
                rtt: stats.path.rtt.as_millis().min(60_000) as u32,
                sent: stats.path.sent_packets, lost: stats.path.lost_packets,
                bytes: stats.udp_tx.bytes, window: stats.path.cwnd,
                congestion: stats.path.congestion_events,
            });
        }
        let mut leg = self.latest;
        leg.congested |= c.datagram_send_buffer_space() < 2 * MAX_PACKET;
        leg.relay_load = load;
        leg
    }

    fn observe(&mut self, s: Sample) {
        let Some(old) = self.previous.replace(s).filter(|old|
            old.id == s.id && s.at.duration_since(old.at) <= Duration::from_secs(2)
            && s.sent >= old.sent && s.lost >= old.lost && s.bytes >= old.bytes
        ) else {
            self.baseline = s.rtt;
            self.latest = Leg { rtt_ms:s.rtt, ..Leg::default() };
            return;
        };
        let elapsed = s.at.duration_since(old.at).as_millis().max(1) as u64;
        let lost = s.lost - old.lost;
        let loss = (lost.saturating_mul(1000) / (s.sent-old.sent).max(1)).min(1000) as u32;
        let delta = s.rtt.abs_diff(old.rtt);
        let spike = s.rtt.saturating_sub(self.baseline);
        self.baseline = (7*self.baseline + s.rtt)/8;
        let congested = s.congestion > old.congestion;
        let cost = (delta + spike + loss + 50*u32::from(congested)).min(100);
        // Bytes/ms * 8 = kbit/s. Subtract measured sends from the current
        // congestion-window estimate, keeping exhausted distinct from unknown.
        let ceiling = s.window.saturating_mul(8)/u64::from(s.rtt.max(1));
        let used = (s.bytes-old.bytes).saturating_mul(8)/elapsed;
        self.latest = Leg {
            wire_kbps:used.min(u64::from(u32::MAX)) as u32,
            rtt_ms:s.rtt, jitter_ms:(self.latest.jitter_ms*3 + delta)/4,
            spike_ms:spike, burst:lost.min(255) as u8,
            loss_per_mille:(self.latest.loss_per_mille + 3*loss)/4,
            instability:((u32::from(self.latest.instability)*7 + cost)/8) as u8,
            available_kbps:Some(ceiling.saturating_sub(used).min(u64::from(u32::MAX)) as u32),
            congested, ..Leg::default()
        };
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn clustered_loss_spike_capacity_decay_and_identity_reset() {
        let base=Sample{id:1,at:Instant::now(),rtt:20,sent:100,lost:0,bytes:1024,window:12000,congestion:0};
        let mut h=History::default();
        h.observe(base);
        let spike=Sample{at:base.at+Duration::from_millis(200),rtt:100,sent:120,lost:3,
            bytes:26024,congestion:1,..base};
        h.observe(spike);
        let leg=h.latest;
        assert_eq!((leg.jitter_ms,leg.spike_ms,leg.burst),(20,80,3));
        assert_eq!(leg.available_kbps,Some(0));
        assert_eq!(leg.wire_kbps,1000);
        assert!(leg.congested && leg.loss_per_mille>80 && leg.instability>0);
        let mut next=spike;
        for _ in 0..32 {
            next.at+=Duration::from_millis(200);
            next.sent+=10;
            next.rtt=20;
            h.observe(next);
        }
        assert_eq!(h.latest.available_kbps,Some(4800));
        assert_eq!((h.latest.loss_per_mille,h.latest.instability),(0,0));
        h.observe(Sample{id:2,..next});
        assert_eq!(h.latest.available_kbps,None);
        assert_eq!(h.latest.wire_kbps,0);
        h.observe(Sample{at:next.at+Duration::from_secs(3),lost:900,id:2,..next});
        assert_eq!(h.latest.burst,0);
    }
}
