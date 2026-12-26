//! Route choice for one game region and traffic class. Call once per probe round.
//! Samples are complete round trips to the same destination, never relay-only pings.
pub mod auto;
pub mod probe;

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum Path {
    Direct,
    Relay { route: u32, egress: u32 },
}

#[derive(Clone, Copy, Debug)]
pub struct Candidate {
    pub path: Path,
    pub measured_at: u64,
    pub rtt_us: [Option<u32>; 100],
    pub load_percent: u8,
    pub extra_bytes_percent: u16,
    pub compatible: bool,
    pub warm: bool,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Metrics {
    pub median: u32,
    pub p95: u32,
    pub p99: u32,
    pub jitter: u32,
    pub lost: u32,
    pub longest_burst: u32,
}

// Nearest rank over a nonempty window. Never mix ingress and game samples.
pub(crate) fn percentiles(samples: &mut [u32]) -> [u32;3] {
    samples.sort_unstable();
    [50,95,99].map(|p|samples[(samples.len()*p).div_ceil(100)-1])
}

impl Candidate {
    pub fn metrics(&self) -> Option<Metrics> {
        let mut received = [0u32; 100];
        let (mut count, mut burst, mut longest, mut delta) = (0usize, 0u32, 0u32, 0u64);
        for sample in self.rtt_us {
            match sample {
                Some(us) => {
                    if count > 0 {
                        delta += u64::from(us.abs_diff(received[count - 1]));
                    }
                    received[count] = us;
                    count += 1;
                    burst = 0;
                }
                None => {
                    burst += 1;
                    longest = longest.max(burst);
                }
            }
        }
        if count == 0 {
            return None;
        }
        let [median,p95,p99]=percentiles(&mut received[..count]);
        Some(Metrics {
            median, p95, p99,
            jitter: (delta / count.saturating_sub(1).max(1) as u64) as u32,
            lost: 100 - count as u32,
            longest_burst: longest,
        })
    }

    fn cost(&self, now: u64, low_data: bool) -> Option<u64> {
        if !self.compatible
            || now.checked_sub(self.measured_at)? > 10
            || self.load_percent >= 95
            || (low_data && self.extra_bytes_percent > 25)
        {
            return None;
        }
        let m = self.metrics()?;
        if m.lost >= 30 {
            return None;
        }
        // All terms are in microsecond equivalents. Tune only with consented field traces.
        Some(
            (u64::from(m.median) * 5 + u64::from(m.p95) * 3 + u64::from(m.p99) * 2) / 10
                + u64::from(m.jitter) * 2
                + u64::from(m.lost) * 7000
                + u64::from(m.longest_burst) * 5000
                + u64::from(self.load_percent.saturating_sub(70)) * 500
                + u64::from(self.extra_bytes_percent) * 50,
        )
    }
}

#[derive(Debug, PartialEq, Eq)]
pub enum Decision {
    Use(Path),
    Hold(Path),
    Interrupted,
    NoEvidence,
}

#[derive(Default)]
pub struct Selector {
    pending: Option<(Path, Path, u8, u64)>,
    switched: Option<u64>,
}

impl Selector {
    // Both the end-to-end route selector and same-mapping ingress trials
    // require three distinct measurements. Times are monotonic seconds.
    pub(crate) fn challenge(&mut self, now:u64, old:Path, path:Path, at:u64, score:u64, cost:u64)->bool {
        if path == old
            || cost.saturating_add(score.div_ceil(10).max(3000)) >= score
            || self.switched.is_some_and(|t| now.saturating_sub(t) < 15)
        {
            self.pending = None;
            return false;
        }
        let wins = match self.pending {
            Some((from, to, n, last))
                if from == old && to == path && at >= last && at - last <= 10 =>
            {
                n + u8::from(at > last)
            }
            _ => 1,
        };
        if wins < 3 {
            self.pending = Some((old, path, wins, at));
            return false;
        }
        self.pending = None;
        true
    }

