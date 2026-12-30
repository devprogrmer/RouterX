//! Opt-in local endpoint for titles supporting a configured server address.
//! No route table changes and no arbitrary remote destination on the socket.
use crate::wfp::Gate;
use std::os::windows::io::OwnedHandle;
mod redirect;
mod booking;
use routerx_core::fec::Traffic;
use ring::{
    digest::{SHA256, digest},
    signature::{ED25519, UnparsedPublicKey},
};
use routerx_core::{
    continuity::Regions,
    grant::{Grant, Kind},
    tunnel::{self, MAX_PACKET, Result},
};
use routerx_service::{Profile, now};
use std::{
    fs,
    io::Read,
    net::{IpAddr, Ipv4Addr, Ipv6Addr, SocketAddr},
    path::{Path, PathBuf},
    thread,
    time::Duration,
};
use tokio::{
    io::AsyncWriteExt,
    net::{TcpListener, UdpSocket},
    sync::oneshot,
};

#[derive(PartialEq, Eq)]
struct Route {
    booking:Option<booking::Offer>,
    driver:Option<[u8;32]>,
    scope:Option<([u8;32],String)>,
    traffic:Traffic,
    companions:Vec<Route>,
    preferred:Option<usize>,
    revision:[u8;32],
    consent:[u8;32],
    selection:Option<[u8;32]>,
    listener: SocketAddr,
    game:SocketAddr,
    remote: SocketAddr,
    backup: Option<SocketAddr>,
    regions: Regions,
    tls_name: String,
    mode: Kind,
    fallback_after: Option<Duration>,
    probe_floor: Option<Duration>,
    expires: u64,
    identity: Profile,
}
// A renewal is one atomic file. Its signature binds both replacement proofs
// to the exact original route, including the image and fallback policy.
fn renewed_until(root:&Path,key:&[u8;32],revision:&[u8;32],base:u64,primary:&Grant,alternate:Option<&Grant>)->Option<u64>{
    let file=match fs::File::open(root.join("lease.signed")){
        Ok(file)=>file,
        Err(e) if e.kind()==std::io::ErrorKind::NotFound=>return Some(base),
        Err(_)=>return None,
    };
    let mut raw=Vec::new();
    file.take(1025).read_to_end(&mut raw).ok()?;
    verify_lease(&raw,key,revision,base,primary,alternate,now())
}

fn verify_lease(raw:&[u8],key:&[u8;32],revision:&[u8;32],base:u64,primary:&Grant,alternate:Option<&Grant>,at:u64)->Option<u64>{
    if raw.len()>1024{return None}
    let (body,sig)=raw.split_at_checked(raw.len().checked_sub(64)?)?;
    UnparsedPublicKey::new(&ED25519,key).verify(body,sig).ok()?;
    let fields=body.strip_prefix(b"routerx/windows-lease/1")?.strip_prefix(revision.as_slice())?;
    let (size,proofs)=fields.split_at_checked(2)?;
    let (first,second)=proofs.split_at_checked(u16::from_be_bytes(size.try_into().ok()?) as usize)?;
    let next=Grant::verify(first,key,at)?;
    let end=next.expires_at();
    if !primary.same_game_scope(&next) || end<=base{return None}
    if let Some(old)=alternate{
        let new=Grant::verify(second,key,at)?;
        if !old.same_game_scope(&new) || new.expires_at()!=end{return None}
    }else if !second.is_empty(){return None}
    Some(end)
}

#[test]
fn lease_requires_the_original_route_and_a_complete_live_pair(){
    use ring::signature::{Ed25519KeyPair,KeyPair};
    let signer=Ed25519KeyPair::from_seed_unchecked(&[4;32]).unwrap();
    let key=signer.public_key().as_ref().try_into().unwrap();
    let proof=|kind:&str,end:u64|{
        let mut bytes=vec![7;32];
        bytes.extend_from_slice(format!("routerx/game/1 {kind} [::1]:99 {end}").as_bytes());
        bytes.extend_from_slice(signer.sign(&bytes).as_ref());
        bytes
    };
    let primary=Grant::verify(&proof("tcp",200),&key,150).unwrap();
    let fallback=Grant::verify(&proof("tls",200),&key,150).unwrap();
    let lease=|revision:u8,first:Vec<u8>,second:Vec<u8>|{
        let mut data=b"routerx/windows-lease/1".to_vec();
        data.extend_from_slice(&[revision;32]);
        data.extend_from_slice(&(first.len() as u16).to_be_bytes());
        data.extend(first);
        data.extend(second);
        data.extend_from_slice(signer.sign(&data).as_ref());
        data
    };
    let verify=|data:&[u8]|verify_lease(data,&key,&[3;32],200,&primary,Some(&fallback),210);
    let mut valid=lease(3,proof("tcp",300),proof("tls",300));
    assert_eq!(verify(&valid),Some(300));
    assert!(verify_lease(&valid,&key,&[3;32],200,&primary,None,210).is_none());
    for n in 0..valid.len(){assert!(verify(&valid[..n]).is_none())}
    valid[0]^=1;
    assert!(verify(&valid).is_none());
    for bad in [
        lease(4,proof("tcp",300),proof("tls",300)),
        lease(3,proof("tcp",300),Vec::new()),
        lease(3,proof("tcp",300),proof("tls",299)),
        lease(3,proof("udp",300),proof("tls",300)),
        lease(3,proof("tcp",210),proof("tls",210)),
    ]{assert!(verify(&bad).is_none())}
}

