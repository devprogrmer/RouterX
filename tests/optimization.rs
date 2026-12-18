use routerx_core::fec::{Decoder, Leg, Optimization, Scheduler, Traffic, LIMIT};
use std::{collections::BTreeSet, time::Instant};

#[test]
fn matched_delivery_and_byte_limits() {
    let trace: Vec<_> = (0..400u32).map(|id| {
        let mut data = vec![0; 4 + (id as usize * 317) % (LIMIT - 3)];
        data[..4].copy_from_slice(&id.to_be_bytes());
        data
    }).collect();
    // Same deterministic erasures on A for every sender, B remains usable.
    let lost = |id: usize, leg: usize| leg == 0 && id.is_multiple_of(10);
    for mode in Optimization::ALL {
        let mut results = Vec::new();
        for single in [true, false] {
            let mut scheduler = Scheduler::new(mode, Traffic::Gameplay);
            let mut decoder = Decoder::default();
            let mut seen = BTreeSet::new();
            let (mut original, mut extra) = (0, 0);
            for (id, payload) in trace.iter().enumerate() {
                let legs = [Leg {rtt_ms: 20, loss_per_mille: 100, ..Leg::default()},
                            Leg {rtt_ms: 60, down: single, ..Leg::default()}];
                let out = scheduler.schedule(payload, legs, !single, false).unwrap();
                original += out.packet.len();
                extra += out.repair.as_ref().map_or(0, |p| p.len());
                assert!(extra * 100 <= original * mode.ceiling() as usize);
                for (leg, frame) in [(out.primary, Some(out.packet)), (1-out.primary, out.repair)] {
                    if let Some(raw) = frame && !lost(id, leg) {
                        for bytes in decoder.receive(raw, Instant::now()) {
                            let seq = u32::from_be_bytes(bytes[..4].try_into().unwrap()) as usize;
                            assert_eq!(&bytes[..], trace[seq]);
                            assert!(seen.insert(seq));
                        }
                    }
                }
            }
            if single { assert_eq!((seen.len(), extra), (360, 0)); }
            results.push(seen.len());
            println!("M04 {mode:?} single={single} delivered={}/400 original={original} extra={extra}",seen.len());
        }
        assert!(results[1] > results[0]);
    }
}

#[test]
fn ceilings_under_pressure_and_profile_priorities() {
    use Optimization::*;
    assert_eq!(Optimization::ALL.map(Optimization::ceiling), [35,0,5,35,25,15]);
    for mode in Optimization::ALL {
        let mut s = Scheduler::new(mode, Traffic::Gameplay);
        let mut repairs = 0;
        let bad = Leg {burst: 2, ..Leg::default()};
        for n in 1..=200 {
            let out = s.schedule(&[1; 248], [bad;2], true, false).unwrap();
            repairs += usize::from(out.repair.is_some());
            assert!(100 * repairs <= n * mode.ceiling() as usize);
        }
        assert_eq!(repairs, 2 * mode.ceiling() as usize);
        for (class, limit) in [(Traffic::Voice,20),(Traffic::Authentication,15),(Traffic::Matchmaking,10)] {
            let mut classified = Scheduler::new(mode,class);
            let mut sent = 0;
            let cap = mode.ceiling().min(limit);
            for n in 1..=200 {
                let out = classified.schedule(&[1;248],[bad;2],true,false).unwrap();
                sent += u64::from(out.repair.is_some());
                assert!(100 * sent <= n * cap);
            }
            assert_eq!(sent, 2 * cap);
        }
        for peer in [Leg {congested:true,..bad}, Leg {relay_load:95,..bad}, Leg {down:true,..bad}] {
            let out = s.schedule(&[1], [peer,bad], true, false).unwrap();
            assert_eq!(out.primary, 1);
            assert!(out.repair.is_none());
        }
        assert!(s.schedule(&[1], [bad;2], false, false).unwrap().repair.is_none());
        let mut s = Scheduler::new(mode, Traffic::Gameplay);
        let mut parity = 0;
        for _ in 0..8 {
            parity += usize::from(s.schedule(&[0;64], [Leg::default();2], true, false).unwrap().repair.is_some());
        }
        assert_eq!(parity, if mode == MaximumStability {2} else {0});
    }
    let legs = [Leg {rtt_ms:10,jitter_ms:12,..Leg::default()},Leg {rtt_ms:45,..Leg::default()}];
    for (mode, index) in [(LowestLatency,0),(Competitive,1)] {
        let mut s = Scheduler::new(mode,Traffic::Gameplay);
        for _ in 0..16 {assert_eq!(s.schedule(&[1],legs,true,false).unwrap().primary,index);}
    }
}
