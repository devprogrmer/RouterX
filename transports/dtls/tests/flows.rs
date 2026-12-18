use ring::{digest::{SHA256, digest}, rand::SystemRandom, signature::{Ed25519KeyPair, KeyPair}};
use routerx_core::{grant::Grant, tunnel::MAX_PACKET};
use routerx_dtls::{Identity, Policy, client, relay};
use std::{fs, net::SocketAddr, path::PathBuf, time::Duration};
use tokio::{net::UdpSocket, time::timeout};

const NAME: &str = "relay.routerx.test";

fn identity(name: &str, trust: &str) -> Identity {
    let dir = PathBuf::from(std::env::var_os("RX_CERTS").unwrap());
    let read = |file: String| fs::read(dir.join(file)).unwrap();
    Identity {
        leaf: read(format!("{name}.leaf")),
        key: read(format!("{name}.pk8")),
        peer_root: read(format!("{trust}.der")),
    }
}

fn proof(game: SocketAddr, player: &Identity, end: u64) -> Policy {
    let key = Ed25519KeyPair::generate_pkcs8(&SystemRandom::new()).unwrap();
    let signer = Ed25519KeyPair::from_pkcs8(key.as_ref()).unwrap();
    let mut body = digest(&SHA256, &player.leaf).as_ref().to_vec();
    body.extend(format!("routerx/game/1 dtls {game} {end}").as_bytes());
    body.extend_from_slice(signer.sign(&body).as_ref());
    Policy { game, authority: signer.public_key().as_ref().try_into().unwrap(), proof: body, counters:Default::default() }
}

fn copy(p: &Policy) -> Policy {
    Policy { game: p.game, authority: p.authority, proof: p.proof.clone(), counters:p.counters.clone() }
}

async fn socket(addr: &str) -> UdpSocket { UdpSocket::bind(addr).await.unwrap() }
async fn pair(addr: &str) -> (UdpSocket, UdpSocket) {
    let a = socket(addr).await;
    let b = socket(addr).await;
    a.connect(b.local_addr().unwrap()).await.unwrap();
    b.connect(a.local_addr().unwrap()).await.unwrap();
    (a,b)
}

async fn quiet(s: &UdpSocket) {
    assert!(timeout(Duration::from_millis(150), s.recv_from(&mut [0; 2048])).await.is_err());
}

async fn exchange(addr: &str) {
    let game = socket(addr).await;
    let player = identity("client", "server");
    let grant = proof(game.local_addr().unwrap(), &player, Grant::now()+30);
    let server = identity("server", "client");
    let (writer, local) = pair(addr).await;
    let (up, left) = pair(addr).await;
    let (down, right) = pair(addr).await;
    let other = socket(addr).await;
    let dest = down.local_addr().unwrap();
    let stats=grant.counters.clone();
    let c = tokio::spawn(client(player, copy(&grant), NAME.into(), up, local));
    let r = tokio::spawn(relay(server, grant, down));
    let proxy = tokio::spawn(async move {
        let mut a = [0; 2048];
        let mut b = [0; 2048];
        loop {
            tokio::select! {
                n = left.recv(&mut a) => {
                    let n = n.unwrap();
                    assert!(n <= 1232);
                    // An encrypted duplicate sent *first* from a changed source port.
                    other.send_to(&a[..n], dest).await.unwrap();
                    right.send(&a[..n]).await.unwrap();
                    right.send(&a[..n]).await.unwrap();
                },
                n = right.recv(&mut b) => {
                    let n = n.unwrap();
                    assert!(n <= 1232);
                    left.send(&b[..n]).await.unwrap();
                    left.send(&b[..n]).await.unwrap();
                }
            }
        }
    });
    let mut buf = [0; MAX_PACKET+1];
    let mut mapping = None;
    for size in [4, MAX_PACKET, 0, 17] {
        let payload = vec![size as u8; size];
        writer.send(&payload).await.unwrap();
        let reply = timeout(Duration::from_secs(4),game.recv_from(&mut buf)).await;
        if c.is_finished() { panic!("client exited: {:?}",c.await); }
        if r.is_finished() { panic!("relay exited: {:?}",r.await); }
        let (n,peer) = reply.unwrap().unwrap();
        assert_eq!(&buf[..n],payload);
        assert_eq!(*mapping.get_or_insert(peer),peer);
        game.send_to(&payload,peer).await.unwrap();
        let n = writer.recv(&mut buf).await.unwrap();
        assert_eq!(&buf[..n],payload);
        quiet(&game).await;
        quiet(&writer).await;
    }
    writer.send(&buf).await.unwrap();
    game.send_to(&buf,mapping.unwrap()).await.unwrap();
    quiet(&game).await;
    quiet(&writer).await;
    assert!(!proxy.is_finished() && !c.is_finished() && !r.is_finished());
    use std::sync::atomic::Ordering::Relaxed;
    assert_eq!(stats.connected.load(Relaxed),2);
    assert_eq!(stats.sent.load(Relaxed),8);
    assert_eq!(stats.delivered.load(Relaxed),8);
    assert_eq!(stats.oversized.load(Relaxed),2);
    assert_eq!(stats.denied.load(Relaxed),0);
    c.abort();
    r.abort();
    proxy.abort();
}