fn load(root: &Path) -> Option<Route> {
    select(root,None)
}

fn reload(root:&Path,expected:&Route)->Option<Route>{
    select(root,expected.booking.as_ref().and_then(|b|b.slot))
}

fn select(root:&Path,requested:Option<usize>)->Option<Route>{
    let cert=crate::device::active(root)?;
    if root.join("regional").try_exists().ok()? {
        // The entire ordered, eligible set participates in the pipe lifetime.
        // Removal, expiry, replacement or a newly valid offer invalidates consent.
        let mut routes=std::array::from_fn(|i|booking::candidate(root,cert,Some(i)));
        let index=routerx_core::regional::choose(&routes,requested)?;
        let mut hash=ring::digest::Context::new(&SHA256);
        hash.update(b"routerx/regional-set/1");
        let mut menu=String::new();
        let mut seen=std::collections::BTreeSet::new();
        for r in routes.iter().flatten(){
            if r.selection.is_none() || r.selection!=routes[index].as_ref()?.selection{return None}
            let offer=r.booking.as_ref()?;
            let label=offer.menu.split_whitespace().skip(1).take(2).collect::<Vec<_>>();
            if !seen.insert(label){return None}
            hash.update(offer.menu.as_bytes());
            hash.update(&r.consent);
            menu.push_str(&offer.menu);
        }
        let mut chosen=routes[index].take()?;
        chosen.booking.as_mut()?.menu=menu;
        chosen.consent=hash.finish().as_ref().try_into().ok()?;
        return Some(chosen)
    }
    if requested.is_some(){return None}
    if root.join("booking.signed").try_exists().ok()? {
        return booking::candidate(root,cert,None);
    }
    signed_route(root,cert)
}

fn signed_route(root:&Path, cert:&[u8])->Option<Route> {
    let choices=root.join("choices");
    if choices.try_exists().ok()? {
        // Fixed operator priority. Never fall through to a legacy route when
        // the catalog is missing, withdrawn or has no eligible choice.
        return (0..4).find_map(|slot|bundle_routes(root,&choices.join(slot.to_string()),cert));
    }
    candidate(root,root,None,Traffic::Gameplay,cert)
}

fn bundle_routes(root:&Path,dir:&Path,cert:&[u8])->Option<Route>{
    let mut primary=candidate(root,dir,Some("gameplay"),Traffic::Gameplay,cert)?;
    let mut consent=ring::digest::Context::new(&SHA256);
    consent.update(b"routerx/windows-group/1");
    consent.update(&primary.consent);
    for (name,traffic) in [
        ("authentication",Traffic::Authentication),
        ("matchmaking",Traffic::Matchmaking),
        ("voice",Traffic::Voice),
    ] {
        let path=dir.join(name);
        if !path.try_exists().ok()? {continue}
        let other=candidate(root,&path,Some(name),traffic,cert)?;
        if other.scope!=primary.scope || other.selection!=primary.selection || other.identity!=primary.identity
            || other.driver!=primary.driver
            || std::iter::once(&primary).chain(&primary.companions).any(|r|
                r.listener.port()==other.listener.port() || r.game==other.game)
        {return None}
        consent.update(name.as_bytes());
        consent.update(&other.consent);
        primary.expires=primary.expires.min(other.expires);
        primary.companions.push(other);
    }
    if !primary.companions.is_empty(){
        primary.consent=consent.finish().as_ref().try_into().ok()?;
    }
    Some(primary)
}

