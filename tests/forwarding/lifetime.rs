//! Hosted namespace only. Duplicate synthetic encrypted datagrams in memory.
//! Both sockets are connected to fixed test peers. No packet data is logged.
use super::{Duration, Path, Result, UdpSocket, launch_signed, timeout, tunnel};
use ring::{digest, rand::SystemRandom, signature::{Ed25519KeyPair, KeyPair}};
use routerx_core::grant::Grant;
use std::{fs, net::SocketAddr};

struct Duplicate {
    to_game: Vec<u8>,
    to_player: Vec<u8>,
}

// Keep the outer address identical across the two relay processes. Drive
// the test sockets only while the matching client operation is pending.
async fn drive<T>(
    inside: &UdpSocket,
    outside: &UdpSocket,
    operation: impl Future<Output=Result<T>>,
    mut sample: Option<&mut Duplicate>,
) -> Result<T> {
    tokio::pin!(operation);
    let mut outbound=[0u8;2048];
    let mut inbound=[0u8;2048];
    loop {
        tokio::select! {
            done=&mut operation=>return done,
            n=inside.recv(&mut outbound)=>{
                let packet=&outbound[..n?];
                if let Some(copy)=sample.as_deref_mut()
                    && (960..1100).contains(&packet.len()) && copy.to_game.is_empty() {
                    copy.to_game=packet.to_vec();
                }
                outside.send(packet).await?;
            }
            n=outside.recv(&mut inbound)=>{
                let packet=&inbound[..n?];
                if let Some(copy)=sample.as_deref_mut()
                    && (960..1100).contains(&packet.len()) && copy.to_player.is_empty() {
                    copy.to_player=packet.to_vec();
                }
                inside.send(packet).await?;
            }
        }
    }
}

async fn exchange(game:&UdpSocket,link:&quinn::Connection,tag:u8)->Result<SocketAddr>{
    link.send_datagram(vec![tag;960].into())?;
    let mut payload=[0;1024];
    let (n,peer)=game.recv_from(&mut payload).await?;
    assert_eq!(&payload[..n],&[tag;960]);
    game.send_to(&[tag+1;960],peer).await?;
    assert_eq!(link.read_datagram().await?.as_ref(),&[tag+1;960]);
    Ok(peer)
}

pub(super) async fn restart_and_expire(root:&Path)->Result<()> {
    let relay="198.51.100.2:39130".parse()?;
    let game=UdpSocket::bind("203.0.113.1:0").await?;
    let outside=UdpSocket::bind("198.51.100.1:0").await?;
    outside.connect(relay).await?;
    let client=root.join("client");
    let server=root.join("server");
    let cert=fs::read(client.join("leaf.der"))?;
    let mut proof=digest::digest(&digest::SHA256,&cert).as_ref().to_vec();
    let key=Ed25519KeyPair::generate_pkcs8(&SystemRandom::new()).map_err(|_|"fixture key")?;
    let signer=Ed25519KeyPair::from_pkcs8(key.as_ref()).map_err(|_|"fixture signer")?;
    let end=Grant::now()+12;
    proof.extend_from_slice(format!("routerx/game/1 udp {} {end}",game.local_addr()?).as_bytes());
    proof.extend_from_slice(signer.sign(&proof).as_ref());
    fs::write(server.join("authority.pub"),signer.public_key().as_ref())?;
    fs::write(server.join("game.grant"),&proof)?;
    let mut saved=Duplicate{to_game:Vec::new(),to_player:Vec::new()};
    for generation in 0..2 {
        let mut worker=launch_signed(root,relay,"udp")?;
        let raw=std::net::UdpSocket::bind("127.0.0.1:0")?;
        let inside=UdpSocket::bind("127.0.0.1:0").await?;
        inside.connect(raw.local_addr()?).await?;
        let dial=tunnel::connect_protected(inside.local_addr()?,"relay.routerx.test",&client,raw);
        let (_ep,link)=drive(&inside,&outside,dial,None).await?;
        // Finish the handshake before sampling. The size band excludes
        // ACKs and MTU probes from the controlled application exchange.
        let source=drive(&inside,&outside,exchange(&game,&link,1),None).await?;
        if generation==0 {
            assert_eq!(drive(&inside,&outside,exchange(&game,&link,3),Some(&mut saved)).await?,source);
            assert!((960..1100).contains(&saved.to_game.len()));
            assert!((960..1100).contains(&saved.to_player.len()));
        }
        for phase in 0..2 {
            if phase==1 {
                link.force_key_update();
                assert_eq!(drive(&inside,&outside,exchange(&game,&link,5),None).await?,source);
            }
            outside.send(&saved.to_game).await?;
            inside.send(&saved.to_player).await?;
            drive(&inside,&outside,async {
                let mut buf=[0;1024];
                tokio::select! {
                    result=game.recv_from(&mut buf)=>{result?;Err("duplicate reached origin".into())},
                    result=link.read_datagram()=>{result?;Err("duplicate reached player".into())},
                    _=tokio::time::sleep(Duration::from_millis(150))=>Ok(()),
                }
            },None).await?;
            assert_eq!(drive(&inside,&outside,exchange(&game,&link,7),None).await?,source);
        }
        if generation==0 {
            drop(worker);
            continue;
        }
        assert!(Grant::now()<end);
        while worker.0.try_wait()?.is_none() {
            tokio::time::sleep(Duration::from_millis(100)).await;
        }
        assert!(worker.0.wait()?.success());
        assert!(Grant::now()>=end);
        assert!(Grant::verify(&proof,signer.public_key().as_ref().try_into()?,Grant::now()).is_none());
        outside.send(&saved.to_game).await?;
        assert!(timeout(Duration::from_millis(200),game.recv_from(&mut [0;1024])).await.is_err());
    }
    println!("Bidirectional encrypted duplicates rejected across key changes and relay restart. Original signed expiry stopped the replacement.");
    Ok(())
}
