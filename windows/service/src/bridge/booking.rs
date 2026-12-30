//! Device-authenticated seat lifecycle. The signed offer permits requesting
//! a seat. The worker starts forwarding only after verifying a live grant.
use super::{Kind,Profile,Regions,Route,Traffic,now};
use crate::{device,inventory::{binding,pin,read}};
use ring::{digest::{SHA256,digest},signature::{ED25519,UnparsedPublicKey}};
use routerx_core::grant::{Grant,until_expiry};
use std::{cell::Cell,fs,net::{IpAddr,Ipv4Addr,Ipv6Addr,SocketAddr},path::Path,sync::Arc,time::Duration};
use tokio::{io::{AsyncReadExt,AsyncWriteExt},net::TcpStream,time::{sleep,timeout}};
use tokio_rustls::TlsConnector;

#[derive(PartialEq,Eq)]
pub(super) struct Offer {
    pub(super) slot:Option<usize>,
    pub(super) menu:String,
    raw:Vec<u8>,
    platform:SocketAddr,
    name:String,
    peer:[u8;32],
    issuer:[u8;32],
}

fn hash(data:&[u8])->[u8;32]{
    digest(&SHA256,data).as_ref().try_into().expect("SHA256")
}

fn address(text:&str)->Option<SocketAddr>{
    let addr=text.parse::<SocketAddr>().ok()?;
    (addr.port()!=0 && !addr.ip().is_unspecified() && !addr.ip().is_multicast()).then_some(addr)
}

pub(super) fn candidate(root:&Path,cert:&[u8],slot:Option<usize>)->Option<Route>{
    let file=match slot {
        None=>root.join("booking.signed"),
        Some(i)=>root.join("regional").join(format!("{i}.signed")),
    };
    let raw=read(&file,1024).ok()?;
    let (body,sig)=raw.split_at_checked(raw.len().checked_sub(64)?)?;
    let library=read(&root.join("library.pub"),32).ok()?;
    UnparsedPublicKey::new(&ED25519,&library).verify(body,sig).ok()?;
    let fields=std::str::from_utf8(body).ok()?.split(' ').collect::<Vec<_>>();
    let (region,server)=match (slot,fields.as_slice()){
        (None,["routerx/windows-booking/1", ..]) if fields.len()==13=>("",""),
        (Some(_),["routerx/windows-booking/2", ..,region,server]) if fields.len()==15 &&
            routerx_core::regional::label(region) && routerx_core::regional::label(server)=>(*region,*server),
        _=>return None,
    };
    let [_,peer,app,relay,version,until,protocol,target,port,remote,tls,platform,name,..]=fields[..] else{return None};
    let peer=pin(peer)?;
    pin(relay)?;
    let issuer:[u8;32]=read(&root.join("authority.pub"),32).ok()?.try_into().ok()?;
    let image=read(&root.join("image.signed"),4096).ok()?;
    let identity=Profile::parse(&image,&issuer,now())?;
    let expires=until.parse::<u64>().ok()?;
    let installed=read(&root.join("library.version"),32).ok()?;
    let installed=std::str::from_utf8(&installed).ok()?.trim();
    let port=port.parse::<u16>().ok()?;
    if peer!=hash(cert) || identity.expected!=pin(app)? || expires<=now() || expires>identity.expires ||
        installed.strip_prefix("pair/").unwrap_or(installed)!=version || port<1024 ||
        !name.bytes().all(|c|c.is_ascii_lowercase() || c.is_ascii_digit() || matches!(c,b'.'|b'-')) {return None}
    let mode=match protocol{"udp"=>Kind::Udp,"tcp"=>Kind::Tcp,_=>return None};
    let game=address(target)?;
    let remote=address(remote)?;
    let platform=address(platform)?;
    let tls_name=tls.to_owned();
    let name=name.to_owned();
    let local=if game.is_ipv4(){IpAddr::V4(Ipv4Addr::LOCALHOST)}else{IpAddr::V6(Ipv6Addr::LOCALHOST)};
    // Bind pipe consent to the exact offer and installed signed image.
    let revision=hash(&[hash(&raw),hash(&image)].concat());
    let bound=binding(root,&identity,revision,game,mode,false,Some("gameplay"))?;
    let menu=if let Some(index)=slot {
        if bound.scope.as_ref()?.1!=region || expires>now().saturating_add(86400){return None}
        format!("{index} {region} {server} {expires}\n")
    }else{String::new()};
    let (consent,selection)=bound.approval;
    Some(Route{booking:Some(Offer{slot,menu,raw,platform,name,peer,issuer}),driver:None,scope:bound.scope,
        traffic:Traffic::Gameplay,companions:Vec::new(),preferred:None,revision,consent,selection,
        listener:SocketAddr::new(local,port),game,remote,backup:None,regions:Regions::BOTH,tls_name,
        mode,fallback_after:None,probe_floor:None,expires,identity})
}

