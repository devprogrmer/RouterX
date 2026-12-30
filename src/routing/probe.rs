//! A next-match recommendation. Never hand a probe socket to gameplay.
use quinn::{Connection,Endpoint};
use ring::{rand::{SecureRandom,SystemRandom},signature::{UnparsedPublicKey,ED25519}};
use std::{io::Read,net::SocketAddr,path::Path,time::{Duration,Instant}};
use tokio::{net::UdpSocket,time::timeout};

const N:usize=8;
const LIMIT:Duration=Duration::from_millis(250);
pub(super) type Window=[Option<u32>;N];
// 0 direct, 1 current relay, 2 alternate. All times are microseconds.
// A missing echo is never replaced with the transport's handshake RTT.
pub type Report=[i64;5];

/// Keep the original decision and attach per-path mean absolute successive
/// RTT change (microseconds) and missed echoes. -1 means unavailable.
pub type DetailedReport=(Report,[i64;6]);

fn quality(samples:[Window;3], attempted:[bool;3])->[i64;6] {
    let mut result=[-1;6];
    for (i,window) in samples.iter().enumerate() {
        if !attempted[i]{continue}
        let valid=window.map(|r|r.filter(|v|(1..=250_000).contains(v)));
        let missed=valid.iter().filter(|v|v.is_none()).count();
        result[2*i+1]=missed as i64;
        if missed==0 {
            let times=valid.map(Option::unwrap);
            result[2*i]=times.windows(2).map(|p|i64::from(p[0].abs_diff(p[1]))).sum::<i64>()/(N-1) as i64;
        }
    }
    result
}

/// One complete signed-plan comparison. Only the probe collector constructs
/// these windows. Keep them local and discard on network or policy change.
#[derive(Clone, Copy)]
pub struct Round {
    pub(super) scope:[u8;32],
    pub(super) game:SocketAddr,
    pub(super) ingress:[Option<SocketAddr>;2],
    pub(super) started:Instant,
    pub(super) ended:Instant,
    pub(super) attempted:[bool;3],
    pub(super) samples:[Window;3],
    pub(super) passive:u32,
}

pub struct Plan {
    scope:[u8;32],
    game:SocketAddr,
    primary:SocketAddr,
    alternate:Option<SocketAddr>,
    name:String,
}

impl Plan {
    /// Only the authority that signed the installed profile can opt a game
    /// into RXG1 echo. The local user must separately request comparison.
    pub fn discover(root:&Path,scope:[u8;32],game:SocketAddr,primary:SocketAddr,name:&str)->Option<Self>{
        let mut raw=Vec::new();
        std::fs::File::open(root.join("probe.signed")).ok()?.take(257).read_to_end(&mut raw).ok()?;
        let key:[u8;32]=std::fs::read(root.join("authority.pub")).ok()?.try_into().ok()?;
        Self::parse(&raw,&key,scope,game,primary,name)
    }
    fn parse(raw:&[u8],key:&[u8;32],scope:[u8;32],game:SocketAddr,primary:SocketAddr,name:&str)->Option<Self>{
        if raw.len()>256 || game.port()==0 || game.ip().is_unspecified() || game.ip().is_multicast(){return None}
        let (body,sig)=raw.split_at_checked(raw.len().checked_sub(64)?)?;
        UnparsedPublicKey::new(&ED25519,key).verify(body,sig).ok()?;
        let extra=body.strip_prefix(b"routerx/echo/1")?.strip_prefix(scope.as_slice())?;
        let alternate=if extra.is_empty(){None}else{
            let addr:SocketAddr=std::str::from_utf8(extra).ok()?.parse().ok()?;
            if addr==primary || addr==game || addr.port()==0 || addr.ip().is_unspecified() ||
                addr.ip().is_multicast() || addr.is_ipv4()!=primary.is_ipv4(){return None}
            Some(addr)
        };
        Some(Self{scope,game,primary,alternate,name:name.to_owned()})
    }

    pub async fn compare(self,ep:Endpoint,socket:std::net::UdpSocket,passive:u32)->Report{
        self.compare_detailed(ep,socket,passive).await.0
    }

    pub async fn compare_detailed(self,ep:Endpoint,socket:std::net::UdpSocket,passive:u32)->DetailedReport {
        match self.measure(ep,socket,passive).await {
            Some(round)=>(decide(round.samples,passive),quality(round.samples,round.attempted)),
            None=>([0,-1,-1,-1,i64::from(passive)],[-1;6]),
        }
    }

