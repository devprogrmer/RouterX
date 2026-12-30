mod channel;
mod device;
mod inventory;
mod bridge;
mod wfp;
use routerx_service::Discovery;
use std::{ffi::OsString, fs, time::Duration};
use std::sync::{Arc, atomic::{AtomicBool, AtomicU32, Ordering}};
use windows_service::{
    define_windows_service,
    service::{
        ServiceControl, ServiceControlAccept, ServiceExitCode, ServiceState, ServiceStatus,
        ServiceType, PowerEventParam,
    },
    service_control_handler::{self, ServiceControlHandlerResult, ServiceStatusHandle},
    service_dispatcher,
};

const NAME: &str = "RouterXService";
define_windows_service!(entry, service_main);

fn main() -> windows_service::Result<()> {
    let mode=std::env::args_os().nth(1);
    if mode.as_deref()==Some(std::ffi::OsStr::new("--verify-device")) {
        let ok=std::env::current_exe().ok().is_some_and(|exe|
            exe.parent().is_some_and(device::verify_pending));
        if !ok { std::process::exit(1); }
        return Ok(());
    }
    let desktop=mode.as_deref()==Some(std::ffi::OsStr::new("--desktop-games"));
    if desktop || mode.is_some_and(|v| v == "--installed-games") {
        // This is a separate, caller-token invocation. No SCM, IPC or WFP.
        if inventory::run(desktop).is_err() {
            eprintln!("Installed game inventory unavailable");
            std::process::exit(1);
        }
        return Ok(());
    }
    service_dispatcher::start(NAME, entry)
}

fn service_main(_: Vec<OsString>) {
    let _ = run();
}

// The hosted lab starts this test executable under SCM. Neither the entry
// point nor the synthetic notification source exists in the shipped binary.
#[test]
#[ignore = "started under SCM by qualify.ps1"]
fn hosted_session_service() {
    service_dispatcher::start(NAME, entry).unwrap();
}

#[cfg(test)]
fn wait_for_queued_command(root:&std::path::Path,pipe:&channel::Channel)->std::io::Result<()>{
    let state=root.join("state");
    let expected=if state.join("queued-on").exists(){128}
        else if state.join("queued-off").exists(){129}
        else{return Ok(())};
    // Pause the sole reader while the renewal response is held. A client
    // starting or opening the pipe does not prove that a command is queued.
    fs::write(state.join("queue-ready"),b"1")?;
    let until=std::time::Instant::now()+Duration::from_secs(3);
    while std::time::Instant::now()<until {
        if pipe.queued()==expected {
            return fs::write(state.join("queue-observed"),expected.to_string());
        }
        std::thread::sleep(Duration::from_millis(10));
    }
    Err(std::io::ErrorKind::TimedOut.into())
}

fn notify_power(state:&tokio::sync::watch::Sender<bool>,event: PowerEventParam) {
    // Even a rapid suspend and resume with the same final state invalidates
    // old subscribers. Do not block the SCM callback on networking or disk.
    let suspended=match event {
        PowerEventParam::Suspend=>true,
        PowerEventParam::ResumeAutomatic|PowerEventParam::ResumeSuspend|PowerEventParam::ResumeCritical=>false,
        _=>return,
    };
    state.send_replace(suspended);
}

#[test]
fn sleep_and_wake_invalidate_every_old_receiver() {
    let (tx,mut service)=tokio::sync::watch::channel(false);
    let worker=service.clone();
    notify_power(&tx,PowerEventParam::PowerStatusChange);
    assert!(!service.has_changed().unwrap());
    notify_power(&tx,PowerEventParam::Suspend);
    assert!(*service.borrow());
    notify_power(&tx,PowerEventParam::ResumeAutomatic);
    assert!(service.has_changed().unwrap());
    assert!(!*service.borrow_and_update());
    assert!(worker.has_changed().unwrap());
    let fresh=service.clone();
    assert!(!fresh.has_changed().unwrap());
    notify_power(&tx,PowerEventParam::ResumeSuspend);
    assert!(fresh.has_changed().unwrap());
    assert!(!*fresh.borrow());
}

