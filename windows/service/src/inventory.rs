//! One-shot discovery in the invoking user's context. Neither matches nor
//! installation paths are persisted or used as live process authorization.
use ring::{digest::{SHA256, digest}, signature::{ED25519, UnparsedPublicKey}};
use routerx_service::{Profile, hash, now};
use std::{
    collections::{BTreeSet, HashMap, HashSet},
    fs::{self, File},
    io::{self, Read, Write},
    os::windows::fs::{MetadataExt, OpenOptionsExt},
    path::{Path, PathBuf},
};

// SAFETY: ABI and fixed-width arguments match native/control.cpp. Neither
// function retains a reference or invokes caller-controlled code.
unsafe extern "C" {
    fn rx_app_path(key: *const u16, view: u32, output: *mut u16, capacity: u32) -> u32;
    fn rx_fixed_drive(letter: u16) -> u32;
    fn rx_publisher(file: std::os::windows::io::RawHandle, path:*const u16, output:*mut u8)->u32;
}

#[derive(Debug)]
struct Build<'a> {
    publisher:[u8;32],
    game: &'a str,
    role: &'a str,
    version: &'a str,
    regions: &'a str,
    search: Option<&'a str>,
    location: Option<(&'a str,&'a str)>,
}
type Images<'a> = HashMap<&'a str, HashMap<[u8; 32], Build<'a>>>;

pub(crate) fn pin(value: &str) -> Option<[u8; 32]> {
    if value.len() != 64 || !value.bytes().all(|b| b.is_ascii_hexdigit() && !b.is_ascii_uppercase()) {
        return None;
    }
    let mut result = [0; 32];
    for (i, byte) in result.iter_mut().enumerate() {
        *byte = u8::from_str_radix(&value[2*i..2*i+2],16).ok()?;
    }
    (result != [0; 32]).then_some(result)
}

fn token(s: &str) -> bool {
    !s.is_empty() && s.len() <= 63 && s.bytes().all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || b"._-".contains(&b))
}

fn parse<'a>(raw: &'a [u8], key: &[u8], revision: u64, at: u64) -> Option<(u64, Images<'a>)> {
    if !(65..=1<<20).contains(&raw.len()) || revision == 0 {return None;}
    let (body, sig) = raw.split_at(raw.len()-64);
    UnparsedPublicKey::new(&ED25519,key).verify(body,sig).ok()?;
    let mut lines = std::str::from_utf8(body).ok()?.strip_suffix('\n')?.split('\n');
    let mut header=lines.next()?.split(' ');
    let format=match header.next()? {
        "routerx/windows-library/1"=>1,
        "routerx/windows-library/2"=>2,
        "routerx/windows-library/3"=>3,
        _=>return None,
    };
    if header.next()? != revision.to_string() {return None;}
    let expires=header.next()?.parse::<u64>().ok()?;
    if expires<=at || header.next().is_some(){return None;}
    let mut images=Images::new();
    let mut seen=HashSet::new();
    for line in lines {
        let mut columns=line.split('\t');
        let line=columns.next()?;
        let search=if format>=2 {
            let text=columns.next()?;
            if text.is_empty() || text.len()>386 || text.trim()!=text || text.chars().any(char::is_control) {return None;}
            Some(text)
        } else {None};
        let location=if format==3 {
            match (columns.next()?,columns.next()?) {
                ("-","-")=>None,
                (channel,path) if roots(channel).is_some() && relative(path)=>Some((channel,path)),
                _=>return None,
            }
        } else {None};
        if columns.next().is_some(){return None;}
        let mut f=line.split(' ');
        let (game,role,image,version)=(f.next()?,f.next()?,f.next()?,f.next()?);
        let publisher=pin(f.next()?)?;
        let digest=pin(f.next()?)?;
        let regions=f.next()?;
        if f.next().is_some() || !token(game) || !matches!(role,"game"|"launcher"|"helper")
            || !seen.insert(digest) || image.len()>124 || !image.ends_with(".exe")
            || !image.starts_with(|c: char| c.is_ascii_alphanumeric())
            || !image.bytes().all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || b"._-".contains(&b))
            || version.is_empty() || version.len()>64 || !version.bytes().all(|b| b.is_ascii_alphanumeric() || b"._+-".contains(&b))
            || !regions.split(',').all(token) {return None;}
        images.entry(image).or_default().insert(digest,Build{game,role,version,regions,search,location,publisher});
    }
    Some((expires,images))
}

fn relative(path:&str)->bool{
    path.len()<=240 && path.split('/').all(|part|{
        let stem=part.split('.').next().unwrap_or_default().trim_end().to_ascii_lowercase();
        part.len()<=80 && part.starts_with(|c:char|c.is_ascii_alphanumeric())
            && !part.ends_with(['.',' '])
            && part.bytes().all(|b|b.is_ascii_alphanumeric() || b" ._()-".contains(&b))
            && !matches!(stem.as_str(),"con"|"prn"|"aux"|"nul")
            && !(stem.len()==4 && (stem.starts_with("com") || stem.starts_with("lpt")) && stem.as_bytes()[3].is_ascii_digit())
    })
}

