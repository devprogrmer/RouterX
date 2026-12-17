//! A running mobile grant must charge suspended time, even across a wall
//! clock correction. The relay still checks its own signed deadline.
use std::time::{Duration, SystemTime, UNIX_EPOCH};

fn boot_time() -> Option<Duration> {
    let mut stamp = std::mem::MaybeUninit::<libc::timespec>::uninit();
    // SAFETY: the aligned output is writable for one native timespec and
    // borrowed exclusively for this call. No pointer escapes the call.
    if unsafe { libc::clock_gettime(libc::CLOCK_BOOTTIME, stamp.as_mut_ptr()) } != 0 {
        return None;
    }
    // SAFETY: clock_gettime returned success and initialized both fields.
    let stamp = unsafe { stamp.assume_init() };
    let seconds = u64::try_from(stamp.tv_sec).ok()?;
    let nanos = u32::try_from(stamp.tv_nsec).ok()?;
    if nanos >= 1_000_000_000 {
        return None;
    }
    Some(Duration::new(seconds, nanos))
}

fn wall_time() -> Option<Duration> {
    SystemTime::now().duration_since(UNIX_EPOCH).ok()
}

pub(super) struct Lifetime {
    boot: Duration,
    effective: Duration,
}

impl Lifetime {
    pub(super) fn start() -> Option<Self> {
        Some(Self {
            boot: boot_time()?,
            effective: wall_time()?,
        })
    }

    fn advance(&mut self, boot: Duration, wall: Duration) -> Option<Duration> {
        let delta = boot.checked_sub(self.boot)?;
        self.effective = self.effective.checked_add(delta)?.max(wall);
        self.boot = boot;
        Some(self.effective)
    }

    pub(super) fn expired(&mut self, end: u64) -> bool {
        boot_time()
            .zip(wall_time())
            .and_then(|(boot, wall)| self.advance(boot, wall))
            .is_none_or(|now| now >= Duration::from_secs(end))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn suspend_and_clock_corrections_never_buy_more_time() {
        let ms = Duration::from_millis;
        let mut clock = Lifetime {
            boot: ms(10),
            effective: ms(100_750),
        };
        assert_eq!(clock.advance(ms(260), ms(50)), Some(ms(101_000)));
        assert_eq!(clock.advance(ms(5260), ms(500)), Some(ms(106_000)));
        assert_eq!(clock.advance(ms(5261), ms(120_000)), Some(ms(120_000)));
        assert_eq!(clock.advance(ms(5262), ms(100_000)), Some(ms(120_001)));
        assert_eq!(clock.advance(ms(5250), ms(100_000)), None);
    }

    #[test]
    fn native_clock_available_and_exact_deadline_denied() {
        let mut clock = Lifetime::start().expect("boot and wall clocks");
        assert!(!clock.expired(u64::MAX));
        assert!(clock.expired(clock.effective.as_secs()));
    }
}
