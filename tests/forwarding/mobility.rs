use super::*;
use routerx_core::mobility::{Session,Transport};
use std::collections::BTreeSet;
use tokio::time::{sleep,sleep_until};

const COUNT:usize=720;
const SIZE:usize=96;
const PERIOD:Duration=Duration::from_millis(50);

fn gateway(n:u8,args:&[&str])->Result<String>{
    let output=Command::new("sudo").args(["-n","ip","netns","exec",&format!("rxgate{n}")])
        .args(args).output()?;
    if !output.status.success(){return Err(format!("gateway {n} operation failed: {}",String::from_utf8_lossy(&output.stderr)).into())}
    Ok(String::from_utf8(output.stdout)?)
}

fn mappings(n:u8,base:u16)->Result<()> {
    let rows=gateway(n,&["conntrack","-L","-p","udp"])?;
    for i in 0..2 {
        assert!(rows.lines().any(|row|row.contains(&format!("src=198.18.{n}.1 dst=198.18.96.254"))
            && row.contains(&format!("dport={}",39300+i))
            && row.contains(&format!("dst=198.18.{n}.5"))
            && row.contains(&format!("dport={}",base+i))),"missing translation {n} {base} {i}");
    }
    println!("S02 TCP and UDP verified ingress {n} translated ports {base} and {}",base+1);
    Ok(())
}

fn churn(n:u8)->Result<()> {
    gateway(n,&["nft","flush","chain","ip","mobile","post",";",
        "add","rule","ip","mobile","post","udp","dport","39300","snat","to",&format!("198.18.{n}.5:44000"),";",
        "add","rule","ip","mobile","post","udp","dport","39301","snat","to",&format!("198.18.{n}.5:44001")])?;
    for port in ["39300","39301"] {
        gateway(n,&["conntrack","-D","-p","udp","--dport",port])?;
    }
    Ok(())
}

fn access()->Result<[std::net::UdpSocket;2]>{
    Ok([std::net::UdpSocket::bind("198.18.94.1:0")?,std::net::UdpSocket::bind("198.18.95.1:0")?])
}

fn record(id:usize)->[u8;SIZE] {
    let mut bytes=[id as u8;SIZE];
    bytes[..4].copy_from_slice(&(id as u32).to_be_bytes());
    bytes
}

#[derive(Default)]
struct Delivery {
    ids:BTreeSet<usize>,
    last:Option<Instant>,
    gaps:[u128;6],
}
impl Delivery {
    fn observe(&mut self,bytes:&[u8]) {
        let id=u32::from_be_bytes(bytes[..4].try_into().unwrap()) as usize;
        assert!(id<COUNT && self.ids.insert(id));
        assert_eq!(bytes,record(id));
        let now=Instant::now();
        if let Some(last)=self.last.replace(now) {
            let gap=&mut self.gaps[id/120];
            *gap=(*gap).max(now.duration_since(last).as_millis());
        }
    }
    fn report(&self,label:&str) {
        let missing:Vec<_>=(0..6).map(|p|120-self.ids.range(p*120..(p+1)*120).count()).collect();
        println!("S02 {label} delivered={}/720 missing={missing:?} max_interarrival_ms={:?}",self.ids.len(),self.gaps);
        assert!(missing.iter().all(|&count|count<60));
        assert!(self.gaps.iter().all(|&ms|ms<3000));
        assert!(self.ids.contains(&0) && self.ids.contains(&(COUNT-1)));
    }
}

