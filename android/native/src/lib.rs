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
    let fd = env.call_method(svc, "openTun", "()I", &[])?.i()?;
    if fd < 0 {
        return Err("permission".into());
    }
    // SAFETY: openTun detaches a fresh ParcelFileDescriptor exactly once.
    // Rust now owns it. File drops it on every exit including failed registration.
    let tun = unsafe { File::from_raw_fd(fd) };
    runtime.block_on(async{
        let device=AsyncFd::new(tun)?;
        let mut flow=Flow::new(game).ok_or("invalid tuple")?;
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
                        let micros=conn.rtt().as_micros().min(i64::MAX as u128) as i64;
                        let sample=routerx_core::continuity::reading(&conn);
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
                    if let Some(data)=flow.outbound(&buffer[..n]){conn.send_datagram(data.to_vec().into())?;sent+=1;}
                }
                packet=conn.read_datagram()=>{
                    let bytes=packet?;
                    if bytes.len()>MAX_PACKET{continue}
                    if let Some(ip)=flow.inbound(&bytes){
                        match device.get_ref().write(&ip){
                            Ok(n) if n==ip.len()=>{received+=1;if !seen{env.call_method(svc,"confirmed","()V",&[])?;seen=true;}}
                            Err(e) if e.kind()==std::io::ErrorKind::WouldBlock=>continue,
                            _=>return Err("tun write".into())
                        }
                    }
                }
            }
        }
    })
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
