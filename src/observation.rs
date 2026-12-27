//! One transient, local control receipt. Never attach payloads or identities.
use std::sync::Mutex;
use std::time::{Duration, Instant};

#[derive(Clone, Copy, PartialEq, Eq)]
pub enum Event {
    MobileStart,
    WindowsBooking,
}

pub struct Receipt {
    pub event: Event,
    pub trace: [u8; 32],
    pub parent: [u8; 16],
}

static LAST: Mutex<Option<(Instant, Receipt)>> = Mutex::new(None);

fn parse(event: Event, headers: &[u8]) -> Option<Receipt> {
    if headers.len() > 4096 {
        return None;
    }
    let mut values = std::str::from_utf8(headers).ok()?.split("\r\n").filter_map(|line| {
        let (key, value) = line.split_once(':')?;
        key.eq_ignore_ascii_case("traceparent").then_some(value.trim())
    });
    let mut parts = values.next()?.split('-');
    if values.next().is_some() || parts.next()? != "00" {
        return None;
    }
    let trace: [u8; 32] = parts.next()?.as_bytes().try_into().ok()?;
    let parent: [u8; 16] = parts.next()?.as_bytes().try_into().ok()?;
    if parts.next()? != "01" || parts.next().is_some()
        || trace == [b'0'; 32] || parent == [b'0'; 16]
        || !trace.iter().chain(&parent).all(|b| b.is_ascii_hexdigit() && !b.is_ascii_uppercase())
    {
        return None;
    }
    Some(Receipt { event, trace, parent })
}

/// Called only after a TLS control response, never during packet handling.
pub fn received(event: Event, headers: &[u8]) {
    if let Ok(mut slot) = LAST.try_lock() {
        *slot = parse(event, headers).map(|v| (Instant::now(), v));
    }
}

/// A local diagnostic reader can consume the receipt once within 30 seconds.
pub fn take() -> Option<Receipt> {
    let (at, v) = LAST.try_lock().ok()?.take()?;
    (at.elapsed() < Duration::from_secs(30)).then_some(v)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn bounded_control_receipt() {
        let line = "Traceparent: 00-11111111111111111111111111111111-2222222222222222-01";
        for kind in [Event::MobileStart, Event::WindowsBooking] {
            received(kind, format!("HTTP/1.1 200 OK\r\n{line}\r\nETag: private").as_bytes());
            let got = take().unwrap();
            assert!(got.event == kind);
            assert_eq!(got.trace, [b'1'; 32]);
            assert_eq!(got.parent, [b'2'; 16]);
            assert!(take().is_none());
            for bad in [format!("{line}\r\n{line}"), line.replace("-01", "-00"),
                        line.replace('1', "0"), line.replace('2', "Z"), "x".repeat(4097)] {
                received(kind, bad.as_bytes());
                assert!(take().is_none());
            }
        }
        let _busy = LAST.lock().unwrap();
        received(Event::MobileStart, line.as_bytes());
    }
}
