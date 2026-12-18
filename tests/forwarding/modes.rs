use super::*;
use routerx_core::{continuity::Adaptive, fec::{Optimization,Traffic}};

pub(super) async fn exercise(root: &Path) -> Result<()> {
    for mode in Optimization::ALL {
        for single in [true,false] {
            let game = UdpSocket::bind("203.0.113.1:0").await?;
            let _relay = launch(root,"0.0.0.0:39130".parse()?,"adaptive",game.local_addr()?)?;
            let backup = if single {"198.51.100.2:39131"} else {"198.51.100.2:39130"};
            let paths = ["192.0.2.2:39130".parse()?,backup.parse()?];
            let mut client = Adaptive::optimized(paths,"relay.routerx.test",&root.join("client"),Traffic::Gameplay,mode)?;
            let count = if single {1} else {2};
            while client.online()<count { assert!(client.next_event().await?.is_empty()); }
            assert_eq!(client.relay_load().iter().flatten().count(),count);
            let mut origin = None;
            let mut buf = [0;128];
            let mut delivered = 0;
            for id in 0..12u8 {
                // Same outage, no polling for a replacement during the outage.
                if id==8 {client.retire(0);}
                let payload = [id;96];
                if !client.send(&payload)? {
                    assert!(single && id>=8);
                    continue;
                }
                let (n,peer) = game.recv_from(&mut buf).await?;
                assert_eq!(&buf[..n],payload);
                assert_eq!(*origin.get_or_insert(peer),peer);
                game.send_to(&payload,peer).await?;
                loop {
                    let data = client.next_event().await?;
                    if !data.is_empty() {
                        assert_eq!(data.len(),1);
                        assert_eq!(&data[0][..],payload);
                        break;
                    }
                }
                delivered+=1;
            }
            assert_eq!(delivered,if single {8} else {12});
            assert!(timeout(Duration::from_millis(40),game.recv_from(&mut buf)).await.is_err());
            println!("M04 {mode:?} legs={count} roundtrips={delivered}/12 primary retired at 8");
        }
    }
    Ok(())
}