// Fixed local roots only. Never enumerate player files or WindowsApps.
fn roots(channel:&str)->Option<&'static [&'static str]>{
    Some(match channel {
        "steam"=>&[r"Program Files (x86)\Steam\steamapps\common",r"SteamLibrary\steamapps\common",r"Steam\steamapps\common"],
        "epic"=>&[r"Program Files\Epic Games","Epic Games"],
        "riot"=>&["Riot Games"],
        "ea"=>&[r"Program Files\EA Games","EA Games"],
        "ubisoft"=>&[r"Program Files (x86)\Ubisoft\Ubisoft Game Launcher\games","Ubisoft Games"],
        "battle.net"=>&["Program Files (x86)","Program Files","Games"],
        "rockstar"=>&[r"Program Files\Rockstar Games","Rockstar Games"],
        "microsoft"=>&["XboxGames"],
        "standalone"=>&["Program Files","Program Files (x86)","Games"],
        _=>return None,
    })
}

fn fixed_volumes()->Vec<PathBuf>{
    (b'C'..=b'Z').filter(|&letter|{
        // SAFETY: single ASCII drive letter passed by value.
        unsafe{rx_fixed_drive(u16::from(letter))!=0}
    }).map(|letter|PathBuf::from(format!("{}:\\",char::from(letter)))).collect()
}

fn registered(image: &str, view: u32) -> Option<PathBuf> {
    let key:Vec<_>=format!(r"Software\Microsoft\Windows\CurrentVersion\App Paths\{image}")
        .encode_utf16().chain([0]).collect();
    let mut buf=[0u16;4096];
    // SAFETY: key is NUL terminated. buf remains writable for the supplied
    // word count, and get() checks the returned count before reading it.
    let count=unsafe{rx_app_path(key.as_ptr(),view,buf.as_mut_ptr(),4096)} as usize;
    if count==0{return None;}
    let text=String::from_utf16(buf.get(..count)?).ok()?;
    let path=PathBuf::from(text.trim_matches('"'));
    path.file_name()?.to_str()?.eq_ignore_ascii_case(image).then_some(path)
}

fn local_file(path:&Path)->Option<File>{
    let s=path.to_str()?;
    let bytes=s.as_bytes();
    if bytes.len()<4 || !bytes[0].is_ascii_alphabetic() || &bytes[1..3]!=b":\\"
        || s[3..].contains([':', '/', '\0']) || s[3..].split('\\').any(|p| p.is_empty() || p.ends_with(['.', ' '])) {return None;}
    // SAFETY: the C++ adapter receives a single ASCII drive letter by value.
    if unsafe{rx_fixed_drive(u16::from(bytes[0]))}==0{return None;}
    let parts:Vec<_>=path.ancestors().collect();
    for part in parts.into_iter().rev() {
        if fs::symlink_metadata(part).ok()?.file_attributes() & 0x400 != 0 {return None;}
    }
    File::options().read(true).share_mode(1).open(path).ok()
}

fn distribution_match(path:&Path,expected:&[u8;32],publisher:&[u8;32])->bool{
    use std::os::windows::{ffi::OsStrExt,io::AsRawHandle};
    let Some(file)=local_file(path) else{return false};
    if hash(path).ok().as_ref()!=Some(expected){return false}
    let wide:Vec<_>=path.as_os_str().encode_wide().chain([0]).collect();
    let mut actual=[0u8;32];
    // SAFETY: the read handle, terminated name and 32 writable bytes live
    // through the synchronous call. No pointers escape to the provider.
    let ok=unsafe{rx_publisher(file.as_raw_handle(),wide.as_ptr(),actual.as_mut_ptr())};
    ok==1 && &actual==publisher
}

// Launcher data supplies candidate roots only. Never enumerate a library,
// use a network path or allow it to choose the executable or signed suffix.
fn steam_paths(text:&str)->impl Iterator<Item=PathBuf>+'_{
    text.lines().filter_map(|line|{
        let value=line.trim().strip_prefix("\"path\"")?.trim().strip_prefix('"')?.strip_suffix('"')?;
        let decoded=value.replace("\\\\","\\");
        let (drive,tail)=decoded.split_once(":\\")?;
        if drive.len()!=1 || !drive.as_bytes()[0].is_ascii_alphabetic() ||
            tail.contains('/') || !relative(&tail.replace('\\',"/")) {return None}
        Some(PathBuf::from(decoded).join(r"steamapps\common"))
    }).take(32)
}

fn steam_libraries(volumes:&[PathBuf])->BTreeSet<PathBuf>{
    let mut roots=BTreeSet::new();
    let registered_dirs=(0..4).filter_map(|view|registered("steam.exe",view))
        .filter_map(|path|path.parent().map(Path::to_owned));
    for base in registered_dirs.chain(volumes.iter().flat_map(|v|
        [v.join(r"Program Files (x86)\Steam"),v.join("Steam")])) {
        let Some(file)=local_file(&base.join(r"steamapps\libraryfolders.vdf")) else{continue};
        let mut text=String::new();
        if file.take(262145).read_to_string(&mut text).is_err() || text.len()>262144 {continue}
        for root in steam_paths(&text){
            roots.insert(root);
            if roots.len()==32{return roots}
        }
    }
    roots
}

