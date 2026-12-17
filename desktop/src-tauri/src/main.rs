#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

#[path="../../../windows/service/src/control_client.rs"]
mod control_client;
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
async fn discovery(window: tauri::WebviewWindow) -> Discovery {
    // Distinguish the first successful renderer IPC call from the native
    // window creation and the subsequent font and interface acknowledgement.
    static FIRST: std::sync::atomic::AtomicBool = std::sync::atomic::AtomicBool::new(true);
    if FIRST.swap(false, std::sync::atomic::Ordering::Relaxed) {
        let _ = window.set_title("RouterX · Checking");
    }
    tauri::async_runtime::spawn_blocking(snapshot).await.ok().flatten().unwrap_or(Discovery::Unknown)
}

#[tauri::command]
async fn boost(enable:bool)->bool{
 tauri::async_runtime::spawn_blocking(move||->Option<()>{
    if enable && snapshot()!=Some(Discovery::Available){return None}
    let exe=std::env::current_exe().ok()?;
    control_client::request(exe.parent()?,enable)?.then_some(())
 }).await.ok().flatten().is_some()
}

#[tauri::command]
async fn interface_ready(window: tauri::WebviewWindow) -> Result<(), ()> {
    window.set_title("RouterX").map_err(|_| ())
}

fn parse_metrics(raw:&str)->Option<Vec<[i64;4]>>{
    if raw.len()>128 || !raw.ends_with('\n'){return None}
    let mut rows=Vec::new();
    for line in raw.lines(){
        let values:Vec<i64>=line.split(' ').map(str::parse).collect::<Result<_,_>>().ok()?;
        let row:[i64;4]=values.try_into().ok()?;
        if !(0..=1).contains(&row[0]) || !(0..=60_000_000).contains(&row[1])
            || !(-1..=60_000_000).contains(&row[2]) || !(0..=10000).contains(&row[3])
            || rows.iter().any(|r:&[i64;4]|r[0]==row[0]) {return None}
        rows.push(row)
    }
    Some(rows)
}

#[tauri::command]
async fn metrics()->Option<Vec<[i64;4]>>{
    tauri::async_runtime::spawn_blocking(||{
        if !matches!(snapshot()?,Discovery::Single|Discovery::Ready|Discovery::Dual){return None}
        let exe=std::env::current_exe().ok()?;
        let mut raw=String::new();
        let file=std::fs::File::open(exe.parent()?.join("state/metrics")).ok()?;
        if file.metadata().ok()?.modified().ok()?.elapsed().ok()?.as_secs()>5{return None}
        file.take(129).read_to_string(&mut raw).ok()?;
        parse_metrics(&raw)
    }).await.ok().flatten()
}

#[test]
fn rejects_stale_format_and_duplicate_slots(){
    assert_eq!(parse_metrics("0 19500 -1 23\n"),Some(vec![[0,19500,-1,23]]));
    for raw in ["0 1 1 0","0 1 1 0\n0 2 2 0\n","1 0 0 10001\n","3 0 0 0\n","0 3 -2 0\n"]{
        assert!(parse_metrics(raw).is_none());
    }
}

fn main() {
    if let Some(action)=std::env::args().nth(1)
        && matches!(action.as_str(),"--register-service"|"--pause-service"|"--remove-service"){
        std::process::exit(if setup::manage(&action).is_ok(){0}else{1})
    }
    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![discovery,boost,interface_ready,metrics])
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
