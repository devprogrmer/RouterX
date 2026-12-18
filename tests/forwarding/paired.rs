use super::*;
use routerx_core::continuity::{Adaptive, Delivery};

fn loss(dev: &str, drop_all: bool) -> Result<()> {
    let percent = if drop_all { "100%" } else { "0%" };
    assert!(Command::new("sudo")
        .args(["tc","qdisc","replace","dev",dev,"root","netem","loss",percent])
        .status()?.success());
    Ok(())
}

async fn wait_for(flow: &mut Adaptive, mask: [bool;2]) -> Result<()> {
    timeout(Duration::from_secs(12), async {
        while flow.sockets().map(|s| s.is_some()) != mask {
            assert!(flow.next_event().await?.is_empty());
        }
        Ok::<_, Box<dyn std::error::Error + Send + Sync>>(())
    }).await??;
    Ok(())
}

async fn exchange(flow: &mut Adaptive, game: &UdpSocket, origin: &mut Option<SocketAddr>,
                  id: u8, expected: [u64;2]) -> Result<()> {
    let before = flow.traffic();
    let payload = [id; tunnel::MAX_PACKET];
    assert!(flow.send(&payload)?);
    let mut buf = [0; 1200];
    let (n,from) = timeout(Duration::from_secs(2),game.recv_from(&mut buf)).await??;
    assert_eq!(&buf[..n],payload);
    assert_eq!(from.ip(),std::net::Ipv4Addr::new(10,47,0,2));
    assert_eq!(*origin.get_or_insert(from),from);
    // Let both originals reach the shared window before generating the reply.
    assert!(timeout(Duration::from_millis(100),game.recv_from(&mut buf)).await.is_err());
    game.send_to(&payload,from).await?;
    let mut delivered = 0;
    while let Ok(event) = timeout(Duration::from_millis(200),flow.next_event()).await {
        for reply in event? {
            assert_eq!(reply.as_ref(),payload);
            delivered += 1;
        }
    }
    assert_eq!(delivered,1);
    for (i,[sent,received]) in flow.traffic().into_iter().enumerate() {
        assert_eq!([sent-before[i][0],received-before[i][1]],[expected[i];2]);
    }
    Ok(())
}

pub(super) async fn exercise(root: &Path) -> Result<()> {
    for (mode,entry,exit,counts,port) in [
        (Delivery::ActiveActive,"transit-aa","exit-aa",[1,1],39210),
        (Delivery::ActivePassive,"transit-ap","exit-ap",[1,0],39220),
    ] {
        let game = UdpSocket::bind("10.47.0.1:0").await?;
        let _exit = launch(root, format!("0.0.0.0:{port}").parse()?,exit,game.local_addr()?)?;
        let paths = ["192.0.2.2:39201".parse()?, "10.49.0.2:39202".parse()?];
        let _a = launch(root,paths[0],entry,format!("10.46.0.2:{port}").parse()?)?;
        let _b = launch(root,paths[1],entry,format!("10.146.0.2:{port}").parse()?)?;
        let dir = root.join("client");
        let name = "relay.routerx.test";
        assert!(tunnel::connect_adaptive(paths[0],name,&dir).await.is_err());
        assert!(Adaptive::paired([paths[0],paths[0]],name,&dir,mode).is_err());
        let mut flow = Adaptive::paired(paths,name,&dir,mode)?;
        wait_for(&mut flow,[true,true]).await?;
        let [Some((a,first)),Some((b,second))] = flow.sockets() else {panic!("missing socket")};
        assert_ne!(a,b);
        assert_eq!([first,second],paths);
        let mut origin = None;
        exchange(&mut flow,&game,&mut origin,1,counts).await?;
        flow.retire(0);
        assert_eq!(flow.online(),1);
        assert!(flow.sockets()[1].is_some());
        wait_for(&mut flow,[true,true]).await?;
        exchange(&mut flow,&game,&mut origin,2,counts).await?;
        // No explicit retirement for these failures. Both legs must detect silence.
        loss("rxhost",true)?;
        wait_for(&mut flow,[false,true]).await?;
        exchange(&mut flow,&game,&mut origin,3,[0,1]).await?;
        loss("rxother",true)?;
        wait_for(&mut flow,[false,false]).await?;
        assert!(!flow.send(b"stale")?);
        loss("rxother",false)?;
        loss("rxhost",false)?;
        wait_for(&mut flow,[true,true]).await?;
        exchange(&mut flow,&game,&mut origin,4,counts).await?;
        println!("M01 {mode:?} independent sockets and ingress, per-leg tx/rx {counts:?}, failover [0,1], dual outage, rejoin, 4/4 unique echoes, stable exit");
    }
    Ok(())
}
