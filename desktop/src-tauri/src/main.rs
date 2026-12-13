#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod setup;
use std::{io::Read, path::Path};
use windows_service::{
    service::{ServiceAccess, ServiceState},
    service_manager::{ServiceManager, ServiceManagerAccess},
};

#[derive(serde::Serialize, PartialEq, Debug)]
#[serde(rename_all = "lowercase")]
enum Discovery {
    Offline,
    Idle,
    Detected,
    Available,
    Connecting,
    Ready,
    Recovering,
    Single,
    Dual,
    Unknown,
}

fn parse(data: &str) -> Discovery {
    match data {
        "idle" => Discovery::Idle,
        s if s.strip_prefix("detected ")
            .and_then(|v| v.parse::<u32>().ok())
            .is_some_and(|pid| pid != 0) => Discovery::Detected,
        _ => Discovery::Unknown,
    }
}

fn snapshot() -> Option<Discovery> {
    let manager = ServiceManager::local_computer(None::<&str>, ServiceManagerAccess::CONNECT).ok()?;
    let service = match manager.open_service(
        "RouterXService",
        ServiceAccess::QUERY_STATUS | ServiceAccess::QUERY_CONFIG,
    ) {
        Ok(s) => s,
        Err(windows_service::Error::Winapi(e)) if e.raw_os_error() == Some(1060) => return Some(Discovery::Offline),
        Err(_) => return None,
    };
    if service.query_status().ok()?.current_state != ServiceState::Running {
        return Some(Discovery::Offline);
    }
    let config=service.query_config().ok()?;
    let binary=Path::new(config.executable_path.to_str()?.trim_matches('"'));
    if !binary.is_absolute() || binary.file_name()? != "routerx-service.exe" {
        return None;
    }
    let mut report=String::new();
    std::fs::File::open(binary.parent()?.join("state/discovery")).ok()?
        .take(64).read_to_string(&mut report).ok()?;
    let status=parse(&report);
    if status!=Discovery::Detected{return Some(status)}
    let read=|name:&str|->Option<String>{
        let mut state=String::new();
        std::fs::File::open(binary.parent()?.join("state").join(name)).ok()?.take(32).read_to_string(&mut state).ok()?;
        Some(state)
    };
    Some(match read("route").as_deref(){
        Some("available")=>Discovery::Available,
        Some("requested")=>match read("endpoint").as_deref(){
            Some("ready")=>Discovery::Ready,
            Some("single")=>Discovery::Single,
            Some("dual")=>Discovery::Dual,
            Some("recovering")=>Discovery::Recovering,
            _=>Discovery::Connecting,
        },
        _=>status,
    })
}

#[tauri::command]
async fn discovery() -> Discovery {
    tauri::async_runtime::spawn_blocking(snapshot).await.ok().flatten().unwrap_or(Discovery::Unknown)
}

#[tauri::command]
async fn boost(enable:bool)->bool{
 tauri::async_runtime::spawn_blocking(move||->Option<()>{
    use windows_service::service::UserEventCode;
    if enable && snapshot()!=Some(Discovery::Available){return None}
    let scm=ServiceManager::local_computer(None::<&str>,ServiceManagerAccess::CONNECT).ok()?;
    let svc=scm.open_service("RouterXService",ServiceAccess::USER_DEFINED_CONTROL).ok()?;
    let event=UserEventCode::from_raw(if enable{128}else{129}).ok()?;
    svc.notify(event).ok()?;
    Some(())
 }).await.ok().flatten().is_some()
}

#[tauri::command]
fn interface_ready(window: tauri::WebviewWindow) -> Result<(), ()> {
    window.set_title("RouterX").map_err(|_| ())
}

fn main() {
    if let Some(action)=std::env::args().nth(1)
        && matches!(action.as_str(),"--register-service"|"--pause-service"|"--remove-service"){
        std::process::exit(if setup::manage(&action).is_ok(){0}else{1})
    }
    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![discovery,boost,interface_ready])
        .run(tauri::generate_context!())
        .expect("RouterX runtime failed");
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn report_format() {
        assert_eq!(parse("idle"),Discovery::Idle);
        assert_eq!(parse("detected 123"),Discovery::Detected);
        for bad in ["","detected","detected 0","detected 1 extra","active"] {
            assert_eq!(parse(bad), Discovery::Unknown);
        }
    }
}