#[tokio::test]
async fn authenticated_dual_stack_replay_and_bounds() {
    for addr in ["127.0.0.1:0","[::1]:0"] {
        timeout(Duration::from_secs(12), exchange(addr)).await.unwrap();
    }
}

#[tokio::test]
async fn replacement_requires_a_new_handshake_and_keeps_original_expiry() {
    let addr="127.0.0.1:0";
    let game=socket(addr).await;
    let p=proof(game.local_addr().unwrap(), &identity("client","server"), Grant::now()+6);
    let mut previous=None;
    let mut buf=[0;1233];
    for generation in 0..2 {
        let (writer,local)=pair(addr).await;
        let (up,left)=pair(addr).await;
        let (down,right)=pair(addr).await;
        let r=tokio::spawn(relay(identity("server","client"),copy(&p),down));
        if let Some((old,record))=previous.take() {
            let stale: Vec<u8>=record;
            assert_ne!(right.local_addr().unwrap(),old);
            right.send(&stale).await.unwrap();
            quiet(&game).await;
        }
        let c=tokio::spawn(client(identity("client","server"),copy(&p),NAME.into(),up,local));
        let (capture,mut captured)=tokio::sync::mpsc::channel(16);
        let proxy=tokio::spawn(async move {
            let mut a=[0;1233];
            let mut b=[0;1233];
            loop {
                tokio::select! {
                    n=left.recv(&mut a)=>{
                        let Ok(n)=n else {break};
                        if capture.send((right.local_addr().unwrap(),a[..n].to_vec())).await.is_err()
                            || right.send(&a[..n]).await.is_err(){break}
                    }
                    n=right.recv(&mut b)=>{
                        let Ok(n)=n else {break};
                        if left.send(&b[..n]).await.is_err(){break}
                    }
                }
            }
        });
        writer.send(&[generation; 1000]).await.unwrap();
        let (n,peer)=timeout(Duration::from_secs(2),game.recv_from(&mut buf)).await.unwrap().unwrap();
        assert_eq!(&buf[..n],&[generation;1000]);
        game.send_to(b"reply",peer).await.unwrap();
        let n=timeout(Duration::from_secs(1),writer.recv(&mut buf)).await.unwrap().unwrap();
        assert_eq!(&buf[..n],b"reply");
        // Capture a known application record after the handshake.
        while captured.try_recv().is_ok() {}
        writer.send(&[generation; 1100]).await.unwrap();
        let (n,source)=timeout(Duration::from_secs(1),game.recv_from(&mut buf)).await.unwrap().unwrap();
        assert_eq!(source,peer);
        assert_eq!(&buf[..n],&[generation;1100]);
        while let Ok((tuple,record))=captured.try_recv(){
            if record.len()>=1100 {previous=Some((tuple,record))}
        }
        assert!(previous.is_some());
        if generation==0 {
            c.abort();
            r.abort();
            proxy.abort();
            let _=tokio::join!(c,r,proxy);
        } else {
            let (client_result,relay_result)=timeout(Duration::from_secs(7),async{tokio::join!(c,r)}).await.unwrap();
            for result in [client_result,relay_result] {
                assert_eq!(result.unwrap().unwrap_err().to_string(),"expired");
            }
            proxy.abort();
            let _released=UdpSocket::bind(peer).await.unwrap();
        }
    }
}

#[tokio::test]
async fn reject_before_game_delivery() {
    for case in ["dns", "root", "grant", "peer", "usage", "scope", "target", "expired"] {
        let addr = "127.0.0.1:0";
        let game = socket(addr).await;
        let (writer, local) = pair(addr).await;
        let (a,b) = pair(addr).await;
        let name = if case=="dns" { "wrong.routerx.test" } else { NAME };
        let player = identity(if case=="usage" {"wrongusage"} else {"client"},
                              if case=="root" {"client"} else {"server"});
        let end = Grant::now() + if case=="expired" {0} else {30};
        let p = proof(game.local_addr().unwrap(), &player, end);
        let mut q = copy(&p);
        match case {
            "grant" => q.proof[1] ^= 1,
            "peer" => q = proof(p.game, &identity("another","server"), end),
            "scope" => q = proof(p.game, &player, end),
            "target" => q.game = writer.local_addr().unwrap(),
            _ => {}
        }
        let c = tokio::spawn(client(player,p,name.into(),a,local));
        let r = tokio::spawn(relay(identity("server","client"),q,b));
        let _ = writer.send(b"never deliver").await;
        // Check the verifying side. Its peer can see an ICMP error when
        // the failing endpoint releases its socket first.
        let (verifier, remote) = if matches!(case, "dns" | "root") {(c,r)} else {(r,c)};
        let error = timeout(Duration::from_secs(3),verifier).await.unwrap();
        quiet(&game).await;
        remote.abort();
        let why = error.unwrap().unwrap_err().to_string();
        println!("rejected {case}: {why}");
        match case {
            "grant" | "expired" => assert_eq!(why,"invalid game proof"),
            "peer" | "target" => assert_eq!(why,"unauthorized game or client"),
            "scope" => assert_eq!(why,"unauthorized record"),
            _ => assert!(why.contains("certificate")),
        }
    }
}
