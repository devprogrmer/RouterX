//! One managed worker serves one reservation throughout in-place renewal.
use std::sync::atomic::{AtomicU64, Ordering::Relaxed};

static UP: AtomicU64 = AtomicU64::new(0);
static DOWN: AtomicU64 = AtomicU64::new(0);

pub(crate) fn upload(n:usize){ UP.fetch_add(n as u64,Relaxed); }
pub(crate) fn download(n:usize){ DOWN.fetch_add(n as u64,Relaxed); }

pub fn snapshot()->[u8;16]{
    let mut out=[0;16];
    out[..8].copy_from_slice(&UP.load(Relaxed).to_be_bytes());
    out[8..].copy_from_slice(&DOWN.load(Relaxed).to_be_bytes());
    out
}
