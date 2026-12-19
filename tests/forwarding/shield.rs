use super::*;
use routerx_core::{continuity::Adaptive, fec::{Optimization,Traffic}};

pub(super) async fn echo(flow:&mut Adaptive, game:&UdpSocket, peer:&mut Option<SocketAddr>, id:u8)->Result<()> {
    let payload=[id;80];
    assert!(flow.send(&payload)?);
    let mut buf=[0;128];
    let (n,from)=timeout(Duration::from_secs(2),game.recv_from(&mut buf)).await??;
    assert_eq!(&buf[..n],payload);
    assert_eq!(*peer.get_or_insert(from),from);
    game.send_to(&payload,from).await?;
    loop {
        let packets=flow.next_event().await?;
        if !packets.is_empty() {
            assert_eq!(packets.len(),1);
            assert_eq!(&packets[0][..],payload);
            return Ok(());
        }
    }
}

pub(super) async fn exercise(root:&Path)->Result<()> {
    let dir=root.join("client");
    let name="relay.routerx.test";
    let a="192.0.2.2:39132".parse()?;
    let b="198.51.100.2:39132".parse()?;
    {
        let game=UdpSocket::bind("203.0.113.1:0").await?;
        let _first=launch(root,a,"adaptive",game.local_addr()?)?;
        let mut flow=Adaptive::optimized([a,b],name,&dir,Traffic::Gameplay,Optimization::Automatic)?;
        while flow.online()==0 {flow.next_event().await?;}
        let mut origin=None;
        echo(&mut flow,&game,&mut origin,1).await?;
        // Same certificate, grant and game, but a separate UDP mapping. B
        // avoids the fixture's small 5 ms delay on A. It must never join.
        let _other=launch_signed(root,b,"adaptive")?;
        timeout(Duration::from_secs(12),async {
            while flow.protection().rejected==0 {
                let _=timeout(Duration::from_millis(100),flow.next_event()).await;
            }
        }).await?;
        assert_eq!(flow.online(),1);
        echo(&mut flow,&game,&mut origin,2).await?;
        flow.retire(0);
        assert!(!flow.send(b"no egress migration")?);
        println!("S01 rejected alternate egress with same grant and faster interface, retained mapping, stopped on loss");
    }
    for rollback in [false,true] {
        let game=UdpSocket::bind("203.0.113.1:0").await?;
        let _relay=launch(root,"0.0.0.0:39132".parse()?,"adaptive",game.local_addr()?)?;
        let mut flow=Adaptive::optimized([a,b],name,&dir,Traffic::Gameplay,Optimization::LowData)?;
        while flow.online()<2 {flow.next_event().await?;}
        assert_eq!(flow.protection().active,None);
        assert_eq!(flow.protection().sent,[0,0]);
        let mut origin=None;
        flow.initial_preference(Some(0));
        echo(&mut flow,&game,&mut origin,0).await?;
        assert_eq!(flow.protection().active,Some(0));
        assert!(Command::new("sudo").args(["tc","qdisc","replace","dev","rxhost","root","netem","delay","45ms"]).status()?.success());
        for id in 1..=24 {
            tokio::time::sleep(Duration::from_millis(300)).await;
            echo(&mut flow,&game,&mut origin,id).await?;
            if flow.protection().trial.is_some(){break}
        }
        let trial=flow.protection();
        let [Some(a_delay),Some(b_delay)]=trial.ingress_us else {panic!("missing authenticated timing")};
        assert!(a_delay[1]>=40_000 && a_delay[2]>=a_delay[1]);
        assert!(b_delay[0]>0 && b_delay[0]<=b_delay[1] && b_delay[1]<=b_delay[2]);
        assert!(trial.scores_us[0].unwrap()>trial.scores_us[1].unwrap());
        assert_eq!((trial.active,trial.trial,trial.sent[1]),(Some(0),Some(1),1));
        assert!(trial.sent[0]>=3);
        assert_eq!(flow.online(),2);
        if rollback {flow.retire(1);}
        else {tokio::time::sleep(Duration::from_millis(850)).await;}
        echo(&mut flow,&game,&mut origin,30).await?;
        let after=flow.protection();
        assert_eq!(after.trial,None);
        assert_eq!(after.active,Some(usize::from(!rollback)));
        assert_eq!(after.rollbacks,u64::from(rollback));
        assert_eq!(after.sent[usize::from(!rollback)],trial.sent[usize::from(!rollback)]+1);
        assert!(Command::new("sudo").args(["tc","qdisc","del","dev","rxhost","root"]).status()?.success());
        println!("S01 prewarmed both legs, trial={trial:?}, after={after:?}, rollback={rollback}, stable game peer");
    }
    Ok(())
}
