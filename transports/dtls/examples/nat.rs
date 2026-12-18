//! Hosted test endpoint. All addresses are fixed to documentation networks
//! or loopback inside disposable namespaces. Never package this example.
use routerx_dtls::{Identity,Policy,client,relay};
use std::{env,fs,path::PathBuf,sync::atomic::Ordering::Relaxed,time::{Duration,Instant}};
use tokio::{net::UdpSocket,time::timeout};
use std::{io::{BufRead,BufReader,Read},process::{Command,Stdio}};

const GAME:&str="192.0.2.1:49100";
const ENTRY:&str="198.51.100.10:4433";
const NAME:&str="relay.routerx.test";

#[tokio::main(flavor="current_thread")]
async fn main() {
    assert_eq!(env::var("RX_RUNNER").unwrap(),"github-hosted");
    let dir=PathBuf::from(env::var_os("RX_CERTS").unwrap());
    let args:Vec<_>=env::args().collect();
    let mobile=args[1]=="client";
    let generation:u16=args[2].parse().unwrap();
    assert!(matches!(generation,1|2));
    let (name,trust)=if mobile {("client","server")} else {("server","client")};
    let read=|file:&str|fs::read(dir.join(file)).unwrap();
    let identity=|| Identity{
        leaf:read(&format!("{name}.leaf")),key:read(&format!("{name}.pk8")),
        peer_root:read(&format!("{trust}.der")),
    };
    let policy=|folder:&str| Policy{
        game:GAME.parse().unwrap(),
        authority:read(&format!("{folder}/authority.pub")).try_into().unwrap(),
        proof:read(&format!("{folder}/game.grant")),counters:Default::default(),
    };
    let socket=|address:String|async move {UdpSocket::bind(address).await.unwrap()};
    let proof=policy("server");
    let metrics=proof.counters.clone();
    let mut worker=None;
    let (game,association)=if mobile {
        let wire=socket(format!("203.0.113.1:{}",41000+generation)).await;
        wire.connect(ENTRY).await.unwrap();
        let local=socket("127.0.0.1:0".into()).await;
        let game=socket("127.0.0.1:0".into()).await;
        game.connect(local.local_addr().unwrap()).await.unwrap();
        local.connect(game.local_addr().unwrap()).await.unwrap();
        (game,Some(tokio::spawn(client(identity(),proof,NAME.into(),wire,local))))
    }else{
        let game=socket(GAME.into()).await;
        let wrong=socket("198.51.100.10:0".into()).await;
        wrong.connect("198.51.100.9:50000").await.unwrap();
        let err=relay(identity(),policy("quic"),wrong).await.unwrap_err();
        assert_eq!(err.to_string(),"wrong local game binding");
        let mut child=Command::new("target/release/routerx-dtls-relay")
            .env_clear().env("CREDENTIALS_DIRECTORY",dir.join("server"))
            .stderr(Stdio::piped()).spawn().unwrap();
        let mut log=BufReader::new(child.stderr.take().unwrap());
        let mut first=String::new();
        log.read_line(&mut first).unwrap();
        assert_eq!(first.trim(),"DTLS socket ready");
        worker=Some((child,log));
        fs::write(dir.join(format!("ready-{generation}")),b"ready").unwrap();
        (game,None)
    };
    let began=Instant::now();
    let mut buf=[0;1151];
    let mut mapping=None;
    for seq in 0..32_u8 {
        let data=[seq;1150];
        if mobile {game.send(&data).await.unwrap();}
        let got=timeout(Duration::from_secs(5),game.recv_from(&mut buf)).await;
        let (n,peer)=got.unwrap().unwrap();
        assert_eq!(&buf[..n],&data);
        assert_eq!(*mapping.get_or_insert(peer),peer);
        if !mobile {game.send_to(&buf[..n],peer).await.unwrap();}
    }
    if let Some(task)=association {
        assert_eq!(metrics.connected.load(Relaxed),1);
        assert_eq!(metrics.sent.load(Relaxed),32);
        assert_eq!(metrics.delivered.load(Relaxed),32);
        println!("SNAT generation {generation}: handshake and 32 maximum payload exchanges in {:?}",began.elapsed());
        fs::write(dir.join(format!("complete-{generation}")),b"done").unwrap();
        task.abort();
        let _=task.await;
    }
    if let Some((mut child,mut log))=worker {
        while !dir.join(format!("complete-{generation}")).is_file() {
            tokio::time::sleep(Duration::from_millis(10)).await;
        }
        assert!(Command::new("/bin/kill").arg("-TERM").arg(child.id().to_string()).status().unwrap().success());
        assert!(child.wait().unwrap().success());
        let mut line=String::new();
        log.read_to_string(&mut line).unwrap();
        assert_eq!(line.trim(),"DTLS closed: connected=1 sent=32 delivered=32 oversized=0 duplicates=0 denied=0");
        let _released=UdpSocket::bind(mapping.unwrap()).await.unwrap();
        println!("Released native relay origin after revocation");
    }
}