fn candidate(root:&Path, bundle:&Path, required:Option<&str>,traffic:Traffic,cert:&[u8])->Option<Route>{
    use crate::inventory::read;
    let raw = read(&bundle.join("route.signed"),1023).ok()?;
    let key: [u8; 32] = read(&root.join("authority.pub"), 32).ok()?.try_into().ok()?;
    if !(130..1024).contains(&raw.len()) {
        return None;
    }
    let (body, sig) = raw.split_at(raw.len() - 64);
    UnparsedPublicKey::new(&ED25519, key)
        .verify(body, sig)
        .ok()?;
    let image = read(&root.join("image.signed"), 4096).ok()?;
    let identity = Profile::parse(&image,&key,now())?;
    let client = bundle.join("client");
    let proof = read(&client.join("game.grant"),384).ok()?;
    if &body[..32] != digest(&SHA256, &image).as_ref()
        || &body[32..64] != digest(&SHA256, &proof).as_ref()
    {
        return None;
    }
    let mut fields = std::str::from_utf8(&body[64..]).ok()?.split(' ');
    // The local family is signed independently of the relay and game.
    // Accept only a family token and construct the loopback address here.
    let version=fields.next()?;
    let local=match version {
        "routerx/windows-endpoint/1"=>IpAddr::V4(Ipv4Addr::LOCALHOST),
        "routerx/windows-endpoint/2" | "routerx/windows-endpoint/3" | "routerx/windows-endpoint/4" | "routerx/windows-endpoint/5" | "routerx/windows-redirect/1"=>match fields.next()?{
            "v4"=>IpAddr::V4(Ipv4Addr::LOCALHOST),
            "v6"=>IpAddr::V6(Ipv6Addr::LOCALHOST),
            _=>return None,
        },
        _=>return None,
    };
    let port = fields.next()?.parse().ok()?;
    let remote: SocketAddr = fields.next()?.parse().ok()?;
    let tls_name = fields.next()?.to_owned();
    let game:SocketAddr = fields.next()?.parse().ok()?;
    let expires: u64 = fields.next()?.parse().ok()?;
    let driver=if version=="routerx/windows-redirect/1" {
        let pin=crate::inventory::pin(fields.next()?)?;
        if pin==[0;32] || !redirect::eligible(local,game,remote) || required.is_none() {
            return None;
        }
        Some(pin)
    }else{None};
    // Historical proofs only establish the original scope. A live deadline
    // still requires current authorization below, including after restart.
    let original=now().min(expires.checked_sub(1)?);
    // The operator binds both modes to one authenticated relay address and
    // game. Only TCP flows may opt into TLS after a bounded QUIC probe.
    let mut probe_floor=None;
    let fallback=if matches!(version,"routerx/windows-endpoint/3"|"routerx/windows-endpoint/4"){
        let budget=fields.next()?.parse::<u64>().ok()?;
        if !(250..=3000).contains(&budget){return None}
        if version=="routerx/windows-endpoint/4" {
            let floor=fields.next()?.parse::<u64>().ok()?;
            if !(250..=budget).contains(&floor){return None}
            probe_floor=Some(Duration::from_millis(floor));
        }
        let pin=fields.next()?;
        let alternate=read(&client.join("fallback.grant"),384).ok()?;
        let actual=digest(&SHA256,&alternate);
        if pin.len()!=64 || !pin.bytes().all(|c|c.is_ascii_hexdigit()) || !pin.as_bytes().chunks_exact(2).zip(actual.as_ref()).all(|(hex,byte)|{
            std::str::from_utf8(hex).ok().and_then(|v|u8::from_str_radix(v,16).ok())==Some(*byte)
        }){return None}
        Some((Duration::from_millis(budget),Grant::verify(&alternate,&key,original)?))
    }else{None};
    let backup=match fields.next(){Some(s)=>Some(s.parse::<SocketAddr>().ok()?),None=>None};
    let regions=if version=="routerx/windows-endpoint/5" {
        backup?;
        Regions::matching(fields.next()?,[fields.next()?,fields.next()?])?
    }else{Regions::BOTH};
    if backup.is_some_and(|b|b==remote || b.port()==0 || b.ip().is_unspecified() || b.ip().is_multicast()) || fields.next().is_some()
        || port < 1024
        || remote.port() == 0
        || remote.ip().is_unspecified()
        || remote.ip().is_multicast()
        || expires > identity.expires
    {
        return None;
    }
    let grant = Grant::verify(&proof, &key, original)?;
    let peer = digest(&SHA256, cert);
    let mode = grant.mode();
    if !matches!(mode, Kind::Udp | Kind::Tcp | Kind::Adaptive | Kind::Tls)
        || (mode==Kind::Tls && driver.is_none())
        || (driver.is_some() && !(mode==Kind::Tls || (mode==Kind::Udp && remote.is_ipv4()==game.is_ipv4())))
        || (mode==Kind::Adaptive)!=backup.is_some()
        || !grant.accepts(mode, game, peer.as_ref().try_into().ok()?, expires - 1)
    {
        return None;
    }
    if let Some((_,alternate))=&fallback
        && (mode!=Kind::Tcp || !alternate.accepts(Kind::Tls,game,peer.as_ref().try_into().ok()?,expires-1))
    {return None}
    let revision=digest(&SHA256,body).as_ref().try_into().ok()?;
    let expires=renewed_until(bundle,&key,&revision,expires,&grant,fallback.as_ref().map(|(_,g)|g))?;
    if expires<=now() || expires>identity.expires{return None}
    // Redirect TCP requires both the TCP origin and dedicated TLS transport
    // in the same signed region and role. A TLS grant cannot enter QUIC.
    let catalog_mode=if mode==Kind::Tls {Kind::Tcp}else{mode};
    let binding=crate::inventory::binding(root,&identity,revision,game,catalog_mode,
        fallback.is_some() || mode==Kind::Tls,required)?;
    let (consent,selection)=binding.approval;
    Some(Route {
        booking:None,
        driver,
        scope:binding.scope,
        traffic,
        companions:Vec::new(),
        consent,
        selection,
        probe_floor,
        fallback_after:fallback.map(|(budget,_)|budget),
        preferred:grant.preference(),
        revision,
        listener:SocketAddr::new(local,port),
        game,
        remote,
        backup,
        regions,
        tls_name,
        mode,
        expires,
        identity,
    })
}

