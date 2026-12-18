use super::*;
use crate::{fec::{Leg,Scheduler},multipath::frame};

fn block() -> [Bytes;5] {
    let mut s=Scheduler::default();
    let legs=[Leg{loss_per_mille:10,..Leg::default()};2];
    let mut packets=Vec::new();
    for i in 0..4 {
        let out=s.schedule(&[i;16],legs,true,false).unwrap();
        packets.push(out.packet);
        packets.extend(out.repair);
    }
    packets.try_into().unwrap()
}

fn ids(batch: Vec<Bytes>) -> Vec<u8> {
    batch.into_iter().map(|b|b[0]).collect()
}

#[test]
fn all_original_and_parity_permutations_deliver_once_in_order() {
    let packets=block();
    let now=Instant::now();
    let mut cases=0;
    for mut n in 0..120 {
        let mut order=vec![0usize,1,2,3,4];
        let mut rx=Playout::default();
        let mut decoder=Decoder::default();
        let mut got=Vec::new();
        while !order.is_empty() {
            let radix=order.len();
            let i=order.remove(n%radix);
            n/=radix;
            for _ in 0..2 {
                got.extend(ids(rx.adaptive(&mut decoder,packets[i].clone(),now,now)));
            }
        }
        assert_eq!(got,[0,1,2,3]);
        assert!(rx.deadline().is_none());
        cases+=1;
    }
    assert_eq!(cases,120);
}

#[test]
fn repair_before_but_never_at_or_after_gap_deadline() {
    let now=Instant::now();
    let packets=block();
    for offset in [HOLD-Duration::from_nanos(1),HOLD,HOLD+Duration::from_nanos(1)] {
        let mut rx=Playout::default();
        let mut decoder=Decoder::default();
        for i in [3,1,2] {
            assert!(rx.adaptive(&mut decoder,packets[i].clone(),now,now).is_empty());
        }
        let at=now+offset;
        let got=ids(rx.adaptive(&mut decoder,packets[4].clone(),at,at));
        if offset<HOLD {assert_eq!(got,[0,1,2,3]);}
        else {assert_eq!(got,[1,2,3]);}
        for p in &packets {
            assert!(rx.adaptive(&mut decoder,p.clone(),at,at).is_empty());
        }
    }
}

#[test]
fn missing_tail_expires_even_without_a_later_original() {
    let now=Instant::now();
    let packets=block();
    for ms in [99,100,101] {
        let mut rx=Playout::default();
        let mut decoder=Decoder::default();
        for p in &packets[..3] {
            assert_eq!(rx.adaptive(&mut decoder,p.clone(),now,now).len(),1);
        }
        let at=now+Duration::from_millis(ms);
        // A shard may wait in the ingress queue. Its deadline starts on admission.
        let got=rx.adaptive(&mut decoder,packets[4].clone(),now,at);
        assert_eq!(got.len(),usize::from(ms<100));
        assert!(rx.adaptive(&mut decoder,packets[4].clone(),at,at).is_empty());
    }
}

#[test]
fn multiple_holes_keep_the_oldest_deadline_and_skip_only_expired_gaps() {
    let mut rx=Playout::default();
    let start=Instant::now();
    let later=start+HOLD/2;
    assert!(rx.plain(2,Bytes::from_static(&[2]),start,start).is_empty());
    assert!(rx.plain(4,Bytes::from_static(&[4]),later,later).is_empty());
    assert!(rx.plain(1,Bytes::from_static(&[1]),later,later).is_empty());
    assert_eq!(rx.deadline(),Some(start+HOLD));
    assert_eq!(ids(rx.flush(start+HOLD)),[1,2]);
    assert_eq!(rx.deadline(),Some(later+HOLD));
    assert_eq!(ids(rx.flush(later+HOLD)),[4]);
    assert!(rx.plain(3,Bytes::new(),later+HOLD,later+HOLD).is_empty());
}

#[test]
fn replay_boundary_and_reused_repair_slot_never_rewind() {
    let mut window=crate::multipath::Window::default();
    assert!(window.admit(128));
    assert!(window.admit(1));
    assert!(!window.admit(1));
    assert!(!window.admit(0));
    let mut decoder=Decoder::default();
    let mut rx=Playout::default();
    let now=Instant::now();
    let shards=block();
    // Blocks 0 and 32 alias the same FEC slot. Old parity must neither
    // replace the new block nor manufacture a second game delivery.
    for i in [0,1,2] {
        let raw=frame(128+i,&shards[i as usize][8..]).unwrap();
        assert!(rx.adaptive(&mut decoder,raw,now,now).is_empty());
        assert!(rx.adaptive(&mut decoder,shards[4].clone(),now,now).is_empty());
    }
    let parity=frame((1u64<<63)|128,&shards[4][8..]).unwrap();
    assert!(rx.adaptive(&mut decoder,parity,now,now).is_empty());
    assert_eq!(ids(rx.flush(now+HOLD)),[0,1,2,3]);
    assert!(rx.adaptive(&mut decoder,shards[3].clone(),now+HOLD,now+HOLD).is_empty());
}

#[test]
fn pressure_and_terminal_sequences_are_bounded_without_wrap() {
    let now=Instant::now();
    let mut rx=Playout::default();
    let mut got=Vec::new();
    for i in 1..=CAP {
        got.extend(ids(rx.plain(i as u64,Bytes::from(vec![i as u8]),now,now)));
        assert!(rx.pending.len()<CAP);
    }
    assert_eq!(got,(1..=CAP as u8).collect::<Vec<_>>());
    assert!(rx.plain(0,Bytes::new(),now,now).is_empty());
    assert!(rx.plain(u64::MAX,Bytes::new(),now,now).is_empty());
    assert_eq!(rx.flush(now+HOLD),[Bytes::new()]);
    for seq in [0,u64::MAX-1,u64::MAX] {
        assert!(rx.plain(seq,Bytes::new(),now+HOLD,now+HOLD).is_empty());
    }
    let mut rx=Playout::default();
    let mut decoder=Decoder::default();
    let base=(1u64<<63)-4;
    let mut packets=block();
    for (i,p) in packets.iter_mut().enumerate() {
        let seq=if i==4 {base|(1u64<<63)} else {base+i as u64};
        *p=frame(seq,&p[8..]).unwrap();
    }
    for i in [4,2,3,0] {
        assert!(rx.adaptive(&mut decoder,packets[i].clone(),now,now).is_empty());
    }
    assert_eq!(ids(rx.flush(now+HOLD)),[0,1,2,3]);
    for p in packets {
        assert!(rx.adaptive(&mut decoder,p,now+HOLD,now+HOLD).is_empty());
    }
}