    /// Same consent, approved endpoints and probe budget as compare.
    pub async fn measure(self,ep:Endpoint,socket:std::net::UdpSocket,passive:u32)->Option<Round>{
        let started=Instant::now();
        let wall=std::time::SystemTime::now();
        let stale=||started.elapsed()>Duration::from_secs(5) ||
            wall.elapsed().unwrap_or(Duration::MAX)>Duration::from_secs(5);
        let links=Links({
            let endpoint=&ep;
            let name=&self.name;
            let dial=|addr:Option<SocketAddr>|async move{
                timeout(Duration::from_millis(1400),endpoint.connect(addr?,name).ok()?).await.ok()?.ok()
            };
            let (a,b)=tokio::join!(dial(Some(self.primary)),dial(self.alternate));
            [a,b]
        });
        if links.0.iter().all(Option::is_none){return None}
        socket.set_nonblocking(true).ok()?;
        let direct=UdpSocket::from_std(socket).ok()?;
        direct.connect(self.game).await.ok()?;
        let [mut baseline,mut primary,mut alternate]=[[None;N];3];
        let rng=SystemRandom::new();
        for (index,((direct_slot,primary_slot),alternate_slot)) in baseline.iter_mut()
            .zip(&mut primary).zip(&mut alternate).enumerate(){
            if stale(){return None}
            let mut tags=[[0u8;20];3];
            for tag in &mut tags{
                tag[..4].copy_from_slice(b"RXG1");
                rng.fill(&mut tag[4..]).ok()?;
            }
            let (d,a,b)=tokio::join!(
                echo(&direct,&tags[0]),via(links.0[0].as_ref(),&tags[1]),via(links.0[1].as_ref(),&tags[2])
            );
            *direct_slot=d;
            *primary_slot=a;
            *alternate_slot=b;
            if index+1<N{tokio::time::sleep(Duration::from_millis(60)).await}
        }
        if stale(){return None}
        Some(Round{attempted:[true,links.0[0].is_some(),links.0[1].is_some()],scope:self.scope,game:self.game,ingress:[Some(self.primary),self.alternate],started,ended:Instant::now(),samples:[baseline,primary,alternate],passive})
    }
}
struct Links([Option<Connection>;2]);
impl Links{
    fn close(&mut self){
        for c in self.0.iter_mut().filter_map(Option::take){c.close(0u8.into(),b"routerx/disconnect")}
    }
}
impl Drop for Links{fn drop(&mut self){self.close()}}

async fn echo(socket:&UdpSocket,tag:&[u8;20])->Option<u32>{
    timeout(LIMIT,async{
        let start=Instant::now();
        socket.send(tag).await.ok()?;
        let mut reply=[0;21];
        let n=socket.recv(&mut reply).await.ok()?;
        (&reply[..n]==tag).then(||micros(start))
    }).await.ok().flatten()
}
async fn via(connection:Option<&Connection>,tag:&[u8;20])->Option<u32>{
    let c=connection?;
    timeout(LIMIT,async{
        let start=Instant::now();
        c.send_datagram(bytes::Bytes::copy_from_slice(tag)).ok()?;
        let reply=c.read_datagram().await.ok()?;
        (reply.as_ref()==tag).then(||micros(start))
    }).await.ok().flatten()
}
fn micros(t:Instant)->u32{t.elapsed().as_micros().clamp(1,1_000_000) as u32}

fn decide(samples:[Window;3],passive:u32)->Report{
    evaluate(samples,passive).0
}

// Only expose a route cost if it cleared the paired gain test.
pub(super) fn evaluate(samples:[Window;3],passive:u32)->(Report,[u32;3]){
    let mut report=[0,-1,-1,-1,i64::from(passive)];
    let mut costs=[u32::MAX;3];
    for (i,window) in samples.iter().enumerate(){
        let mut sorted=window.map(|v|v.unwrap_or(u32::MAX));
        sorted.sort_unstable();
        if sorted[N-1]>250_000 || sorted[0]==0{continue}
        let median=sorted[N/2-1].midpoint(sorted[N/2]);
        report[i+1]=i64::from(median);
        let jitter=window.windows(2).map(|p|p[0].unwrap().abs_diff(p[1].unwrap())).sum::<u32>()/(N-1) as u32;
        costs[i]=median+(sorted[N-1]-median)/4+jitter;
    }
    if report[1]<0 || passive==0 || passive>250_000{return (report,[u32::MAX;3])}
    let margin=(costs[0]/10).max(3000);
    let mut best=costs[0];
    for i in 1..=2{
        if costs[i]==u32::MAX{continue}
        // Session response time includes game processing. It can veto an
        // optimistic active estimate for the live relay, never create a win.
        let cost=if i==1{costs[i].max(passive)}else{costs[i]};
        let wins=samples[0].iter().zip(samples[i]).filter(|(d,r)|r.unwrap()+margin<d.unwrap()).count();
        if wins>=7 && cost+margin<costs[0] {
            costs[i]=cost;
            if cost<best{best=cost;report[0]=i as i64}
        }else{costs[i]=u32::MAX}
    }
    (report,costs)
}