pub(crate) fn read(path:&Path, limit:u64)->Result<Vec<u8>,()> {
    let mut data=Vec::new();
    File::open(path).map_err(|_|())?.take(limit+1).read_to_end(&mut data).map_err(|_|())?;
    if data.len() as u64>limit{return Err(());}
    Ok(data)
}

#[derive(PartialEq)]
struct Library {
    paired: bool,
    key: Vec<u8>,
    revision: u64,
    raw: Vec<u8>,
}

impl Library {
    fn load(root:&Path)->Result<Self,()> {
        let version=read(&root.join("library.version"),32)?;
        Self::generation(root,&version)
    }

    fn generation(root:&Path,version:&[u8])->Result<Self,()> {
        let text=std::str::from_utf8(version).map_err(|_|())?.trim();
        let paired=text.starts_with("pair/");
        let revision:u64=text.strip_prefix("pair/").unwrap_or(text).parse().map_err(|_|())?;
        if paired && text!=format!("pair/{revision}"){return Err(())}
        let name=if paired {format!("library.{revision}.signed")} else {"library.signed".to_owned()};
        let library=Self {
            paired,revision,
            key:read(&root.join("library.pub"),32)?,
            raw:read(&root.join(name),1<<20)?,
        };
        library.floor(root,None)?;
        Ok(library)
    }

    // Discovery checks only the public revision and projection fingerprint.
    // The service also checks the route digest while holding the update lock.
    fn floor(&self,root:&Path,routes:Option<&[u8;32]>)->Result<u64,()>{
        let path=root.join("catalog.floor");
        if !path.try_exists().map_err(|_|())?{return Ok(0)}
        let record:[u8;72]=read(&path,72)?.try_into().map_err(|_|())?;
        let n=u64::from_be_bytes(record[..8].try_into().map_err(|_|())?);
        if n==0 || n>self.revision || (n==self.revision &&
            (record[8..40]!=self.stamp() || routes.is_some_and(|stamp|record[40..]!=*stamp))){return Err(())}
        Ok(n)
    }

    fn images(&self)->Option<(u64,Images<'_>)>{
        parse(&self.raw,&self.key,self.revision,now())
    }

    fn stamp(&self)->[u8;32]{
        digest(&SHA256,&self.raw).as_ref().try_into().expect("SHA256")
    }
}

fn selection(stamp:&[u8;32],image:&[u8;32])->[u8;32]{
    let mut data=[0;64];
    data[..32].copy_from_slice(stamp);
    data[32..].copy_from_slice(image);
    digest(&SHA256,&data).as_ref().try_into().expect("SHA256")
}

// Service-side checks use only protected policy bytes. Never consult the
// caller's registry or open a user-provided path under the service token.
pub type Approval=([u8;32],Option<[u8;32]>);

#[derive(PartialEq,Eq)]
pub struct Binding {
    pub approval: Approval,
    pub scope: Option<([u8;32],String)>,
}
use routerx_core::grant::Kind;
use std::net::SocketAddr;

struct Routes {
    stamp:[u8;32],
    rows:String,
}

impl Routes {
    fn category(&self,build:&Build<'_>,image:&[u8;32],game:SocketAddr,mode:Kind,fallback:bool)->Option<(&str,&str)> {
        let protocol=match mode{Kind::Udp=>"udp",Kind::Tcp=>"tcp",Kind::Adaptive=>"adaptive",_=>return None};
        let mut primary=None;
        let mut alternatives=HashSet::new();
        for row in self.rows.lines(){
            let mut fields=row.split(' ');
            let (title,region,app)=(fields.next()?,fields.next()?,pin(fields.next()?)?);
            let (category,transport,target)=(fields.next()?,fields.next()?,fields.next()?.parse::<SocketAddr>().ok()?);
            if fields.next().is_some() || !matches!(category,"gameplay"|"authentication"|"matchmaking"|"voice"){return None}
            if &app!=image || title!=build.game || !build.regions.split(',').any(|r|r==region) || target!=game{continue}
            let scope=(region,category);
            if transport==protocol && primary.replace(scope).is_some(){return None}
            if transport=="tls"{alternatives.insert(scope);}
        }
        let scope=primary?;
        (!fallback || alternatives.contains(&scope)).then_some(scope)
    }
}

