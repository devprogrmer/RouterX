//! Hosted namespace only. Duplicate synthetic encrypted datagrams in memory.
//! Both sockets are connected to fixed test peers. No packet data is logged.
use super::{Duration, Instant, Path, Result, TcpListener, UdpSocket, launch, launch_signed, timeout, tunnel};
use ring::{digest, rand::SystemRandom, signature::{Ed25519KeyPair, KeyPair}};
use routerx_core::grant::Grant;
use std::{fs, net::SocketAddr};
use tokio::io::{AsyncReadExt, AsyncWriteExt};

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

fn short_grant(root:&Path, mode:&str, game:SocketAddr, end:u64)->Result<(Vec<u8>,[u8;32])> {
    let client=root.join("client");
    let server=root.join("server");
    let cert=fs::read(client.join("leaf.der"))?;
    let mut proof=digest::digest(&digest::SHA256,&cert).as_ref().to_vec();
    let key=Ed25519KeyPair::generate_pkcs8(&SystemRandom::new()).map_err(|_|"fixture key")?;
    let signer=Ed25519KeyPair::from_pkcs8(key.as_ref()).map_err(|_|"fixture signer")?;
    proof.extend_from_slice(format!("routerx/game/1 {mode} {game} {end}").as_bytes());
    proof.extend_from_slice(signer.sign(&proof).as_ref());
    fs::write(server.join("authority.pub"),signer.public_key().as_ref())?;
    fs::write(server.join("game.grant"),&proof)?;
    Ok((proof,signer.public_key().as_ref().try_into()?))
}

pub(super) async fn restart_and_expire(root:&Path)->Result<()> {
    let relay="198.51.100.2:39130".parse()?;
    let game=UdpSocket::bind("203.0.113.1:0").await?;
    let outside=UdpSocket::bind("198.51.100.1:0").await?;
    outside.connect(relay).await?;
    let client=root.join("client");
    let end=Grant::now()+12;
    let (proof,authority)=short_grant(root,"udp",game.local_addr()?,end)?;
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
        assert!(Grant::verify(&proof,&authority,Grant::now()).is_none());
        outside.send(&saved.to_game).await?;
        assert!(timeout(Duration::from_millis(200),game.recv_from(&mut [0;1024])).await.is_err());
    }
    println!("Bidirectional encrypted duplicates rejected across key changes and relay restart. Original signed expiry stopped the replacement.");
    Ok(())
}

// Keep both peers alive. Neither a client-side FIN nor application close
// may be the reason an abandoned origin socket becomes available again.
pub(super) async fn silent_peers(root:&Path)->Result<()> {
    let addr="198.51.100.2:39131".parse()?;
    let listener=TcpListener::bind("203.0.113.1:0").await?;
    let mut relay=launch(root,addr,"tcp",listener.local_addr()?)?;
    let outside=UdpSocket::bind("198.51.100.1:0").await?;
    outside.connect(addr).await?;
    let raw=std::net::UdpSocket::bind("127.0.0.1:0")?;
    let inside=UdpSocket::bind("127.0.0.1:0").await?;
    inside.connect(raw.local_addr()?).await?;
    let client=root.join("client");
    let name="relay.routerx.test";
    let dial=tunnel::connect_protected(inside.local_addr()?,name,&client,raw);
    let (_endpoint,conn)=drive(&inside,&outside,dial,None).await?;
    let (mut send,mut recv)=conn.open_bi().await?;
    let mut origin=drive(&inside,&outside,async {
        send.write_all(b"X").await?;
        let (mut game,_)=listener.accept().await?;
        assert_eq!(game.read_u8().await?,b'X');
        game.write_all(b"Y").await?;
        let mut reply=[0];
        recv.read_exact(&mut reply).await?;
        assert_eq!(reply,[b'Y']);
        Ok(game)
    },None).await?;
    // Stop driving both directions, including transport pings and ACKs.
    // The TCP grant still has about a minute left. Its worker must survive.
    let started=Instant::now();
    let silent=async {
        assert_eq!(timeout(Duration::from_secs(36),origin.read(&mut [0])).await??,0);
        assert!(started.elapsed()>=Duration::from_secs(28));
        assert!(relay.0.try_wait()?.is_none());
        println!("Silent QUIC origin released after {} ms with relay still active",started.elapsed().as_millis());
        Ok::<(),Box<dyn std::error::Error+Send+Sync>>(())
    };
    // A TLS session has no QUIC idle timer. Give it a separate short grant
    // after the first process has loaded its immutable TCP authorization.
    let tls=async {
        let addr="198.51.100.2:39132".parse()?;
        let game=TcpListener::bind("203.0.113.1:0").await?;
        let end=Grant::now()+12;
        short_grant(root,"tls",game.local_addr()?,end)?;
        let mut worker=launch_signed(root,addr,"tls")?;
        let mut player=routerx_core::stream::connect(addr,name,&client).await?;
        player.write_all(b"Z").await?;
        player.flush().await?;
        let (mut origin,_)=game.accept().await?;
        assert_eq!(origin.read_u8().await?,b'Z');
        assert!(Grant::now()<end);
        assert_eq!(timeout(Duration::from_secs(15),origin.read(&mut [0])).await??,0);
        assert!(Grant::now()>=end);
        while worker.0.try_wait()?.is_none() {
            tokio::time::sleep(Duration::from_millis(100)).await;
        }
        assert!(worker.0.wait()?.success());
        println!("Silent TLS origin released at signed expiry with player still open");
        Ok::<(),Box<dyn std::error::Error+Send+Sync>>(())
    };
    tokio::try_join!(silent,tls)?;
    Ok(())
}
