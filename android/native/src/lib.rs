//! JNI calls execute on a dedicated service thread. No JNIEnv or object escapes a call.
mod flow;
mod identity;
mod lifetime;
mod managed;
mod tcp;

const TCP: &str = "routerx/android/tcp1";
const DUAL: &str = "routerx/android/tcp2";
const SET: &str = "routerx/android/set1";
const MIX: &str = "routerx/android/mix1";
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
    fs::File,
    io::{Read, Write},
    net::{SocketAddr, UdpSocket},
    os::fd::{AsRawFd, FromRawFd},
    path::{Path, PathBuf},
    time::Duration,
};
use tokio::io::unix::AsyncFd;

// Profiles assign slots to a fixed relay in advance. The packet can only
// match a signed game tuple. It never supplies a relay or an upstream address.
fn routes(fields: &[&str]) -> Result<Vec<(SocketAddr, SocketAddr)>> {
    if fields.len() != 7 {
        return Err("invalid profile".into());
    }
    let count = match fields[0] {
        "routerx/android/1" => 1,
        TCP | DUAL if fields[2].split(':').count() == 3 => 1,
        "routerx/android/2" => 2,
        SET | MIX if fields[2].split(':').count() == 3 => {
            let n = fields[3].split(',').count();
            if !(1..=SLOTS).contains(&(n - usize::from(fields[0] == MIX))) {
                return Err("route limit".into());
            }
            n
        }
        _ => return Err("profile version".into()),
    };
    let games: Vec<_> = fields[3].split(',').collect();
    let relays: Vec<_> = fields[4].split(',').collect();
    if games.len() != count || relays.len() != count {
        return Err("route count".into());
    }
    let mut list: Vec<(SocketAddr, SocketAddr)> = Vec::new();
    for (target, dest) in games.into_iter().zip(relays) {
        let game: SocketAddr = target.parse()?;
        let relay: SocketAddr = dest.parse()?;
        if Flow::new(game).is_none()
            || target != game.to_string()
            || dest != relay.to_string()
            || relay.port() == 0
            || relay.ip().is_unspecified()
            || relay.ip().is_multicast()
            || list.iter().any(|(g, r)| {
                *g == game
                    || *r == relay
                    || (!matches!(fields[0], SET | MIX) && g.is_ipv4() != game.is_ipv4())
                    || r.is_ipv4() != relay.is_ipv4()
            })
        {
            return Err("invalid route".into());
        }
        list.push((game, relay));
    }
    Ok(list)
}

#[test]
fn generated_routes_preserve_pairing() {
    for seed in 1..=256_u16 {
        let port = seed.wrapping_mul(40503);
        let games = format!("[2001:db8::1]:{port},[2001:db8::2]:{port}");
        let relays = format!("192.0.2.1:{port},192.0.2.2:{port}");
        let parse = |r: &str| routes(&["routerx/android/2", "app", "hash", &games, r, "name", "1"]);
        let pairs = parse(&relays).unwrap();
        assert_eq!(pairs.len(), 2);
        for ((game, relay), (g, r)) in pairs.iter().zip(games.split(',').zip(relays.split(','))) {
            assert_eq!(game.to_string(), g);
            assert_eq!(relay.to_string(), r);
        }
        let invalid = format!("192.0.2.1:{port},192.0.2.2:0");
        assert!(parse(&invalid).is_err());
    }
}

#[test]
fn signed_route_count_and_scope() {
    let v2 = "routerx/android/2";
    let games = "192.0.2.1:2000,192.0.2.2:2000";
    let relays = "192.0.2.3:3000,192.0.2.3:3001";
    let parse = |v, g, r| routes(&[v, "app", "hash", g, r, "name", "1"]);
    assert_eq!(parse(v2, games, relays).unwrap().len(), 2);
    assert!(parse("routerx/android/1", games, relays).is_err());
    assert!(parse(v2, games, "192.0.2.3:3000").is_err());
    assert!(parse(v2, games, "192.0.2.3:3000,192.0.2.3:3000").is_err());
    assert!(parse(v2, "192.0.2.1:2000,192.0.2.1:2000", relays).is_err());
    assert!(parse(v2, "192.0.2.1:2000,[2001:db8::1]:2000", relays).is_err());
    let mixed = "192.0.2.1:2000,[2001:db8::1]:2000,192.0.2.2:3000";
    let endpoints = "192.0.2.3:3000,192.0.2.3:3001,192.0.2.3:3002";
    for version in [SET, MIX] {
        assert!(parse(version, mixed, endpoints).is_err());
        let fields = [version, "app", "hash:1:apk", mixed, endpoints, "name", "1"];
        assert_eq!(routes(&fields).unwrap().len(), 3);
    }
}

