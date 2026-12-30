mod ports;
#[path = "ports/access.rs"]
mod access;
#[path = "ports/booking.rs"]
mod booking;
#[path = "ports/redirect.rs"]
mod redirect;
#[path = "ports/direct.rs"]
mod direct;
#[path = "ports/transit.rs"]
mod transit;
use ring::{
    rand::SystemRandom,
    signature::{Ed25519KeyPair, KeyPair},
};
use routerx_service::{DOMAIN, Profile, hash, now};
use std::{env, fs, path::Path};

fn main() {
    let Some(arg) = env::args().nth(1) else {
        std::thread::sleep(std::time::Duration::from_secs(90));
        return;
    };
    if arg=="direct" {
        direct::other();
        return;
    }
    if arg == "probe" {
        use std::net::{SocketAddr, TcpStream, UdpSocket};
        let addr: SocketAddr = env::args().nth(2).unwrap().parse().unwrap();
        assert!(addr.ip().is_loopback() && ports::is_probe(addr.port()));
        let udp = UdpSocket::bind(SocketAddr::new(addr.ip(), 0)).unwrap();
        let sent = udp.connect(addr).and_then(|_| udp.send(b"fixture"));
        println!("probe UDP result {sent:?}");
        let tcp = TcpStream::connect_timeout(&addr, std::time::Duration::from_secs(2));
        if tcp.as_ref().is_err_and(|e| e.raw_os_error() == Some(10013))
            && (sent.is_ok()
                || sent
                    .as_ref()
                    .is_err_and(|e| e.raw_os_error() == Some(10013)))
        {
            std::process::exit(21)
        }
        sent.unwrap();
        tcp.unwrap();
        return;
    }
    let dir = Path::new(&arg);
    let path = dir.join("fixture.exe");
    // Keep a single disposable issuer across profile changes in this job.
    let issuer=std::path::PathBuf::from(env::var_os("RUNNER_TEMP").unwrap()).join("rx-fixture-issuer.pk8");
    if !issuer.exists() {
        use std::io::Write;
        let secret=Ed25519KeyPair::generate_pkcs8(&SystemRandom::new()).unwrap();
        fs::File::create_new(&issuer).unwrap().write_all(secret.as_ref()).unwrap();
    }
    let signer = Ed25519KeyPair::from_pkcs8(&fs::read(issuer).unwrap()).unwrap();
    let key = signer.public_key().as_ref();
    if env::args().nth(2).as_deref()==Some("helper"){
        let mut projection=format!("routerx/windows-library/1 8 {}\n",now()+300);
        {
            use std::fmt::Write as _;
            write!(projection,"fixture helper fixture.exe 1.0 {} ","1".repeat(64)).unwrap();
            for v in hash(&path).unwrap(){write!(projection,"{v:02x}").unwrap();}
            projection.push_str(" eu,oce\n");
        }
        let mut bytes=projection.into_bytes();
        bytes.extend_from_slice(signer.sign(&bytes).as_ref());
        fs::write(dir.join("library.pub"),key).unwrap();
        fs::write(dir.join("library.version"),"8").unwrap();
        fs::write(dir.join("library.signed"),bytes).unwrap();
        return;
    }
    if matches!(env::args().nth(2).as_deref(),Some("inventory"|"distribution"|"mismatch")){
        let observed=fs::read_to_string(dir.join("sample.obs")).unwrap();
        let fields:Vec<_>=observed.split_whitespace().collect();
        assert_eq!(fields.len(),3);
        let mode=env::args().nth(2).unwrap();
        let (format,suffix)=if mode=="inventory"{(1,"")}else{(3,"\tFixture\tstandalone\tRouterX-Lab/other")};
        let publisher=if mode=="mismatch"{"1".repeat(64)}else{fields[1].to_owned()};
        let mut projection=format!("routerx/windows-library/{format} 8 {}\nfixture game rx-g01-probe.exe {} {publisher} {} eu,oce{suffix}\n",now()+300,fields[0],fields[2]).into_bytes();
        projection.extend_from_slice(signer.sign(&projection).as_ref());
        fs::write(dir.join("library.pub"),key).unwrap();
        fs::write(dir.join("library.version"),"8").unwrap();
        fs::write(dir.join("library.signed"),projection).unwrap();
        return;
    }
    let mut body = DOMAIN.to_vec();
    let until = now() + 180;
    body.extend_from_slice(&until.to_be_bytes());
    body.extend_from_slice(&hash(&path).unwrap());
    body.extend_from_slice(path.to_str().unwrap().as_bytes());
    body.extend_from_slice(signer.sign(&body).as_ref());
    assert!(Profile::parse(&body, key, now()).is_some());
    assert!(Profile::parse(&body, key, until).is_none());
    fs::write(dir.join("authority.pub"), key).unwrap();
    fs::write(dir.join("image.signed"), &body).unwrap();
    if let Some(mode) = env::args().nth(2) {
        if matches!(mode.as_str(),"redirect"|"redirect6"|"redirect-udp"|"redirect-udp6") {
            redirect::denied(dir,&mode,&signer,&body,until);
        }else{
            endpoint(dir, &mode, &signer, &body, until);
        }
    }
    body[2] ^= 1;
    assert!(Profile::parse(&body, key, now()).is_none());
}

