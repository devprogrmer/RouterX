use routerx_core::{
    grant::Grant,
    tunnel::{self, Result},
};
use std::io::Read;
use std::{fs, path::Path, sync::Arc};
use routerx_core::admission::{Budget, Sessions};

#[tokio::main(worker_threads = 2)]
async fn main() -> Result<()> {
    #[cfg(unix)]
    if std::env::var("ROUTERX_METER").as_deref()==Ok("1") {
        use std::io::Write;
        use tokio::signal::unix::{signal, SignalKind};
        let mut stop=signal(SignalKind::terminate())?;
        let mut tick=tokio::time::interval(std::time::Duration::from_secs(1));
        let worker=run();
        tokio::pin!(worker);
        loop {
            let result=tokio::select!{
                r=&mut worker=>Some(r),
                _=stop.recv()=>Some(Ok(())),
                _=tick.tick()=>None,
            };
            let mut pipe=std::io::stdout().lock();
            pipe.write_all(&routerx_core::meter::snapshot())?;
            pipe.flush()?;
            if let Some(r)=result{return r}
        }
    }
    run().await
}

async fn run() -> Result<()> {
    let mut args = std::env::args().skip(1);
    let addr = args.next().ok_or("expected bind address")?.parse()?;
    let dir = args.next().ok_or("expected credentials directory")?;
    let dir = Path::new(&dir);
    let authority: [u8; 32] = fs::read(dir.join("authority.pub"))?
        .try_into()
        .map_err(|_| "invalid authority")?;
    let read_grant = || -> std::io::Result<Vec<u8>> {
        let mut proof = Vec::new();
        fs::File::open(dir.join("game.grant"))?.take(385).read_to_end(&mut proof)?;
        Ok(proof)
    };
    let grant = Arc::new(
        Grant::verify(&read_grant()?, &authority, Grant::now())
            .ok_or("invalid grant")?,
    );
    let managed = std::env::var("ROUTERX_MANAGED_GAME").as_deref()==Ok("1")
        || (grant.mode()==routerx_core::grant::Kind::Udp
            && std::env::var("ROUTERX_MANAGED_UDP").as_deref()==Ok("1"));
    let renew=async {
        let mut refresh=tokio::time::interval(std::time::Duration::from_secs(1));
        refresh.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
        loop {
            refresh.tick().await;
            if let Ok(proof)=read_grant()
                && grant.extend_game(&proof,&authority,Grant::now())
            {
                if grant.mode()==routerx_core::grant::Kind::Udp {
                    eprintln!("renewed UDP grant");
                }else{
                    eprintln!("renewed game grant");
                }
            }
        }
    };
    tokio::pin!(renew);
    if grant.mode() == routerx_core::grant::Kind::Tls {
        return tokio::select!{
            result=routerx_core::stream::serve(addr,dir,grant.clone())=>result,
            _=&mut renew, if managed=>Err("renewal stopped".into()),
        };
    }
    let endpoint = tunnel::server(addr, dir, &grant)?;
    let shared = tunnel::shared(&grant).await?;
    let mut flows = Sessions::default();
    let mut retries = Budget::default();
    let expiry = grant.expired();
    tokio::pin!(expiry);
    eprintln!("listening");
    loop {
        tokio::select! {
            _=tokio::signal::ctrl_c()=>break,
            _=&mut expiry=>break,
            _=&mut renew, if managed=>break,
            incoming=endpoint.accept()=>{
                let Some(i)=incoming else {break};
                if !i.remote_address_validated() {
                    if i.may_retry() && retries.admit() {let _ = i.retry();} else {i.ignore();}
                    continue;
                }
                if !flows.available() {i.refuse();continue}
                let policy=grant.clone();
                let hop=dir.join("hop");
                let shared=shared.clone();
                flows.spawn(async move{
                    if tunnel::serve(i,policy,shared,hop).await.is_err(){eprintln!("flow ended with error");}
                });
            }
        }
    }
    endpoint.close(0u8.into(), b"shutdown");
    flows.shutdown().await;
    Ok(())
}