const CERT_LIMIT: u64 = 64 * 1024;

#[test]
fn enrollment_reads_require_complete_bounded_input() {
    use std::io::{Cursor, Error, ErrorKind};
    for limit in [32, 384, 2048, CERT_LIMIT] {
        assert!(bounded(&[][..], limit).is_err());
        let bytes = vec![1; limit as usize];
        assert_eq!(bounded(bytes.as_slice(), limit).unwrap(), bytes);
        let mut oversized = Cursor::new(vec![1; limit as usize + 8]);
        assert!(bounded(&mut oversized, limit).is_err());
        assert_eq!(oversized.position(), limit + 1);
    }
    struct Failed;
    impl Read for Failed {
        fn read(&mut self, _: &mut [u8]) -> std::io::Result<usize> {
            Err(Error::from(ErrorKind::UnexpectedEof))
        }
    }
    assert!(bounded(b"prefix".as_slice().chain(Failed), 32).is_err());
}

fn bounded(input: impl Read, limit: u64) -> Result<Vec<u8>> {
    // Read one extra byte so a valid prefix cannot hide trailing data.
    let mut bytes = Vec::new();
    input.take(limit + 1).read_to_end(&mut bytes)?;
    if bytes.is_empty() || bytes.len() as u64 > limit {
        return Err("invalid enrollment size".into());
    }
    Ok(bytes)
}

fn enrolled(dir: &Path, name: &str, limit: u64) -> Result<Vec<u8>> {
    bounded(File::open(dir.join(name))?, limit)
}

fn profile(dir: &Path) -> Result<String> {
    if dir.join("platform.addr").try_exists()? {
        return managed::current(dir);
    }
    let raw = enrolled(dir, "mobile.signed", 2048)?;
    let first = enrolled(dir, "game.grant", 384)?;
    if raw.starts_with(b"routerx/android/set1 ") || raw.starts_with(b"routerx/android/mix1 ") {
        let body = raw.get(..raw.len().saturating_sub(64)).ok_or("profile")?;
        let fields: Vec<_> = std::str::from_utf8(body)?.split(' ').collect();
        let count = routes(&fields)?.len();
        let mut grants = vec![first];
        for i in 1..count {
            grants.push(enrolled(dir, &format!("route{i}.grant"), 384)?);
        }
        let proofs: Vec<_> = grants.iter().map(Vec::as_slice).collect();
        return profile_bytes(dir, &raw, &proofs);
    }
    if raw.starts_with(b"routerx/android/tcp2 ") {
        let fallback = enrolled(dir, "fallback.grant", 384)?;
        return profile_bytes(dir, &raw, &[&first, &fallback]);
    }
    if raw.starts_with(b"routerx/android/2 ") {
        let second = enrolled(dir, "second.grant", 384)?;
        profile_bytes(dir, &raw, &[&first, &second])
    } else {
        profile_bytes(dir, &raw, &[&first])
    }
}

