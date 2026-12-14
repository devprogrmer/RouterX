mod channel;
mod bridge;
mod wfp;
use routerx_service::Discovery;
use std::{ffi::OsString, fs, sync::mpsc, time::Duration};
use windows_service::{
    define_windows_service,
    service::{
        ServiceControl, ServiceControlAccept, ServiceExitCode, ServiceState, ServiceStatus,
        ServiceType,
    },
    service_control_handler::{self, ServiceControlHandlerResult},
    service_dispatcher,
};

const NAME: &str = "RouterXService";
define_windows_service!(entry, service_main);

fn main() -> windows_service::Result<()> {
    service_dispatcher::start(NAME, entry)
}

fn service_main(_: Vec<OsString>) {
    let _ = run();
}

fn run() -> Result<(), Box<dyn std::error::Error>> {
    let (sender, stop) = mpsc::sync_channel(1);
    let handler = service_control_handler::register(NAME, move |control| match control {
        ServiceControl::Stop | ServiceControl::Shutdown => {
            let _ = sender.try_send(());
            ServiceControlHandlerResult::NoError
        }
        ServiceControl::Interrogate => ServiceControlHandlerResult::NoError,
        _ => ServiceControlHandlerResult::NotImplemented,
    })?;
    let status = |state, accepted| {
        handler.set_service_status(ServiceStatus {
            service_type: ServiceType::OWN_PROCESS,
            current_state: state,
            controls_accepted: accepted,
            exit_code: ServiceExitCode::Win32(0),
            checkpoint: 0,
            wait_hint: Duration::ZERO,
            process_id: None,
        })
    };
    let exe = std::env::current_exe()?;
    let root = exe.parent().ok_or("missing installation directory")?;
    let report = root.join("state").join("discovery");
    // A hard process exit bypasses Drop. Clear all volatile state before
    // SCM reports Running. Never restore a previously requested route.
    for name in ["discovery","target","route","metrics","endpoint"] {
        let path=root.join("state").join(name);
        for attempt in 0..=10 {
            match fs::remove_file(&path) {
                Ok(())=>break,
                Err(e) if e.kind()==std::io::ErrorKind::NotFound=>break,
                Err(e) if attempt<10 && matches!(e.raw_os_error(),Some(32|33))=>{
                    std::thread::sleep(Duration::from_millis(25));
                }
                Err(e)=>return Err(e.into()),
            }
        }
    }
    let mut detector = Discovery::default();
    status(
        ServiceState::Running,
        ServiceControlAccept::STOP | ServiceControlAccept::SHUTDOWN,
    )?;
    let mut last = None;
    let mut endpoint = None;
    let mut allowed=None;
    let mut channel:Option<channel::Channel>=None;
    let target=root.join("state/target");
    let route=root.join("state/route");
    let mut last_route="";
    loop {
        let found = detector.detected(root);
        let candidate=found.and_then(|pid|bridge::approval(root).map(|id|(pid,id)));
        if candidate!=allowed{allowed=None;}
        if channel.as_ref().map(|c|c.target)!=candidate{
            channel=None;
            let _=fs::remove_file(&target);
            if let Some(binding)=candidate{
                channel=channel::Channel::open(root,binding);
            }
        }
        if let Some(pipe)=channel.as_mut(){
            match pipe.poll(){
                128=>allowed=candidate,
                129=>allowed=None,
                _=>{}
            }
        }else{allowed=None;}
        bridge::Session::reconcile(&mut endpoint,root,allowed);
        let next=if allowed.is_some(){"requested"}else if channel.is_some(){"available"}else{"inactive"};
        if next!=last_route && fs::write(&route,next).is_ok(){last_route=next;}
        if last != Some(found) {
            let text = found.map_or_else(|| "idle".to_string(), |pid| format!("detected {pid}"));
            if fs::write(&report, text).is_ok() {
                last = Some(found)
            }
        }
        if !matches!(
            stop.recv_timeout(Duration::from_secs(1)),
            Err(mpsc::RecvTimeoutError::Timeout)
        ) {
            break;
        }
    }
    status(ServiceState::StopPending, ServiceControlAccept::empty())?;
    drop(channel);
    let _=fs::remove_file(target);
    drop(endpoint);
    let _=fs::remove_file(route);
    let _ = fs::remove_file(report);
    status(ServiceState::Stopped, ServiceControlAccept::empty())?;
    Ok(())
}
