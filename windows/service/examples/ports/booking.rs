//! Installed worker against a disposable, mutually authenticated assignment
//! server and a real relay. Platform/PostgreSQL decisions run in Transport.
use ring::{digest::{SHA256,digest},signature::{Ed25519KeyPair,KeyPair}};
use routerx_core::{grant::Grant,tunnel};
use routerx_service::{hash,now};
use rustls::{RootCertStore,ServerConfig,crypto::aws_lc_rs,server::WebPkiClientVerifier};
use std::{fs,path::Path,sync::Arc,time::Duration};
use tokio::{io::{AsyncReadExt,AsyncWriteExt},net::{TcpListener,TcpStream,UdpSocket},time::{sleep,timeout}};
use tokio_rustls::{TlsAcceptor,server::TlsStream};

fn hex(bytes:&[u8])->String{
    use std::fmt::Write;
    let mut text=String::new();
    for b in bytes { write!(text,"{b:02x}").unwrap(); }
    text
}

struct Platform {
    listener:TcpListener,
    tls:TlsAcceptor,
    leaf:Vec<u8>,
    offer:Vec<u8>,
}
impl Platform {
    async fn receive(&self,op:u8,proof:Option<(u8,&[u8])>)->TlsStream<TcpStream>{
        let mut conn=self.tls.accept(self.listener.accept().await.unwrap().0).await.unwrap();
        assert_eq!(conn.get_ref().1.peer_certificates().unwrap()[0].as_ref(),self.leaf.as_slice());
        let mut head=Vec::new();
        while !head.ends_with(b"\r\n\r\n"){
            assert!(head.len()<2048);
            head.push(conn.read_u8().await.unwrap());
        }
        let head=String::from_utf8(head).unwrap();
        assert!(head.starts_with("POST /v1/windows-booking HTTP/1.1\r\n"));
        assert!(head.contains("\r\nX-RouterX: 1\r\n"));
        assert!(head.contains(&format!("Content-Length: {}\r\n",69+self.offer.len())));
        let mut raw=vec![0;69+self.offer.len()];
        conn.read_exact(&mut raw).await.unwrap();
        assert_eq!(&raw[..4],b"RXW1");
        assert_eq!(raw[4],op);
        if let Some((reference,old))=proof{
            assert_eq!(raw[5..37],[reference;32]);
            assert_eq!(&raw[37..69],digest(&SHA256,old).as_ref());
        }else{assert_eq!(raw[5..69],[0;64])}
        assert!(raw[69..]==self.offer);
        conn
    }
}

async fn reply(mut conn:TlsStream<TcpStream>,status:&str,proof:Option<(u8,&[u8])>){
    let mut body=Vec::new();
    if let Some((reference,proof))=proof{
        body.extend_from_slice(b"RXW1");
        body.extend_from_slice(&[reference;32]);
        body.extend_from_slice(proof);
    }
    let head=format!("HTTP/1.1 {status}\r\nConnection: close\r\nContent-Length: {}\r\n\r\n",body.len());
    conn.write_all(head.as_bytes()).await.unwrap();
    conn.write_all(&body).await.unwrap();
    conn.shutdown().await.unwrap();
}