// Between pipes, conservatively invalidate any in-flight discovery. Never
// query processes or wait for the service loop from the SCM callback.
const UNBOUND: u32 = u32::MAX;

fn notify_session(state: &tokio::sync::watch::Sender<bool>, bound: &AtomicU32, changed: u32) {
    let active = bound.load(Ordering::Acquire);
    if active == UNBOUND || active == changed {
        // A new watch generation cancels the worker and discards queued
        // consent, without accidentally waking a suspended machine.
        state.send_modify(|_| {});
    }
}

#[test]
fn session_changes_revoke_only_the_bound_logon_and_preserve_sleep() {
    let (events, mut service) = tokio::sync::watch::channel(false);
    let worker = service.clone();
    let bound = AtomicU32::new(7);
    notify_session(&events, &bound, 8);
    assert!(!service.has_changed().unwrap() && !worker.has_changed().unwrap());
    // A rapid lock/unlock must not restore the previous consent.
    notify_session(&events, &bound, 7);
    notify_session(&events, &bound, 7);
    assert!(service.has_changed().unwrap());
    assert!(!*service.borrow_and_update());
    assert!(worker.has_changed().unwrap());
    let fresh = service.clone();
    assert!(!fresh.has_changed().unwrap());
    bound.store(8, Ordering::Release);
    notify_session(&events, &bound, 7);
    assert!(!fresh.has_changed().unwrap());
    notify_session(&events, &bound, 8);
    assert!(fresh.has_changed().unwrap());
    notify_power(&events, PowerEventParam::Suspend);
    assert!(*service.borrow_and_update());
    bound.store(UNBOUND, Ordering::Release);
    notify_session(&events, &bound, 9);
    assert!(service.has_changed().unwrap() && *service.borrow());
}

fn service_status(state: ServiceState, accepted: ServiceControlAccept) -> ServiceStatus {
    let pending = state == ServiceState::StopPending;
    ServiceStatus {
        service_type: ServiceType::OWN_PROCESS,
        current_state: state,
        controls_accepted: accepted,
        exit_code: ServiceExitCode::Win32(0),
        checkpoint: u32::from(pending),
        wait_hint: if pending { Duration::from_secs(10) } else { Duration::ZERO },
        process_id: None,
    }
}

// A stop is a terminal state, not a consumable message. Only the SCM
// dispatcher publishes it. The worker retains sole ownership of teardown.
#[derive(Default)]
struct Shutdown(AtomicBool);

impl Shutdown {
    fn request(&self, worker: &std::thread::Thread) {
        self.0.store(true, Ordering::Release);
        worker.unpark();
    }

    fn requested(&self) -> bool {
        self.0.load(Ordering::Acquire)
    }

    fn wait(&self) {
        let start = std::time::Instant::now();
        while !self.requested() {
            let Some(left) = Duration::from_secs(1).checked_sub(start.elapsed()) else { break };
            std::thread::park_timeout(left);
        }
    }
}

#[test]
fn shutdown_before_idle_is_sticky_and_idempotent() {
    let shutdown = Shutdown::default();
    assert!(!shutdown.requested());
    shutdown.request(&std::thread::current());
    shutdown.request(&std::thread::current());
    shutdown.wait();
    assert!(shutdown.requested());
    shutdown.wait();
    assert!(shutdown.requested());
}

