//! Heuristic for shared impairment. Detect coincident transport losses from
//! local QUIC counters without inspecting game payloads or sending probes.
use quinn::Connection;
use std::time::{Duration, Instant};

#[derive(Default)]
pub(crate) struct Diversity {
    previous: Option<Sample>,
    affected: u16,
    both: u16,
    suppressed: Option<Instant>,
}

struct Sample {
    time: Instant,
    ids: [usize; 2],
    counters: [(u64, u64); 2],
}

impl Diversity {
    pub fn eligible(&mut self, paths: [Option<&Connection>; 2]) -> bool {
        let [Some(a), Some(b)] = paths else {
            *self = Self::default();
            return false;
        };
        if a.remote_address().ip().to_canonical() == b.remote_address().ip().to_canonical() {
            *self = Self::default();
            return false;
        }
        let now = Instant::now();
        if self.previous.as_ref().is_some_and(|p| {
            p.ids == [a.stable_id(), b.stable_id()] && now.duration_since(p.time) < Duration::from_millis(250)
        }) {
            return self.suppressed.is_none_or(|until| now >= until);
        }
        self.observe(Sample {
            time: now,
            ids: [a.stable_id(), b.stable_id()],
            counters: [a, b].map(|c| {
                let s = c.stats().path;
                (s.sent_packets, s.lost_packets)
            }),
        })
    }

    fn observe(&mut self, sample: Sample) -> bool {
        let now = sample.time;
        let ids = sample.ids;
        let counters = sample.counters;
        let Some(old) = self.previous.replace(sample) else {return true};
        if ids != old.ids || now.duration_since(old.time) > Duration::from_secs(2) {
            self.affected = 0;
            self.both = 0;
            self.suppressed = None;
            return true;
        }
        if let Some(until) = self.suppressed {
            if now < until {return false}
            // Resume on a bounded trial, without accumulating repair credit.
            self.suppressed = None;
            self.both = 0;
            self.affected = 0;
            return true;
        }
        let mut losses = [false; 2];
        for (i, loss) in losses.iter_mut().enumerate() {
            let (sent, lost) = counters[i];
            let (prior_sent, prior_lost) = old.counters[i];
            if sent <= prior_sent || lost < prior_lost {
                return true;
            }
            *loss = lost > prior_lost;
        }
        self.affected = (self.affected << 1) | u16::from(losses[0] || losses[1]);
        self.both = (self.both << 1) | u16::from(losses[0] && losses[1]);
        let affected = self.affected.count_ones();
        if affected >= 4 && self.both.count_ones() * 4 >= affected * 3 {
            self.suppressed = Some(now + Duration::from_secs(3));
            return false;
        }
        true
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn shared_loss_cools_down_without_penalizing_disjoint_losses() {
        let start = Instant::now();
        let mut shared = Diversity::default();
        let mut independent = Diversity::default();
        for tick in 0..=16u64 {
            let sample = |other| Sample{
                time: start + Duration::from_millis(250*tick),
                ids:[4,8],
                counters:[(tick*20,tick),(tick*8,other)],
            };
            assert!(independent.observe(sample(0)));
            assert_eq!(shared.observe(sample(tick)), !(4..16).contains(&tick));
        }
    }

    #[test]
    fn replacement_and_idle_reset_old_path_evidence() {
        let start=Instant::now();
        let mut paths=Diversity::default();
        for tick in 0..=4u64 {
            paths.observe(Sample{time:start+Duration::from_millis(tick*250),ids:[1,2],counters:[(tick*10,tick);2]});
        }
        assert!(paths.suppressed.is_some());
        assert!(paths.observe(Sample{time:start+Duration::from_millis(1250),ids:[1,3],counters:[(1,0);2]}));
        assert_eq!(paths.affected,0);
        assert!(paths.observe(Sample{time:start+Duration::from_secs(5),ids:[1,3],counters:[(100,10);2]}));
        assert_eq!(paths.affected,0);
    }
}
