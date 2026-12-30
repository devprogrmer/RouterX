//! Fixed, caller-token inventory command. No registry paths or executable
//! names are accepted from the renderer. Only the service can grant a route.
use crate::{Discovery, control_client};
use serde::Serialize;
use std::{
    fs::{self, File},
    io::Read,
    os::windows::{fs::MetadataExt, process::CommandExt},
    path::Path,
    process::{Command, Stdio},
    sync::Mutex,
    thread,
    time::{Duration, Instant, SystemTime, UNIX_EPOCH},
};

#[derive(Serialize)]
#[serde(untagged)]
pub enum Report {
    Plain(Discovery),
    Managed { status: Discovery, stamp: String, active: Option<String>, booking: Option<&'static str>, regional:bool, offers:Option<(String,Vec<(u8,String,String,u64)>)> },
}

// Metadata is a cheap refresh hint only. Admission never trusts it.
pub fn report(status: Discovery) -> Report {
    let Some(exe) = std::env::current_exe().ok() else { return Report::Plain(Discovery::Unknown) };
    let Some(root) = exe.parent() else { return Report::Plain(Discovery::Unknown) };
    let mut stamp = String::new();
    for file in ["library.pub","library.version","library.signed"] {
        match fs::symlink_metadata(root.join(file)) {
            Ok(m) => stamp.push_str(&format!("{file}-{}-{}",m.last_write_time(),m.len())),
            Err(e) if e.kind()==std::io::ErrorKind::NotFound => (),
            Err(_) => stamp.push_str("unreadable"),
        }
    }
    if stamp.is_empty() { return Report::Plain(status) }
    let regional=root.join("regional").is_dir();
    let mut offers=None;
    let active = (|| {
        let mut bytes=Vec::new();
        File::open(root.join("state/target")).ok()?.take(69).read_to_end(&mut bytes).ok()?;
        offers=control_client::regions(root,&bytes);
        control_client::selected(&bytes)?
    })();
    // Expose only fixed UI states, never the signed offer or lease reference.
    let booking = if active.is_some() && (regional || root.join("booking.signed").is_file()) {
        let mut value=String::new();
        if let Ok(file)=File::open(root.join("state/booking")) {
            let _=file.take(32).read_to_string(&mut value);
        }
        Some(match (&status,value.as_str()) {
            (Discovery::Available,"denied")=>"denied",
            (Discovery::Available,"expired")=>"expired",
            (Discovery::Available,"unavailable")=>"unavailable",
            (Discovery::Available,_)=>"offer",
            (_,"renewed")=>"renewed",
            (_,"booked")=>"booked",
            _=>"checking",
        })
    }else{None};
    Report::Managed {status,stamp,active,booking,regional,offers}
}

#[derive(Serialize)]
pub struct Game {
    search: Option<String>,
    game: String,
    version: String,
    regions: String,
    id: String,
}

#[derive(Serialize)]
pub struct Library {
    expires: u64,
    games: Vec<Game>,
}

const MAX: u64 = 2 << 20;
impl Library {
    pub fn contains(&self,id:&str)->bool{
        self.games.iter().any(|g|g.id==id)
    }
}
fn parse(raw:&str, now:u64)->Option<Library>{
    if raw.len() as u64 > MAX || !raw.ends_with('\n') {return None}
    let mut rows=raw.lines();
    let mut header=rows.next()?.split(' ');
    let localized=match header.next()? {"rx-games/1"=>false,"rx-games/2"=>true,_=>return None};
    if header.next()?.parse::<u64>().ok()?==0 {return None}
    let expires=header.next()?.parse::<u64>().ok()?;
    if expires<=now || expires>9_007_199_254_740 || header.next().is_some(){return None}
    let token=|s:&str| !s.is_empty() && s.len()<=63 && s.bytes().all(|v|v.is_ascii_lowercase() || v.is_ascii_digit() || b"._-".contains(&v));
    let mut games=Vec::new();
    let mut seen=std::collections::HashSet::new();
    for row in rows {
        let (row,search)=if localized {
            let (fields,text)=row.split_once('\t')?;
            if text.is_empty() || text.len()>386 || text.trim()!=text || text.chars().any(char::is_control) {return None}
            (fields,Some(text.to_owned()))
        } else {(row,None)};
        let mut f=row.split(' ');
        let (game,version,regions,id)=(f.next()?,f.next()?,f.next()?,f.next()?);
        if f.next().is_some() || !token(game) || !regions.split(',').all(token)
            || version.is_empty() || version.len()>64 || !version.bytes().all(|b|b.is_ascii_alphanumeric() || b"._+-".contains(&b))
            || id.len()!=64 || !id.bytes().all(|v|v.is_ascii_hexdigit() && !v.is_ascii_uppercase())
            || !seen.insert(id) {return None}
        games.push(Game {search,game:game.into(),version:version.into(),regions:regions.into(),id:id.into()});
    }
    Some(Library {expires,games})
}

pub fn scan(root:&Path)->Option<Library>{
    // Shed concurrent scans rather than queueing repeated full-image reads.
    static SCAN:Mutex<()>=Mutex::new(());
    let _guard=SCAN.try_lock().ok()?;
    let helper=root.join("routerx-service.exe");
    let info=fs::symlink_metadata(&helper).ok()?;
    if !info.is_file() || info.file_attributes() & 0x400 != 0 {return None}
    let mut child=Command::new(helper).arg("--desktop-games").current_dir(root)
        .creation_flags(0x08000000).stdin(Stdio::null()).stderr(Stdio::null()).stdout(Stdio::piped()).spawn().ok()?;
    let mut output=child.stdout.take()?.take(MAX+1);
    let read=thread::Builder::new().spawn(move || {
        let mut raw=String::new();
        output.read_to_string(&mut raw).ok()?;
        Some(raw)
    });
    let started=Instant::now();
    let success=loop {
        match child.try_wait(){
            Ok(Some(status))=>break status.success(),
            Ok(None) if read.is_ok() && started.elapsed()<Duration::from_secs(12)=>thread::sleep(Duration::from_millis(25)),
            _=>{
                let _=child.kill();
                let _=child.wait();
                break false
            }
        }
    };
    let raw=read.ok()?.join().ok()??;
    if !success{return None}
    parse(&raw,SystemTime::now().duration_since(UNIX_EPOCH).ok()?.as_secs())
}

#[test]
fn rejects_partial_stale_or_ambiguous_inventory(){
    let header="rx-games/1 8 200\n";
    let row=format!("arena 1.2 eu,me {}\n","a".repeat(64));
    let raw=format!("{header}{row}");
    let localized=format!("rx-games/2 8 200\n{}\tArena بازی\n",row.trim_end());
    assert_eq!(parse(&localized,199).unwrap().games[0].search.as_deref(),Some("Arena بازی"));
    assert!(parse(&localized.replace("Arena","A\tB"),199).is_none());
    assert!(parse(&localized.replace("rx-games/2","rx-games/1"),199).is_none());
    assert_eq!(parse(header,199).unwrap().games.len(),0);
    assert_eq!(parse(&raw,199).unwrap().games[0].game,"arena");
    assert!(parse(&raw,200).is_none());
    assert!(parse(&format!("{raw}{row}"),199).is_none());
    assert!(parse(raw.trim_end(),199).is_none());
    assert!(parse(&raw.replace("arena","../arena"),199).is_none());
    assert!(parse(&raw.replace("eu,me","eu,"),199).is_none());
    assert!(parse(&raw.replace("arena","arena helper"),199).is_none());
}
