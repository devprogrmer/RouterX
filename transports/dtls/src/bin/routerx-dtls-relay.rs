//! Native Linux worker for one preassigned and authenticated association.
//! The supervisor retains the right to withdraw the assignment at any time.
use routerx_core::grant::Grant;
use routerx_dtls::{Identity,Policy,relay};
use std::{fs,io::{self, Read},net::SocketAddr,os::unix::fs::PermissionsExt,path::Path,sync::atomic::Ordering};
use tokio::net::UdpSocket;

fn read(dir:&Path, file:&str, limit:u64)->io::Result<Vec<u8>> {
    let path=dir.join(file);
    let meta=fs::symlink_metadata(&path)?;
    if !meta.is_file() || meta.permissions().mode() & 0o077 != 0 {
        return Err(io::Error::other("unprotected credential"));
    }
    let mut bytes=Vec::new();
    fs::File::open(path)?.take(limit+1).read_to_end(&mut bytes)?;
    if bytes.is_empty() || bytes.len() as u64>limit {
        return Err(io::Error::other("invalid credential length"));
    }
    Ok(bytes)
}

fn address(dir:&Path,file:&str)->io::Result<SocketAddr>{
    let value=read(dir,file,96)?;
    let address=std::str::from_utf8(&value).ok().and_then(|s|s.trim().parse::<SocketAddr>().ok())
        .filter(|a|a.port()!=0 && !a.ip().is_unspecified() && !a.ip().is_multicast());
    address.ok_or_else(||io::Error::other("invalid assigned endpoint"))
}

async fn serve(dir:&Path)->Result<(),Box<dyn std::error::Error+Send+Sync>>{
    let meta=fs::symlink_metadata(dir)?;
    if !dir.is_absolute() || !meta.is_dir() || meta.permissions().mode() & 0o077 != 0 {
        return Err("unprotected credentials directory".into());
    }
    let authority=read(dir,"authority.pub",32)?.try_into().map_err(|_|"invalid issuer")?;
    let proof=read(dir,"game.grant",384)?;
    let game=Grant::verify(&proof,&authority,Grant::now())
        .and_then(|g|g.dtls_target()).ok_or("invalid DTLS proof")?;
    let id=Identity{
        leaf:read(dir,"leaf.der",8192)?,
        key:read(dir,"key.der",8192)?,
        peer_root:read(dir,"trust.der",8192)?,
    };
    let policy=Policy{game,authority,proof,counters:Default::default()};
    let stats=policy.counters.clone();
    let bind=address(dir,"bind")?;
    let peer=address(dir,"peer")?;
    let udp=UdpSocket::bind(bind).await?;
    udp.connect(peer).await?;
    let mut stop=tokio::signal::unix::signal(tokio::signal::unix::SignalKind::terminate())?;
    eprintln!("DTLS socket ready");
    let result=tokio::select! {
        biased;
        _=stop.recv()=>Ok(()),
        value=relay(id,policy,udp)=>value,
    };
    eprintln!("DTLS closed: connected={} sent={} delivered={} oversized={} duplicates={} denied={}",
        stats.connected.load(Ordering::Relaxed),stats.sent.load(Ordering::Relaxed),
        stats.delivered.load(Ordering::Relaxed),stats.oversized.load(Ordering::Relaxed),
        stats.duplicate_frames.load(Ordering::Relaxed),stats.denied.load(Ordering::Relaxed));
    result
}

#[tokio::main(flavor="current_thread")]
async fn main()->std::process::ExitCode{
    let Some(dir)=std::env::var_os("CREDENTIALS_DIRECTORY") else {
        return std::process::ExitCode::FAILURE;
    };
    // Never log a private path, certificate, game or network identifier.
    if serve(Path::new(&dir)).await.is_err(){
        eprintln!("DTLS assignment unavailable or ended");
        return std::process::ExitCode::FAILURE;
    }
    std::process::ExitCode::SUCCESS
}
