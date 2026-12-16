use routerx_core::{
    grant::Grant,
    tunnel::{self, Result},
};
use std::io::Read;
use std::{fs, path::Path, sync::Arc};
use tokio::sync::Semaphore;

#[tokio::main(worker_threads = 2)]
async fn main() -> Result<()> {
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
    if grant.mode() == routerx_core::grant::Kind::Tls {
        return routerx_core::stream::serve(addr, dir, grant).await;
    }
    let endpoint = tunnel::server(addr, dir, &grant)?;
    let shared = tunnel::shared(&grant).await?;
    let slots = Arc::new(Semaphore::new(64));
    let managed = grant.mode() == routerx_core::grant::Kind::Udp
        && std::env::var("ROUTERX_MANAGED_UDP").as_deref() == Ok("1");
    let mut refresh = tokio::time::interval(std::time::Duration::from_secs(1));
    let expiry = grant.expired();
    tokio::pin!(expiry);
    eprintln!("listening");
    loop {
        tokio::select! {
            _=tokio::signal::ctrl_c()=>break,
            _=&mut expiry=>break,
            _=refresh.tick(), if managed => {
                if let Ok(proof) = read_grant()
                    && grant.extend_udp(&proof, &authority, Grant::now())
                {
                    eprintln!("renewed UDP grant");
                }
            }
            incoming=endpoint.accept()=>{
                let Some(i)=incoming else {break};
                if !i.remote_address_validated() && i.may_retry() {i.retry().map_err(|_|"retry failed")?; continue}
                let Ok(permit)=slots.clone().try_acquire_owned() else {i.refuse();continue};
                let policy=grant.clone();
                let hop=dir.join("hop");
                let shared=shared.clone();
                tokio::spawn(async move{
                    let _permit=permit;
                    if tunnel::serve(i,policy,shared,hop).await.is_err(){eprintln!("flow ended with error");}
                });
            }
        }
    }
    endpoint.close(0u8.into(), b"shutdown");
    Ok(())
}
