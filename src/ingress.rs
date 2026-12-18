//! A busy path cannot consume its sibling's share of the game queue.
//! Keep control events out of the data budget. QUIC owns wire pacing.
use crate::tunnel::MAX_PACKET;
use bytes::Bytes;
use std::sync::Arc;
use tokio::sync::{OwnedSemaphorePermit, Semaphore, mpsc};

const PER_LEG: usize = 32;
pub(crate) const DATA_SLOTS: usize = PER_LEG * 2;

pub(crate) struct Queued {
    pub(crate) packet: Bytes,
    pub(crate) admitted: std::time::Instant,
    _slot: OwnedSemaphorePermit,
}

pub(crate) struct Budget {
    slots: Arc<Semaphore>,
    dropped: u64,
}

impl Budget {
    pub(crate) fn load(&self) -> u8 {
        ((PER_LEG - self.slots.available_permits()) * 100 / PER_LEG) as u8
    }
    pub(crate) fn new() -> Self {
        Self { slots: Arc::new(Semaphore::new(PER_LEG)), dropped: 0 }
    }

    // Both paths share a FIFO for replay ordering. During a transient
    // overload drop the offered datagram, never the authenticated link.
    pub(crate) async fn offer<T>(
        &mut self,
        tx: &mpsc::Sender<T>,
        packet: Bytes,
        wrap: impl FnOnce(Queued) -> T,
    ) -> Result<(), &'static str> {
        if !(8..=MAX_PACKET + 8).contains(&packet.len()) {
            return Err("invalid multipath frame length");
        }
        if tx.is_closed() { return Err("receiver closed"); }
        if let Ok(slot) = self.slots.clone().try_acquire_owned() {
            match tx.try_send(wrap(Queued {packet, admitted:std::time::Instant::now(), _slot: slot})) {
                Ok(()) => return Ok(()),
                Err(mpsc::error::TrySendError::Closed(_)) => return Err("receiver closed"),
                Err(mpsc::error::TrySendError::Full(_)) => {}
            }
        }
        self.dropped = self.dropped.saturating_add(1);
        if self.dropped.is_power_of_two() {
            eprintln!("multipath queue drops {}", self.dropped);
        }
        // A ready QUIC receive buffer can otherwise monopolize a worker.
        tokio::task::yield_now().await;
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::convert::identity;

    #[tokio::test]
    async fn stalled_consumer_preserves_peer_space_then_recovers() {
        let (tx, mut rx) = mpsc::channel(DATA_SLOTS);
        let mut busy = Budget::new();
        let mut quiet = Budget::new();
        for id in 0..1024_u64 {
            busy.offer(&tx, Bytes::copy_from_slice(&id.to_be_bytes()), identity).await.unwrap();
        }
        assert_eq!(busy.dropped, 1024 - PER_LEG as u64);
        assert_eq!(tx.capacity(), PER_LEG);
        for _ in 0..PER_LEG {
            quiet.offer(&tx, Bytes::from_static(b"priority"), identity).await.unwrap();
        }
        assert_eq!(quiet.dropped, 0);
        assert_eq!(tx.capacity(), 0);
        for id in 0..PER_LEG as u64 {
            assert_eq!(rx.recv().await.unwrap().packet.as_ref(), &id.to_be_bytes());
        }
        busy.offer(&tx, Bytes::from_static(b"restored"), identity).await.unwrap();
        for _ in 0..PER_LEG {
            assert_eq!(rx.recv().await.unwrap().packet.as_ref(), b"priority");
        }
        assert_eq!(rx.recv().await.unwrap().packet.as_ref(), b"restored");
        assert_eq!(busy.slots.available_permits(), PER_LEG);
        assert_eq!(quiet.slots.available_permits(), PER_LEG);
        assert!(busy.offer(&tx, Bytes::new(), identity).await.is_err());
        drop(rx);
        assert!(busy.offer(&tx, Bytes::from_static(b"shutdown"), identity).await.is_err());
    }

    #[tokio::test]
    async fn queue_full_and_cancel_release_every_permit() {
        let (tx,rx)=mpsc::channel(1);
        let mut leg=Budget::new();
        for _ in 0..2 {
            leg.offer(&tx, Bytes::from(vec![0; MAX_PACKET+8]), identity).await.unwrap();
        }
        assert_eq!(leg.dropped,1);
        assert_eq!(leg.slots.available_permits(),PER_LEG-1);
        drop(rx);
        assert_eq!(leg.slots.available_permits(),PER_LEG);
        assert!(leg.offer(&tx, Bytes::from(vec![0; MAX_PACKET+9]), identity).await.is_err());
    }
}