    pub(crate) fn settle(&mut self,now:u64){
        self.pending=None;
        self.switched=Some(now);
    }

    pub(crate) fn clear_pending(&mut self){ self.pending=None; }

    pub fn choose(
        &mut self,
        now: u64,
        routes: &[Candidate],
        current: Option<Path>,
        in_match: bool,
        low_data: bool,
    ) -> Decision {
        let mut best = None;
        let mut active = None;
        let mut direct = None;
        for r in routes {
            if in_match && Some(r.path) != current {
                match (current, r.path) {
                    (Some(Path::Relay { egress: a, .. }), Path::Relay { egress: b, .. })
                        if a == b && r.warm => {}
                    _ => continue,
                }
            }
            let Some(cost) = r.cost(now, low_data) else {
                continue;
            };
            if Some(r.path) == current {
                active = Some(cost);
            }
            if r.path == Path::Direct {
                direct = Some(cost);
            }
            if best.is_none_or(|(score, _, _)| cost < score) {
                best = Some((cost, r.path, r.measured_at));
            }
        }
        let Some((cost, path, at)) = best else {
            self.pending = None;
            return if in_match {
                Decision::Interrupted
            } else {
                Decision::NoEvidence
            };
        };
        let Some(old) = current else {
            self.pending = None;
            return Decision::Use(if direct.is_some_and(|d| d <= cost + 3000) {
                Path::Direct
            } else {
                path
            });
        };
        if let Some(score) = active && !self.challenge(now,old,path,at,score,cost) {
            return Decision::Hold(old);
        }
        self.settle(now);
        Decision::Use(path)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    fn route(path: Path, us: u32) -> Candidate {
        Candidate {
            path,
            measured_at: 10,
            rtt_us: [Some(us); 100],
            load_percent: 30,
            extra_bytes_percent: 0,
            compatible: true,
            warm: true,
        }
    }
    const A: Path = Path::Relay {
        route: 1,
        egress: 1,
    };
    const B: Path = Path::Relay {
        route: 2,
        egress: 1,
    };

    #[test]
    fn prefer_direct_on_noise_and_avoid_burst_loss() {
        let mut s = Selector::default();
        let d = route(Path::Direct, 50000);
        let mut a = route(A, 48000);
        assert_eq!(
            s.choose(10, &[d, a], None, false, false),
            Decision::Use(Path::Direct)
        );
        a.rtt_us = [Some(20000); 100];
        a.rtt_us[..4].fill(None);
        assert_eq!(a.metrics().unwrap().longest_burst, 4);
        assert_eq!(
            s.choose(10, &[a, d], None, false, false),
            Decision::Use(Path::Direct)
        );
        assert_eq!(s.choose(21, &[d], None, false, false), Decision::NoEvidence);
    }
    #[test]
    fn require_fresh_rounds_and_retain_mapping() {
        let mut s = Selector::default();
        let a = route(A, 90000);
        let mut b = route(B, 50000);
        for t in [10, 10, 11] {
            b.measured_at = t;
            assert_eq!(
                s.choose(t, &[a, b], Some(A), true, false),
                Decision::Hold(A)
            );
        }
        b.measured_at = 12;
        assert_eq!(
            s.choose(12, &[a, b], Some(A), true, false),
            Decision::Use(B)
        );
        let fast = route(A, 20000);
        assert_eq!(
            s.choose(13, &[fast, b], Some(B), true, false),
            Decision::Hold(B)
        );
        assert_eq!(
            s.choose(14, &[fast], Some(B), true, false),
            Decision::Use(A)
        );
        b.warm = false;
        assert_eq!(
            s.choose(15, &[b, route(Path::Direct, 1)], Some(A), true, false),
            Decision::Interrupted
        );
        b.extra_bytes_percent = 100;
        assert_eq!(s.choose(16, &[b], None, false, true), Decision::NoEvidence);
    }
}