// Persist the highest authenticated pair independently of the replaceable
// version file. An empty projection is a withdrawal and advances this floor.
fn routes(root:&Path,library:&Library)->Option<Routes>{
    static UPDATE:std::sync::Mutex<()>=std::sync::Mutex::new(());
    let _guard=UPDATE.lock().ok()?;
    let (until,_)=library.images()?;
    let name=if library.paired {format!("routes.{}.signed",library.revision)}else{"routes.signed".to_owned()};
    let raw=read(&root.join(name),1<<20).ok()?;
    let (body,sig)=raw.split_at(raw.len().checked_sub(64)?);
    UnparsedPublicKey::new(&ED25519,&library.key).verify(body,sig).ok()?;
    let (header,rows)=std::str::from_utf8(body).ok()?.split_once('\n')?;
    let mut fields=header.split(' ');
    if fields.next()? != "routerx/windows-routes/1" || fields.next()? != library.revision.to_string()
        || fields.next()? != until.to_string() || pin(fields.next()?)? != library.stamp()
        || fields.next().is_some() || (!rows.is_empty() && !rows.ends_with('\n')){return None}
    let stamp:[u8;32]=digest(&SHA256,&raw).as_ref().try_into().ok()?;
    let floor=root.join("catalog.floor");
    let previous=library.floor(root,Some(&stamp)).ok()?;
    if previous<library.revision{
        let stage=root.join("catalog.floor.tmp");
        let record=[library.revision.to_be_bytes().as_slice(),&library.stamp(),&stamp].concat();
        match File::create_new(&stage){
            Ok(mut file)=>{
                file.write_all(&record).ok()?;
                file.sync_all().ok()?;
            }
            // Retry only an exact, complete record left by an interrupted
            // update. Never discard an unknown or higher pending floor.
            Err(e) if e.kind()==io::ErrorKind::AlreadyExists && read(&stage,72).ok()?==record=>{}
            Err(_)=>return None,
        }
        fs::rename(stage,floor).ok()?;
    }
    Some(Routes{stamp,rows:rows.to_owned()})
}

// Trusted provisioning writes immutable versioned files first, then renames
// a complete pair/N selector to catalog.next. The service never follows a
// supplied filename. Advance the floor before exposing the new selection.
pub fn synchronize(root:&Path)->Option<()>{
    let pending=root.join("catalog.next");
    let marker=read(&pending,32).ok()?;
    let candidate=Library::generation(root,&marker).ok()?;
    if !candidate.paired{return None}
    let active=root.join("library.version");
    let bytes=read(&active,32).ok()?;
    let text=std::str::from_utf8(&bytes).ok()?.trim();
    let current=text.strip_prefix("pair/").unwrap_or(text).parse::<u64>().ok()?;
    if candidate.revision<=current{return None}
    routes(root,&candidate)?;
    if read(&pending,32).ok()?!=marker || read(&active,32).ok()?!=bytes{return None}
    fs::rename(pending,active).ok()
}

pub fn refresh(root:&Path){
    if (root.join("routes.signed").is_file() || root.join("catalog.floor").is_file()) && let Ok(library)=Library::load(root){
        let _=routes(root,&library);
    }
}

pub fn binding(root:&Path,profile:&Profile,route:[u8;32],game:SocketAddr,mode:Kind,fallback:bool,required:Option<&str>)->Option<Binding>{
    if required.is_some() || root.join("routes.signed").try_exists().ok()? || root.join("catalog.floor").try_exists().ok()?{
        let library=Library::load(root).ok()?;
        let current=routes(root,&library)?;
        let (_,images)=library.images()?;
        let name=profile.path.file_name()?.to_str()?.to_ascii_lowercase();
        let build=images.get(name.as_str())?.get(&profile.expected)?;
        let (region,category)=current.category(build,&profile.expected,game,mode,fallback)?;
        if required.is_some_and(|expected|category!=expected){return None}
        let approval=approved(&library,profile,selection(&route,&current.stamp))?;
        return Some(Binding{approval,scope:Some((current.stamp,region.to_owned()))});
    }
    if ["library.pub","library.version","library.signed"].iter()
        .all(|name|matches!(root.join(name).try_exists(),Ok(false))){
        return Some(Binding{approval:(route,None),scope:None});
    }
    let library=Library::load(root).ok()?;
    if library.paired{return None}
    Some(Binding{approval:approved(&library,profile,route)?,scope:None})
}

fn approved(library:&Library,profile:&Profile,route:[u8;32])->Option<Approval>{
    let (_,images)=library.images()?;
    let name=profile.path.file_name()?.to_str()?.to_ascii_lowercase();
    let build=images.get(name.as_str())?.get(&profile.expected)?;
    if build.role!="game" || (build.location.is_some() &&
        !distribution_match(&profile.path,&profile.expected,&build.publisher)){return None}
    let id=selection(&library.stamp(),&profile.expected);
    Some((selection(&route,&id),Some(id)))
}