pub fn exercise(dir:&Path,signer:&Ed25519KeyPair,base:u16,until:u64,mode:&str){
    let regional=mode=="booking-regional";
    let deny=mode=="booking-denied";
    let session=matches!(mode,"booking-session"|"booking-queued-on"|"booking-queued-off");
    let rt=tokio::runtime::Builder::new_current_thread().enable_all().build().unwrap();
    rt.block_on(async{
        timeout(Duration::from_secs(55),async{
            let read=|name:&str|fs::read(dir.join(name)).unwrap();
            let leaf=read("device/leaf.der");
            let peer=digest(&SHA256,&leaf);
            let app=hex(&hash(&dir.join("fixture.exe")).unwrap());
            let provider=Arc::new(aws_lc_rs::default_provider());
            let mut roots=RootCertStore::empty();
            roots.add(read("server/trust.der").into()).unwrap();
            let verifier=WebPkiClientVerifier::builder_with_provider(Arc::new(roots),provider.clone()).build().unwrap();
            let config=ServerConfig::builder_with_provider(provider)
                .with_protocol_versions(&[&rustls::version::TLS13]).unwrap()
                .with_client_cert_verifier(verifier)
                .with_single_cert(vec![read("server/leaf.der").into()],rustls::pki_types::PrivatePkcs8KeyDer::from(read("server/key.der")).into()).unwrap();
            let addr=|n:u16|std::net::SocketAddr::from(([127,0,0,1],base+n));
            let (game,remote,local,platform)=(addr(2),addr(3),addr(4),addr(5));
            let revision=String::from_utf8(read("library.version")).unwrap();
            let mut offer=format!("routerx/windows-booking/1 {} {app} {} {revision} {until} udp {game} {} {remote} relay.routerx.test {platform} relay.routerx.test",
                hex(peer.as_ref()),hex(digest(&SHA256,&read("server/leaf.der")).as_ref()),local.port()).into_bytes();
            if regional{
                offer=String::from_utf8(offer).unwrap().replace("booking/1","booking/2").into_bytes();
                offer.extend_from_slice(b" eu alpha");
            }
            offer.extend_from_slice(signer.sign(&offer).as_ref());
            let service=Platform{listener:TcpListener::bind(platform).await.unwrap(),tls:TlsAcceptor::from(Arc::new(config)),leaf,offer};
            let path=if regional{
                fs::create_dir(dir.join("regional")).unwrap();
                // The first valid slot points elsewhere. The platform accepts only
                // the explicitly chosen EU tuple, so accidentally taking auto fails.
                let body=std::str::from_utf8(&service.offer[..service.offer.len()-64]).unwrap();
                let mut other=body.replace(&format!(" udp {game} "),&format!(" udp {} ",addr(8)))
                    .replace(" eu alpha"," oce pacific").into_bytes();
                other.extend_from_slice(signer.sign(&other).as_ref());
                fs::write(dir.join("regional/0.signed"),other).unwrap();
                // This correctly signed label conflicts with the route projection.
                let mut wrong=body.replace(" eu alpha"," oce unrelated").into_bytes();
                wrong.extend_from_slice(signer.sign(&wrong).as_ref());
                fs::write(dir.join("regional/1.signed"),wrong).unwrap();
                dir.join("regional/2.signed")
            }else{dir.join("booking.signed")};
            let ready=dir.join("state/endpoint");
            fs::write(&path,&service.offer).unwrap();
            if regional{
                let probe=service.receive(b'P',None).await;
                assert!(!ready.exists());
                reply(probe,"204 No Content",None).await;
            }
            let first=service.receive(b'B',None).await;
            assert!(!ready.exists());
            let issue=|end:u64|{
                let mut raw=peer.as_ref().to_vec();
                raw.extend_from_slice(format!("routerx/game/1 udp {game} {end}").as_bytes());
                raw.extend_from_slice(signer.sign(&raw).as_ref());
                raw
            };
            let initial=now()+10;
            let proof=issue(initial);
            let key:&[u8;32]=signer.public_key().as_ref().try_into().unwrap();
            let grant=Arc::new(Grant::verify(&proof,key,now()).unwrap());
            let relay=tunnel::server(remote,&dir.join("server"),&grant).unwrap();
            let replacement=relay.clone();
            let shared=tunnel::shared(&grant).await.unwrap();
            let policy=grant.clone();
            let hop=dir.join("unused");
            let worker=tokio::spawn(async move{
                let incoming=relay.accept().await.unwrap();
                let result=tunnel::serve(incoming,policy,shared,hop).await;
                relay.wait_idle().await;
                result
            });
            let origin=UdpSocket::bind(game).await.unwrap();
            let source=UdpSocket::bind(("127.0.0.1",0)).await.unwrap();
            source.connect(local).await.unwrap();
            reply(first,"200 OK",Some((7,&proof))).await;
            while !ready.exists(){sleep(Duration::from_millis(50)).await;}
            let echo=|id:u8|{
                let (origin,source)=(&origin,&source);
                async move{
                    let mut buf=[0;32];
                    source.send(&[id;16]).await.unwrap();
                    let (len,mapping)=origin.recv_from(&mut buf).await.unwrap();
                    assert_eq!(&buf[..len],&[id;16]);
                    origin.send_to(&buf[..len],mapping).await.unwrap();
                    let n=source.recv(&mut buf).await.unwrap();
                    assert_eq!(&buf[..n],&[id;16]);
                    mapping
                }
            };
            let mapping=echo(1).await;
            let renew=service.receive(b'R',Some((7,&proof))).await;
            let current=if deny{
                reply(renew,"403 Forbidden",None).await;
                proof
            }else if session{
                let late=issue(now()+55);
                assert!(ready.exists());
                fs::write(dir.join("state/session-held"),b"1").unwrap();
                while ready.exists(){sleep(Duration::from_millis(20)).await;}
                drop(UdpSocket::bind(local).await.unwrap());
                reply(renew,"200 OK",Some((7,&late))).await;
                late
            }else{
                reply(renew,"200 OK",Some((7,&proof))).await;
                let renew=service.receive(b'R',Some((7,&proof))).await;
                assert_eq!(read("state/booking"),b"booked");
                let next=issue(now()+60);
                assert!(grant.extend_game(&next,key,now()));
                reply(renew,"200 OK",Some((7,&next))).await;
                while now()<=initial{sleep(Duration::from_millis(100)).await;}
                assert_eq!(echo(2).await,mapping);
                assert_eq!(read("state/booking"),b"renewed");
                fs::write(dir.join("state/booked-echo"),b"1").unwrap();
                next
            };
            let release=service.receive(b'D',Some((7,&current))).await;
            assert!(!ready.exists());
            if deny || session{
                reply(release,if deny{"403 Forbidden"}else{"204 No Content"},None).await;
                if deny{assert_eq!(read("state/booking"),b"denied");}
                assert!(!dir.join("state/metrics").exists());
                drop(UdpSocket::bind(local).await.unwrap());
                assert!(now()<initial);
                worker.abort();
                let marker=if session{"session-released"}else{"seat-closed"};
                fs::write(dir.join("state").join(marker),b"1").unwrap();
                let fresh=service.receive(b'B',None).await;
                if session{assert!(dir.join("state/fresh-consent").exists());}
                assert!(!ready.exists());
                let next=issue(now()+if session{60}else{12});
                let policy=Arc::new(Grant::verify(&next,key,now()).unwrap());
                let shared=tunnel::shared(&policy).await.unwrap();
                let hop=dir.join("unused");
                let second=tokio::spawn(async move{
                    tunnel::serve(replacement.accept().await.unwrap(),policy,shared,hop).await
                });
                reply(fresh,"200 OK",Some((8,&next))).await;
                while !ready.exists(){sleep(Duration::from_millis(50)).await;}
                echo(3).await;
                if session{
                    fs::write(dir.join("state/other-logon"),b"1").unwrap();
                    while !dir.join("state/stale-rejected").exists(){
                        assert!(ready.exists());
                        sleep(Duration::from_millis(50)).await;
                    }
                    assert!(dir.join("state/other-logon.observed").exists());
                    echo(4).await;
                    fs::write(dir.join("state/fresh-confirmed"),b"1").unwrap();
                    let release=service.receive(b'D',Some((8,&next))).await;
                    assert!(!ready.exists());
                    reply(release,"204 No Content",None).await;
                    second.abort();
                    fs::remove_file(path).unwrap();
                    println!("Session renewal released with late proof. Fresh consent survived stale commands and unrelated session event, echoed and released");
                    return;
                }
                // Commit a renewal but hold its response until disconnect has
                // closed the actual listener. Only the new proof can release it.
                let pending=service.receive(b'R',Some((8,&next))).await;
                let late=issue(now()+60);
                assert!(ready.exists());
                fs::write(dir.join("state/renewal-held"),b"1").unwrap();
                while ready.exists(){sleep(Duration::from_millis(20)).await;}
                drop(UdpSocket::bind(local).await.unwrap());
                assert!(!dir.join("state/metrics").exists());
                reply(pending,"200 OK",Some((8,&late))).await;
                let release=service.receive(b'D',Some((8,&late))).await;
                reply(release,"204 No Content",None).await;
                // Keep the offer and game live across multiple service polls.
                for _ in 0..25 {
                    assert!(!ready.exists() && !dir.join("state/metrics").exists());
                    assert_ne!(read("state/booking"),b"renewed");
                    assert!(timeout(Duration::from_millis(100),service.listener.accept()).await.is_err(),
                        "unexpected booking traffic after disconnect");
                }
                assert_eq!(read("state/route"),b"available");
                drop(UdpSocket::bind(local).await.unwrap());
                second.abort();
                println!("Fresh booking echoed. Late renewal released once without reopening the endpoint or booking another seat");
            }else{
                reply(release,"204 No Content",None).await;
                println!("Booked and renewed one Windows seat, preserved UDP mapping past expiry and released on disconnect");
            }
            fs::remove_file(path).unwrap();
            if regional{
                for name in ["regional/0.signed","regional/1.signed"]{
                    fs::remove_file(dir.join(name)).unwrap();
                }
                fs::remove_dir(dir.join("regional")).unwrap();
            }
            worker.abort();
        }).await.unwrap()
    });
}