// Keep staging and finalization on the same thread with no cancellation point.
pub(crate) fn with_staged_policy<P: PartialEq, S>(
    expected: &P, reload: impl FnOnce() -> Option<P>,
    stage: impl FnOnce() -> Option<S>, finish: impl FnOnce(S, bool) -> Option<()>,
) -> Option<()> {
    let staged = stage()?;
    finish(staged, reload().as_ref() == Some(expected))
}

pub fn approval(root:&Path)->Option<(crate::inventory::Approval,String)> {
    let route=load(root)?;
    Some(((route.consent,route.selection),route.booking.map(|b|b.menu).unwrap_or_default()))
}

#[cfg(test)]
pub(crate) fn fixture_route(root: &Path) -> Option<impl PartialEq> {
    signed_route(root, b"fixture")
}

#[cfg(test)]
pub(crate) fn signed_approval(root:&Path,cert:&[u8])->Option<crate::inventory::Approval> {
    let route=signed_route(root,cert)?;
    Some((route.consent,route.selection))
}

// Keep the connection identifier process-local. Only aggregate values reach
// the desktop. A new connection resets the previous RTT observation.
#[derive(Default)]
struct Monitor {
 previous:[Option<[u64;4]>;2],
}
impl Monitor {
 fn publish(&mut self,dir:&Path,samples:[Option<[u64;4]>;2]){
  let mut report=String::new();
  for (slot,sample) in samples.iter().copied().enumerate(){
    if let Some([id,rtt,sent,lost])=sample{
      let delta=match self.previous[slot]{
       Some([prior,us,n,_]) if prior==id && sent>n => rtt.abs_diff(us) as i64,
       _=> -1,
      };
      let loss=lost.saturating_mul(10000)/sent.max(1);
      report.push_str(&format!("{slot} {rtt} {delta} {loss}\n"));
    }
  }
  self.previous=samples;
  let _=fs::write(dir.join("state/metrics"),report);
 }
}
const FLOW_LIMIT: usize = 4;
const QUEUE: usize = 16;

// The forwarding JoinSet is aborted on cancellation. Keep only the QUIC
// close path alive outside it, with no listener or game data channels.
fn on_release(
    pending: &tokio::sync::watch::Receiver<()>,
    close: impl Future<Output = ()> + Send + 'static,
) -> oneshot::Sender<()> {
    let ticket = pending.clone();
    let (guard, released) = oneshot::channel();
    tokio::spawn(async move {
        let _ = released.await;
        let _ = tokio::time::timeout(Duration::from_millis(500), close).await;
        drop(ticket);
    });
    guard
}

use routerx_core::fec::Optimization;
struct Group<'a> {
    primary:&'a Route,
    process:&'a OwnedHandle,
    batch:Option<redirect::Batch>,
    ready:tokio::sync::Barrier,
}

// Keep all non-Send WFP handles on the worker thread. Dropping this
// future closes every listener, including on a sibling setup failure.
async fn forward(dir:&Path,primary:&Route,(pid,process):(u32,OwnedHandle),pending:tokio::sync::watch::Receiver<()>,profile:(Optimization,bool))->Result<()>{
    let batch=match primary.driver {
        Some(pin)=>Some(redirect::Batch::open(dir,primary,pid,&process,pin).await?),
        None=>None,
    };
    let group=Group{primary,process:&process,batch,ready:tokio::sync::Barrier::new(1+primary.companions.len())};
    let companion=|index:usize| {
        let group=&group;
        let pending=pending.clone();
        async move {
            if let Some(route)=primary.companions.get(index){
                pump(dir,route,pid,pending,(profile.0,false),group).await?;
                return Err("companion stopped".into());
            }
            Ok::<(),Box<dyn std::error::Error + Send + Sync>>(())
        }
    };
    coordinate(pump(dir,primary,pid,pending.clone(),profile,&group), companion).await
}

// Keep all four futures scoped to this worker. An error drops every sibling
// before the caller releases the batch and its dynamic filters.
async fn coordinate<F: Future<Output = Result<()>>>(
    primary: impl Future<Output = Result<()>>,
    companion: impl Fn(usize) -> F,
) -> Result<()> {
    tokio::try_join!(primary, companion(0), companion(1), companion(2))?;
    Ok(())
}

