//! Opt-in local endpoint for titles supporting a configured server address.
//! No route table changes and no arbitrary remote destination on the socket.
use crate::wfp::Gate;
use ring::{
    digest::{SHA256, digest},
    signature::{ED25519, UnparsedPublicKey},
};
use routerx_core::{
    grant::{Grant, Kind},
    tunnel::{self, MAX_PACKET, Result},
};
use routerx_service::{Profile, now};
use std::{
    fs,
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
    preferred:Option<usize>,
    revision:[u8;32],
    listener: SocketAddr,
    remote: SocketAddr,
    backup: Option<SocketAddr>,
    tls_name: String,
    mode: Kind,
    expires: u64,
    identity: Profile,
}
fn load(root: &Path) -> Option<Route> {
    let identity = Profile::load(root)?;
    let raw = fs::read(root.join("route.signed")).ok()?;
    let key: [u8; 32] = fs::read(root.join("authority.pub")).ok()?.try_into().ok()?;
    if !(130..1024).contains(&raw.len()) {
        return None;
    }
    let (body, sig) = raw.split_at(raw.len() - 64);
    UnparsedPublicKey::new(&ED25519, key)
        .verify(body, sig)
        .ok()?;
    let image = fs::read(root.join("image.signed")).ok()?;
    let client = root.join("client");
    let proof = fs::read(client.join("game.grant")).ok()?;
    if &body[..32] != digest(&SHA256, &image).as_ref()
        || &body[32..64] != digest(&SHA256, &proof).as_ref()
    {
        return None;
    }
    let mut fields = std::str::from_utf8(&body[64..]).ok()?.split(' ');
    // The local family is signed independently of the relay and game.
    // Accept only a family token and construct the loopback address here.
    let local=match fields.next()? {
        "routerx/windows-endpoint/1"=>IpAddr::V4(Ipv4Addr::LOCALHOST),
        "routerx/windows-endpoint/2"=>match fields.next()?{
            "v4"=>IpAddr::V4(Ipv4Addr::LOCALHOST),
            "v6"=>IpAddr::V6(Ipv6Addr::LOCALHOST),
            _=>return None,
        },
        _=>return None,
    };
    let port = fields.next()?.parse().ok()?;
    let remote: SocketAddr = fields.next()?.parse().ok()?;
    let tls_name = fields.next()?.to_owned();
    let game = fields.next()?.parse().ok()?;
    let expires: u64 = fields.next()?.parse().ok()?;
    let backup=match fields.next(){Some(s)=>Some(s.parse::<SocketAddr>().ok()?),None=>None};
    if backup.is_some_and(|b|b==remote || b.port()==0 || b.ip().is_unspecified() || b.ip().is_multicast()) || fields.next().is_some()
        || port < 1024
        || remote.port() == 0
        || remote.ip().is_unspecified()
        || remote.ip().is_multicast()
        || expires <= now()
        || expires > identity.expires
    {
        return None;
    }
    let grant = Grant::verify(&proof, &key, now())?;
    let cert = fs::read(client.join("leaf.der")).ok()?;
    let peer = digest(&SHA256, &cert);
    let mode = grant.mode();
    if !matches!(mode, Kind::Udp | Kind::Tcp | Kind::Adaptive) || (mode==Kind::Adaptive)!=backup.is_some()
        || !grant.accepts(mode, game, peer.as_ref().try_into().ok()?, expires - 1)
    {
        return None;
    }
    Some(Route {
        preferred:grant.preference(),
        revision:digest(&SHA256,body).as_ref().try_into().ok()?,
        listener:SocketAddr::new(local,port),
        remote,
        backup,
        tls_name,
        mode,
        expires,
        identity,
    })
}