fn endpoint(dir: &Path, mode: &str, signer: &Ed25519KeyPair, image: &[u8], until: u64) {
    use ring::digest::{SHA256, digest};
    use routerx_core::{grant::Grant, tunnel};
    use tokio::{
        io::{AsyncReadExt, AsyncWriteExt},
        net::{TcpListener, TcpStream, UdpSocket},
        time::{Duration, sleep, timeout},
    };
    let compare=mode=="udp";
    let lobby=mode.starts_with("lobby-");
    let mode=mode.strip_prefix("lobby-").unwrap_or(mode);
    let via=mode.starts_with("via-");
    let mode=mode.strip_prefix("via-").unwrap_or(mode);
    let parallel=via || mode.starts_with("parallel-");
    let mode=mode.strip_prefix("parallel-").unwrap_or(mode);
    let measured=mode=="measured";
    let regional=mode=="regional";
    let automatic=measured || mode=="auto";
    let recover=mode=="recover";
    let withdrawal=mode=="withdrawal";
    let revoke=mode=="device-revoke";
    let booking_mode=mode;
    let booked=matches!(mode,"booking-regional"|"booking"|"booking-denied"|"booking-session"|"booking-queued-on"|"booking-queued-off");
    let managed=withdrawal || revoke || booked;
    let rotate=mode=="key-change";
    let power_cycle=mode=="power";
    let disconnect=mode=="disconnect" || managed || rotate;
    let (mode,v6)=match mode {
        _ if booked=>("udp",false),
        "power"|"key-change"|"disconnect"|"recover"|"withdrawal"|"device-revoke"=>("udp",false),
        "udp6"=>("udp",true),
        "tcp6"=>("tcp",true),
        "auto"|"measured"=>("tcp",false),
        "adaptive6"|"regional"=>("adaptive",true),
        "udp"|"tcp"=>(mode,false),
        _=>panic!("unsupported mode"),
    };
    let adaptive=mode=="adaptive";
    let renewed_end=until;
    let dual=adaptive && !regional;
    let until=if lobby{now()+58}else if dual || measured{now()+16}else{until};
    let client = dir.join("client");
    let cert = fs::read(dir.join("device/leaf.der")).unwrap();
    let base=ports::choose();
    let host=if v6 {"[::1]"}else{"127.0.0.1"};
    let game=format!("{host}:{}",base+2);
    let companions=[("authentication",base+6),("matchmaking",base+9),("voice",base+12)];
    if managed {
        use std::fmt::Write as _;
        let hex=|bytes:&[u8]|{
            let mut s=String::new();
            for b in bytes {write!(s,"{b:02x}").unwrap();}
            s
        };
        let app=hex(&hash(&dir.join("fixture.exe")).unwrap());
        let signed=|s:String|{
            let mut bytes=s.into_bytes();
            bytes.extend_from_slice(signer.sign(&bytes).as_ref());
            bytes
        };
        // Redirect qualification leaves a protected catalog floor of 23.
        // A later game must use a signed successor, never a legacy route.
        let revisions:&[(u64,&str)]=if revoke {
            &[(28,"library")]
        } else if booking_mode=="booking-queued-off" {
            &[(27,"library")]
        } else if booking_mode=="booking-queued-on" {
            &[(26,"library")]
        } else if booking_mode=="booking-session" {
            &[(25,"library")]
        } else if booked {
            &[(24,"library")]
        } else {
            &[(9,"library"),(10,"next"),(11,"retired")]
        };
        for &(revision,name) in revisions {
            let mut body=format!("routerx/windows-library/1 {revision} {until}\n");
            if name!="retired"{writeln!(body,"fixture game fixture.exe 1.0 {} {app} eu,oce","1".repeat(64)).unwrap();}
            let library=signed(body);
            let stamp=hex(digest(&SHA256,&library).as_ref());
            let target=if name=="library"{game.clone()}else{format!("{host}:{}",base+1)};
            let mut body=format!("routerx/windows-routes/1 {revision} {until} {stamp}\n");
            if name!="retired"{writeln!(body,"fixture eu {app} gameplay udp {target}").unwrap();}
            if booking_mode=="booking-regional"{
                writeln!(body,"fixture oce {app} gameplay udp {host}:{}",base+8).unwrap();
            }
            if name=="next" {
                for (name,port) in companions {
                    writeln!(body,"fixture eu {app} {name} udp {host}:{port}").unwrap();
                }
            }
            let rules=signed(body);
            fs::write(dir.join(format!("{name}.signed")),library).unwrap();
            fs::write(dir.join(match name{"library"=>"routes.signed","next"=>"next.routes",_=>"retired.routes"}),rules).unwrap();
        }
        fs::write(dir.join("library.pub"),signer.public_key().as_ref()).unwrap();
        fs::write(dir.join("library.version"),revisions[0].0.to_string()).unwrap();
    }
    if booked {
        booking::exercise(dir,signer,base,until,booking_mode);
        return;
    }
    let relay=format!("127.0.0.1:{}",base+3);
    let local=format!("{host}:{}",base+4);
    let backup=format!("{host}:{}",base+5);
    let listener=base+4;
    let header=if regional {"routerx/windows-endpoint/5 v6"}else if measured {"routerx/windows-endpoint/4 v4"}else if automatic {"routerx/windows-endpoint/3 v4"}else if v6 {"routerx/windows-endpoint/2 v6"}else{"routerx/windows-endpoint/1"};
    let mut proof = digest(&SHA256, &cert).as_ref().to_vec();
    let request=if adaptive {format!("routerx/game/2 adaptive {game} {until} 65 9")}
        else{format!("routerx/game/1 {mode} {game} {until}")};
    proof.extend_from_slice(request.as_bytes());
    proof.extend_from_slice(signer.sign(&proof).as_ref());
    fs::write(client.join("game.grant"), &proof).unwrap();
    let grant = Grant::verify(
        &proof,
        signer.public_key().as_ref().try_into().unwrap(),
        now(),
    )
    .unwrap();
    let mut route = digest(&SHA256, image).as_ref().to_vec();
    route.extend_from_slice(digest(&SHA256, &proof).as_ref());
    route.extend_from_slice(
        format!("{header} {listener} {relay} relay.routerx.test {game} {until}")
            .as_bytes(),
    );
    if adaptive{
        route.extend_from_slice(format!(" {backup}").as_bytes());
        if regional {route.extend_from_slice(b" ci other ci");}
    }
    let alternate=if automatic{
        let mut token=digest(&SHA256,&cert).as_ref().to_vec();
        token.extend_from_slice(format!("routerx/game/1 tls {game} {until}").as_bytes());
        token.extend_from_slice(signer.sign(&token).as_ref());
        fs::write(client.join("fallback.grant"),&token).unwrap();
        let mut pin=String::new();
        for byte in digest(&SHA256,&token).as_ref(){
            use std::fmt::Write;
            write!(pin,"{byte:02x}").unwrap();
        }
        let limits=if measured {"1200 400"} else {"1200"};
        route.extend_from_slice(format!(" {limits} {pin}").as_bytes());
        Some(Grant::verify(&token,signer.public_key().as_ref().try_into().unwrap(),now()).unwrap())
    }else{None};
    let route_id=digest(&SHA256,&route);
    if compare || disconnect{
        let mut permit=b"routerx/echo/1".to_vec();
        permit.extend_from_slice(route_id.as_ref());
        permit.extend_from_slice(backup.as_bytes());
        permit.extend_from_slice(signer.sign(&permit).as_ref());
        fs::write(dir.join("probe.signed"),permit).unwrap();
    }
    route.extend_from_slice(signer.sign(&route).as_ref());
    let renew=|primary:&Grant,secondary:Option<&Grant>|{
        let extend=|old:&Grant,text:String|{
            let mut proof=digest(&SHA256,&cert).as_ref().to_vec();
            proof.extend_from_slice(text.as_bytes());
            proof.extend_from_slice(signer.sign(&proof).as_ref());
            assert!(old.extend_game(&proof,signer.public_key().as_ref().try_into().unwrap(),now()));
            proof
        };
        let first=extend(primary,request.replace(&format!(" {until}"),&format!(" {renewed_end}")));
        let mut lease=b"routerx/windows-lease/1".to_vec();
        lease.extend_from_slice(route_id.as_ref());
        lease.extend_from_slice(&u16::try_from(first.len()).unwrap().to_be_bytes());
        lease.extend_from_slice(&first);
        if let Some(old)=secondary{
            lease.extend_from_slice(&extend(old,format!("routerx/game/1 tls {game} {renewed_end}")));
        }
        lease.extend_from_slice(signer.sign(&lease).as_ref());
        fs::write(dir.join("lease.tmp"),lease).unwrap();
        fs::rename(dir.join("lease.tmp"),dir.join("lease.signed")).unwrap();
        println!("Extended live {mode} lease from {until} to {renewed_end}");
    };
    let rt = tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
        .unwrap();
    rt.block_on(async {
        timeout(Duration::from_secs(if lobby{105}else if withdrawal || rotate{60}else{30}), async {
            if let Some(alternate)=alternate{
                let target=TcpListener::bind(&game).await.unwrap();
                let remote=relay.parse().unwrap();
                let credentials=dir.join("server");
                let alternate=std::sync::Arc::new(alternate);
                let active=alternate.clone();
                let (retire,retired)=tokio::sync::oneshot::channel::<()>();
                let tls=tokio::spawn(async move{
                    routerx_core::stream::accept_until(remote,&credentials,active,async {
                        retired.await.expect("TLS retirement sender lost");
                    }).await
                });
                fs::write(dir.join("route.signed"), &route).unwrap();
                let ready=dir.join("state/endpoint");
                while !ready.exists(){sleep(Duration::from_millis(100)).await}
                if measured {
                    // This authenticated endpoint offers only the UDP ALPN.
                    // A completed protocol refusal must not open the TLS origin.
                    let mut token=digest(&SHA256,&cert).as_ref().to_vec();
                    token.extend_from_slice(format!("routerx/game/1 udp {game} {until}").as_bytes());
                    token.extend_from_slice(signer.sign(&token).as_ref());
                    let policy=Grant::verify(&token,signer.public_key().as_ref().try_into().unwrap(),now()).unwrap();
                    let wrong=tunnel::server(remote,&dir.join("server"),&policy).unwrap();
                    let mut denied=TcpStream::connect(&local).await.unwrap();
                    let incoming=timeout(Duration::from_secs(2),wrong.accept()).await.unwrap().unwrap();
                    assert!(incoming.await.is_err());
                    let ended=timeout(Duration::from_secs(2),denied.read(&mut [0u8;1])).await.unwrap();
                    assert!(matches!(ended,Ok(0)|Err(_)));
                    assert!(timeout(Duration::from_millis(350),target.accept()).await.is_err());
                    wrong.close(0u8.into(),b"test complete");
                    wrong.wait_idle().await;
                    drop(wrong);
                    tokio::task::yield_now().await;
                    println!("Incompatible QUIC protocol refused without TLS origin");
                }
                // Consume no QUIC traffic until the game has a live fallback stream.
                let blocked=UdpSocket::bind(remote).await.unwrap();
                let mut first=TcpStream::connect(&local).await.unwrap();
                let mut datagram=[0u8;1600];
                assert!(blocked.recv_from(&mut datagram).await.unwrap().0>=1200);
                let (mut original,_)=target.accept().await.unwrap();
                original.write_all(b"tls").await.unwrap();
                let mut data=[0u8;3];
                first.read_exact(&mut data).await.unwrap();
                assert_eq!(&data,b"tls");
                // Two confirmed timeouts permit a shorter third probe.
                // Retain every existing socket while UDP is unavailable.
                let mut retained=Vec::new();
                for round in 2..=3 {
                    let began=std::time::Instant::now();
                    let mut stream=TcpStream::connect(&local).await.unwrap();
                    let (mut origin,_)=target.accept().await.unwrap();
                    origin.write_all(b"alt").await.unwrap();
                    stream.read_exact(&mut data).await.unwrap();
                    assert_eq!(&data,b"alt");
                    let elapsed=began.elapsed();
                    println!("Authenticated fallback {round} ready after {} ms",elapsed.as_millis());
                    if round==2 || !measured {
                        assert!(elapsed>=Duration::from_millis(1200));
                    } else {
                        assert!(elapsed>=Duration::from_millis(400) && elapsed<Duration::from_millis(1200));
                    }
                    retained.push((stream,origin));
                }
                if measured{
                    renew(&grant,Some(&alternate));
                    while now()<=until+1{sleep(Duration::from_millis(100)).await}
                }
                // Await listener closure, keeping the bounded workers through revocation.
                retire.send(()).expect("TLS listener exited before recovery");
                let mut sessions=tls.await.unwrap().unwrap();
                drop(blocked);
                let available=tunnel::server(remote,&dir.join("server"),&grant).unwrap();
                let shared=tunnel::shared(&grant).await.unwrap();
                let hop=dir.join("unused");
                let quic=tokio::spawn(async move{
                    let incoming=available.accept().await.unwrap();
                    tunnel::serve(incoming,std::sync::Arc::new(grant),shared,hop).await
                });
                let mut second=TcpStream::connect(&local).await.unwrap();
                let (mut recovered,_)=target.accept().await.unwrap();
                recovered.write_all(b"new").await.unwrap();
                second.read_exact(&mut data).await.unwrap();
                assert_eq!(&data,b"new");
                first.write_all(b"old").await.unwrap();
                original.read_exact(&mut data).await.unwrap();
                assert_eq!(&data,b"old");
                for (mut stream,mut origin) in retained {
                    origin.write_all(b"old").await.unwrap();
                    stream.read_exact(&mut data).await.unwrap();
                    assert_eq!(&data,b"old");
                }
                assert!(timeout(Duration::from_millis(300),target.accept()).await.is_err());
                fs::remove_file(client.join("fallback.grant")).unwrap();
                while ready.exists(){sleep(Duration::from_millis(100)).await}
                sessions.shutdown().await;
                if measured{fs::remove_file(dir.join("lease.signed")).unwrap()}
                assert!(!dir.join("state/metrics").exists());
                fs::remove_file(dir.join("route.signed")).unwrap();
                quic.abort();
                println!("Authenticated TLS after UDP timeout, fresh QUIC recovery, retained original stream and paired revocation passed");
                return;
            }
            // The client still has only a game proof and an entry address.
            // Inter-node permissions and the hop key stay with the relays.
            let (grant,exit)=if via {
                assert_eq!(mode,"udp");
                let (entry,exit)=transit::start(dir,&game,until);
                (entry,Some(exit))
            } else {(grant,None)};
            let relay_addr=relay.parse().unwrap();
            let upstream=if recover {backup.parse().unwrap()} else {relay_addr};
            let server=tunnel::server(upstream, &dir.join("server"), &grant).unwrap();
            let mut access=if recover {
                Some(access::Access::start(relay_addr,upstream).await)
            }else{None};
            let grant = std::sync::Arc::new(grant);
            let live=grant.clone();
            let shared=tunnel::shared(&grant).await.unwrap();
            let primary=server.clone();
            let second=if adaptive || compare{
                let other=tunnel::server(backup.parse().unwrap(),&dir.join("server"),&grant).unwrap();
                let policy=grant.clone();
                let state=shared.clone();
                let hop=dir.join("unused");
                Some(tokio::spawn(async move{
                    let incoming=other.accept().await.unwrap();
                    let result=tunnel::serve(incoming,policy,state,hop).await;
                    other.wait_idle().await;
                    result
                }))
            }else{None};
            let hop = dir.join(if via {"hop"} else {"unused"});
            use std::sync::{Arc,atomic::{AtomicUsize,Ordering}};
            let attempts=Arc::new(AtomicUsize::new(0));
            let accepted=attempts.clone();
            let relay_task = tokio::spawn(async move {
                let mut tasks=tokio::task::JoinSet::new();
                loop {
                    tokio::select!{
                        Some(result)=tasks.join_next(), if !tasks.is_empty()=>{
                            let _=result.unwrap();
                        }
                        incoming=server.accept()=>{
                            let Some(incoming)=incoming else {break};
                            accepted.fetch_add(1,Ordering::Relaxed);
                            tasks.spawn(tunnel::serve(incoming,grant.clone(),shared.clone(),hop.clone()));
                        }
                    }
                }
            });
            let active=if managed {dir.join("choices/0")}else{dir.to_owned()};
            if managed {
                fs::create_dir_all(active.join("client")).unwrap();
                fs::write(active.join("client/game.grant"),&proof).unwrap();
            }
            let mut responders=Vec::new();
            let successor=if withdrawal {
                let next=dir.join("choices/1");
                fs::create_dir_all(next.join("client")).unwrap();
                let target=format!("{host}:{}",base+1);
                let mut token=digest(&SHA256,&cert).as_ref().to_vec();
                token.extend_from_slice(format!("routerx/game/1 udp {target} {until}").as_bytes());
                token.extend_from_slice(signer.sign(&token).as_ref());
                let policy=Grant::verify(&token,signer.public_key().as_ref().try_into().unwrap(),now()).unwrap();
                let mut body=digest(&SHA256,image).as_ref().to_vec();
                body.extend_from_slice(digest(&SHA256,&token).as_ref());
                body.extend_from_slice(format!("{header} {listener} {backup} relay.routerx.test {target} {until}").as_bytes());
                body.extend_from_slice(signer.sign(&body).as_ref());
                fs::write(next.join("client/game.grant"),token).unwrap();
                for (name,port) in companions {
                    let bundle=next.join(name);
                    fs::create_dir_all(bundle.join("client")).unwrap();
                    let target=format!("{host}:{port}");
                    let remote=format!("{host}:{}",port+1);
                    let mut token=digest(&SHA256,&cert).as_ref().to_vec();
                    token.extend_from_slice(format!("routerx/game/1 udp {target} {until}").as_bytes());
                    token.extend_from_slice(signer.sign(&token).as_ref());
                    let policy=Grant::verify(&token,signer.public_key().as_ref().try_into().unwrap(),now()).unwrap();
                    let mut route=digest(&SHA256,image).as_ref().to_vec();
                    route.extend_from_slice(digest(&SHA256,&token).as_ref());
                    route.extend_from_slice(format!("{header} {} {remote} relay.routerx.test {target} {until}",port+2).as_bytes());
                    route.extend_from_slice(signer.sign(&route).as_ref());
                    fs::write(bundle.join("client/game.grant"),token).unwrap();
                    fs::write(bundle.join("route.signed"),route).unwrap();
                    let server=tunnel::server(remote.parse().unwrap(),&dir.join("server"),&policy).unwrap();
                    let shared=tunnel::shared(&policy).await.unwrap();
                    let origin=UdpSocket::bind(target).await.unwrap();
                    let root=dir.to_owned();
                    responders.push((origin,tokio::spawn(async move {
                        let incoming=server.accept().await.unwrap();
                        assert!(root.join("state/switch-request").exists(),"early companion dial");
                        let result=tunnel::serve(incoming,Arc::new(policy),shared,root.join("unused")).await;
                        server.wait_idle().await;
                        result
                    })));
                }
                fs::write(next.join("route.signed"),body).unwrap();
                let relay=tunnel::server(backup.parse().unwrap(),&dir.join("server"),&policy).unwrap();
                let shared=tunnel::shared(&policy).await.unwrap();
                Some((relay,Arc::new(policy),shared,target))
            }else{None};
            fs::write(active.join("route.signed"), &route).unwrap();
            let ready = dir.join("state/endpoint");
            let status:&[u8]=if regional{b"single"}else if dual{b"dual"}else{b"ready"};
            while fs::read(&ready).ok().as_deref() != Some(status) {
                sleep(Duration::from_millis(100)).await
            }
            let metrics=dir.join("state/metrics");
            let expected=if dual {8}else{4};
            let counts=loop{
                let stats=fs::read_to_string(&metrics).unwrap_or_default();
                let values:Vec<i64>=stats.split_whitespace().map(|s|s.parse().unwrap()).collect();
                if values.len()==expected{break values}
                sleep(Duration::from_millis(100)).await;
            };
            for (slot,path) in counts.chunks_exact(4).enumerate(){
                assert_eq!(path[0],slot as i64+i64::from(regional));
                assert!((0..=60_000_000).contains(&path[1]));
                assert!((0..=10000).contains(&path[3]));
            }
            if lobby {
                sleep(Duration::from_secs(34)).await;
                assert_eq!(fs::read(&ready).unwrap(),status);
                assert_eq!(attempts.load(Ordering::Relaxed),1,"idle listener redialed");
            }
            let mut buffer = [0; 512];
            let mut mappings=[None;4];
            if parallel && mode=="udp" {
                let destination=UdpSocket::bind(&game).await.unwrap();
                // Try the private port before saturation too. A full table
                // must not mask a missing image filter.
                direct::udp(dir, &destination).await;
                assert!(timeout(Duration::from_millis(400),destination.recv_from(&mut buffer)).await.is_err());
                let mut sockets=Vec::new();
                for _ in 0..5{
                    let socket=UdpSocket::bind(format!("{host}:0")).await.unwrap();
                    socket.connect(&local).await.unwrap();
                    sockets.push(socket);
                }
                for round in 0..10u8 {
                    for (id,socket) in sockets[..4].iter().enumerate(){
                        socket.send(&[round,id as u8]).await.unwrap();
                    }
                    let mut batch=Vec::new();
                    for _ in 0..4{
                        let (n,peer)=destination.recv_from(&mut buffer).await.unwrap();
                        assert_eq!(n,2);
                        assert_eq!(buffer[0],round);
                        let id=buffer[1] as usize;
                        assert_eq!(*mappings[id].get_or_insert(peer),peer);
                        assert!(batch.iter().all(|&(other,prior)|other!=id && prior!=peer));
                        batch.push((id,peer));
                    }
                    if round==0{
                        direct::udp(dir, &destination).await;
                        if !via {
                            direct::downloads(dir,destination.local_addr().unwrap(),true).await;
                            assert!(ready.exists());
                        }
                        sockets[4].send(b"excess").await.unwrap();
                        assert!(timeout(Duration::from_millis(400),destination.recv_from(&mut buffer)).await.is_err());
                    }
                    for (id,peer) in batch.into_iter().rev(){
                        destination.send_to(&[round,id as u8],peer).await.unwrap();
                    }
                    for (id,socket) in sockets[..4].iter().enumerate(){
                        let n=socket.recv(&mut buffer).await.unwrap();
                        assert_eq!(&buffer[..n],&[round,id as u8]);
                    }
                }
                assert_eq!(attempts.load(Ordering::Relaxed),4);
                println!("40 UDP echoes on four distinct stable mappings, excess source denied");
            } else if parallel {
                let destination=TcpListener::bind(&game).await.unwrap();
                let mut sources=Vec::new();
                let mut origins=Vec::new();
                for id in 0..4u8{
                    let mut socket=TcpStream::connect(&local).await.unwrap();
                    socket.write_all(&[id]).await.unwrap();
                    socket.shutdown().await.unwrap();
                    sources.push(socket);
                }
                for _ in 0..4{
                    let (mut origin,_)=destination.accept().await.unwrap();
                    let mut data=Vec::new();
                    origin.read_to_end(&mut data).await.unwrap();
                    assert_eq!(data.len(),1);
                    origins.push((origin,data[0]));
                }
                direct::tcp(dir, &destination).await;
                let mut excess=TcpStream::connect(&local).await.unwrap();
                let _=excess.write_all(b"excess").await;
                assert!(timeout(Duration::from_millis(400),destination.accept()).await.is_err());
                for (mut origin,id) in origins.into_iter().rev(){
                    origin.write_all(&[id,42]).await.unwrap();
                    origin.shutdown().await.unwrap();
                }
                for (id,mut socket) in sources.into_iter().enumerate(){
                    let mut data=Vec::new();
                    socket.read_to_end(&mut data).await.unwrap();
                    assert_eq!(data,[id as u8,42]);
                }
                println!("Four isolated half-closed TCP streams, reversed responses, fifth stream denied");
            } else if mode == "udp" || adaptive {
                let destination = UdpSocket::bind(&game).await.unwrap();
                let source = UdpSocket::bind(if v6{"[::1]:0"}else{"127.0.0.1:0"}).await.unwrap();
                source.connect(&local).await.unwrap();
                let mut mapping = None;
                for i in 0..10u8 {
                    if i==5 && let Some(link)=access.as_mut(){
                        link.interrupt(&source,&destination).await;
                    }
                    if power_cycle && i==5 {
                        let state=dir.join("state");
                        let target=state.join("target");
                        let previous=fs::read(&target).unwrap();
                        fs::write(state.join("power-suspend"),b"1").unwrap();
                        while fs::read(state.join("discovery")).ok().as_deref()!=Some(b"idle"){
                            sleep(Duration::from_millis(100)).await;
                        }
                        assert!(state.join("power-suspend.observed").exists());
                        assert_eq!(fs::read(state.join("route")).unwrap(),b"inactive");
                        assert!(!target.exists() && !ready.exists() && !metrics.exists());
                        // Prove the worker actually surrendered the listener.
                        drop(UdpSocket::bind(&local).await.unwrap());
                        fs::write(state.join("power-resume"),b"1").unwrap();
                        while fs::read(state.join("route")).ok().as_deref()!=Some(b"available"){
                            sleep(Duration::from_millis(100)).await;
                        }
                        assert!(state.join("power-resume.observed").exists());
                        assert_ne!(fs::read(&target).unwrap(),previous);
                        sleep(Duration::from_millis(1200)).await;
                        assert!(!ready.exists() && !metrics.exists());
                        assert_eq!(attempts.load(Ordering::Relaxed),1);
                        fs::write(state.join("power-idle"),b"1").unwrap();
                        while fs::read(&ready).ok().as_deref()!=Some(status){
                            sleep(Duration::from_millis(100)).await;
                        }
                        assert_eq!(attempts.load(Ordering::Relaxed),2);
                        mapping=None;
                    }
                    if i==5 && lobby {
                        renew(&live,None);
                        sleep(Duration::from_secs(34)).await;
                        assert!(now()>until);
                        assert_eq!(attempts.load(Ordering::Relaxed),1);
                    }
                    if i==5 && dual {
                        renew(&live,None);
                        while now()<=until+1{sleep(Duration::from_millis(100)).await}
                        assert_eq!(fs::read(&ready).expect("renewed endpoint vanished before failover"),b"dual");
                        assert!(!second.as_ref().unwrap().is_finished(),"secondary stopped before failover");
                        println!("Renewed dual endpoint survived original expiry; closing primary");
                        primary.close(0u8.into(),b"hosted failover");
                        while fs::read(&ready).ok().as_deref()!=Some(b"single"){
                            sleep(Duration::from_millis(50)).await;
                        }
                    }
                    if dual { println!("Adaptive echo {i}: sending to service"); }
                    let payload = [i; 256];
                    source.send(&payload).await.unwrap();
                    let (len, peer) = destination.recv_from(&mut buffer).await.unwrap();
                    assert_eq!(&buffer[..len], payload);
                    if dual { println!("Adaptive echo {i}: origin received"); }
                    assert_eq!(*mapping.get_or_insert(peer), peer);
                    destination.send_to(&payload, peer).await.unwrap();
                    let n = source.recv(&mut buffer).await.unwrap();
                    assert_eq!(&buffer[..n], payload);
                    if compare && i==2{
                        let mut probes=std::collections::HashMap::new();
                        for _ in 0..24{
                            let (n,from)=destination.recv_from(&mut buffer).await.unwrap();
                            assert_eq!(n,20);
                            assert_eq!(&buffer[..4],b"RXG1");
                            assert_ne!(from,peer);
                            *probes.entry(from).or_insert(0)+=1;
                            destination.send_to(&buffer[..n],from).await.unwrap();
                        }
                        assert_eq!(probes.len(),3);
                        assert!(probes.values().all(|count|*count==8));
                        let path=dir.join("state/comparison");
                        let values=loop{
                            if let Ok(raw)=fs::read_to_string(&path)
                                && raw.ends_with('\n'){
                                break raw.split_whitespace().map(|v|v.parse::<i64>().unwrap()).collect::<Vec<_>>()
                            }
                            sleep(Duration::from_millis(25)).await;
                        };
                        assert!(matches!(values.as_slice(),[0,d,r,a,p] if *d>0 && *r>0 && *a>0 && *p>0));
                        let raw=fs::read_to_string(dir.join("state/comparison-details")).unwrap();
                        let details=raw.split_whitespace().map(|v|v.parse::<i64>().unwrap()).collect::<Vec<_>>();
                        assert_eq!(&details[..5],values.as_slice());
                        assert!(matches!(&details[5..],[d,0,r,0,a,0] if *d>=0 && *r>=0 && *a>=0));
                        assert_eq!(attempts.load(Ordering::Relaxed),2);
                        println!("Matched eight game echoes per path across direct and two authenticated relays. Direct on loopback. Microseconds {values:?}");
                    }
                }
            } else {
                let destination = TcpListener::bind(&game).await.unwrap();
                let mut source = TcpStream::connect(&local).await.unwrap();
                if lobby {
                    let (mut origin,_) = destination.accept().await.unwrap();
                    sleep(Duration::from_secs(8)).await;
                    assert_eq!(attempts.load(Ordering::Relaxed),2);
                    origin.write_all(b"server").await.unwrap();
                    let mut data=[0;6];
                    source.read_exact(&mut data).await.unwrap();
                    assert_eq!(&data,b"server");
                    source.write_all(b"gaming").await.unwrap();
                    origin.read_exact(&mut data).await.unwrap();
                    assert_eq!(&data,b"gaming");
                    renew(&live,None);
                    sleep(Duration::from_secs(34)).await;
                    assert!(now()>until);
                    origin.write_all(b"resume").await.unwrap();
                    source.read_exact(&mut data).await.unwrap();
                    assert_eq!(&data,b"resume");
                    source.shutdown().await.unwrap();
                    assert_eq!(origin.read(&mut data).await.unwrap(),0);
                    origin.shutdown().await.unwrap();
                    assert_eq!(source.read(&mut data).await.unwrap(),0);
                    assert_eq!(attempts.load(Ordering::Relaxed),2);
                } else {
                source.write_all(b"gaming").await.unwrap();
                source.shutdown().await.unwrap();
                let (mut origin, _) = destination.accept().await.unwrap();
                let mut data = Vec::new();
                origin.read_to_end(&mut data).await.unwrap();
                assert_eq!(data, b"gaming");
                origin.write_all(b"response").await.unwrap();
                origin.shutdown().await.unwrap();
                data.clear();
                source.read_to_end(&mut data).await.unwrap();
                assert_eq!(data, b"response");
                }
            }
            if lobby {
                println!("Quiet {mode} lobby and mid-game pause retained the connection without retries");
            }
            if power_cycle {
                println!("Synthetic suspend reclaimed UDP listener, resume waited for consent and echoed five fresh packets");
            }
            if recover{
                assert_eq!(attempts.load(Ordering::Relaxed),1,"access change redialed relay");
                println!("Access loss and NAT port change retained the game peer and one QUIC session across five fresh echoes");
                fs::write(dir.join("state/active-before-crash"),b"1").unwrap();
                while !dir.join("state/recovery-checked").exists(){
                    sleep(Duration::from_millis(100)).await;
                }
                assert!(dir.join("route.signed").exists());
                assert!(!ready.exists());
                assert!(!metrics.exists());
            }
            if disconnect{
                assert_eq!(attempts.load(Ordering::Relaxed),1);
                assert!(!dir.join("state/comparison").exists());
                println!("Signed echo support without user opt-in opened no comparison connection");
                let marker=if revoke {"state/device-echo"} else if withdrawal {"state/managed-echo"} else {"state/echoed"};
                fs::write(dir.join(marker),b"1").unwrap();
                while ready.exists(){sleep(Duration::from_millis(100)).await;}
                assert!(active.join("route.signed").exists());
                if let Some((relay,policy,state,target))=successor {
                    assert_eq!(fs::read_to_string(dir.join("library.version")).unwrap().trim(),"10");
                    while fs::read(dir.join("state/route")).ok().as_deref()!=Some(b"available"){
                        sleep(Duration::from_millis(100)).await;
                    }
                    assert!(timeout(Duration::from_secs(2),relay.accept()).await.is_err(),"replacement dialed without consent");
                    assert!(!ready.exists());
                    let destination=UdpSocket::bind(target).await.unwrap();
                    fs::write(dir.join("state/switch-idle"),b"1").unwrap();
                    let incoming=relay.accept().await.unwrap();
                    assert!(dir.join("state/switch-request").exists(),"selection alone dialed replacement");
                    let task=tokio::spawn(tunnel::serve(incoming,policy,state,dir.join("unused")));
                    while fs::read(&ready).ok().as_deref()!=Some(status){
                        sleep(Duration::from_millis(100)).await;
                    }
                    let source=UdpSocket::bind("127.0.0.1:0").await.unwrap();
                    source.connect(&local).await.unwrap();
                    source.send(b"revision-10").await.unwrap();
                    let (n,peer)=destination.recv_from(&mut buffer).await.unwrap();
                    assert_eq!(&buffer[..n],b"revision-10");
                    destination.send_to(b"replacement",peer).await.unwrap();
                    let n=source.recv(&mut buffer).await.unwrap();
                    assert_eq!(&buffer[..n],b"replacement");
                    assert_eq!(attempts.load(Ordering::Relaxed),1);
                    for ((name,port),(origin,worker)) in companions.into_iter().zip(&responders) {
                        assert!(!worker.is_finished());
                        let socket=UdpSocket::bind("127.0.0.1:0").await.unwrap();
                        socket.connect(("127.0.0.1",port+2)).await.unwrap();
                        socket.send(name.as_bytes()).await.unwrap();
                        let (n,peer)=origin.recv_from(&mut buffer).await.unwrap();
                        assert_eq!(&buffer[..n],name.as_bytes());
                        let reply=format!("{name}-confirmed");
                        origin.send_to(reply.as_bytes(),peer).await.unwrap();
                        let n=socket.recv(&mut buffer).await.unwrap();
                        assert_eq!(&buffer[..n],reply.as_bytes());
                        println!("Signed {name} forwarding confirmed");
                    }
                    // Withdraw just one required grant with all signed routes intact.
                    fs::remove_file(dir.join("choices/1/voice/client/game.grant")).unwrap();
                    while ready.exists(){sleep(Duration::from_millis(100)).await;}
                    for (_,port) in companions {
                        let _released=UdpSocket::bind(("127.0.0.1",port+2)).await.unwrap();
                    }
                    fs::remove_file(dir.join("choices/1/route.signed")).unwrap();
                    task.abort();
                    println!("Signed gameplay switch waited for fresh consent and echoed via revision 10");
                }else if rotate {
                    while !dir.join("state/key-restart-checked").exists() {
                        assert!(now()<until && !ready.exists());
                        sleep(Duration::from_millis(100)).await;
                    }
                    assert!(now()<until && active.join("route.signed").exists());
                    assert_ne!(fs::read(dir.join("device/leaf.der")).unwrap(),cert);
                    assert_eq!(attempts.load(Ordering::Relaxed),1);
                    println!("Replacement identity could not reuse the original grant");

                    // Preserve the game, listener and issuer. Bind the successor to
                    // the enrolled leaf and use a separate relay to observe early dials.
                    let leaf=fs::read(dir.join("device/leaf.der")).unwrap();
                    let mut token=digest(&SHA256,&leaf).as_ref().to_vec();
                    token.extend_from_slice(request.as_bytes());
                    token.extend_from_slice(signer.sign(&token).as_ref());
                    let policy=Grant::verify(&token,signer.public_key().as_ref().try_into().unwrap(),now()).unwrap();
                    let next=tunnel::server(backup.parse().unwrap(),&dir.join("server"),&policy).unwrap();
                    let state=tunnel::shared(&policy).await.unwrap();
                    let destination=UdpSocket::bind(&game).await.unwrap();
                    let mut body=digest(&SHA256,image).as_ref().to_vec();
                    body.extend_from_slice(digest(&SHA256,&token).as_ref());
                    body.extend_from_slice(format!("{header} {listener} {backup} relay.routerx.test {game} {until}").as_bytes());
                    body.extend_from_slice(signer.sign(&body).as_ref());
                    fs::write(client.join("game.grant"),token).unwrap();
                    fs::write(active.join("route.signed"),body).unwrap();
                    while fs::read(dir.join("state/route")).ok().as_deref()!=Some(b"available"){
                        assert!(!ready.exists());
                        sleep(Duration::from_millis(100)).await;
                    }
                    assert!(timeout(Duration::from_secs(2),next.accept()).await.is_err(),"reissued grant reused consent");
                    assert!(!ready.exists() && !metrics.exists());
                    fs::write(dir.join("state/key-idle"),b"1").unwrap();
                    let incoming=next.accept().await.unwrap();
                    assert!(dir.join("state/key-request").exists());
                    let worker=tokio::spawn(tunnel::serve(incoming,Arc::new(policy),state,dir.join("unused")));
                    while fs::read(&ready).ok().as_deref()!=Some(status){
                        sleep(Duration::from_millis(100)).await;
                    }
                    let source=UdpSocket::bind("127.0.0.1:0").await.unwrap();
                    source.connect(&local).await.unwrap();
                    fs::write(dir.join("state/key-active"),b"1").unwrap();
                    while !dir.join("state/key-replay-checked").exists(){
                        assert!(ready.exists());
                        sleep(Duration::from_millis(100)).await;
                    }
                    source.send(b"new-device").await.unwrap();
                    let (n,peer)=destination.recv_from(&mut buffer).await.unwrap();
                    assert_eq!(&buffer[..n],b"new-device");
                    destination.send_to(b"fresh-consent",peer).await.unwrap();
                    let n=source.recv(&mut buffer).await.unwrap();
                    assert_eq!(&buffer[..n],b"fresh-consent");
                    fs::write(dir.join("state/key-echo"),b"1").unwrap();
                    while ready.exists(){sleep(Duration::from_millis(100)).await;}
                    assert!(dir.join("state/key-disconnect").exists());
                    assert_eq!(attempts.load(Ordering::Relaxed),1);
                    worker.abort();
                    println!("Same game echoed after reissue and fresh consent, then disconnected");
                }else if revoke {
                    assert!(dir.join("device.revoked").exists());
                    while fs::read(dir.join("state/route")).ok().as_deref()!=Some(b"inactive"){
                        sleep(Duration::from_millis(100)).await;
                    }
                    assert!(!dir.join("state/target").exists());
                    fs::write(dir.join("state/device-closed"),b"1").unwrap();
                    while !dir.join("state/device-restart-checked").exists(){
                        sleep(Duration::from_millis(100)).await;
                    }
                    assert!(now()<until && active.join("route.signed").exists());
                    assert_eq!(attempts.load(Ordering::Relaxed),1);
                    println!("Device revocation closed active worker and survived restart with valid grant");
                }else{
                    println!("Authenticated disconnect closed active worker with valid grant");
                }
            }
            // Removing only the endpoint grant must stop the worker with the image still active.
            if exit.is_some() {
                transit::check_owners(mappings,true);
            }
            if lobby || dual{
                println!("Completed game echoes; withdrawing extended lease");
                fs::remove_file(dir.join("lease.signed")).unwrap();
                while ready.exists(){sleep(Duration::from_millis(100)).await}
                println!("Expired original route could not outlive lease withdrawal");
            }
            fs::remove_file(active.join("route.signed")).unwrap();
            while ready.exists() {
                sleep(Duration::from_millis(100)).await
            }
            assert!(!metrics.exists());
            if parallel && !via && mode=="udp" {
                direct::downloads(dir,game.parse().unwrap(),false).await;
                assert!(!ready.exists());
            }
            if compare || disconnect{
                assert!(!dir.join("state/comparison").exists());
                fs::remove_file(dir.join("probe.signed")).unwrap();
            }
            if let Some(worker)=second{
                if compare{
                    worker.await.unwrap().unwrap();
                }else if regional{
                    worker.abort();
                    assert_eq!(attempts.load(Ordering::Relaxed),0);
                    println!("R02 signed region selected only slot 1, 10/10 UDP echoes, zero excluded primary dials");
                }else{
                    worker.abort();
                    println!("Dual to single relay verified, 10/10 UDP echoes retained one origin mapping");
                }
            }
            if let Some(exit)=exit {
                // Revocation must release the exit while ingress is still live.
                assert!(!relay_task.is_finished());
                exit.finish().await;
                transit::check_owners(mappings,false);
                let mut reclaimed=Vec::new();
                for peer in mappings {
                    reclaimed.push(UdpSocket::bind(peer.unwrap()).await.unwrap());
                }
                assert_eq!(reclaimed.len(),4);
                assert!(!relay_task.is_finished());
                println!("Reclaimed all four exit ports after revocation while entry stayed live");
            }
            relay_task.abort();
            println!("SCM WFP -> authenticated QUIC -> {mode} {local} verified and revoked");
        })
        .await
        .unwrap()
    });
}