pub(super) async fn exercise(root:&Path)->Result<()> {
    let listener=TcpListener::bind("203.0.113.1:0").await?;
    let game=UdpSocket::bind("203.0.113.1:0").await?;
    let a="198.18.96.254:39300".parse()?;
    let b="198.18.96.254:39301".parse()?;
    let _tcp=launch(root,a,"tcp",listener.local_addr()?)?;
    let _udp=launch(root,b,"udp",game.local_addr()?)?;
    let client=root.join("client");
    let name="relay.routerx.test";
    let tcp=Session::connect(a,name,&client,access()?,Transport::Tcp).await?;
    let udp=Session::connect(b,name,&client,access()?,Transport::Udp).await?;
    let ids=[tcp.connection().stable_id(),udp.connection().stable_id()];
    assert!(tcp.network_changed(2).is_err());
    assert_eq!(tcp.active(),0);
    let (mut send,mut recv)=tunnel::open_game_stream(tcp.connection()).await?;
    let (mut stream,peer)=listener.accept().await?;
    stream.set_nodelay(true)?;
    let mut tcp_rx=Delivery::default();
    let mut udp_rx=Delivery::default();
    let mut tcp_game=Delivery::default();
    let mut udp_game=Delivery::default();
    let mut origin=None;
    let start=Instant::now();
    let drive=async {
        for id in 0..COUNT {
            sleep_until((start+PERIOD*id as u32).into()).await;
            match id {
                110=>mappings(94,43000)?,
                120=>churn(94)?,
                230=>mappings(94,44000)?,
                240=>{gateway(94,&["sysctl","-qw","net.ipv4.ip_forward=0"])?;}
                350=>{
                    mappings(95,43000)?;
                    for flow in [&tcp,&udp] {assert_eq!(flow.active(),1);}
                    gateway(94,&["sysctl","-qw","net.ipv4.ip_forward=1"])?;
                }
                360=>churn(95)?,
                470=>mappings(95,44000)?,
                480|600=>{for flow in [&tcp,&udp] {flow.network_changed(usize::from(id==600))?;}}
                590=>{for flow in [&tcp,&udp] {assert_eq!(flow.active(),0);}}
                _=>{}
            }
            let data=record(id);
            send.write_all(&data).await?;
            udp.connection().send_datagram(data.to_vec().into())?;
        }
        send.finish()?;
        Ok::<_,Box<dyn std::error::Error+Send+Sync>>(())
    };
    let serve_tcp=async {
        let mut buf=[0;SIZE];
        for id in 0..COUNT {
            stream.read_exact(&mut buf).await?;
            assert_eq!(buf,record(id));
            assert_eq!(stream.peer_addr()?,peer);
            tcp_game.observe(&buf);
            stream.write_all(&buf).await?;
        }
        assert_eq!(stream.read(&mut buf).await?,0);
        stream.write_all(b"fin").await?;
        stream.shutdown().await?;
        Ok::<_,Box<dyn std::error::Error+Send+Sync>>(())
    };
    let receive_tcp=async {
        let mut buf=[0;SIZE];
        for id in 0..COUNT {
            recv.read_exact(&mut buf).await?;
            assert_eq!(buf,record(id));
            tcp_rx.observe(&buf);
        }
        assert_eq!(recv.read_to_end(3).await?,b"fin");
        Ok::<_,Box<dyn std::error::Error+Send+Sync>>(())
    };
    let datagrams=async {
        let mut buf=[0;SIZE+1];
        let end=sleep(Duration::from_secs(38));
        tokio::pin!(end);
        loop {
            tokio::select! {
                _=&mut end=>break,
                packet=game.recv_from(&mut buf)=>{
                    let (size,from)=packet?;
                    assert_eq!(*origin.get_or_insert(from),from);
                    udp_game.observe(&buf[..size]);
                    game.send_to(&buf[..size],from).await?;
                }
                packet=udp.connection().read_datagram()=>udp_rx.observe(packet?.as_ref()),
            }
        }
        Ok::<_,Box<dyn std::error::Error+Send+Sync>>(())
    };
    tokio::try_join!(drive,serve_tcp,receive_tcp,datagrams)?;
    assert_eq!(ids,[tcp.connection().stable_id(),udp.connection().stable_id()]);
    for flow in [&tcp,&udp] {
        assert_eq!(flow.active(),1);
        assert_eq!(flow.switches(),3);
    }
    assert!(timeout(Duration::from_millis(100),listener.accept()).await.is_err());
    assert!(udp_rx.ids.is_subset(&udp_game.ids));
    assert_eq!(peer.ip(),std::net::Ipv4Addr::new(203,0,113,2));
    assert_eq!(origin.unwrap().ip(),peer.ip());
    println!("S02 same QUIC identities, one TCP peer {peer}, UDP peer {}, 36s, baseline/NAT/loss/NAT/change/change",origin.unwrap());
    tcp_game.report("TCP game");
    tcp_rx.report("TCP echoes");
    udp_game.report("UDP game");
    udp_rx.report("UDP echoes");
    Ok(())
}
