//! Deterministic application byte accounting. Excludes QUIC, IP and control frames.
use routerx_core::fec::{Leg, Scheduler, Traffic, LIMIT};

const COUNT: usize = 400;

#[derive(Default, Debug)]
struct Totals {
    originals: usize,
    duplicate: usize,
    parity: usize,
    sent: [usize; 2],
}

fn trial(class: Traffic, legs: [Leg; 2], diverse: bool, economy: bool, size: usize) -> Totals {
    let mut scheduler = Scheduler::default();
    scheduler.set_traffic(class);
    let mut t = Totals::default();
    let payload = vec![0x34; size];
    for _ in 0..COUNT {
        let out = scheduler.schedule(&payload, legs, diverse, economy).unwrap();
        t.sent[out.primary] += 1;
        t.originals += out.packet.len();
        if let Some(extra) = out.repair {
            if extra == out.packet {
                t.duplicate += extra.len();
            } else {
                assert_ne!(extra[0] & 128, 0);
                assert_eq!(extra.len(), size + 10);
                t.parity += extra.len();
            }
        }
        assert!(100 * (t.duplicate + t.parity) <= 35 * t.originals);
    }
    t
}

#[test]
fn weighted_share_responds_to_each_signal_and_recovers() {
    let base = Leg { rtt_ms: 20, ..Leg::default() };
    let mut s = Scheduler::default();
    for worse in [
        Leg { jitter_ms: 18, ..base }, Leg { burst: 3, ..base },
        Leg { spike_ms: 65, ..base }, Leg { available_kbps: Some(180), ..base },
        Leg { congested: true, ..base }, Leg { instability: 70, ..base },
        Leg { relay_load: 86, ..base }, Leg { loss_per_mille: 17, ..base },
        Leg { rtt_ms: 55, ..base }, Leg { down: true, ..base },
    ] {
        for (pair, bad) in [([worse,base],0),([base,worse],1)] {
            let count = (0..100).filter(|_| {
                s.schedule(b"input",pair,true,false).unwrap().primary == bad
            }).count();
            assert!(count < 40, "{worse:?} sent {count}");
            if worse.congested || worse.down { assert_eq!(count,0); }
        }
        let restored = (0..100).filter(|_| {
            s.schedule(b"input",[base;2],true,false).unwrap().primary == 0
        }).count();
        assert_eq!(restored,50);
    }
    let mildly_worse = Leg { jitter_ms: 6, ..base };
    let gameplay = trial(Traffic::Gameplay,[base,mildly_worse],true,false,64);
    let voice = trial(Traffic::Voice,[base,mildly_worse],true,false,64);
    assert!(voice.sent[1] < gameplay.sent[1] && voice.sent[1] > 0);
}

#[test]
fn transitions_do_not_bank_repairs_or_strand_asymmetric_groups() {
    let mut scheduler = Scheduler::default();
    let healthy = Leg { rtt_ms: 30, ..Leg::default() };
    let mild = Leg { loss_per_mille: 10, ..healthy };
    let mut parity = 0;
    for _ in 0..400 {
        let dispatch=scheduler.schedule(&[1;64],[mild,healthy],true,false).unwrap();
        if let Some(extra)=dispatch.repair {
            assert_ne!(extra[0]&128,0);
            parity+=1;
        }
    }
    assert!(parity>0);
    let spike=Leg{spike_ms:70,..healthy};
    for _ in 0..100 {
        assert!(scheduler.schedule(&[1;64],[spike;2],false,false).unwrap().repair.is_none());
    }
    assert!(scheduler.schedule(&[1;64],[spike;2],true,false).unwrap().repair.is_none());
    let a=trial(Traffic::Voice,[spike;2],true,false,64);
    let b=trial(Traffic::Matchmaking,[spike;2],true,false,64);
    assert!(a.duplicate>0 && b.duplicate==0);
    assert!(scheduler.schedule(b"x",[Leg{down:true,..healthy};2],true,false).is_err());
}

#[test]
fn repair_pressure_matrix() {
    for size in [64,256,LIMIT] {
        for class in [Traffic::Gameplay, Traffic::Voice, Traffic::Authentication, Traffic::Matchmaking] {
            for (name,loss,burst) in [("isolated",25,0),("burst",25,3),("severe",100,0)] {
                let base = Leg { rtt_ms: 20, loss_per_mille: loss, burst, ..Leg::default() };
                let mut baseline = 0;
                for (case,leg) in [
                    ("normal",base), ("limited",Leg { available_kbps: Some(300), ..base }),
                    ("busy",Leg { relay_load: 85, ..base }),
                    ("saturated",Leg { relay_load: 97, ..base }),
                    ("exhausted",Leg { available_kbps: Some(0), ..base }),
                    ("congested",Leg { congested: true, ..base }),
                    ("shared",base),("economy",base),
                ] {
                    let t = trial(class,[leg;2],case!="shared",case=="economy",size);
                    let extra = t.duplicate+t.parity;
                    match case {
                        "normal" => {
                            baseline = extra;
                            assert!(extra>0);
                            assert_eq!(t.duplicate==0,name=="isolated");
                            assert_eq!(t.parity>0,name=="isolated");
                        }
                        "limited"|"busy" => assert!(extra>0 && extra<baseline,"{class:?} {case} {t:?}"),
                        _ => assert_eq!(extra,0),
                    }
                    println!("M02 {size} {class:?} {name} {case} original={} dup={} fec={}",t.originals,t.duplicate,t.parity);
                }
            }
        }
    }
}