fn profile_bytes(dir: &Path, raw: &[u8], proofs: &[&[u8]]) -> Result<String> {
    use ring::signature::{UnparsedPublicKey, ED25519};
    if !(65..=2048).contains(&raw.len()) {
        return Err("profile length".into());
    }
    let (body, sig) = raw.split_at(raw.len() - 64);
    UnparsedPublicKey::new(&ED25519, enrolled(dir, "catalog.pub", 32)?)
        .verify(body, sig)
        .map_err(|_| "signature")?;
    let text = std::str::from_utf8(body)?;
    let fields: Vec<_> = text.split(' ').collect();
    let destinations = routes(&fields)?;
    let now = Grant::now();
    if fields[6].parse::<u64>()? <= now {
        return Err("expired profile".into());
    }
    let authority = enrolled(dir, "authority.pub", 32)?
        .try_into()
        .map_err(|_| "authority")?;
    let cert = enrolled(dir, "leaf.der", CERT_LIMIT)?;
    let peer = ring::digest::digest(&ring::digest::SHA256, &cert);
    let dual = fields[0] == DUAL;
    if destinations.len() + usize::from(dual) != proofs.len() {
        return Err("proof count".into());
    }
    if dual {
        let grant = Grant::verify(proofs[1], &authority, now).ok_or("fallback grant")?;
        if !grant.accepts(Kind::Tls, destinations[0].0, peer.as_ref().try_into()?, now)
            || grant.expires_at() != fields[6].parse::<u64>()?
        {
            return Err("fallback scope".into());
        }
    }
    for (i, ((game, _), proof)) in destinations.iter().zip(proofs).enumerate() {
        let grant = Grant::verify(proof, &authority, now).ok_or("grant")?;
        let stream = fields[0] == MIX && i + 1 == destinations.len();
        let kind = if stream || matches!(fields[0], TCP | DUAL) {
            Kind::Tcp
        } else {
            Kind::Udp
        };
        if !grant.accepts(kind, *game, peer.as_ref().try_into()?, now)
            || grant.expires_at() != fields[6].parse::<u64>()?
        {
            return Err("scope".into());
        }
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

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_Signed_refresh(
    mut env: JNIEnv,
    _object: JObject,
    dir: JString,
    active: JString,
) -> jint {
    std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let path: String = env.get_string(&dir).ok()?.into();
        let active: String = env.get_string(&active).ok()?.into();
        managed::refresh(Path::new(&path), &active).ok()
    }))
    .ok()
    .flatten()
    .unwrap_or(-1)
}

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_Signed_reference(
    env: JNIEnv,
    _object: JObject,
) -> jstring {
    let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        Some(env.new_string(managed::reference()?).ok()?.into_raw())
    }));
    result.ok().flatten().unwrap_or(std::ptr::null_mut())
}

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_Signed_release(
    mut env: JNIEnv,
    _object: JObject,
    dir: JString,
    tag: JString,
) -> jint {
    std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let path: String = env.get_string(&dir).ok()?.into();
        let reference: String = env.get_string(&tag).ok()?.into();
        managed::release(Path::new(&path), &reference).ok()
    }))
    .ok()
    .flatten()
    .unwrap_or(-1)
}

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_Signed_games(
    mut env: JNIEnv,
    _object: JObject,
    dir: JString,
) -> jstring {
    let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let path: String = env.get_string(&dir).ok()?.into();
        let data = managed::games(Path::new(&path)).ok()?;
        Some(env.new_string(data).ok()?.into_raw())
    }));
    result.ok().flatten().unwrap_or(std::ptr::null_mut())
}

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_Signed_start(
    mut env: JNIEnv,
    _object: JObject,
    dir: JString,
    tag: JString,
) -> jint {
    std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let path: String = env.get_string(&dir).ok()?.into();
        let reference: String = env.get_string(&tag).ok()?.into();
        managed::start(Path::new(&path), &reference).ok()
    }))
    .ok()
    .flatten()
    .unwrap_or(-1)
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
fn reclaimable(
    last: &[std::time::Instant; SLOTS],
    now: std::time::Instant,
    index: usize,
    count: usize,
) -> Option<usize> {
    let slot = (index..SLOTS).step_by(count).min_by_key(|&i| last[i])?;
    (now.duration_since(last[slot]) >= Duration::from_secs(90)).then_some(slot)
}

#[test]
fn reclamation_requires_game_inactivity() {
    let start = std::time::Instant::now();
    let mut last = [start; SLOTS];
    let early = start + Duration::from_secs(89);
    let idle = start + Duration::from_secs(90);
    assert_eq!(reclaimable(&last, early, 0, 1), None);
    last[0] = start + Duration::from_secs(5);
    assert_eq!(reclaimable(&last, idle, 0, 1), Some(1));
    assert_eq!(reclaimable(&last, idle, 0, 2), Some(2));
}