pub fn run(desktop:bool)->Result<(),()> {
    let exe=std::env::current_exe().map_err(|_|())?;
    let home=exe.parent().ok_or(())?;
    let dirs:Vec<PathBuf>=std::env::args_os().skip(2).map(PathBuf::from).collect();
    if dirs.len()>32 || dirs.iter().any(|d| !d.is_absolute()){return Err(());}
    if desktop && !dirs.is_empty(){return Err(())}
    let files=Library::load(home)?;
    let (until,images)=files.images().ok_or(())?;
    let stamp=files.stamp();
    let mut results=BTreeSet::new();
    let volumes=std::sync::OnceLock::new();
    let steam=std::sync::OnceLock::new();
    for (image,builds) in images {
        let candidates:BTreeSet<_>=(0..4).filter_map(|view|registered(image,view))
            .chain(dirs.iter().map(|dir|dir.join(image))).collect();
        let mut matched=HashSet::new();
        for path in candidates {
            if let Some(_hold)=local_file(&path) && let Ok(hash)=hash(&path) && builds.get(&hash).is_some_and(|b|b.location.is_none()) {
                matched.insert(hash);
            }
        }
        for (hash,b) in &builds {
            if let Some((channel,dir))=b.location {
                let relative_dir=dir.replace('/',"\\");
                let drives=volumes.get_or_init(fixed_volumes);
                if channel=="steam" && steam.get_or_init(||steam_libraries(drives)).iter()
                    .any(|base|distribution_match(&base.join(&relative_dir).join(image),hash,&b.publisher)){
                    matched.insert(*hash);
                    continue;
                }
                'volumes: for volume in drives {
                    for root in roots(channel).ok_or(())? {
                        let path=volume.join(root).join(&relative_dir).join(image);
                        if distribution_match(&path,hash,&b.publisher) {
                            matched.insert(*hash);
                            break 'volumes;
                        }
                    }
                }
            }
        }
        for hash in &matched {
                let b=builds.get(hash).ok_or(())?;
                if desktop {
                    if b.role!="game"{continue}
                    use std::fmt::Write as _;
                    let mut id=String::with_capacity(64);
                    for v in selection(&stamp,hash){write!(id,"{v:02x}").map_err(|_|())?;}
                    let mut row=format!("{} {} {} {id}",b.game,b.version,b.regions);
                    if let Some(text)=b.search { row.push('\t'); row.push_str(text); }
                    results.insert(row);
                }else{
                    results.insert(format!("{} {} {} {}",b.game,b.role,b.version,b.regions));
                }
        }
    }
    if now()>=until || Library::load(home)?!=files{return Err(());}
    let mut out=io::stdout().lock();
    if desktop {
        let version=if files.raw.starts_with(b"routerx/windows-library/1 "){1}else{2};
        writeln!(out,"rx-games/{version} {} {until}",files.revision).map_err(|_|())?;
    }
    for row in results {writeln!(out,"{row}").map_err(|_|())?;}
    Ok(())
}

#[cfg(test)]
pub(crate) mod tests {
    use super::*;
    use ring::signature::{Ed25519KeyPair, KeyPair};

    #[test]
    fn protected_routes_refresh_withdraw_and_recover(){
        let (root, _) = signed_redirect_fixture();
        fs::remove_dir_all(root).unwrap();
    }