async fn pump(dir: &Path, route: &Route, pid:u32, pending:tokio::sync::watch::Receiver<()>,(profile,compare):(Optimization,bool),group:&Group<'_>) -> Result<()> {
    if let Some(batch)=&group.batch {
        return redirect::serve(dir,route,batch,group).await
    }
    if let Some(backup)=route.backup{return adaptive(dir,route,backup,pid,profile,group).await}
    let primary=route.traffic==Traffic::Gameplay;
    let client = dir.join("client");
    let udp=route.mode==Kind::Udp;
    // Keep the QUIC association alive across lobby pauses. The relay consumes
    // transport PINGs locally and the signed route still bounds the lifetime.
    let bind=if route.remote.is_ipv4(){"0.0.0.0:0"}else{"[::]:0"};
    let fallback_after=route.fallback_after;
    use routerx_core::selection::{History,Selected,select};
    let history=History::default();
    let (mut warm,initial,server_first)=if fallback_after.is_some(){
        // For dual-authorized routes the probe is per accepted socket.
        // Never preconnect TLS because its handshake can open the origin.
        (None,None,true)
    }else{
        let pair=if udp{
            tunnel::connect_protected(route.remote,&route.tls_name,&client,
                std::net::UdpSocket::bind(bind)?).await?
        }else{
            tunnel::probe_tcp(route.remote,&route.tls_name,&client).await?
        };
        let initial=routerx_core::continuity::reading(&pair.1);
        if udp{(Some(pair),initial,false)}else{
            let explicit=tunnel::explicit_open(&pair.1)?;
            pair.1.close(0u8.into(),b"routerx/preflight");
            (None,initial,explicit)
        }
    };
    let mut warm_guard = warm.as_ref().map(|(ep,c)| {
        let (endpoint,connection) = (ep.clone(),c.clone());
        on_release(&pending,async move {
            connection.close(0u8.into(),b"routerx/disconnect");
            endpoint.wait_idle().await;
        })
    });
    let _gate = Gate::open(dir, route.listener.port(),pid)?;
    let mut monitor=Monitor::default();
    let mut timer=tokio::time::interval(Duration::from_secs(2));
    timer.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
    timer.tick().await;
    let addr = route.listener;
    let report = dir.join("state/endpoint");
    // All tasks are scoped to this gate, signed policy and user approval.
    // Sample one live connection. Never average distinct QUIC counters.
    let mut flows=tokio::task::JoinSet::<(u64, SocketAddr)>::new();
    let mut readings=std::collections::BTreeMap::<u64,Option<[u64;4]>>::new();
    let (observations,mut samples)=tokio::sync::mpsc::channel(FLOW_LIMIT*2);
    let mut serial=0u64;
    let remote=route.remote;
    let socket=if udp {Some(UdpSocket::bind(addr).await?)}else{None};
    let listener=if udp {None}else{Some(TcpListener::bind(addr).await?)};
    let mut peers=std::collections::HashMap::<SocketAddr,(u64,tokio::sync::mpsc::Sender<Vec<u8>>)>::new();
    let (out,mut replies)=tokio::sync::mpsc::channel::<(SocketAddr,u64,Vec<u8>)>(QUEUE*FLOW_LIMIT);
    let mut buf=[0u8;MAX_PACKET+1];
    let mut passive=routerx_core::routing::probe::Passive::default();
    let mut discovery=if compare && udp && profile!=Optimization::LowData{
        routerx_core::routing::probe::Plan::discover(dir,route.revision,route.game,remote,&route.tls_name)
            .zip(warm.as_ref().map(|(ep,_)|ep.clone()))
    }else{None};
    let mut survey=tokio::task::JoinSet::<routerx_core::routing::probe::DetailedReport>::new();
    let comparison=dir.join("state/comparison");
    let mut published:Option<std::time::Instant>=None;
    group.ready.wait().await;
    if reload(dir,group.primary).as_ref()!=Some(group.primary){return Err("profile changed".into())}
    if primary {
        monitor.publish(dir,[initial,None]);
        fs::write(&report, "ready")?;
    }
    loop {
        let (source,tcp,rx) = tokio::select! {
            item=async {socket.as_ref().unwrap().recv_from(&mut buf).await}, if udp => {
                let (n,peer)=item?;
                if !peer.ip().is_loopback() || n>MAX_PACKET {continue}
                if let Some((id,tx))=peers.get(&peer){
                    if tx.try_send(buf[..n].to_vec()).is_ok() && *id==1 && discovery.is_some(){passive.sent()}
                    continue
                }
                if flows.len()>=FLOW_LIMIT {continue}
                let (tx,rx)=tokio::sync::mpsc::channel::<Vec<u8>>(QUEUE);
                tx.try_send(buf[..n].to_vec())?;
                serial=serial.checked_add(1).ok_or("flow limit")?;
                if serial==1 && discovery.is_some(){passive.sent()}
                peers.insert(peer,(serial,tx));
                (peer,None,Some(rx))
            }
            item=async {listener.as_ref().unwrap().accept().await}, if !udp => {
                let (socket,peer)=item?;
                if !peer.ip().is_loopback() || flows.len()>=FLOW_LIMIT {continue}
                serial=serial.checked_add(1).ok_or("flow limit")?;
                (peer,Some(socket),None)
            }
            Some((peer,id,bytes))=replies.recv(), if udp=>{
                // Ignore delayed packets from any prior binding of this port.
                if peers.get(&peer).is_some_and(|(active,_)|*active==id){
                    socket.as_ref().unwrap().send_to(&bytes,peer).await?;
                    if id==1 && discovery.is_some()
                        && let Some(turn)=passive.response()
                        && let Some((plan,ep))=discovery.take()
                        && let Ok(direct)=std::net::UdpSocket::bind(if route.game.is_ipv4(){"0.0.0.0:0"}else{"[::]:0"})
                    {
                        survey.spawn(plan.compare_detailed(ep,direct,turn));
                    }
                }
                continue
            }
            Some(result)=survey.join_next(),if !survey.is_empty()=>{
                if let Ok(([choice,direct,relay,other,turn],[dj,dm,rj,rm,aj,am]))=result{
                    let details=dir.join("state/comparison-details");
                    let _=fs::remove_file(&details);
                    let _=fs::write(details,format!("{choice} {direct} {relay} {other} {turn} {dj} {dm} {rj} {rm} {aj} {am}\n"));
                    let _=fs::write(&comparison,format!("{choice} {direct} {relay} {other} {turn}\n"));
                    published=Some(std::time::Instant::now());
                }
                continue
            }
            Some((id,sample))=samples.recv()=>{
                if let Some(entry)=readings.get_mut(&id){*entry=sample}
                continue
            }
            Some(result)=flows.join_next(), if !flows.is_empty()=>{
                let (id,peer)=result?;
                readings.remove(&id);
                peers.remove(&peer);
                continue
            }
            _=timer.tick()=>{
                if published.is_some_and(|t|t.elapsed()>=Duration::from_secs(10)){
                    let _=fs::remove_file(&comparison);
                    let _=fs::remove_file(dir.join("state/comparison-details"));
                    published=None;
                }
                let current=if let Some((_,conn))=&warm {
                    if conn.close_reason().is_some(){return Err("relay closed".into())}
                    routerx_core::continuity::reading(conn)
                }else{readings.values().find_map(|value| *value)};
                if primary {monitor.publish(dir,[current,None]);}
                continue
            }
        };
        let id=serial;
        // Only signed v4 TCP routes authorize a variable probe budget.
        // Keep the decision fixed for the lifetime of the accepted socket.
        let history=history.clone();
        let fallback_after=if let (Some(limit),Some(floor))=(fallback_after,route.probe_floor) {
            Some(history.lock().map_err(|_|"setup history unavailable")?
                .budget(std::time::Instant::now(),limit,flows.len()).max(floor))
        }else{fallback_after};
        readings.insert(id,None);
        let first=warm.take();
        let guard=warm_guard.take();
        let pending=pending.clone();
        let name=route.tls_name.clone();
        let client=client.clone();
        let out=out.clone();
        let observations=observations.clone();
        flows.spawn(async move{
            let run=async {
                if let Some(stream)=tcp.as_ref().filter(|_| !server_first) {
                    // QUIC open_bi is invisible to the peer until the first
                    // write. Peek without consuming the game's first byte.
                    if tokio::time::timeout(Duration::from_secs(120),stream.peek(&mut [0u8;1])).await??==0 {
                        return Ok(());
                    }
                }
                let (endpoint,conn)=match (first,fallback_after) {
                    (Some(pair),_)=>pair,
                    (None,Some(budget))=>{
                        // Only elapsed setup time permits the alternate.
                        // Authentication failures and explicit refusals fail closed.
                        let probe=async {
                            let pair=tunnel::connect_open(remote,&name,&client).await?;
                            if !tunnel::explicit_open(&pair.1)?{return Err("profile mismatch".into())}
                            Ok(pair)
                        };
                        match select(&history,id,budget,probe,
                            routerx_core::stream::connect(remote,&name,&client)).await? {
                            Selected::Quic(pair)=>pair,
                            Selected::Tls(mut tls)=>{
                                let mut socket=tcp.ok_or("missing TCP flow")?;
                                socket.set_nodelay(true)?;
                                tokio::io::copy_bidirectional(&mut socket,&mut tls).await?;
                                return Ok(())
                            }
                        }
                    }
                    (None,None) if server_first=>tunnel::connect_open(remote,&name,&client).await?,
                    (None,None)=>tunnel::connect_protected(remote,&name,&client,std::net::UdpSocket::bind(bind)?).await?,
                };
                let _guard = guard.or_else(|| udp.then(|| {
                    let (endpoint,connection)=(endpoint.clone(),conn.clone());
                    on_release(&pending,async move {
                        connection.close(0u8.into(),b"routerx/disconnect");
                        endpoint.wait_idle().await;
                    })
                }));
                let forward=async{
                    if let Some(mut queue)=rx{
                        loop{
                            tokio::select!{
                                // UDP has no FIN. Reclaim abandoned slots even
                                // while QUIC keepalives continue on the wire.
                                _=tokio::time::sleep(Duration::from_secs(120))=>return Ok(()),
                                packet=queue.recv()=>{
                                    let Some(data)=packet else {return Ok(())};
                                    conn.send_datagram(data.into())?;
                                }
                                item=conn.read_datagram()=>{
                                    let data=item?;
                                    if data.len()<=MAX_PACKET{
                                        let _=out.try_send((source,id,data.to_vec()));
                                    }
                                }
                            }
                        }
                    }
                    let mut socket=tcp.ok_or("missing stream")?;
                    socket.set_nodelay(true)?;
                    let (mut send,mut recv)=tunnel::open_game_stream(&conn).await?;
                    let (mut read,mut write)=socket.split();
                    let up=async{
                        tokio::io::copy(&mut read,&mut send).await?;
                        send.shutdown().await
                    };
                    let down=async{
                        tokio::io::copy(&mut recv,&mut write).await?;
                        write.shutdown().await
                    };
                    tokio::try_join!(up,down)?;
                    Ok::<(),Box<dyn std::error::Error+Send+Sync>>(())
                };
                tokio::pin!(forward);
                let mut sample=tokio::time::interval(Duration::from_secs(2));
                sample.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
                loop{
                    tokio::select!{
                        result=&mut forward=>return result,
                        _=conn.closed()=>return Err("relay closed".into()),
                        _=sample.tick()=>{
                            let _=observations.try_send((id,routerx_core::continuity::reading(&conn)));
                        }
                    }
                }
            };
            // Failure only retires the affected socket.
            let _:Result<()>=run.await;
            (id,source)
        });
    }
}

