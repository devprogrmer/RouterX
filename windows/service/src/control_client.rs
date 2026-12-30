//! Shared local client for the installed desktop and the isolated service test.
use std::{
    ffi::c_void,
    fs::{self,OpenOptions},
    io::{Read,Write},
    os::windows::{fs::OpenOptionsExt,io::AsRawHandle},
    path::Path,
    thread::sleep,
    time::{Duration,Instant},
};
use windows_service::{
    service::{ServiceAccess,ServiceState},
    service_manager::{ServiceManager,ServiceManagerAccess},
};

#[link(name="kernel32")]
unsafe extern "system" {
    fn GetNamedPipeServerProcessId(pipe:*mut c_void,pid:*mut u32)->i32;
    fn PeekNamedPipe(pipe:*mut c_void,buf:*mut c_void,size:u32,read:*mut u32,available:*mut u32,left:*mut u32)->i32;
}

fn failed(stage:&str)->Option<bool>{
    let code=std::io::Error::last_os_error().raw_os_error();
    eprintln!("RouterX desktop control {stage} failed, OS status {code:?}");
    None
}

pub fn selected(snapshot:&[u8])->Option<Option<String>>{
    match snapshot.len(){
        36=>Some(None),
        68=>{
            use std::fmt::Write as _;
            let mut id=String::with_capacity(64);
            for byte in &snapshot[36..]{write!(id,"{byte:02x}").ok()?;}
            Some(Some(id))
        }
        _=>None,
    }
}

#[test]
fn only_one_exact_echo_confirms_control() {
    for opcode in (128..=134).chain(144..=149) {
        for reply in 0..=u8::MAX {
            let expected = if reply == opcode {Some(true)} else if reply == 0 {Some(false)} else {None};
            assert_eq!(confirmation(opcode,1,reply),expected);
        }
        for size in [0,2,37,u32::MAX] {
            assert_eq!(confirmation(opcode,size,opcode),None);
        }
    }
}

fn confirmation(opcode:u8,available:u32,answer:u8)->Option<bool>{
    match (available,answer) {
        (1,0)=>Some(false),
        (1,echo) if echo==opcode=>Some(true),
        _=>None,
    }
}

#[test]
fn requests_bind_enabled_profiles_to_the_selected_game() {
    let mut snapshot=[0xab;68];
    snapshot[..36].fill(0x35);
    let game="ab".repeat(32);
    for len in 0..=69 {
        let bytes=vec![0;len];
        assert_eq!(command(&bytes,false,0,None).is_some(),matches!(len,36|68));
    }
    for profile in 0..=u8::MAX {
        let message=command(&snapshot,true,profile,Some(&game));
        let allowed=[0,1,2,3,4,5,16,17,18,19,20,21];
        let codes=[128,130,131,132,133,134,144,145,146,147,148,149];
        let expected=allowed.iter().position(|&p|p==profile).map(|i|codes[i]);
        assert_eq!(message.map(|m|m[0]),expected);
        if let Some(frame)=message {
            assert_eq!(&frame[1..],&snapshot[..36]);
        }
        assert!(command(&snapshot,true,profile,None).is_none());
        assert!(command(&snapshot,true,profile,Some("other")).is_none());
        assert!(command(&snapshot[..36],true,profile,Some(&game)).is_none());
        assert_eq!(command(&snapshot[..36],true,profile,None).map(|m|m[0]),expected);
        assert_eq!(command(&snapshot,false,profile,None).unwrap()[0],129);
    }
}

fn command(snapshot:&[u8],enable:bool,profile:u8,game:Option<&str>)->Option<[u8;37]>{
    let opcode=match (enable,profile) {
        (false,_)=>129,
        (true,0)=>128,
        (true,1..=5)=>129+profile,
        (true,16..=21)=>128+profile,
        _=>return None,
    };
    let expected=selected(snapshot)?;
    if enable && expected.as_deref()!=game{return None}
    let mut message=[0u8;37];
    message[0]=opcode;
    message[1..].copy_from_slice(&snapshot[..36]);
    Some(message)
}

#[allow(dead_code)]
pub fn request(root:&Path,enable:bool,profile:u8,game:Option<&str>)->Option<bool>{
    request_choice(root,enable,profile,game,None,None)
}

// The service owns both files. Never expose a pipe instance or grant to JS.
pub type RegionMenu=(String,Vec<(u8,String,String,u64)>);

pub fn regions(root:&Path,snapshot:&[u8])->Option<RegionMenu>{
    if snapshot.len()!=68 || !root.join("regional").is_dir(){return None}
    let mut bytes=Vec::new();
    fs::File::open(root.join("state/regions")).ok()?.take(1025).read_to_end(&mut bytes).ok()?;
    parse_regions(snapshot,&bytes)
}

