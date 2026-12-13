//! Reproducible cost and correctness of RouterX application framing.
//! No socket, cipher, OS routing or ISP costs are represented here.
use routerx_core::fec::{Decoder, Leg, Scheduler, LIMIT};
use std::time::{Duration, Instant};

const GROUPS: usize = 10_000;
const COUNT: usize = GROUPS * 4;

fn scenario(bytes: usize, mode: &str) {
    let mut encoder = Scheduler::default();
    let mut decoder = Decoder::default();
    let legs = [
        Leg { rtt_ms: 24, loss_per_mille: 63, ..Leg::default() },
        Leg { rtt_ms: 50, loss_per_mille: 63, ..Leg::default() },
    ];
    let mut raw = 0usize;
    let mut repairs = 0usize;
    let mut seen = vec![false; COUNT];
    let mut seed = 0x726f7574_u32;
    let mut timings = Vec::with_capacity(GROUPS);
    let mut payload = vec![0x5a; bytes];
    let mut network_clock = Instant::now();
    for group in 0..GROUPS {
        seed = seed.wrapping_mul(1664525).wrapping_add(1013904223);
        let missing = (seed >> 30) as usize;
        let lost = group % 4 == 0;
        network_clock += Duration::from_millis(4);
        let start = Instant::now();
        let data = std::array::from_fn::<_, 4, _>(|slot| {
            let id = (group * 4 + slot) as u64;
            payload[..8].copy_from_slice(&id.to_be_bytes());
            let frame = encoder.schedule(&payload, legs, mode != "shared", mode == "economy").unwrap();
            raw += frame.packet.len();
            frame
        });
        let mut accept = |packet| {
            for body in decoder.receive(packet, network_clock) {
                let id = u64::from_be_bytes(body[..8].try_into().unwrap()) as usize;
                assert_eq!(id / 4, group);
                assert_eq!(body.len(), bytes);
                assert!(body[8..].iter().all(|v| *v == 0x5a));
                assert!(!std::mem::replace(&mut seen[id], true), "duplicate");
            }
        };
        // One of four groups loses exactly one systematic frame. Deliver the
        // repair first, reorder originals and deliberately replay a survivor.
        if let Some(repair) = &data[3].repair {
            repairs += repair.len();
            if !(mode == "correlated" && lost) {
                accept(repair.clone());
            }
        }
        for i in [3, 0, 2, 1, 2] {
            if !lost || i != missing {
                accept(data[i].packet.clone());
            }
        }
        timings.push(start.elapsed().as_nanos());
    }
    let delivered = seen.into_iter().filter(|v| *v).count();
    let expected = if mode == "diverse" { COUNT } else { COUNT - GROUPS / 4 };
    assert_eq!(delivered, expected);
    assert!(repairs * 100 <= raw * 35);
    if matches!(mode, "shared" | "economy") {
        assert_eq!(repairs, 0);
    }
    timings.sort_unstable();
    println!("| {mode} | {bytes} | {delivered}/{COUNT} | {raw} | {repairs} | {} | {} | {} |",
        timings[GROUPS / 2], timings[GROUPS * 95 / 100], timings[GROUPS * 99 / 100]);
}

fn main() {
    println!("## Synthetic application framing and validation");
    println!("Seed 0x726f7574. One scheduled loss per 16 inputs. Timings include validation and replay checks per four-frame group. No network or encryption.\n");
    println!("| Mode | Payload B | Delivered | Framed B | Extra B | p50 ns | p95 ns | p99 ns |");
    println!("|---|---:|---:|---:|---:|---:|---:|---:|");
    for size in [64, 256, LIMIT] {
        for mode in ["economy", "shared", "correlated", "diverse"] {
            scenario(size, mode);
        }
    }
}
