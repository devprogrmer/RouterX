use super::*;
use routerx_core::fec::{Leg,Scheduler};

async fn expect(game:&UdpSocket, peer:&mut Option<SocketAddr>, ids:&[u8]) -> Result<()> {
    let mut buf=[0;128];
    for &id in ids {
        let (n,from)=timeout(Duration::from_secs(1),game.recv_from(&mut buf)).await??;
        assert_eq!(*peer.get_or_insert(from),from);
        assert_eq!(&buf[..n],&[id;64]);
    }
    Ok(())
}

pub(super) async fn exercise(root:&Path)->Result<()> {
    let game=UdpSocket::bind("203.0.113.1:0").await?;
    let _relay=launch(root,"0.0.0.0:39127".parse()?,"adaptive",game.local_addr()?)?;
    let dir=root.join("client");
    let name="relay.routerx.test";
    let (_ea,a)=tunnel::connect_adaptive("192.0.2.2:39127".parse()?,name,&dir).await?;
    let (_eb,b)=tunnel::connect_adaptive("198.51.100.2:39127".parse()?,name,&dir).await?;
    let mut scheduler=Scheduler::default();
    let mut originals=Vec::new();
    let mut parity=Vec::new();
    for id in 0..16u8 {
        let legs=[Leg{loss_per_mille:10,..Leg::default()};2];
        let out=scheduler.schedule(&[id;64],legs,true,false)?;
        originals.push(out.packet);
        parity.extend(out.repair);
    }
    assert_eq!(parity.len(),4);
    let mut peer=None;
    // Omit shard 1. Parity and its duplicate may arrive before the first leg.
    for id in [3,0,2] {a.send_datagram(originals[id].clone())?;}
    for _ in 0..2 {b.send_datagram(parity[0].clone())?;}
    expect(&game,&mut peer,&[0,1,2,3]).await?;
    b.send_datagram(originals[1].clone())?;

    // Two holes cannot be repaired. The receiver must wake up without another send.
    for id in [7,5] {b.send_datagram(originals[id].clone())?;}
    a.send_datagram(parity[1].clone())?;
    expect(&game,&mut peer,&[5,7]).await?;
    for id in [4,6] {b.send_datagram(originals[id].clone())?;}
    b.send_datagram(parity[1].clone())?;

    // The last shard has no following gap yet. Expire the XOR group independently.
    for id in [8,9,10] {b.send_datagram(originals[id].clone())?;}
    expect(&game,&mut peer,&[8,9,10]).await?;
    tokio::time::sleep(Duration::from_millis(130)).await;
    b.send_datagram(parity[2].clone())?;
    for id in [13,12,15,14] {b.send_datagram(originals[id].clone())?;}
    expect(&game,&mut peer,&[12,13,14,15]).await?;
    a.send_datagram(originals[11].clone())?;
    for extra in parity {b.send_datagram(extra)?;}
    let mut buf=[0;128];
    assert!(timeout(Duration::from_millis(120),game.recv_from(&mut buf)).await.is_err());
    println!("M03 two authenticated legs, 13 ordered unique deliveries, 1 repair, 2 unrecoverable holes, 1 expired tail, no late or duplicate game delivery");
    Ok(())
}
