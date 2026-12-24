//! One listener serves exactly one signed game grant and peer. Charge
//! attempts before spawning, even if authentication subsequently fails.
use std::time::{Duration, Instant};
use tokio::task::JoinSet;

const CAPACITY: usize = 64;
const COST: Duration = Duration::from_millis(32);
const BURST: Duration = Duration::from_millis(32 * CAPACITY as u64);

pub struct Budget {
    credit: Duration,
    last: Instant,
}

impl Default for Budget {
    fn default() -> Self {
        Self { credit: BURST, last: Instant::now() }
    }
}

impl Budget {
    pub fn admit(&mut self) -> bool {
        self.take(Instant::now())
    }

    fn take(&mut self, now: Instant) -> bool {
        self.credit = self.credit.saturating_add(now.duration_since(self.last)).min(BURST);
        self.last = now;
        if self.credit < COST {
            return false;
        }
        self.credit -= COST;
        true
    }
}

#[derive(Default)]
pub struct Sessions {
    attempts: Budget,
    tasks: JoinSet<()>,
}

impl Sessions {
    // Include completed but unreaped tasks in the bound. There is no waiter queue.
    pub fn available(&mut self) -> bool {
        while self.tasks.try_join_next().is_some() {}
        self.tasks.len() < CAPACITY && self.attempts.admit()
    }

    pub fn spawn(&mut self, flow: impl Future<Output = ()> + Send + 'static) {
        assert!(self.tasks.len() < CAPACITY);
        self.tasks.spawn(flow);
    }

    pub async fn shutdown(&mut self) {
        self.tasks.shutdown().await;
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn churn_cannot_borrow_future_capacity() {
        let mut budget = Budget::default();
        let start = budget.last;
        for round in 0..=1000 {
            let now = start + Duration::from_millis(round);
            let accepted = (0..100).filter(|_| budget.take(now)).count();
            assert_eq!(accepted, if round == 0 { 64 } else { usize::from(round % 32 == 0) });
        }
        assert_eq!((0..100).filter(|_| budget.take(start + BURST * 10)).count(), 64);
    }

    #[tokio::test]
    async fn cancellation_releases_every_owner() {
        let owner = std::sync::Arc::new(());
        let mut sessions = Sessions::default();
        for _ in 0..CAPACITY {
            assert!(sessions.available());
            let guard = owner.clone();
            sessions.spawn(async move {
                let _guard = guard;
                std::future::pending::<()>().await;
            });
        }
        sessions.attempts = Budget::default();
        assert!(!sessions.available());
        sessions.shutdown().await;
        assert_eq!(std::sync::Arc::strong_count(&owner), 1);
        assert!(sessions.available());
    }
}