fn replace_path(
    env: &mut JNIEnv,
    svc: &JObject,
    relay: SocketAddr,
    endpoint: &quinn::Endpoint,
) -> Result<bool> {
    let bind = if relay.is_ipv4() {
        "0.0.0.0:0"
    } else {
        "[::]:0"
    };
    let Ok(next) = UdpSocket::bind(bind) else {
        return Ok(false);
    };
    let fd = JValue::Int(next.as_raw_fd());
    Ok(env.call_method(svc, "protect", "(I)Z", &[fd])?.z()?
        && next.set_nonblocking(true).is_ok()
        && endpoint.rebind(next).is_ok())
}

fn start(env: &mut JNIEnv, svc: &JObject, dir: PathBuf, expected: String) -> Result<()> {
    let mut lifetime = lifetime::Lifetime::start().ok_or("grant clock")?;
    let checked = profile(&dir)?;
    if checked != expected {
        return Err("profile changed".into());
    }
    let fields: Vec<_> = checked.split(' ').collect();
    let mut destinations = routes(&fields)?;
    let stream = if fields[0] == MIX {
        destinations.pop()
    } else {
        None
    };
    let count = destinations.len();
    let relay = destinations[0].1;
    let mut expires: u64 = fields[6].parse()?;
    let tag = managed::reference().filter(|_| dir.join("platform.addr").exists());
    let mut inspected = std::time::Instant::now();
    // Neither transport may revive an expired session after suspension or
    // adopt another reservation's scope during a managed lease renewal.
    let mut admitted = |clock: &mut lifetime::Lifetime, end: &mut u64| -> Result<bool> {
        if clock.expired(*end) {
            return Ok(false);
        }
        if let Some(id) = &tag {
            if inspected.elapsed() >= Duration::from_secs(2) {
                inspected = std::time::Instant::now();
                let Ok(next) = managed::current(&dir) else {
                    return Ok(false);
                };
                let (scope, deadline) = next.rsplit_once(' ').ok_or("scope")?;
                let updated = deadline.parse::<u64>()?;
                if managed::reference().as_ref() != Some(id)
                    || updated < *end
                    || checked.rsplit_once(' ').map(|v| v.0) != Some(scope)
                    || clock.expired(*end)
                {
                    return Ok(false);
                }
                *end = updated;
            }
        }
        Ok(true)
    };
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
    let tls = identity::client(&dir, "trust.der")?;
    if matches!(fields[0], TCP | DUAL) {
        return runtime.block_on(async {
            let fallback = (fields[0] == DUAL).then(|| tls.clone());
            let endpoint = tunnel::mobile_tcp_endpoint(tls, socket)?;
            let fd = env.call_method(svc, "openTun", "()I", &[])?.i()?;
            if fd < 0 {
                return Err("permission".into());
            }
            // SAFETY: openTun transfers a detached descriptor to this call only.
            let file = unsafe { File::from_raw_fd(fd) };
            let mut live = |confirmed: bool, fd: Option<i32>| -> Result<bool> {
                if !admitted(&mut lifetime, &mut expires)?
                    || !env.call_method(svc, "keepRunning", "()Z", &[])?.z()?
                {
                    return Ok(false);
                }
                if env.call_method(svc, "needsRebind", "()Z", &[])?.z()? {
                    if replace_path(env, svc, relay, &endpoint)? {
                        env.call_method(svc, "rebound", "()V", &[])?;
                    } else {
                        env.call_method(svc, "rebindFailed", "()V", &[])?;
                    }
                }
                if confirmed {
                    env.call_method(svc, "confirmed", "()V", &[])?;
                }
                if let Some(fd) = fd {
                    return Ok(env
                        .call_method(svc, "protect", "(I)Z", &[JValue::Int(fd)])?
                        .z()?);
                }
                Ok(true)
            };
            let result = tcp::run(
                file,
                &endpoint,
                destinations[0],
                fields[5],
                fallback,
                None,
                &mut live,
            )
            .await;
            endpoint.close(0u8.into(), b"routerx/disconnect");
            let _ = tokio::time::timeout(Duration::from_secs(1), endpoint.wait_idle()).await;
            result
        });
    }
    let streams = if let Some(route) = stream {
        let extra = UdpSocket::bind(if relay.is_ipv4() {
            "0.0.0.0:0"
        } else {
            "[::]:0"
        })?;
        let fd = JValue::Int(extra.as_raw_fd());
        if !env.call_method(svc, "protect", "(I)Z", &[fd])?.z()? {
            return Err("protect stream".into());
        }
        let _entered = runtime.enter();
        Some((route, tunnel::mobile_tcp_endpoint(tls.clone(), extra)?))
    } else {
        None
    };
    let connect = tunnel::connect_signed(relay, fields[5], tls, socket);
    let (endpoint, conn) = runtime.block_on(connect)?;
    // Authenticate each signed destination before opening TUN. In data
    // saver mode the other slots use the bounded per-flow handshake below.
    let mut paths: Paths = [Some(conn), None, None, None];
    let saver = env.call_method(svc, "dataSaver", "()Z", &[])?.z()?;
    let compare = !saver && env.call_method(svc, "compareGame", "()Z", &[])?.z()?;
    let mut discovery = if compare {
        let scope = ring::digest::digest(&ring::digest::SHA256, checked.as_bytes());
        routerx_core::routing::probe::Plan::discover(
            &dir,
            scope.as_ref().try_into()?,
            destinations[0].0,
            relay,
            fields[5],
        )
    } else {
        None
    };
    if compare {
        env.call_method(
            svc,
            "comparisonReady",
            "(Z)V",
            &[JValue::Bool(u8::from(discovery.is_some()))],
        )?;
    }
    let warm = if saver { count } else { SLOTS };
    if warm > 1 {
        runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(6), async {
                for (i, path) in paths.iter_mut().enumerate().take(warm).skip(1) {
                    let remote = destinations[i % count].1;
                    *path = Some(endpoint.connect(remote, fields[5])?.await?);
                }
                Ok::<(), Box<dyn std::error::Error + Send + Sync>>(())
            })
            .await?
        })?;
    }
    if lifetime.expired(expires) {
        return Ok(());
    }
    let fd = env.call_method(svc, "openTun", "()I", &[])?.i()?;
    if fd < 0 {
        return Err("permission".into());
    }
    // SAFETY: openTun detaches a fresh ParcelFileDescriptor exactly once.
    // Rust now owns it. File drops it on every exit including failed registration.
    let tun = unsafe { File::from_raw_fd(fd) };
    let outcome: Result<()> = runtime.block_on(async{
        // One reader owns the TUN. TCP uses a write duplicate and a bounded
        // packet queue. Dropping this future also cancels all stream links.
        let (tx,rx)=tokio::sync::mpsc::channel(32);
        let connected=std::cell::Cell::new(false);
        let writer=streams.as_ref().map(|_|tun.try_clone()).transpose()?;
        let mut stream_loop=Box::pin(async {
            let Some((route,ep))=&streams else{return std::future::pending().await};
            let mut clock=lifetime::Lifetime::start().ok_or("clock")?;
            let end=fields[6].parse()?;
            tcp::run(writer.ok_or("writer")?,ep,*route,fields[5],None,Some(rx),|report,_|{
                if report {connected.set(true)}
                Ok(!clock.expired(end))
            }).await
        });
        let device=AsyncFd::new(tun)?;
        let mut flows:[Option<Flow>;SLOTS]=std::array::from_fn(|_|None);
        let mut opening=tokio::task::JoinSet::<(usize,Option<quinn::Connection>,std::time::Instant,Vec<u8>)>::new();
        // Use the same sequential authentication as the normal startup.
        // Never block the TUN or already authenticated slots while waiting.
        let dial_gate=std::sync::Arc::new(tokio::sync::Mutex::new(()));
        let mut cold=std::array::from_fn::<_,SLOTS,_>(|i|i>=warm);
        let mut last_game=[std::time::Instant::now();SLOTS];
        let mut buffer=[0;1501];
        let mut tick=tokio::time::interval(Duration::from_millis(250));
        let mut seen=false;
        let mut sent=[0i64;SLOTS];
        let mut received=[0i64;SLOTS];
        let mut published=None;
        let mut interval=Duration::from_secs(1);
        let mut previous:Option<[u64;4]>=None;
        let mut last_rebind=None;
        let mut passive=routerx_core::routing::probe::Passive::default();
        let mut survey=tokio::task::JoinSet::<routerx_core::routing::probe::DetailedReport>::new();
        loop {
            tokio::select!{
                result=&mut stream_loop=>return result,
                _=tick.tick()=>{
                    if connected.replace(false){env.call_method(svc,"confirmed","()V",&[])?;}
                    if !admitted(&mut lifetime,&mut expires)?{return Ok(())}
                    if !env.call_method(svc,"keepRunning","()Z",&[])?.z()?{return Ok(())}
                    if last_rebind.is_none_or(|t:std::time::Instant| t.elapsed()>=Duration::from_secs(2)) && env.call_method(svc,"needsRebind","()Z",&[])?.z()? {
                        last_rebind=Some(std::time::Instant::now());
                        let udp=replace_path(env,svc,relay,&endpoint)?;
                        let tcp=match &streams {
                            Some((_,ep))=>replace_path(env,svc,relay,ep)?,
                            None=>true,
                        };
                        if udp && tcp {
                                env.call_method(svc,"rebound","()V",&[])?;
                                // The initial network callback can precede the first
                                // game packet. Keep an unused signed permit, but never
                                // mix samples across networks or repeat a started batch.
                                passive=Default::default();
                                survey=tokio::task::JoinSet::new();
                                seen=false;
                                previous=None;
                                published=None;
                        } else {
                            env.call_method(svc,"rebindFailed","()V",&[])?;
                        }
                    }
                    if published.is_none_or(|last:std::time::Instant|last.elapsed()>=interval){
                        // Several QUIC slots may serve the same signed destination. Publish
                        // its ordinal, never an address, and never count warm slots as routes.
                        let Some((slot,conn))=paths.iter().enumerate().find_map(|(i,c)|flows[i].as_ref().and(c.as_ref()).map(|p|(i,p)))
                            .or_else(||paths.iter().enumerate().find_map(|(i,c)|c.as_ref().map(|p|(i,p)))) else {continue};
                        let micros=conn.rtt().as_micros().min(i64::MAX as u128) as i64;
                        let sample=routerx_core::continuity::reading(conn);
                        let delta=match (previous,sample) {
                            (Some([id,before,count,_]),Some([next,after,n,_])) if id==next && n>count => after.abs_diff(before) as i64,
                            _=>-1,
                        };
                        let loss=sample.map(|[_,_,n,l]| (l.saturating_mul(10000)/n.max(1)).min(10000) as i64).unwrap_or(-1);
                        previous=sample;
                        let slow=env.call_method(svc,"metrics","(JJJJJJJJJJJJJ)Z",&[
                            JValue::Long(micros),JValue::Long(delta),JValue::Long(loss),
                            JValue::Long(count as i64),JValue::Long((slot%count) as i64),
                            JValue::Long(sent[0]),JValue::Long(received[0]),
                            JValue::Long(sent[1]),JValue::Long(received[1]),
                            JValue::Long(sent[2]),JValue::Long(received[2]),
                            JValue::Long(sent[3]),JValue::Long(received[3])
                        ])?.z()?;
                        interval=Duration::from_secs(if slow{5}else{1});
                        published=Some(std::time::Instant::now());
                    }
                }
                ready=device.readable()=>{
                    if lifetime.expired(expires){return Ok(())}
                    let mut guard=ready?;
                    let Ok(n)=guard.try_io(|d|d.get_ref().read(&mut buffer))else{continue};
                    let n=n?;
                    if n==0{ return Err("tun closed".into()) }
                    // Existing sessions keep forwarding while another socket authenticates.
                    let packet=&buffer[..n];
                    if let Some((game,_))=stream {
                        if tcp::allowed(packet,game){
                            let _=tx.try_send(packet.to_vec());
                            continue;
                        }
                    }
                    let now=std::time::Instant::now();
                    let found=flows.iter_mut().enumerate().find_map(|(slot,flow)|{
                        flow.as_mut()?.outbound(packet).map(|data|(slot,data))
                    });
                    let (slot,data,new)=if let Some((slot,data))=found{
                        (slot,data,false)
                    }else{
                        let Some((index,new_flow,data))=destinations.iter().enumerate().find_map(|(i,(game,_))|{
                            let mut flow=Flow::new(*game)?;
                            let data=flow.outbound(packet)?;
                            Some((i,flow,data))
                        }) else{continue};
                        let slot=if let Some(i)=(index..SLOTS).step_by(count).find(|&i|flows[i].is_none()){
                            i
                        }else{
                            let Some(i)=reclaimable(&last_game,now,index,count) else{continue};
                            // Delayed replies cannot be delivered to a replacement game port.
                            let Some(old)=paths[i].take() else{continue};
                            old.close(0u8.into(),b"routerx/disconnect");
                            i
                        };
                        flows[slot]=Some(new_flow);
                        (slot,data,true)
                    };
                    last_game[slot]=now;
                    if let Some(path)=&paths[slot]{
                        path.send_datagram(data.to_vec().into())?;
                        if slot==0 && discovery.is_some(){passive.sent()}
                        sent[slot%count]+=1;
                    }else if new{
                        let relay=destinations[slot%count].1;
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
                        if created.elapsed()<=deadline
                            && env.call_method(svc,"keepRunning","()Z",&[])?.z()? {
                            if lifetime.expired(expires){return Ok(())}
                            path.send_datagram(first.into())?;
                            sent[slot%count]+=1;
                        }
                        paths[slot]=Some(path);
                    }else{
                        flows[slot]=None;
                        if paths.iter().all(Option::is_none) && opening.is_empty(){return Err("relay unavailable".into())}
                    }
                }
                Some(result)=survey.join_next(),if !survey.is_empty()=>{
                    if let Ok(values)=result{
                        if lifetime.expired(expires) || !env.call_method(svc,"keepRunning","()Z",&[])?.z()?{return Ok(())}
                        let (report,details)=values;
                        let mut fields=[0i64;11];
                        fields[..5].copy_from_slice(&report);
                        fields[5..].copy_from_slice(&details);
                        env.call_method(svc,"comparisonDetails","(JJJJJJJJJJJ)V",&fields.map(JValue::Long))?;
                    }
                }
                (slot,reply)=next_reply(&paths)=>{
                    if lifetime.expired(expires){return Ok(())}
                    let Some(bytes)=reply else {
                        if slot==0{
                            passive=Default::default();
                            survey=tokio::task::JoinSet::new();
                        }
                        paths[slot]=None;
                        flows[slot]=None;
                        if paths.iter().all(Option::is_none) && opening.is_empty(){return Err("relay closed".into())}
                        continue;
                    };
                    if bytes.len()>MAX_PACKET{continue}
                    if let Some(ip)=flows[slot].as_ref().and_then(|flow|flow.inbound(&bytes)){
                        match device.get_ref().write(&ip){
                            Ok(n) if n==ip.len()=>{
                                last_game[slot]=std::time::Instant::now();
                                received[slot%count]+=1;
                                if !seen{env.call_method(svc,"confirmed","()V",&[])?;seen=true;}
                                if slot==0 && discovery.is_some(){
                                    if let Some(turn)=passive.response(){
                                        let bind=if destinations[0].0.is_ipv4(){"0.0.0.0:0"}else{"[::]:0"};
                                        if let (Some(plan),Ok(direct))=(discovery.take(),UdpSocket::bind(bind)){
                                            if env.call_method(svc,"protect","(I)Z",&[JValue::Int(direct.as_raw_fd())])?.z()?{
                                                survey.spawn(plan.compare_detailed(endpoint.clone(),direct,turn));
                                            }
                                        }
                                    }
                                }
                            }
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
    {
        if let Some((_, ep)) = streams {
            ep.close(0u8.into(), b"routerx/disconnect");
        }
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
