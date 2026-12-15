//! Invoked synchronously by the elevated per-machine installer.
//! SCM operations are deliberately absent from the WebView command table.
use std::os::windows::fs::{MetadataExt,OpenOptionsExt};
use std::{path::Path,ffi::OsString,time::Duration,io};
use windows_service::{
 service::{ServiceAction,ServiceActionType,ServiceFailureActions,ServiceFailureResetPeriod,Service,ServiceAccess,ServiceInfo,ServiceState,ServiceType,ServiceErrorControl,ServiceStartType},
 service_manager::{ServiceManager,ServiceManagerAccess}
};

type Result<T>=std::result::Result<T,Box<dyn std::error::Error>>;
const NAME:&str="RouterXService";

fn wait(s:&Service,expected:ServiceState)->Result<()> {
 for _ in 0..120{
 if s.query_status()?.current_state==expected{return Ok(())}
 std::thread::sleep(Duration::from_millis(100));
 }
 Err(io::Error::other("service state timeout").into())
}

// SCM can report Stopped while the old process still owns its image.
// Wait for replacement access without changing bytes or creating a file.
// A missing binary is expected during repair.
fn wait_for_image_release(exe:&Path)->Result<()> {
    for attempt in 0..=100 {
        match std::fs::symlink_metadata(exe) {
            Err(e) if e.kind()==io::ErrorKind::NotFound=>return Ok(()),
            Err(e)=>return Err(e.into()),
            Ok(m) if !m.is_file() || m.file_attributes() & 0x400 != 0=>{
                return Err("invalid service image".into());
            }
            Ok(_)=>{}
        }
        match std::fs::OpenOptions::new().write(true).share_mode(0)
            .custom_flags(0x0020_0000) // FILE_FLAG_OPEN_REPARSE_POINT
            .open(exe) {
            Ok(_)=>return Ok(()),
            Err(e) if matches!(e.raw_os_error(),Some(5 | 32 | 33)) && attempt<100=>{
                std::thread::sleep(Duration::from_millis(100));
            }
            Err(e)=>return Err(e.into()),
        }
    }
    Err("service image remained in use".into())
}

// Unexpected process exits only. Two attempts in a burst, then stop until
// operator intervention. This never executes a command or reboots the machine.
fn configure_recovery(service:&Service)->Result<()> {
    let restart=|seconds| ServiceAction{
        action_type:ServiceActionType::Restart,
        delay:Duration::from_secs(seconds),
    };
    service.update_failure_actions(ServiceFailureActions{
        reset_period:ServiceFailureResetPeriod::After(Duration::from_secs(3600)),
        reboot_msg:None,
        command:None,
        actions:Some(vec![
            restart(3),
            restart(15),
            ServiceAction{action_type:ServiceActionType::None,delay:Duration::ZERO},
        ]),
    })?;
    service.set_failure_actions_on_non_crash_failures(false)?;
    Ok(())
}

// Registration is also the repair path when an existing service lost its
// reports directory. Never follow a state junction or a redirected executable.
fn prepare_install(root:&Path,exe:&Path)->Result<()> {
    let image=std::fs::symlink_metadata(exe)?;
    if !image.is_file() || image.file_attributes() & 0x400 != 0 {
        return Err("invalid service image".into());
    }
    let state=root.join("state");
    match std::fs::create_dir(&state) {
        Ok(())=>{},
        Err(e) if e.kind()==io::ErrorKind::AlreadyExists=>{},
        Err(e)=>return Err(e.into()),
    }
    let directory=std::fs::symlink_metadata(&state)?;
    if !directory.is_dir() || directory.file_attributes() & 0x400 != 0 {
        return Err("invalid state directory".into());
    }
    Ok(())
}

pub fn manage(action:&str)->Result<()> {
 let root=std::env::current_exe()?.parent().ok_or("missing install root")?.to_owned();
 let trusted=std::path::PathBuf::from(std::env::var_os("ProgramW6432").ok_or("64 bit installation required")?).join("RouterX");
 if root!=trusted || std::fs::symlink_metadata(&root)?.file_attributes() & 0x400 != 0{return Err("unexpected location".into())}
 let exe=root.join("routerx-service.exe");
 let scm=ServiceManager::local_computer(None::<&str>,ServiceManagerAccess::CONNECT|ServiceManagerAccess::CREATE_SERVICE)?;
 let mut access=ServiceAccess::QUERY_STATUS|ServiceAccess::QUERY_CONFIG|ServiceAccess::START|ServiceAccess::STOP|ServiceAccess::DELETE;
 if action=="--register-service"{access|=ServiceAccess::CHANGE_CONFIG;}
 let mut fresh=false;
 let service=match scm.open_service(NAME,access){
 Ok(s)=>{
 let config=s.query_config()?;
 if Path::new(config.executable_path.to_str().ok_or("invalid path")?.trim_matches('"'))!=exe{return Err("foreign service".into())}
 if action=="--register-service"{prepare_install(&root,&exe)?;}
 s
 }
 Err(windows_service::Error::Winapi(e)) if e.raw_os_error()==Some(1060)=>{
 if action!="--register-service"{return Ok(())}
 prepare_install(&root,&exe)?;
 fresh=true;
 scm.create_service(&ServiceInfo{
 name:OsString::from(NAME),display_name:OsString::from("RouterX Game Network"),
 service_type:ServiceType::OWN_PROCESS,start_type:ServiceStartType::AutoStart,
 error_control:ServiceErrorControl::Normal,executable_path:exe.clone(),
 launch_arguments:vec![],dependencies:vec![],account_name:None,account_password:None,
 },access)?
 }
 Err(e)=>return Err(e.into())
 };
 match action {
 "--register-service"=>{
 if let Err(error)=configure_recovery(&service) {
    if fresh {let _=service.delete();}
    return Err(error);
 }
 if service.query_status()?.current_state==ServiceState::Running{return Ok(())}
 let result=service.start::<&str>(&[]).map_err(Into::into).and_then(|_|wait(&service,ServiceState::Running));
 if result.is_err() && fresh {let _=service.stop();let _=service.delete();}
 result
 }
 "--pause-service"|"--remove-service"=>{
 let state=service.query_status()?.current_state;
 if state!=ServiceState::Stopped && state!=ServiceState::StopPending{service.stop()?;}
 wait(&service,ServiceState::Stopped)?;
 wait_for_image_release(&exe)?;
 if action=="--remove-service"{service.delete()?;}
 Ok(())
 }
 _=>Err("unsupported installer command".into())
 }
}