/// Observe unambiguous single-outstanding exchanges only, without retaining
/// payloads or treating unsolicited game traffic as a response.
#[derive(Default)]
pub struct Passive{
    sent:Option<Instant>,
    ambiguous:bool,
    values:[u32;3],
    count:usize,
    last:Option<Instant>,
}
impl Passive{
    pub fn sent(&mut self){
        if self.sent.replace(Instant::now()).is_some(){self.ambiguous=true}
    }
    pub fn response(&mut self)->Option<u32>{
        let start=self.sent.take()?;
        if std::mem::take(&mut self.ambiguous) || start.elapsed()>LIMIT{
            self.count=0;
            return None
        }
        if self.last.is_some_and(|t|t.elapsed()>Duration::from_secs(3)){self.count=0}
        self.last=Some(Instant::now());
        self.values[self.count]=micros(start);
        self.count+=1;
        if self.count!=3{return None}
        self.count=0;
        self.values.sort_unstable();
        Some(self.values[1])
    }
}

#[cfg(test)]
mod tests{
    use super::*;

    #[test]
    fn compare_echo_quality_without_imputing_absence(){
        let complete=std::array::from_fn(|i|Some(1000+100*i as u32));
        let mut partial=complete;
        partial[2]=None;
        assert_eq!(quality([complete,partial,[None;N]],[true,true,false]),[100,0,-1,1,-1,-1]);
        assert_eq!(quality([[None;N];3],[true,false,true]),[-1,8,-1,-1,-1,8]);
        assert_eq!(decide([complete,complete,complete],1000)[0],0);
    }

    #[tokio::test]
    async fn stale_or_oversized_echo_is_not_a_measurement(){
        let origin=UdpSocket::bind("127.0.0.1:0").await.unwrap();
        let source=UdpSocket::bind("127.0.0.1:0").await.unwrap();
        source.connect(origin.local_addr().unwrap()).await.unwrap();
        for reply in [&[1u8;20][..],&[2u8;21][..]]{
            let responder=async{
                let mut packet=[0;21];
                let (n,peer)=origin.recv_from(&mut packet).await.unwrap();
                assert_eq!(n,20);
                origin.send_to(reply,peer).await.unwrap();
            };
            let (sample,())=tokio::join!(echo(&source,&[2;20]),responder);
            assert_eq!(sample,None)
        }
    }

    #[test]
    fn direct_on_noise_loss_outliers_or_poor_live_responses(){
        let d=[Some(50_000);N];
        let a=[Some(25_000);N];
        let missing=[None;N];
        assert_eq!(decide([d,a,missing],30_000),[1,50_000,25_000,-1,30_000]);
        assert_eq!(decide([d,a,[Some(20_000);N]],30_000)[0],2);
        assert_eq!(decide([d,a,missing],48_000)[0],0);
        for gain in 0..=5000{
            assert_eq!(decide([d,[Some(50_000-gain);N],missing],10_000)[0],0)
        }
        for (index,_) in d.iter().enumerate(){
            for bad in [None,Some(0),Some(u32::MAX),Some(230_000)]{
                let mut altered=a;
                altered[index]=bad;
                assert_eq!(decide([d,altered,missing],10_000)[0],0);
            }
            let mut lost=d;
            lost[index]=None;
            assert_eq!(decide([lost,a,missing],10_000)[0],0);
        }
    }
    #[test]
    fn discovery_is_signed_scoped_and_bounded(){
        use ring::signature::{Ed25519KeyPair,KeyPair};
        let signer=Ed25519KeyPair::from_seed_unchecked(&[3;32]).unwrap();
        let key=signer.public_key().as_ref().try_into().unwrap();
        let sign=|extra:&str|{
            let mut raw=[b"routerx/echo/1".as_slice(),&[2;32],extra.as_bytes()].concat();
            raw.extend_from_slice(signer.sign(&raw).as_ref());
            raw
        };
        let parse=|raw:&[u8],scope|Plan::parse(raw,&key,scope,"127.0.0.1:99".parse().unwrap(),"127.0.0.1:90".parse().unwrap(),"relay.test");
        let valid=sign("127.0.0.1:91");
        assert!(parse(&valid,[2;32]).unwrap().alternate.is_some());
        assert!(parse(&valid,[4;32]).is_none());
        for i in 0..valid.len(){assert!(parse(&valid[..i],[2;32]).is_none())}
        for extra in ["127.0.0.1:90","127.0.0.1:99","127.0.0.1:91,127.0.0.1:92","0.0.0.0:90","[::1]:90"]{
            assert!(parse(&sign(extra),[2;32]).is_none())
        }
    }
    #[test]
    fn passive_requires_three_distinct_exchanges(){
        let mut p=Passive::default();
        p.sent();p.sent();
        assert_eq!(p.response(),None);
        assert_eq!(p.response(),None);
        for _ in 0..2{p.sent();assert_eq!(p.response(),None)}
        p.sent=Some(Instant::now()-Duration::from_secs(1));
        assert_eq!(p.response(),None);
        for i in 1..=3{p.sent();assert_eq!(p.response().is_some(),i==3)}
    }
}
