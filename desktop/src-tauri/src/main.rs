#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

#[path="../../../windows/service/src/control_client.rs"]
mod control_client;
mod account;
mod library;
mod setup;
mod tray;
use std::{io::Read, path::Path};
use tauri::Manager;
use std::sync::atomic::{AtomicBool, Ordering};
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

// A slow renderer gets one recovery attempt before it has ever reached
// discovery. There is no reload once the user can request a game route.
static STARTING: AtomicBool = AtomicBool::new(true);

fn local_startup(url:&tauri::Url)->bool {
    matches!(url.scheme(),"http"|"https") && url.host_str()==Some("tauri.localhost")
        && url.port().is_none() && matches!(url.path(),"/"|"/index.html")
        && url.query().is_none() && url.fragment().is_none()
        && url.username().is_empty() && url.password().is_none()
}

// The controller can exist before its first local navigation has committed.
// Never reload an arbitrary URL or copy its path or arguments into the app.
#[derive(Debug, PartialEq)]
enum StartupAction { Reload, OpenIndex, Ignore }

fn startup_action(url: &tauri::Url, starting: bool) -> StartupAction {
    if !starting {
        StartupAction::Ignore
    } else if local_startup(url) {
        StartupAction::Reload
    } else if url.as_str() == "about:blank" {
        StartupAction::OpenIndex
    } else {
        StartupAction::Ignore
    }
}

#[test]
fn recovery_never_reopens_a_session_or_follows_a_blank_redirect() {
    let blank = "about:blank".parse().unwrap();
    let app = "http://tauri.localhost/".parse().unwrap();
    assert_eq!(startup_action(&blank, true), StartupAction::OpenIndex);
    assert_eq!(startup_action(&app, true), StartupAction::Reload);
    for url in [&blank, &app] {
        assert_eq!(startup_action(url, false), StartupAction::Ignore);
    }
    for raw in ["about:blank#x","about:blank?next=x","https://example.org/","data:text/plain,blank"] {
        assert_eq!(startup_action(&raw.parse().unwrap(), true), StartupAction::Ignore);
    }
}

#[test]
fn startup_recovery_is_local_only(){
    assert!(local_startup(&"http://tauri.localhost/".parse().unwrap()));
    for url in ["https://example.org/", "http://tauri.localhost.example.org/","http://tauri.localhost:8123/", "http://tauri.localhost/?next=x", "http://tauri.localhost/x"]{
        assert!(!local_startup(&url.parse().unwrap()));
    }
}

#[tauri::command]
async fn discovery(window: tauri::WebviewWindow) -> library::Report {
    // Distinguish the first successful renderer IPC call from the native
    // window creation and the subsequent font and interface acknowledgement.
    if STARTING.swap(false, Ordering::AcqRel) {
        let _ = window.set_title("RouterX · Checking");
    }
    tauri::async_runtime::spawn_blocking(|| library::report(snapshot().unwrap_or(Discovery::Unknown)))
        .await.unwrap_or(library::Report::Plain(Discovery::Unknown))
}

#[tauri::command]
async fn installed_games()->Option<library::Library>{
    tauri::async_runtime::spawn_blocking(||library::scan(std::env::current_exe().ok()?.parent()?)).await.ok().flatten()
}

#[tauri::command]
async fn boost(enable:bool,profile:u8,compare:Option<bool>,game:Option<String>,epoch:Option<String>,slot:Option<u8>)->bool{
 STARTING.store(false,Ordering::Release);
 tauri::async_runtime::spawn_blocking(move||->Option<()>{
    if enable && snapshot()!=Some(Discovery::Available){return None}
    if profile>5{return None}
    let profile=if enable && compare==Some(true){profile+16}else{profile};
    let exe=std::env::current_exe().ok()?;
    let root=exe.parent()?;
    if enable && let Some(id)=game.as_deref()
        && (id.len()!=64 || !library::scan(root)?.contains(id)){return None}
    control_client::request_choice(root,enable,profile,game.as_deref(),epoch.as_deref(),slot)?.then_some(())
 }).await.ok().flatten().is_some()
}

