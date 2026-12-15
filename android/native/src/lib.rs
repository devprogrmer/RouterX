//! JNI calls execute on a dedicated service thread. No JNIEnv or object escapes a call.
mod flow;
use flow::Flow;
use jni::{
    objects::{JObject, JString, JValue},
    sys::{jint, jstring},
    JNIEnv,
};
use routerx_core::{
    grant::{Grant, Kind},
    tunnel::{self, Result, MAX_PACKET},
};
use std::{
    fs::{self, File},
    io::{Read, Write},
    net::{SocketAddr, UdpSocket},
    os::fd::{AsRawFd, FromRawFd},
    path::{Path, PathBuf},
    time::Duration,
};
use tokio::io::unix::AsyncFd;

fn profile(dir: &Path) -> Result<String> {
    use ring::signature::{UnparsedPublicKey, ED25519};
    let raw = fs::read(dir.join("mobile.signed"))?;
    if !(65..=2048).contains(&raw.len()) {
        return Err("profile length".into());
    }
    let (body, sig) = raw.split_at(raw.len() - 64);
    UnparsedPublicKey::new(&ED25519, fs::read(dir.join("catalog.pub"))?)
        .verify(body, sig)
        .map_err(|_| "signature")?;
    let text = std::str::from_utf8(body)?;
    let fields: Vec<_> = text.split(' ').collect();
    if fields.len() != 7
        || fields[0] != "routerx/android/1"
        || fields[6].parse::<u64>()? <= Grant::now()
    {
        return Err("invalid profile".into());
    }
    let game: SocketAddr = fields[3].parse()?;
    let _: SocketAddr = fields[4].parse()?;
    if Flow::new(game).is_none() || fields[3] != game.to_string() {
        return Err("invalid origin".into());
    }
    let authority = fs::read(dir.join("authority.pub"))?
        .try_into()
        .map_err(|_| "authority")?;
    let grant = Grant::verify(&fs::read(dir.join("game.grant"))?, &authority, Grant::now())
        .ok_or("grant")?;
    let cert = fs::read(dir.join("leaf.der"))?;
    let peer = ring::digest::digest(&ring::digest::SHA256, &cert);
    if !grant.accepts(Kind::Udp, game, peer.as_ref().try_into()?, Grant::now()) {
        return Err("scope".into());
    }
    Ok(text.to_owned())
}

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_Signed_profile(
    mut env: JNIEnv,
    _object: JObject,
    dir: JString,
) -> jstring {
    let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let path: String = env.get_string(&dir).ok()?.into();
        let data = profile(Path::new(&path)).ok()?;
        Some(env.new_string(data).ok()?.into_raw())
    }));
    result.ok().flatten().unwrap_or(std::ptr::null_mut())
}

// Each local UDP source port owns a separate authenticated QUIC connection.
// All connections share the one protected endpoint, including during rebind.
const SLOTS: usize = 4;
type Paths = [Option<quinn::Connection>; SLOTS];

async fn receive(paths: &Paths, slot: usize) -> (usize, Option<Vec<u8>>) {
    let Some(connection) = &paths[slot] else {
        return std::future::pending().await;
    };
    let reply = connection.read_datagram().await.ok();
    (slot, reply.map(|bytes| bytes.to_vec()))
}

async fn next_reply(paths: &Paths) -> (usize, Option<Vec<u8>>) {
    tokio::select! {
        r=receive(paths,0)=>r,
        r=receive(paths,1)=>r,
        r=receive(paths,2)=>r,
        r=receive(paths,3)=>r,
    }
}

// QUIC control packets must not pin abandoned game ports forever.
// Reclaim a slot only under pressure and after sustained game inactivity.
fn reclaimable(last: &[std::time::Instant; SLOTS], now: std::time::Instant) -> Option<usize> {
    let slot = (0..SLOTS).min_by_key(|&i| last[i])?;
    (now.duration_since(last[slot]) >= Duration::from_secs(90)).then_some(slot)
}

#[test]
fn reclamation_requires_game_inactivity() {
    let start = std::time::Instant::now();
    let mut last = [start; SLOTS];
    assert_eq!(reclaimable(&last, start + Duration::from_secs(89)), None);
    last[0] = start + Duration::from_secs(5);
    assert_eq!(reclaimable(&last, start + Duration::from_secs(90)), Some(1));
}

fn classify<'a>(
    flows: &mut [Option<Flow>; SLOTS],
    game: SocketAddr,
    packet: &'a [u8],
) -> Option<(usize, &'a [u8])> {
    for (slot, flow) in flows.iter_mut().enumerate() {
        if let Some(data) = flow.as_mut().and_then(|f| f.outbound(packet)) {
            return Some((slot, data));
        }
    }
    let slot = flows.iter().position(Option::is_none)?;
    let mut flow = Flow::new(game)?;
    let data = flow.outbound(packet)?;
    flows[slot] = Some(flow);
    Some((slot, data))
}

