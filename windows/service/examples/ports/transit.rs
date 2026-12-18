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

pub(super) fn start(dir:&Path,game:&str,end:u64)->(Grant,Exit) {
    let player=fs::read(dir.join("client/leaf.der")).unwrap();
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
            let _=done.unwrap();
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