    // Leave the original signed policy installed and return a second valid
    // policy for the same selection with a different driver pin.
    pub(crate) fn signed_redirect_fixture() -> (PathBuf, Vec<u8>) {
        use std::fmt::Write as _;
        let root=std::env::temp_dir().join(format!("rx-catalog-{}-{}",std::process::id(),now()));
        fs::create_dir(&root).unwrap();
        let key=Ed25519KeyPair::from_seed_unchecked(&[7;32]).unwrap();
        let until=now()+300;
        let app="2".repeat(64);
        let profile=Profile{path:PathBuf::from("arena.exe"),expected:[0x22;32],expires:until};
        let install=|revision:u64,rows:&str|{
            let mut raw=format!("routerx/windows-library/1 {revision} {until}\narena game arena.exe 1.0 {} {app} eu\n","1".repeat(64)).into_bytes();
            raw.extend_from_slice(key.sign(&raw).as_ref());
            let mut header=format!("routerx/windows-routes/1 {revision} {until} ");
            for byte in digest(&SHA256,&raw).as_ref(){write!(header,"{byte:02x}").unwrap();}
            let mut rules=format!("{header}\n{rows}").into_bytes();
            rules.extend_from_slice(key.sign(&rules).as_ref());
            fs::write(root.join("library.pub"),key.public_key().as_ref()).unwrap();
            fs::write(root.join("library.version"),revision.to_string()).unwrap();
            fs::write(root.join("library.signed"),raw).unwrap();
            fs::write(root.join("routes.signed"),rules).unwrap();
        };
        let check=|port,mode,fallback|binding(&root,&profile,[4;32],SocketAddr::from(([192,0,2,1],port)),mode,fallback,None).map(|b|b.approval);
        let row=|c:&str,p:&str,n:u16|format!("arena eu {app} {c} {p} 192.0.2.1:{n}\n");
        let rows=row("gameplay","udp",1000)+&row("matchmaking","adaptive",1001)
            +&row("voice","udp",1002)+&row("authentication","tcp",1003)+&row("authentication","tls",1003);
        install(8,&rows);
        let original=check(1000,Kind::Udp,false).unwrap();
        assert!(check(1001,Kind::Adaptive,false).is_some());
        assert!(check(1002,Kind::Udp,false).is_some());
        assert!(check(1003,Kind::Tcp,true).is_some());
        assert!(check(1000,Kind::Tcp,false).is_none());
        assert!(check(1004,Kind::Udp,false).is_none());
        let old=fs::read(root.join("routes.signed")).unwrap();
        install(9,"");
        fs::write(root.join("routes.signed"),&old).unwrap();
        assert!(check(1000,Kind::Udp,false).is_none());
        install(9,"");
        fs::copy(root.join("library.signed"),root.join("library.9.signed")).unwrap();
        let staged=root.join("routes.9.signed");
        fs::copy(root.join("routes.signed"),&staged).unwrap();
        let valid=fs::read(&staged).unwrap();
        install(8,&rows);
        fs::write(root.join("catalog.next"),"pair/9").unwrap();
        fs::write(&staged,&old).unwrap();
        assert!(synchronize(&root).is_none());
        assert_eq!(check(1000,Kind::Udp,false),Some(original));
        fs::write(&staged,valid).unwrap();
        // Simulate interruption after writing the floor, before the pointer
        // swap. A restart cannot use 8 or require a downgrade to recover.
        let pending=Library::generation(&root,b"pair/9").unwrap();
        assert!(routes(&root,&pending).is_some());
        assert!(Library::load(&root).is_err());
        assert!(synchronize(&root).is_some());
        assert_eq!(Library::load(&root).unwrap().revision,9);
        assert!(check(1000,Kind::Udp,false).is_none());
        fs::write(root.join("catalog.next"),"pair/9").unwrap();
        assert!(synchronize(&root).is_none());
        fs::remove_file(root.join("catalog.next")).unwrap();
        refresh(&root);
        install(8,&rows);
        assert!(Library::load(&root).is_err());
        assert!(check(1000,Kind::Udp,false).is_none());
        install(9,&rows);
        assert!(check(1000,Kind::Udp,false).is_none());
        install(10,&rows);
        assert_ne!(original,check(1000,Kind::Udp,false).unwrap());
        install(11,&(rows+&row("voice","udp",1000)));
        assert!(check(1000,Kind::Udp,false).is_none());
        let path=root.join("routes.signed");
        let mut bad=fs::read(&path).unwrap();
        *bad.last_mut().unwrap()^=1;
        fs::write(&path,bad).unwrap();
        assert!(check(1002,Kind::Udp,false).is_none());
        fs::remove_file(path).unwrap();
        assert!(check(1002,Kind::Udp,false).is_none());

        // Exercise the same signed file loader used by discovery and connect.
        let sign=|mut bytes:Vec<u8>|{
            bytes.extend_from_slice(key.sign(&bytes).as_ref());
            bytes
        };
        let mut image=routerx_service::DOMAIN.to_vec();
        image.extend_from_slice(&until.to_be_bytes());
        image.extend_from_slice(&profile.expected);
        image.extend_from_slice(br"C:\Games\arena.exe");
        let image=sign(image);
        fs::write(root.join("image.signed"),&image).unwrap();
        fs::write(root.join("authority.pub"),key.public_key().as_ref()).unwrap();
        fs::create_dir(root.join("client")).unwrap();
        fs::write(root.join("client/leaf.der"),b"fixture").unwrap();
        let provision=|slot:&str,port:u16,kind:&str,listener:u16| {
            let dir=root.join(format!("choices/{slot}"));
            fs::create_dir_all(dir.join("client")).unwrap();
            let mut proof=digest(&SHA256,b"fixture").as_ref().to_vec();
            proof.extend_from_slice(format!("routerx/game/1 {kind} 192.0.2.1:{port} {until}").as_bytes());
            let proof=sign(proof);
            let mut body=digest(&SHA256,&image).as_ref().to_vec();
            body.extend_from_slice(digest(&SHA256,&proof).as_ref());
            body.extend_from_slice(format!("routerx/windows-endpoint/1 {listener} 192.0.2.2:443 relay.test 192.0.2.1:{port} {until}").as_bytes());
            fs::write(dir.join("client/game.grant"),proof).unwrap();
            fs::write(dir.join("route.signed"),sign(body)).unwrap();
        };
        provision("0",1000,"udp",4500);
        provision("1",1003,"tcp",4500);
        let choose=||crate::bridge::signed_approval(&root,b"fixture");
        assert!(choose().is_none());
        let udp=row("gameplay","udp",1000);
        let tcp=row("gameplay","tcp",1003);
        install(12,&(udp.clone()+&tcp));
        let first=choose().unwrap();
        assert!(crate::bridge::signed_approval(&root,b"other").is_none());
        assert!(crate::bridge::approval(&root).is_none(),"a plaintext leaf is not enrollment");
        assert_eq!(choose(),Some(first));
        let primary=root.join("choices/0/route.signed");
        let saved=fs::read(&primary).unwrap();
        fs::write(&primary,[0;1024]).unwrap();
        assert_ne!(choose().unwrap(),first);
        fs::write(primary,saved).unwrap();
        assert_eq!(choose(),Some(first));
        install(13,&(row("voice","udp",1000)+&tcp));
        assert_ne!(choose().unwrap(),first);
        let grant=root.join("choices/1/client/game.grant");
        let valid=fs::read(&grant).unwrap();
        fs::copy(root.join("choices/0/client/game.grant"),&grant).unwrap();
        assert!(choose().is_none());
        fs::write(grant,valid).unwrap();
        assert!(choose().is_some());
        install(12,&udp);
        assert!(choose().is_none());
        install(14,"");
        assert!(choose().is_none());
        let rows=udp+&row("authentication","tcp",1003)+&row("matchmaking","udp",1001)+&row("voice","udp",1002);
        install(15,&rows);
        let alone=choose().unwrap();
        provision("0/authentication",1003,"tcp",4501);
        let paired=choose().unwrap();
        assert_ne!(alone.0,paired.0);
        assert_eq!(alone.1,paired.1);
        provision("0/matchmaking",1002,"udp",4502);
        assert!(choose().is_none(),"voice cannot fill matchmaking");
        provision("0/matchmaking",1001,"udp",4501);
        assert!(choose().is_none(),"shared listener port");
        provision("0/matchmaking",1001,"udp",4502);
        provision("0/voice",1002,"udp",4503);
        let complete=choose().unwrap();
        assert_ne!(paired.0,complete.0);
        provision("0/voice",1002,"udp",4504);
        assert_ne!(choose().unwrap().0,complete.0);
        fs::copy(root.join("choices/0/client/game.grant"),root.join("choices/0/voice/client/game.grant")).unwrap();
        assert!(choose().is_none(),"swapped companion grant");
        provision("0/voice",1002,"udp",4503);
        install(16,&rows);
        assert_ne!(choose().unwrap().0,complete.0);
        install(17,&row("gameplay","udp",1000));
        assert!(choose().is_none(),"stale companion routes");
        // A redirect always requires a separate signed mode, an exact
        // catalog match and a dedicated TLS grant. Never reinterpret v1.
        fs::remove_dir_all(root.join("choices/0")).unwrap();
        let redirect=|target:&str,family:&str,driver:&str,kind:&str| {
            let mut proof=digest(&SHA256,b"fixture").as_ref().to_vec();
            proof.extend_from_slice(format!("routerx/game/1 {kind} 192.0.2.1:1003 {until}").as_bytes());
            let proof=sign(proof);
            let mut body=digest(&SHA256,&image).as_ref().to_vec();
            body.extend_from_slice(digest(&SHA256,&proof).as_ref());
            body.extend_from_slice(format!("routerx/windows-redirect/1 {family} 4500 192.0.2.2:443 relay.test {target} {until} {driver}").as_bytes());
            fs::write(root.join("choices/1/client/game.grant"),proof).unwrap();
            fs::write(root.join("choices/1/route.signed"),sign(body)).unwrap();
            choose()
        };
        let pin="3".repeat(64);
        let target="192.0.2.1:1003";
        install(18,&row("gameplay","tcp",1003));
        assert!(redirect(target,"v4",&pin,"tls").is_none());
        install(19,&(row("gameplay","tcp",1003)+&row("gameplay","tls",1003)));
        let bound=redirect(target,"v4",&pin,"tls").unwrap();
        assert_ne!(bound.0,redirect(target,"v4",&"4".repeat(64),"tls").unwrap().0);
        for bad in ["0".repeat(64),"3".repeat(63),"A".repeat(64),format!("{pin} 192.0.2.3:443")] {
            assert!(redirect(target,"v4",&bad,"tls").is_none());
        }
        assert!(redirect(target,"v6",&pin,"tls").is_none());
        assert!(redirect(target,"v4",&pin,"tcp").is_none());
        assert!(redirect("192.0.2.1:1004","v4",&pin,"tls").is_none());
        assert!(redirect(target,"v4",&pin,"tls").is_some());
        let signed=root.join("choices/1/route.signed");
        let stage=|change: &dyn Fn(&Path)| {
            let current=||crate::bridge::fixture_route(&root);
            let approved=current().unwrap();
            let mut finished=false;
            let result=crate::bridge::with_staged_policy(&approved,current,||{
                change(&signed);
                Some(())
            },|(),valid|{
                finished=true;
                valid.then_some(())
            });
            assert!(finished,"staged work must always finish");
            result.is_some()
        };
        assert!(stage(&|_|{}));
        let original=fs::read(&signed).unwrap();
        assert!(!stage(&|_| {
            let replacement=redirect(target,"v4",&"4".repeat(64),"tls").unwrap();
            assert_ne!(replacement.0,bound.0);
            assert_eq!(replacement.1,bound.1);
        }));
        // A fresh admission can stage the new valid policy.
        assert!(stage(&|_|{}));
        let replacement=fs::read(&signed).unwrap();
        fs::write(&signed,&original).unwrap();
        assert_eq!(choose().unwrap(),bound);
        assert!(!stage(&|p| fs::remove_file(p).unwrap()));
        fs::write(&signed,&original).unwrap();
        assert!(!stage(&|p| fs::write(p,b"truncated").unwrap()));
        fs::write(&signed,&original).unwrap();
        let mut changed=fs::read(&signed).unwrap();
        changed[64]^=1;
        fs::write(&signed,changed).unwrap();
        assert!(choose().is_none());
        fs::write(signed,original).unwrap();
        assert_eq!(choose().unwrap(),bound);
        (root, replacement)
    }