pub struct Session {
    pid:u32,
    route: Route,
    deadline:tokio::sync::watch::Sender<u64>,
    cancel: Option<oneshot::Sender<()>>,
    worker: Option<thread::JoinHandle<()>>,
}
// A booking names one signed endpoint. An IPC profile cannot authorize
// extra probes or redundant traffic, even when the renderer is bypassed.
#[test]
fn auto_booking_checks_budget_and_local_family_before_reserving() {
    use Optimization::{Automatic,LowData};
    for unrestricted in [false,true] {
        for profile in Optimization::ALL {
            for compare in [false,true] {
                let request=(profile,compare);
                assert_eq!(session_profile(request,true,unrestricted),
                           (request==(Automatic,false)).then_some((LowData,false)));
                let expected=if request==(Automatic,false) && !unrestricted {
                    (LowData,false)
                }else{request};
                assert_eq!(session_profile(request,false,unrestricted),Some(expected));
            }
        }
    }
    assert_eq!(LowData.ceiling(),0);
    assert_eq!(Automatic.ceiling(),35);
    // Exercise the real read without assuming a runner tariff.
    let actual=session_profile((Automatic,false),false,unrestricted_network()).unwrap();
    assert!(matches!(actual,(LowData | Automatic,false)));
    for kind in [Kind::Tcp,Kind::Udp] {
        assert!(local_endpoint(kind,"127.0.0.1:0".parse().unwrap()));
        assert!(local_endpoint(kind,"[::1]:0".parse().unwrap()));
    }
    let busy=std::net::TcpListener::bind("127.0.0.1:0").unwrap();
    assert!(!local_endpoint(Kind::Tcp,busy.local_addr().unwrap()));
    assert!(!local_endpoint(Kind::Udp,"0.0.0.0:0".parse().unwrap()));
}

