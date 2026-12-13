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

pub fn request(root:&Path,enable:bool)->Option<bool>{
    let manager=ServiceManager::local_computer(None::<&str>,ServiceManagerAccess::CONNECT).ok()?;
    let service=manager.open_service("RouterXService",ServiceAccess::QUERY_STATUS).ok()?;
    let snapshot=fs::read(root.join("state/target")).ok()?;
    if snapshot.len()!=36{return None}
    let mut message=[0u8;37];
    message[0]=if enable{128}else{129};
    message[1..].copy_from_slice(&snapshot);
    let until=Instant::now()+Duration::from_secs(6);
    let mut pipe=loop{
        if Instant::now()>=until{return None}
        // SYNCHRONIZE + FILE_READ_DATA + FILE_WRITE_DATA, identification only.
        match OpenOptions::new().access_mode(0x0010_0003).security_qos_flags(0x10000)
            .open(r"\\.\pipe\RouterX.Game.v1"){
            Ok(file)=>break file,
            Err(e) if matches!(e.raw_os_error(),Some(231|2))=>sleep(Duration::from_millis(50)),
            _=>return None,
        }
    };
    let mut pid=0;
    // SAFETY: the pipe stays open and the output is a valid DWORD.
    if unsafe{GetNamedPipeServerProcessId(pipe.as_raw_handle(),&mut pid)}==0 || pid<=4{return None}
    let status=service.query_status().ok()?;
    if status.current_state!=ServiceState::Running || status.process_id!=Some(pid){return None}
    if pipe.write(&message).ok()?!=message.len(){return None}
    while Instant::now()<until{
        let mut available=0;
        // SAFETY: request only the available-byte count on our own live handle.
        if unsafe{PeekNamedPipe(pipe.as_raw_handle(),std::ptr::null_mut(),0,std::ptr::null_mut(),&mut available,std::ptr::null_mut())}==0{return None}
        if available!=0{
            let mut answer=[0u8];
            pipe.read_exact(&mut answer).ok()?;
            return Some(answer[0]==message[0]);
        }
        sleep(Duration::from_millis(25));
    }
    None
}