fn start(env: &mut JNIEnv, svc: &JObject, dir: PathBuf, expected: String) -> Result<()> {
    let checked = profile(&dir)?;
    if checked != expected {
        return Err("profile changed".into());
    }
    let fields: Vec<_> = checked.split(' ').collect();
    let relay: SocketAddr = fields[4].parse()?;
    let game: SocketAddr = fields[3].parse()?;
    let expires: u64 = fields[6].parse()?;
    let socket = UdpSocket::bind(if relay.is_ipv4() {
        "0.0.0.0:0"
    } else {
        "[::]:0"
    })?;
    if !env
        .call_method(svc, "protect", "(I)Z", &[JValue::Int(socket.as_raw_fd())])?
        .z()?
    {
        return Err("protect".into());
    }
    let runtime = tokio::runtime::Builder::new_multi_thread()
        .worker_threads(2)
        .enable_all()
        .build()?;
    let (endpoint, conn) =
        runtime.block_on(tunnel::connect_protected(relay, fields[5], &dir, socket))?;
    // Always authenticate one protected path before opening TUN. In data
    // saver mode the other slots use the bounded per-flow handshake below.
    let mut paths: Paths = [Some(conn), None, None, None];
    let saver = env.call_method(svc, "dataSaver", "()Z", &[])?.z()?;
    if !saver {
        runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(6), async {
                for path in &mut paths[1..] {
                    *path = Some(endpoint.connect(relay, fields[5])?.await?);
                }
                Ok::<(), Box<dyn std::error::Error + Send + Sync>>(())
            })
            .await?
        })?;
    }
    let fd = env.call_method(svc, "openTun", "()I", &[])?.i()?;
    if fd < 0 {
        return Err("permission".into());
    }
    // SAFETY: openTun detaches a fresh ParcelFileDescriptor exactly once.
    // Rust now owns it. File drops it on every exit including failed registration.
    let tun = unsafe { File::from_raw_fd(fd) };
    let outcome: Result<()> = runtime.block_on(async{
        let device=AsyncFd::new(tun)?;
        let mut flows:[Option<Flow>;SLOTS]=std::array::from_fn(|_|None);
        let mut opening=tokio::task::JoinSet::<(usize,Option<quinn::Connection>,std::time::Instant,Vec<u8>)>::new();
        // Use the same sequential authentication as the normal startup.
        // Never block the TUN or already authenticated slots while waiting.
        let dial_gate=std::sync::Arc::new(tokio::sync::Mutex::new(()));
        let mut cold=[false,saver,saver,saver];
        let mut last_game=[std::time::Instant::now();SLOTS];
        let mut buffer=[0;1501];
        let mut tick=tokio::time::interval(Duration::from_millis(250));
        let mut seen=false;
        let mut sent=0i64;
        let mut received=0i64;
        let mut published=None;
        let mut interval=Duration::from_secs(1);
        let mut previous:Option<[u64;4]>=None;
        let mut last_rebind=None;
        loop {
            tokio::select!{
                _=tick.tick()=>{
                    if Grant::now()>=expires || !env.call_method(svc,"keepRunning","()Z",&[])?.z()?{return Ok(())}
                    if last_rebind.is_none_or(|t:std::time::Instant| t.elapsed()>=Duration::from_secs(2)) && env.call_method(svc,"needsRebind","()Z",&[])?.z()? {
                        last_rebind=Some(std::time::Instant::now());
                        // A failed replacement leaves the current session alone.
                        if let Ok(next)=UdpSocket::bind(if relay.is_ipv4(){"0.0.0.0:0"}else{"[::]:0"}){
                            if env.call_method(svc,"protect","(I)Z",&[JValue::Int(next.as_raw_fd())])?.z()?
                               && next.set_nonblocking(true).is_ok() && endpoint.rebind(next).is_ok() {
                                env.call_method(svc,"rebound","()V",&[])?;
                                seen=false;
                                previous=None;
                                published=None;
                            }
                        }
                    }
                    if published.is_none_or(|last:std::time::Instant|last.elapsed()>=interval){
                        let Some(conn)=paths.iter().enumerate().find_map(|(i,c)|flows[i].as_ref().and(c.as_ref()))
                            .or_else(||paths.iter().flatten().next()) else {continue};
                        let micros=conn.rtt().as_micros().min(i64::MAX as u128) as i64;
                        let sample=routerx_core::continuity::reading(conn);
                        let delta=match (previous,sample) {
                            (Some([id,before,count,_]),Some([next,after,n,_])) if id==next && n>count => after.abs_diff(before) as i64,
                            _=>-1,
                        };
                        let loss=sample.map(|[_,_,n,l]| (l.saturating_mul(10000)/n.max(1)).min(10000) as i64).unwrap_or(-1);
                        previous=sample;
                        let slow=env.call_method(svc,"metrics","(JJJJJ)Z",&[JValue::Long(micros),JValue::Long(sent),JValue::Long(received),JValue::Long(delta),JValue::Long(loss)])?.z()?;
                        interval=Duration::from_secs(if slow{5}else{1});
                        published=Some(std::time::Instant::now());
                    }
                }
                ready=device.readable()=>{
                    let mut guard=ready?;
                    let Ok(n)=guard.try_io(|d|d.get_ref().read(&mut buffer))else{continue};
                    let n=n?;
                    if n==0{ return Err("tun closed".into()) }
                    // Existing sessions keep forwarding while another socket authenticates.
                    let mut free=flows.iter().position(Option::is_none);
                    let now=std::time::Instant::now();
                    let (slot,data)=if let Some(found)=classify(&mut flows,game,&buffer[..n]){
                        found
                    }else{
                        if free.is_some(){continue}
                        let Some(slot)=reclaimable(&last_game,now) else{continue};
                        let Some(mut new_flow)=Flow::new(game) else{continue};
                        let Some(data)=new_flow.outbound(&buffer[..n]) else{continue};
                        // Never let a delayed reply on an old QUIC connection
                        // reach a replacement game's source port.
                        let Some(old)=paths[slot].take() else{continue};
                        old.close(0u8.into(),b"routerx/disconnect");
                        flows[slot]=Some(new_flow);
                        free=Some(slot);
                        (slot,data)
                    };
                    last_game[slot]=now;
                    if let Some(path)=&paths[slot]{
                        path.send_datagram(data.to_vec().into())?;
                        sent+=1;
                    }else if free==Some(slot){
                        let gate=dial_gate.clone();
                        let client=endpoint.clone();
                        let name=fields[5].to_owned();
                        let first=data.to_vec();
                        let created=std::time::Instant::now();
                        opening.spawn(async move{
                            let connect=async {
                                let _permit=gate.lock().await;
                                client.connect(relay,&name).ok()?.await.ok()
                            };
                            let path=tokio::time::timeout(Duration::from_secs(3),connect).await.ok().flatten();
                            (slot,path,created,first)
                        });
                    }
                }
                ready=opening.join_next(),if !opening.is_empty()=>{
                    let (slot,path,created,first)=ready.ok_or("missing connection")??;
                    if let Some(path)=path{
                        // Only the first cold start may wait for other handshakes.
                        // A reopened path retains the shorter freshness bound.
                        let first_open=std::mem::take(&mut cold[slot]);
                        let deadline=Duration::from_millis(if first_open{2000}else{500});
                        if created.elapsed()<=deadline && Grant::now()<expires
                            && env.call_method(svc,"keepRunning","()Z",&[])?.z()? {
                            path.send_datagram(first.into())?;
                            sent+=1;
                        }
                        paths[slot]=Some(path);
                    }else{
                        flows[slot]=None;
                        if paths.iter().all(Option::is_none) && opening.is_empty(){return Err("relay unavailable".into())}
                    }
                }
                (slot,reply)=next_reply(&paths)=>{
                    let Some(bytes)=reply else {
                        paths[slot]=None;
                        flows[slot]=None;
                        if paths.iter().all(Option::is_none) && opening.is_empty(){return Err("relay closed".into())}
                        continue;
                    };
                    if bytes.len()>MAX_PACKET{continue}
                    if let Some(ip)=flows[slot].as_ref().and_then(|flow|flow.inbound(&bytes)){
                        match device.get_ref().write(&ip){
                            Ok(n) if n==ip.len()=>{last_game[slot]=std::time::Instant::now();received+=1;if !seen{env.call_method(svc,"confirmed","()V",&[])?;seen=true;}}
                            Err(e) if e.kind()==std::io::ErrorKind::WouldBlock=>continue,
                            _=>return Err("tun write".into())
                        }
                    }
                }
            }
        }
    });
    // The TUN has been dropped. Leave the protected socket and runtime alive
    // briefly so QUIC can actually transmit close frames for each live slot.
    if outcome.is_ok() {
        endpoint.close(0u8.into(), b"routerx/disconnect");
        runtime.block_on(async {
            let _ = tokio::time::timeout(Duration::from_secs(1), endpoint.wait_idle()).await;
        });
    }
    outcome
}

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_GameService_forward(
    mut env: JNIEnv,
    svc: JObject,
    dir: JString,
    text: JString,
) -> jint {
    match std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| -> Result<()> {
        let path: String = env.get_string(&dir)?.into();
        let expected: String = env.get_string(&text)?.into();
        start(&mut env, &svc, PathBuf::from(path), expected)
    })) {
        Ok(Ok(())) => 0,
        _ => -1,
    }
}