    #[test]
    fn consent_requires_the_exact_game_and_changes_with_the_projection(){
        let signer=Ed25519KeyPair::from_seed_unchecked(&[7;32]).unwrap();
        let sign=|revision,role:&str|{
            let mut raw=format!("routerx/windows-library/1 {revision} {}\narena {role} arena.exe 1.0 {} {} eu\n",
                now()+300,"1".repeat(64),"2".repeat(64)).into_bytes();
            raw.extend_from_slice(signer.sign(&raw).as_ref());
            Library{paired:false,revision,raw,key:signer.public_key().as_ref().to_vec()}
        };
        let mut profile=Profile{path:PathBuf::from(r"C:\Games\Arena.exe"),expected:[0x22;32],expires:now()+120};
        let library=sign(8,"game");
        let route=[4;32];
        let (consent,id)=approved(&library,&profile,route).unwrap();
        assert_eq!(id,Some(selection(&library.stamp(),&profile.expected)));
        assert_ne!(consent,route);
        assert_ne!(approved(&library,&profile,[5;32]).unwrap().0,consent);
        let updated=approved(&sign(9,"game"),&profile,route).unwrap();
        assert_ne!(updated.0,consent);
        assert_ne!(updated.1,id);
        for role in ["launcher","helper"]{
            assert!(approved(&sign(8,role),&profile,route).is_none());
        }
        profile.expected[0]^=1;
        assert!(approved(&library,&profile,route).is_none());
        profile.expected[0]^=1;
        profile.path.set_file_name("other.exe");
        assert!(approved(&library,&profile,route).is_none());
    }