pub fn approval(root:&Path)->Option<[u8;32]> { Some(load(root)?.revision) }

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
async fn pump(dir: &Path, route: &Route, pid:u32) -> Result<()> {
    if let Some(backup)=route.backup{return adaptive(dir,route,backup,pid).await}
    let client = dir.join("client");
    let (_endpoint, conn) = tunnel::connect(route.remote, &route.tls_name, &client).await?;
    let _gate = Gate::open(dir, route.listener.port(),pid)?;
    if load(dir).as_ref() != Some(route) {
        return Err("profile changed".into());
    }
    let mut monitor=Monitor::default();
    let mut timer=tokio::time::interval(Duration::from_secs(2));
    timer.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
    let sample=|| [routerx_core::continuity::reading(&conn),None];
    timer.tick().await;
    monitor.publish(dir,sample());
    let forward=async {
    let addr = route.listener;
    let report = dir.join("state/endpoint");
    if route.mode == Kind::Udp {
        let socket = UdpSocket::bind(addr).await?;
        fs::write(&report, "ready")?;
        let mut buf = [0u8; MAX_PACKET + 1];
        let mut source = None;
        loop {
            tokio::select! {
            item=socket.recv_from(&mut buf)=>{
            let(n,peer)=item?;
            if n>MAX_PACKET || source.is_some_and(|p|p!=peer){continue}
            source=Some(peer);
            conn.send_datagram(buf[..n].to_vec().into())?;
            }
            item=conn.read_datagram()=>{
            let data=item?;
            if let Some(peer)=source && data.len()<=MAX_PACKET{
            socket.send_to(&data,peer).await?;
            }
            }
            }
        }
    }
    let listener = TcpListener::bind(addr).await?;
    fs::write(&report, "ready")?;
    let (mut socket, _) = tokio::select! {
    item=listener.accept()=>item?,
    _=conn.closed()=>return Err("relay closed".into())
    };
    socket.set_nodelay(true)?;
    let (mut send, mut recv) = conn.open_bi().await?;
    let (mut read, mut write) = socket.split();
    let up = async {
        tokio::io::copy(&mut read, &mut send).await?;
        send.shutdown().await
    };
    let down = async {
        tokio::io::copy(&mut recv, &mut write).await?;
        write.shutdown().await
    };
    tokio::try_join!(up, down)?;
    Ok::<(),Box<dyn std::error::Error+Send+Sync>>(())
    };
    tokio::pin!(forward);
    loop {
      tokio::select!{
       result=&mut forward=>return result,
       _=timer.tick()=>monitor.publish(dir,sample()),
      }
    }
}

pub struct Session {
    pid:u32,
    route: Route,
    cancel: Option<oneshot::Sender<()>>,
    worker: Option<thread::JoinHandle<()>>,
}
impl Session {
    pub fn reconcile(current: &mut Option<Self>, root: &Path, intent: Option<(u32,[u8;32])>) {
        let pid=intent.map(|a|a.0).unwrap_or_default();
        let policy = intent.and_then(|(_,id)|load(root).filter(|r|r.revision==id));
        if current.as_ref().is_some_and(|s| {
            s.pid==pid && Some(&s.route) == policy.as_ref() && s.worker.as_ref().is_some_and(|w| !w.is_finished())
        }) {
            return;
        }
        *current = None;
        let Some(route) = policy else { return };
        let dir = root.to_owned();
        let (cancel, stop) = oneshot::channel();
        let Some(checked) = load(root).filter(|v| *v == route) else {
            return;
        };
        if let Ok(worker) = thread::Builder::new()
            .name("RouterX game endpoint".into())
            .spawn(move || run(dir, checked, pid, stop))
        {
            *current = Some(Self {
                pid,
                route,
                cancel: Some(cancel),
                worker: Some(worker),
            });
        }
    }
}
fn run(dir: PathBuf, route: Route, pid:u32, stop: oneshot::Receiver<()>) {
    if let Ok(rt) = tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
    {
        rt.block_on(async {
            tokio::select! {
            _=stop=>{},
            _=tokio::time::sleep(Duration::from_secs(route.expires.saturating_sub(now())))=>{},
            _=pump(&dir,&route,pid)=>{}
            }
        })
    }
    let _ = fs::remove_file(dir.join("state/metrics"));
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
async fn adaptive(dir:&Path,route:&Route,backup:SocketAddr,pid:u32)->Result<()>{
 use routerx_core::{continuity::Adaptive,fec::LIMIT};
 let mut client=Adaptive::start([route.remote,backup],&route.tls_name,&dir.join("client"),false)?;
 client.initial_preference(route.preferred);
 while client.online()==0{client.next_event().await?;}
 let _gate=Gate::open(dir,route.listener.port(),pid)?;
 if load(dir).as_ref()!=Some(route){return Err("profile changed".into())}
 let socket=UdpSocket::bind(route.listener).await?;
 let report=dir.join("state/endpoint");
 let mut status=None;
 let mut monitor=Monitor::default();
 let mut timer=tokio::time::interval(Duration::from_secs(2));
 timer.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
 let mut buf=[0;LIMIT+1];
 let mut source=None;
 loop{
 let online=client.online();
 if status!=Some(online){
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
 _=timer.tick()=>monitor.publish(dir,client.readings()),
 replies=client.next_event()=>{
 let data=replies?;
 if let Some(peer)=source{for payload in data{socket.send_to(&payload,peer).await?;}}
 }
 }
 }
}