fn run() -> Result<(), Box<dyn std::error::Error>> {
    if routerx_core::tunnel::install_windows_identity(device::tls).is_err() {
        return Err("device identity initialization failed".into());
    }
    let stop = Arc::new(Shutdown::default());
    let signal = Arc::clone(&stop);
    let worker = std::thread::current();
    let (power_events,mut power)=tokio::sync::watch::channel(false);
    #[cfg(test)]
    let lab_events=power_events.clone();
    let session = Arc::new(AtomicU32::new(UNBOUND));
    let bound = session.clone();
    // Registration returns the status handle. Publish it before accepting
    // controls, then acknowledge Stop on the dispatcher, even during a scan.
    let status_handle = Arc::new(std::sync::OnceLock::<ServiceStatusHandle>::new());
    let dispatcher = status_handle.clone();

    let handler = service_control_handler::register(NAME, move |control| match control {
        ServiceControl::Stop | ServiceControl::Shutdown => {
            if signal.requested() {
                return ServiceControlHandlerResult::NoError;
            }
            let Some(handle) = dispatcher.get() else {
                return ServiceControlHandlerResult::Other(1061); // ERROR_SERVICE_CANNOT_ACCEPT_CTRL
            };
            let pending = service_status(ServiceState::StopPending, ServiceControlAccept::empty());
            let reported = handle.set_service_status(pending);
            // Wake only after publication. The worker alone owns cleanup and
            // the final Stopped transition. Still request cleanup on SCM error.
            signal.request(&worker);
            if reported.is_err() {
                return ServiceControlHandlerResult::Other(31); // ERROR_GEN_FAILURE
            }
            ServiceControlHandlerResult::NoError
        }
        ServiceControl::PowerEvent(event) => {
            notify_power(&power_events,event);
            ServiceControlHandlerResult::NoError
        }
        ServiceControl::SessionChange(event) => {
            notify_session(&power_events, &bound, event.notification.session_id);
            ServiceControlHandlerResult::NoError
        }
        ServiceControl::Interrogate => ServiceControlHandlerResult::NoError,
        _ => ServiceControlHandlerResult::NotImplemented,
    })?;
    status_handle.set(handler).map_err(|_| "duplicate SCM handle")?;
    let status = |state, accepted| handler.set_service_status(service_status(state, accepted));
    let exe = std::env::current_exe()?;
    let root = exe.parent().ok_or("missing installation directory")?;
    let report = root.join("state").join("discovery");
    // A hard process exit bypasses Drop. Clear all volatile state before
    // SCM reports Running. Never restore a previously requested route.
    for name in ["discovery","target","route","metrics","endpoint","comparison","booking","regions"] {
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
        ServiceControlAccept::STOP | ServiceControlAccept::SHUTDOWN | ServiceControlAccept::POWER_EVENT
            | ServiceControlAccept::SESSION_CHANGE,
    )?;
    let mut last = None;
    let mut endpoint = None;
    let mut allowed=None;
    let mut profile=routerx_core::fec::Optimization::Automatic;
    let mut compare=false;
    let mut channel:Option<channel::Channel>=None;
    let mut next_catalog=std::time::Instant::now();
    let target=root.join("state/target");
    let route=root.join("state/route");
    let mut last_route="";
    loop {
        // Qualification only. Hold the worker before it can consume Stop,
        // independently of runner speed or the duration of a discovery scan.
        #[cfg(test)]
        if root.join("state/hold-scan").exists() {
            let held = root.join("state/scan-held");
            fs::write(&held, b"1")?;
            let deadline = std::time::Instant::now() + Duration::from_secs(10);
            while root.join("state/hold-scan").try_exists()? {
                if std::time::Instant::now() >= deadline {
                    return Err("qualification scan hold expired".into());
                }
                std::thread::sleep(Duration::from_millis(20));
            }
            fs::remove_file(held)?;
        }
        if stop.requested() { break; }
        // Resume must also be deliverable while discovery and IPC are absent.
        #[cfg(test)]
        for (marker,event) in [("power-suspend",PowerEventParam::Suspend),
                               ("power-resume",PowerEventParam::ResumeAutomatic)] {
            let path=root.join("state").join(marker);
            if path.exists(){
                notify_power(&lab_events,event);
                fs::rename(&path,path.with_extension("observed"))?;
            }
        }
        #[cfg(test)]
        if let Some(pipe)=channel.as_ref(){
            for (marker,id) in [("session-held",pipe.session_id()),("other-logon",pipe.session_id()^1)]{
                let path=root.join("state").join(marker);
                if path.exists(){
                    if marker=="session-held"{wait_for_queued_command(root,pipe)?;}
                    notify_session(&lab_events,&session,id);
                    fs::rename(&path,path.with_extension("observed"))?;
                }
            }
        }
        if power.has_changed()? {
            session.store(UNBOUND, Ordering::Release);
            drop(power.borrow_and_update());
            allowed=None;
            channel=None;
            endpoint=None;
            let _=fs::remove_file(&target);
        }
        let sleeping=*power.borrow();
        if !sleeping && std::time::Instant::now()>=next_catalog {
            let _=inventory::synchronize(root);
            next_catalog=std::time::Instant::now()+Duration::from_secs(5);
        }
        let found = if sleeping {None} else {detector.detected(root)};
        if stop.requested() { break; }
        let approval=found.and_then(|pid|bridge::approval(root).map(|((id,game),menu)|((pid,id),game,menu)));
        if approval.is_none() && !sleeping {inventory::refresh(root);}
        let candidate=approval.as_ref().map(|(target,_,_)|*target);
        if candidate!=allowed{allowed=None;}
        if channel.as_ref().map(|c|c.target)!=candidate{
            session.store(UNBOUND, Ordering::Release);
            channel=None;
            let _=fs::remove_file(&target);
            let _=fs::remove_file(root.join("state/booking"));
            if let Some((binding,game,menu))=approval{
                channel=channel::Channel::open_with_menu(root,binding,game,&menu);
                if let Some(pipe) = &channel {
                    session.store(pipe.session_id(), Ordering::Release);
                }
            }
        }
        if power.has_changed()? {
            if stop.requested() { break; }
            continue;
        }
        if stop.requested() { break; }
        if let Some(pipe)=channel.as_mut(){
            match pipe.poll(){
                action @ (128 | 130..=134 | 144..=149) if allowed.is_none()=>{
                    pipe.slot=None;
                    compare=action>=144;
                    let index=if compare{action-144}else{action.saturating_sub(129)} as usize;
                    if let Some(selected)=routerx_core::fec::Optimization::ALL.get(index){
                        profile=*selected;
                        allowed=candidate;
                    }
                }
                action @ 160..=163 if allowed.is_none() && pipe.regional=>{
                    pipe.slot=Some((action-160) as usize);
                    profile=routerx_core::fec::Optimization::Automatic;
                    compare=false;
                    allowed=candidate;
                }
                129=>allowed=None,
                _=>{}
            }
        }else{allowed=None;}
        if stop.requested() { break; }
        bridge::Session::reconcile(&mut endpoint,root,&mut allowed,&power,(profile,compare),channel.as_ref());
        let next=if allowed.is_some(){"requested"}else if channel.is_some(){"available"}else{"inactive"};
        if next!=last_route && fs::write(&route,next).is_ok(){last_route=next;}
        if last != Some(found) {
            let text = found.map_or_else(|| "idle".to_string(), |pid| format!("detected {pid}"));
            if fs::write(&report, text).is_ok() {
                last = Some(found)
            }
        }
        stop.wait();
        if stop.requested() { break; }
    }
    // Advance only after actual progress. Never report Stopped while the
    // consent channel or the active transport worker is still owned here.
    let progress = |checkpoint| {
        let mut pending = service_status(ServiceState::StopPending, ServiceControlAccept::empty());
        pending.checkpoint = checkpoint;
        let _ = handler.set_service_status(pending);
    };
    progress(2);
    drop(channel);
    let _=fs::remove_file(target);
    progress(3);
    drop(endpoint);
    progress(4);
    let _=fs::remove_file(root.join("state/booking"));
    let _=fs::remove_file(route);
    let _ = fs::remove_file(report);
    status(ServiceState::Stopped, ServiceControlAccept::empty())?;
    Ok(())
}