struct Seat {
    reference:[u8;32],
    proof:[u8;32],
    end:u64,
}

// Only the read half of an already flushed request survives cancellation.
// Keeping the future also preserves any partially received response bytes.
type Reply = std::pin::Pin<Box<dyn Future<Output=Option<Vec<u8>>>>>;

#[derive(Default)]
pub(super) struct Booking {
    seat:Option<Seat>,
    pending:Option<Reply>,
}

impl Booking {
    async fn late_reply(&mut self)->Option<Vec<u8>>{
        timeout(Duration::from_millis(500),self.pending.take()?).await.ok().flatten()
    }
}

#[derive(Clone,Copy)]
enum Failure{Denied,Unavailable}

fn response(raw:&[u8])->Result<&[u8],Failure>{
    let bad=Failure::Unavailable;
    let end=raw.windows(4).position(|v|v==b"\r\n\r\n").ok_or(bad)?;
    let mut fields=std::str::from_utf8(&raw[..end]).map_err(|_|bad)?.split("\r\n");
    match fields.next(){
        Some("HTTP/1.1 403 Forbidden")=>return Err(Failure::Denied),
        Some("HTTP/1.1 200 OK")=>{},
        _=>return Err(bad),
    }
    let body=&raw[end+4..];
    let mut length=None;
    for field in fields{
        let (key,value)=field.split_once(':').ok_or(bad)?;
        if key.eq_ignore_ascii_case("transfer-encoding"){return Err(bad)}
        if key.eq_ignore_ascii_case("content-length") && length.replace(value.trim().parse::<usize>().map_err(|_|bad)?).is_some(){return Err(bad)}
    }
    if length!=Some(body.len()) || !(133..=420).contains(&body.len()) || !body.starts_with(b"RXW1"){return Err(bad)}
    routerx_core::observation::received(routerx_core::observation::Event::WindowsBooking,&raw[..end]);
    Ok(body)
}

impl Offer{
    async fn send(&self,dir:&Path,op:u8,seat:Option<&Seat>)->Option<Reply>{
        let tls=device::tls(&dir.join("client")).ok()?;
        let socket=TcpStream::connect(self.platform).await.ok()?;
        let mut stream=TlsConnector::from(Arc::new(tls)).connect(self.name.clone().try_into().ok()?,socket).await.ok()?;
        let mut body=vec![0;69];
        body[..4].copy_from_slice(b"RXW1");
        body[4]=op;
        if let Some(old)=seat{
            body[5..37].copy_from_slice(&old.reference);
            body[37..].copy_from_slice(&old.proof);
        }
        body.extend_from_slice(&self.raw);
        let head=format!("POST /v1/windows-booking HTTP/1.1\r\nHost: {}:{}\r\nX-RouterX: 1\r\nContent-Type: application/octet-stream\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",self.name,self.platform.port(),body.len());
        stream.write_all(head.as_bytes()).await.ok()?;
        stream.write_all(&body).await.ok()?;
        stream.flush().await.ok()?;
        Some(Box::pin(async move {
            let mut raw=Vec::new();
            stream.take(4097).read_to_end(&mut raw).await.ok()?;
            (raw.len()<=4096).then_some(raw)
        }))
    }

    async fn request(&self,dir:&Path,route:&Route,booking:&mut Booking)->Result<Seat,Failure>{
        let op=if booking.seat.is_some(){b'R'}else{b'B'};
        let result=timeout(Duration::from_secs(5),async {
            let reply=self.send(dir,op,booking.seat.as_ref()).await?;
            booking.pending.insert(reply).await
        }).await;
        booking.pending=None;
        let raw=result.ok().flatten().ok_or(Failure::Unavailable)?;
        self.validate(&raw,route,booking.seat.as_ref())
    }