#[tauri::command]
async fn interface_ready(window: tauri::WebviewWindow) -> Result<(), ()> {
    STARTING.store(false,Ordering::Release);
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

#[tauri::command]
async fn comparison()->Option<([i64;5],u64,Option<[i64;6]>)>{
    tauri::async_runtime::spawn_blocking(||{
        if snapshot()!=Some(Discovery::Ready){return None}
        let exe=std::env::current_exe().ok()?;
        let file=std::fs::File::open(exe.parent()?.join("state/comparison")).ok()?;
        let modified=file.metadata().ok()?.modified().ok()?;
        let mut raw=String::new();
        file.take(81).read_to_string(&mut raw).ok()?;
        if raw.len()>80 || !raw.ends_with('\n'){return None}
        let values:[i64;5]=raw.split_whitespace().map(str::parse).collect::<Result<Vec<_>,_>>().ok()?.try_into().ok()?;
        let [choice,d,r,a,p]=values;
        if !(0..=2).contains(&choice) || !(1..=1_000_000).contains(&p)
            || [d,r,a].iter().any(|v|*v!= -1 && !(1..=250_000).contains(v))
            || (choice>0 && (d<0 || values[choice as usize+1]<0)){return None}
        let remaining=std::time::Duration::from_secs(10).checked_sub(modified.elapsed().ok()?)?;
        let ms=remaining.as_millis() as u64;
        // Older services only publish the five-value decision. A missing,
        // inconsistent or stale companion never supplies quality estimates.
        let quality=(|| -> Option<[i64;6]> {
            let extra=std::fs::File::open(exe.parent()?.join("state/comparison-details")).ok()?;
            let stamp=extra.metadata().ok()?.modified().ok()?;
            if modified.duration_since(stamp).ok()?.as_millis()>500 || stamp.elapsed().ok()?.as_secs()>=10{return None}
            let mut raw=String::new();
            extra.take(161).read_to_string(&mut raw).ok()?;
            if raw.len()>160 || !raw.ends_with('\n'){return None}
            let data=raw.split_whitespace().map(str::parse::<i64>).collect::<Result<Vec<_>,_>>().ok()?;
            if data.get(..5)?!=values{return None}
            let result:[i64;6]=data[5..].try_into().ok()?;
            for (i,row) in result.chunks_exact(2).enumerate(){
                if values[i+1]>0 {
                    if row[1]!=0 || !(0..=250_000).contains(&row[0]){return None}
                }else if row[0]!= -1 || !matches!(row[1],-1|1..=8){return None}
            }
            Some(result)
        })();
        (ms>0).then_some((values,ms,quality))
    }).await.ok().flatten()
}

// Compiled only for the unbundled hosted screenshot executable. The release
// build never accepts geometry, scale or controller instructions from the UI.
#[cfg(feature = "hosted-capture")]
fn capture_geometry(window: &tauri::WebviewWindow) -> Result<(), Box<dyn std::error::Error>> {
    use webview2_com::Microsoft::Web::WebView2::Win32::ICoreWebView2Controller3;
    use windows_core::Interface;

    let (width, height, scale) = match std::env::args().nth(1).as_deref() {
        Some("--compact") => (750_u32, 580_u32, 1.0),
        Some("--large") => (2160, 1350, 1.5),
        _ => return Err("Missing capture dimensions".into()),
    };
    window.set_size(tauri::PhysicalSize::new(width, height))?;
    window.with_webview(move |webview| {
        let apply = || -> windows_core::Result<()> {
            let controller: ICoreWebView2Controller3 = webview.controller().cast()?;
            // SAFETY: with_webview runs on the owning UI thread. The live COM
            // reference outlasts both calls and scale is fixed to 1.0 or 1.5.
            unsafe {
                controller.SetShouldDetectMonitorScaleChanges(false)?;
                controller.SetRasterizationScale(scale)?;
            }
            Ok(())
        };
        if apply().is_err() {
            std::process::exit(2);
        }
    })?;
    Ok(())
}

fn main() {
    if let Some(action)=std::env::args().nth(1)
        && matches!(action.as_str(),"--register-service"|"--pause-service"|"--remove-service"){
        std::process::exit(if setup::manage(&action).is_ok(){0}else{1})
    }
    tauri::Builder::default()
        .setup(|app|{
            let window=app.get_webview_window("main").ok_or("missing main window")?;
            if STARTING.load(Ordering::Acquire) {
                window.set_title("RouterX · Controller")?;
            }
            tray::install(app)?;
            #[cfg(feature = "hosted-capture")]
            capture_geometry(&window)?;
            if STARTING.load(Ordering::Acquire) {
                window.set_title("RouterX · Starting")?;
            }
            let handle=app.handle().clone();
            std::thread::spawn(move ||{
                std::thread::sleep(std::time::Duration::from_secs(8));
                if !STARTING.load(Ordering::Acquire){return}
                let Some(window)=handle.get_webview_window("main") else{return};
                let ui=window.clone();
                let _=window.run_on_main_thread(move ||{
                    // Check both the current URL and the discovery latch on
                    // the UI thread, after any delay in the dispatch queue.
                    let Ok(url) = ui.url() else { return };
                    match startup_action(&url, STARTING.load(Ordering::Acquire)) {
                        StartupAction::Reload => {
                            let _=ui.set_title("RouterX · Reloading");
                            let _=ui.reload();
                        }
                        StartupAction::OpenIndex => {
                            if let Ok(index) = "http://tauri.localhost/".parse() {
                                let _=ui.set_title("RouterX · Navigating");
                                let _=ui.navigate(index);
                            }
                        }
                        StartupAction::Ignore => {}
                    }
                });
            });
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![discovery,installed_games,boost,interface_ready,metrics,comparison,account::account])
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
