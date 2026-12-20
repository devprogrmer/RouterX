//! Additional configured-mode run with an independent, loopback-only exit.
use ring::{digest::{SHA256,digest},rand::SystemRandom,signature::{Ed25519KeyPair,KeyPair}};
use routerx_core::{grant::Grant,tunnel};
use std::{fs,path::Path,sync::Arc};
use tokio::task::JoinHandle;

fn issue(leaf:&[u8],kind:&str,target:&str,end:u64)->Grant {
    let seed=Ed25519KeyPair::generate_pkcs8(&SystemRandom::new()).unwrap();
    let issuer=Ed25519KeyPair::from_pkcs8(seed.as_ref()).unwrap();
    let mut body=digest(&SHA256,leaf).as_ref().to_vec();
    body.extend_from_slice(format!("routerx/game/1 {kind} {target} {end}").as_bytes());
    body.extend_from_slice(issuer.sign(&body).as_ref());
    Grant::verify(&body,issuer.public_key().as_ref().try_into().unwrap(),Grant::now()).unwrap()
}

pub(super) struct Exit(JoinHandle<usize>);

// The exit binds a wildcard UDP socket. A successful bind to the specific
// loopback address does not prove that the wildcard owner released it.
// Check the fixture PID and family without logging the system socket table.
pub(super) fn check_owners(mappings:[Option<std::net::SocketAddr>;4],live:bool) {
    let system=std::env::var_os("SystemRoot").unwrap();
    let result=std::process::Command::new(Path::new(&system).join("System32/netstat.exe"))
        .arg("-ano").output().unwrap();
    assert!(result.status.success());
    let data=String::from_utf8_lossy(&result.stdout);
    let pid=std::process::id().to_string();
    let endpoints:Vec<std::net::SocketAddr>=data.lines().filter_map(|line|{
        let mut fields=line.split_whitespace();
        if fields.next()? != "UDP" {return None}
        let addr=fields.next()?;
        if fields.next_back()? != pid {return None}
        addr.parse().ok()
    }).collect();
    // The entry relay still owns its socket in both samples.
    assert!(!endpoints.is_empty(),"fixture UDP inventory missing");
    for peer in mappings {
        let peer=peer.unwrap();
        let owned=endpoints.iter().any(|addr|addr.port()==peer.port()
            && addr.is_ipv4()==peer.is_ipv4()
            && (addr.ip().is_unspecified() || addr.ip()==peer.ip()));
        assert_eq!(owned,live,"unexpected exit socket ownership");
    }
}

pub(super) fn start(dir:&Path,game:&str,end:u64)->(Grant,Exit) {
    let player=fs::read(dir.join("device/leaf.der")).unwrap();
    let hop=fs::read(dir.join("hop/leaf.der")).unwrap();
    assert_ne!(player,hop);
    let policy=Arc::new(issue(&hop,"exit-udp",game,end));
    let exit=tunnel::server("127.0.0.1:0".parse().unwrap(),&dir.join("server"),&policy).unwrap();
    let entry=issue(&player,"transit-udp",&exit.local_addr().unwrap().to_string(),end);
    let worker=tokio::spawn(async move {
        let mut flows=tokio::task::JoinSet::new();
        for _ in 0..4 {
            let incoming=exit.accept().await.unwrap();
            flows.spawn(tunnel::serve(incoming,policy.clone(),None,Default::default()));
        }
        let mut released=0;
        while let Some(done)=flows.join_next().await {
            done.unwrap().expect("expected authenticated UDP disconnect at the exit");
            released+=1;
        }
        released
    });
    (entry,Exit(worker))
}

impl Exit {
    pub(super) async fn finish(self) {
        let closed=tokio::time::timeout(std::time::Duration::from_secs(5),self.0).await.unwrap().unwrap();
        assert_eq!(closed,4);
        println!("Configured UDP traversed a separately authorized exit and released all four origin mappings");
    }
}