    fn validate(&self,raw:&[u8],route:&Route,seat:Option<&Seat>)->Result<Seat,Failure>{
        let data=response(raw)?;
        let reference:[u8;32]=data[4..36].try_into().map_err(|_|Failure::Unavailable)?;
        let now=now();
        let grant=Grant::verify(&data[36..],&self.issuer,now).ok_or(Failure::Denied)?;
        let end=grant.expires_at();
        let proof=hash(&data[36..]);
        if reference==[0;32] || !grant.accepts(route.mode,route.game,&self.peer,now) ||
            end>route.expires || end>now.saturating_add(95) ||
            seat.is_some_and(|s|s.reference!=reference || s.end<=now || s.end>end ||
                (s.end==end && s.proof!=proof)){return Err(Failure::Denied)}
        Ok(Seat{reference,proof,end})
    }

    pub(super) async fn release(&self,dir:&Path,route:&Route,mut booking:Booking){
        // The platform may have advanced the proof before disconnect. Never
        // poll the forwarding or renewal loops again. Reserve time for D even
        // when the response stalls, within the original one-second budget.
        let _=timeout(Duration::from_secs(1),async {
            if let Some(raw)=booking.late_reply().await
                && let Ok(latest)=self.validate(&raw,route,booking.seat.as_ref()){
                booking.seat=Some(latest);
            }
            if let Some(seat)=booking.seat.as_ref()
                && let Some(reply)=self.send(dir,b'D',Some(seat)).await{
                let _=reply.await;
            }
        }).await;
    }
}

pub(super) async fn authorized<F:Future>(dir:&Path,route:&Route,booking:&mut Booking,forward:F){
    let Some(offer)=&route.booking else{forward.await;return};
    let state=dir.join("state/booking");
    let report=|value:&str|{let _=fs::write(&state,value);};
    let fail=|e|report(match e{Failure::Denied=>"denied",Failure::Unavailable=>"unavailable"});
    report("checking");
    if offer.slot.is_some(){
        // Authenticated eligibility probe. No seat or proof is issued by P.
        let preview=timeout(Duration::from_secs(4),async{
            offer.send(dir,b'P',None).await?.await
        }).await.ok().flatten();
        match preview.as_deref(){
            Some(raw) if raw.starts_with(b"HTTP/1.1 204 No Content\r\n") && raw.ends_with(b"\r\n\r\n")=>{},
            Some(raw) if raw.starts_with(b"HTTP/1.1 403 Forbidden\r\n")=>{fail(Failure::Denied);return},
            _=>{fail(Failure::Unavailable);return}
        }
        if super::reload(dir,route).as_ref()!=Some(route){fail(Failure::Denied);return}
    }
    let first=match offer.request(dir,route,booking).await{
        Ok(first)=>first,
        Err(e)=>{fail(e);return}
    };
    let deadline=Cell::new(first.end);
    booking.seat=Some(first);
    if super::reload(dir,route).as_ref()!=Some(route){report("denied");return}
    report("booked");
    let renew=async{
        loop{
            let left=deadline.get().saturating_sub(now());
            sleep(Duration::from_secs((left/2).clamp(1,30))).await;
            let next=match offer.request(dir,route,booking).await{
                Ok(next)=>next,
                Err(e)=>{fail(e);return}
            };
            // An unchanged proof confirms the remaining interval only.
            if next.end>deadline.get(){
                deadline.set(next.end);
                booking.seat=Some(next);
                report("renewed");
            }
        }
    };
    tokio::select!{
        biased;
        _=until_expiry(||deadline.get())=>report("expired"),
        _=renew=>{},
        _=forward=>report("unavailable"),
    }
}

#[tokio::test(start_paused = true)]
async fn stalled_reply_is_consumed_once_and_leaves_time_to_release(){
    let mut booking=Booking{
        seat:Some(Seat{reference:[7;32],proof:[1;32],end:100}),
        pending:Some(Box::pin(std::future::pending())),
    };
    let start=tokio::time::Instant::now();
    assert!(booking.late_reply().await.is_none());
    assert!(booking.pending.is_none());
    assert_eq!(booking.seat.unwrap().proof,[1;32]);
    assert_eq!(start.elapsed(),Duration::from_millis(500));
}

#[test]
fn booking_response_requires_a_single_bounded_complete_body(){
    let mut raw=b"HTTP/1.1 200 OK\r\nContent-Length: 133\r\n\r\nRXW1".to_vec();
    raw.extend([1;129]);
    assert!(response(&raw).is_ok());
    raw.pop();
    assert!(response(&raw).is_err());
    assert!(response(b"HTTP/1.1 200 OK\r\nContent-Length: 133\r\nContent-Length: 133\r\n\r\n").is_err());
    assert!(matches!(response(b"HTTP/1.1 403 Forbidden\r\n\r\n"),Err(Failure::Denied)));
}