fn parse_regions(snapshot:&[u8],bytes:&[u8])->Option<RegionMenu>{
    if bytes.len()>1024 || bytes.get(..32)?!=snapshot.get(4..36)? {return None}
    let epoch=bytes.get(32..48)?.iter().map(|b|format!("{b:02x}")).collect::<String>();
    let mut rows=Vec::new();
    for line in std::str::from_utf8(bytes.get(48..)?).ok()?.lines(){
        let mut f=line.split(' ');
        let slot=f.next()?.parse::<u8>().ok()?;
        let (region,server)=(f.next()?,f.next()?);
        let end=f.next()?.parse::<u64>().ok()?;
        if slot>=4 || rows.iter().any(|&(i,_,_,_)|i>=slot) || f.next().is_some() ||
            [region,server].iter().any(|s|s.is_empty() || s.len()>63 ||
                !s.bytes().all(|b|b.is_ascii_lowercase() || b.is_ascii_digit() || b"._-".contains(&b))){return None}
        rows.push((slot,region.to_owned(),server.to_owned(),end))
    }
    (!rows.is_empty()).then_some((epoch,rows))
}

#[test]
fn regional_snapshot_requires_current_pipe_and_unique_slots(){
    let target=[7;68];
    let mut data=vec![7;48];
    data.extend_from_slice(b"0 eu a 200\n2 me b 300\n");
    assert_eq!(parse_regions(&target,&data).unwrap().1.len(),2);
    assert!(parse_regions(&[1;68],&data).is_none());
    data.extend_from_slice(b"2 me c 400\n");
    assert!(parse_regions(&target,&data).is_none());
}

pub fn request_choice(root:&Path,enable:bool,profile:u8,game:Option<&str>,epoch:Option<&str>,slot:Option<u8>)->Option<bool>{
    let manager=ServiceManager::local_computer(None::<&str>,ServiceManagerAccess::CONNECT).ok()?;
    let service=manager.open_service("RouterXService",ServiceAccess::QUERY_STATUS).ok()?;
    let mut snapshot=Vec::new();
    fs::File::open(root.join("state/target")).ok()?.take(69).read_to_end(&mut snapshot).ok()?;
    let mut message=command(&snapshot,enable,profile,game)?;
    if enable && (epoch.is_some() || slot.is_some() || root.join("regional").try_exists().ok()?) {
        let (current,rows)=regions(root,&snapshot)?;
        if profile!=0 || epoch?!=current{return None}
        let now=std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).ok()?.as_secs();
        let chosen=match slot {
            Some(id)=>rows.iter().find(|r|r.0==id)?,
            None=>rows.first()?,
        };
        if chosen.3<=now{return None}
        message[0]=160+chosen.0;
    }
    let until=Instant::now()+Duration::from_secs(6);
    let mut pipe=loop{
        if Instant::now()>=until{return None}
        // SYNCHRONIZE + FILE_READ_ATTRIBUTES for peer identification + read/write data, identification only.
        match OpenOptions::new().access_mode(0x0010_0083).security_qos_flags(0x10000)
            .open(r"\\.\pipe\RouterX.Game.v1"){
            Ok(file)=>break file,
            Err(e) if matches!(e.raw_os_error(),Some(231|2))=>sleep(Duration::from_millis(50)),
            Err(e)=>{eprintln!("RouterX control open failed, OS status {:?}",e.raw_os_error());return None},
        }
    };
    let mut pid=0;
    // SAFETY: the pipe stays open and the output is a valid DWORD.
    if unsafe{GetNamedPipeServerProcessId(pipe.as_raw_handle(),&mut pid)}==0 || pid<=4{return failed("peer lookup")}
    let status=service.query_status().ok()?;
    if status.current_state!=ServiceState::Running || status.process_id!=Some(pid){eprintln!("RouterX control peer mismatch");return None}
    if pipe.write(&message).inspect_err(|e|eprintln!("RouterX request write failed {:?}",e.raw_os_error())).ok()?!=message.len(){return None}
    while Instant::now()<until{
        let mut available=0;
        // SAFETY: request only the available-byte count on our own live handle.
        if unsafe{PeekNamedPipe(pipe.as_raw_handle(),std::ptr::null_mut(),0,std::ptr::null_mut(),&mut available,std::ptr::null_mut())}==0{return failed("response availability")}
        if available!=0{
            let mut answer=[0u8];
            pipe.read_exact(&mut answer).ok()?;
            return confirmation(message[0],available,answer[0]);
        }
        sleep(Duration::from_millis(25));
    }
    None
}