    #[test]
    fn steam_hints_are_bounded_and_untrusted(){
        let hints=r#"
          "path"   "D:\\Other Games\\SteamLibrary"
          "path"   "\\\\server\\share"
          "path"   "C:\\Games\\..\\Secret"
          "path"   "C:\\Games:stream"
          "path"   "C:\\NUL"
          "other"  "C:\\Games"
        "#;
        assert_eq!(steam_paths(hints).collect::<Vec<_>>(),[PathBuf::from(r"D:\Other Games\SteamLibrary\steamapps\common")]);
        assert_eq!(steam_paths(&hints.repeat(40)).count(),32);
        let exe=std::env::current_exe().unwrap();
        assert!(!distribution_match(&exe,&hash(&exe).unwrap(),&[1;32]));
    }

    #[test]
    fn only_complete_current_builds_can_be_discovered() {
        let signer=Ed25519KeyPair::from_seed_unchecked(&[7;32]).unwrap();
        let key=signer.public_key().as_ref();
        let signed=|rows:&str|{
            let mut raw=format!("routerx/windows-library/1 8 200\n{rows}").into_bytes();
            raw.extend_from_slice(signer.sign(&raw).as_ref());
            raw
        };
        let row=format!("arena game arena.exe 1.2 {} {} eu,me\n","1".repeat(64),"2".repeat(64));
        let raw=signed(&row);
        let localized=|label:&str|{
            let mut bytes=format!("routerx/windows-library/2 8 200\n{}\t{label}\n",row.trim_end()).into_bytes();
            bytes.extend_from_slice(signer.sign(&bytes).as_ref());
            bytes
        };
        let named=localized("Arena بازی");
        for channel in ["steam","epic","riot","ea","ubisoft","battle.net","rockstar","microsoft","standalone"] {
            let mut bytes=format!("routerx/windows-library/3 8 200\n{}\tArena\t{channel}\tGame/Bin\n",row.trim_end()).into_bytes();
            bytes.extend_from_slice(signer.sign(&bytes).as_ref());
            assert_eq!(parse(&bytes,key,8,199).unwrap().1["arena.exe"][&[0x22;32]].location,Some((channel,"Game/Bin")));
        }
        for bad in ["..","Test/../Other",r"C:\Oops","Game//Bin","x/COM1.txt","trailing.","/remote","NUL"] {
            assert!(!relative(bad));
        }
        assert_eq!(parse(&named,key,8,199).unwrap().1["arena.exe"][&[0x22;32]].search,Some("Arena بازی"));
        assert!(parse(&localized("a\tb"),key,8,199).is_none());
        assert!(parse(&localized(""),key,8,199).is_none());
        let (_,images)=parse(&raw,key,8,199).unwrap();
        assert_eq!(images["arena.exe"][&[0x22;32]].regions,"eu,me");
        assert!(parse(&raw,key,8,200).is_none());
        assert!(parse(&raw,key,9,199).is_none());
        assert!(parse(&raw,&[0;32],8,199).is_none());
        for rows in [row.repeat(2), row.replace("game","update"),row.replace("arena.exe","../arena.exe"),row.replace("eu,me","eu,")]{
            assert!(parse(&signed(&rows),key,8,199).is_none());
        }
        let auxiliary=signed(&row.replace("game","helper"));
        let (_,images)=parse(&auxiliary,key,8,199).unwrap();
        assert_eq!(images["arena.exe"][&[0x22;32]].role,"helper");
        assert!(parse(&signed(""),key,8,199).unwrap().1.is_empty());
    }
}
