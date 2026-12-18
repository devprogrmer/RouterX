//! One playout cursor per signed flow direction, independent of leg changes.
use crate::fec::Decoder;
use bytes::Bytes;
use std::{collections::BTreeMap,time::{Duration,Instant}};

const HOLD: Duration = Duration::from_millis(20);
const CAP: usize = 32;

#[derive(Default)]
pub(crate) struct Playout {
    // One past u64::MAX represents exhaustion, never sequence zero.
    next: u128,
    pending: BTreeMap<u64,(Instant,Bytes)>,
}

impl Playout {
    pub(crate) fn deadline(&self) -> Option<Instant> {
        self.pending.values().map(|(due,_)|*due).min()
    }

    fn drain(&mut self, now:Instant, out:&mut Vec<Bytes>) {
        // Release through the highest overdue sequence. A later arrival with
        // a lower sequence must not postpone any existing deadline.
        let through=self.pending.iter().rev()
            .find_map(|(&seq,(due,_))|(*due<=now).then_some(seq));
        while let Some((&seq,_))=self.pending.first_key_value() {
            if u128::from(seq)>self.next && self.pending.len()<CAP
                && through.is_none_or(|last|seq>last) {break;}
            let (_,(_,packet))=self.pending.pop_first().unwrap();
            out.push(packet);
            self.next=u128::from(seq)+1;
        }
    }

    pub(crate) fn flush(&mut self, now:Instant) -> Vec<Bytes> {
        let mut out=Vec::new();
        self.drain(now,&mut out);
        out
    }

    fn admit(&mut self, seq:u64, payload:Bytes, at:Instant, out:&mut Vec<Bytes>) {
        let position=u128::from(seq);
        if position<self.next {return;}
        if position==self.next {
            self.next+=1;
            out.push(payload);
        } else {
            // A single decode can supply two shards. If the first filled
            // the queue, release the smaller head before storing the second.
            if self.pending.len()==CAP {
                if self.pending.first_key_value().is_some_and(|(&first,_)|seq<first) {
                    self.next=position+1;
                    out.push(payload);
                    return;
                }
                let (head,(_,body))=self.pending.pop_first().unwrap();
                self.next=u128::from(head)+1;
                out.push(body);
            }
            self.pending.entry(seq).or_insert((at+HOLD,payload));
        }
    }

    pub(crate) fn plain(&mut self, seq:u64, payload:Bytes, at:Instant, now:Instant) -> Vec<Bytes> {
        let mut out=self.flush(now);
        self.admit(seq,payload,at,&mut out);
        self.drain(now,&mut out);
        out
    }

    pub(crate) fn adaptive(&mut self, decoder:&mut Decoder, packet:Bytes, at:Instant, now:Instant) -> Vec<Bytes> {
        let mut out=self.flush(now);
        decoder.numbered(packet,at,now,|seq,body|self.admit(seq,body,at,&mut out));
        self.drain(now,&mut out);
        out
    }
}

pub(crate) async fn wait(due:Option<Instant>) {
    match due {
        Some(at)=>tokio::time::sleep_until(at.into()).await,
        None=>std::future::pending().await,
    }
}

#[cfg(test)]
#[path = "order_tests.rs"]
mod tests;