fn unrestricted_network()->bool{
    unsafe extern "C" { fn rx_unrestricted_network()->bool; }
    // SAFETY: the linked noexcept C ABI takes no arguments, returns a C++
    // bool and retains no references. No network identifiers enter Rust.
    unsafe { rx_unrestricted_network() }
}

fn session_profile(request:(Optimization,bool),fixed:bool,unrestricted:bool)->Option<(Optimization,bool)>{
    // An explicit signed comparison or user-selected optimization on a
    // non-booked route keeps its existing separate authorization checks.
    if request!=(Optimization::Automatic,false) {
        return (!fixed).then_some(request)
    }
    if fixed || !unrestricted {Some((Optimization::LowData,false))}else{Some(request)}
}
fn local_endpoint(mode:Kind,addr:SocketAddr)->bool{
    if !addr.ip().is_loopback(){return false}
    match mode {
        Kind::Tcp=>std::net::TcpListener::bind(addr).is_ok(),
        Kind::Udp=>std::net::UdpSocket::bind(addr).is_ok(),
        _=>false,
    }
}

impl Session {
    pub fn reconcile(current: &mut Option<Self>, root: &Path, intent: &mut Option<(u32,[u8;32])>,power:&tokio::sync::watch::Receiver<bool>,profile:(Optimization,bool),channel:Option<&crate::channel::Channel>) {
        if power.has_changed().unwrap_or(true) || *power.borrow(){*current=None;return}
        let power=power.clone();
        let pid=intent.map(|a|a.0).unwrap_or_default();
        let policy = intent.and_then(|(_,id)|select(root,channel.and_then(|c|c.slot)).filter(|r|r.consent==id));
        if let Some(s)=current.as_mut() {
            // A missing/older lease, expired worker or changed identity cannot
            // reuse queued consent. Require a new explicit connect.
            if let Some(next)=policy.as_ref()
                && s.pid==pid && s.route.consent==next.consent
                && now()<s.route.expires && next.expires>=s.route.expires
                && s.worker.as_ref().is_some_and(|w| !w.is_finished())
            {
                if next.expires>s.route.expires{
                    s.route.expires=next.expires;
                    s.deadline.send_replace(next.expires);
                }
                return;
            }
            *current=None;
            *intent=None;
            return;
        }
        *current = None;
        let Some(route) = policy else { *intent=None; return };
        let fixed=route.booking.is_some();
        let Some(profile)=session_profile(profile,fixed,unrestricted_network()) else {
            *intent=None;
            let _=fs::write(root.join("state/booking"),"denied");
            return;
        };
        // A snapshot only. The real listener must bind again after authorization.
        if fixed && !local_endpoint(route.mode,route.listener) {
            *intent=None;
            let _=fs::write(root.join("state/booking"),"unavailable");
            return;
        }
        let dir = root.to_owned();
        let (cancel, stop) = oneshot::channel();
        let (deadline,expires)=tokio::sync::watch::channel(route.expires);
        let Some(checked) = reload(root,&route).filter(|v| *v == route) else {
            *intent=None;
            return;
        };
        let Some(process)=channel.filter(|c|Some(c.target)==*intent).and_then(|c|c.game()) else {
            *intent=None;
            return;
        };
        if let Ok(worker) = thread::Builder::new()
            .name("RouterX game endpoint".into())
            .spawn(move || run(dir, checked, (pid,process), stop, power,profile,expires))
        {
            *current = Some(Self {
                pid,
                route,
                deadline,
                cancel: Some(cancel),
                worker: Some(worker),
            });
        }else{
            *intent=None;
            if route.booking.is_some(){let _=fs::write(root.join("state/booking"),"unavailable");}
        }
    }
}
fn run(dir: PathBuf, route: Route, game:(u32,OwnedHandle), stop: oneshot::Receiver<()>, mut power:tokio::sync::watch::Receiver<bool>,profile:(Optimization,bool),expires:tokio::sync::watch::Receiver<u64>) {
    if let Ok(rt) = tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
    {
        rt.block_on(async {
            if *power.borrow() || now()>=route.expires {return}
            let (drained,pending)=tokio::sync::watch::channel(());
            let mut booking=booking::Booking::default();
            tokio::select! {
            biased;
            _=stop=>{},
            _=power.changed()=>{},
            _=routerx_core::grant::until_expiry(||*expires.borrow())=>{},
            _=booking::authorized(&dir,&route,&mut booking,forward(&dir,&route,game,pending,profile))=>{}
            }
            // Drop listeners before waiting on a bounded best-effort release.
            if let Some(offer)=&route.booking{
                let _=fs::remove_file(dir.join("state/endpoint"));
                let _=fs::remove_file(dir.join("state/metrics"));
                offer.release(&dir,&route,booking).await;
            }
            // Listener and gate have dropped. Give all closing associations
            // one shared deadline before the current-thread runtime exits.
            let _=tokio::time::timeout(Duration::from_millis(600),drained.closed()).await;
        })
    }
    let _ = fs::remove_file(dir.join("state/metrics"));
    let _ = fs::remove_file(dir.join("state/comparison"));
    let _ = fs::remove_file(dir.join("state/comparison-details"));
    let _ = fs::remove_file(dir.join("state/endpoint"));
}
impl Drop for Session {
    fn drop(&mut self) {
        if let Some(cancel) = self.cancel.take() {
            let _ = cancel.send(());
        }
        if let Some(worker) = self.worker.take() {
            let _ = worker.join();
        }
    }
}
async fn adaptive(dir:&Path,route:&Route,backup:SocketAddr,pid:u32,profile:Optimization,group:&Group<'_>)->Result<()>{
 use routerx_core::{continuity::Adaptive,fec::LIMIT};
 let primary=route.traffic==Traffic::Gameplay;
 let mut client=Adaptive::regional([route.remote,backup],&route.tls_name,&dir.join("client"),route.traffic,profile,route.regions)?;
 client.initial_preference(route.preferred);
 while client.online()==0{client.next_event().await?;}
 let _gate=Gate::open(dir,route.listener.port(),pid)?;
 let socket=UdpSocket::bind(route.listener).await?;
 group.ready.wait().await;
 if reload(dir,group.primary).as_ref()!=Some(group.primary){return Err("profile changed".into())}
 let report=dir.join("state/endpoint");
 let mut status=None;
 let mut monitor=Monitor::default();
 let mut timer=tokio::time::interval(Duration::from_secs(2));
 timer.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
 let mut buf=[0;LIMIT+1];
 let mut source=None;
 loop{
 let online=client.online();
 if primary && status!=Some(online){
 fs::write(&report,["recovering","single","dual"][online])?;
 status=Some(online);
 }
 tokio::select!{
 item=socket.recv_from(&mut buf)=>{
 let(n,peer)=item?;
 if n>LIMIT || source.is_some_and(|p|p!=peer){continue}
 source=Some(peer);
 client.send(&buf[..n])?;
 }
 _=timer.tick(), if primary=>monitor.publish(dir,client.readings()),
 replies=client.next_event()=>{
 let data=replies?;
 if let Some(peer)=source{for payload in data{socket.send_to(&payload,peer).await?;}}
 }
 }
 }
}
