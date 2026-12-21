//! Desktop-only preferences. No service control, booking or game approval.
use std::io;
use tauri::{
    Manager,
    menu::{CheckMenuItem, Menu, MenuItem},
    tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
};
use winreg::{RegKey, enums::{HKEY_CURRENT_USER, KEY_QUERY_VALUE, KEY_SET_VALUE}};

const RUN: &str = r"Software\Microsoft\Windows\CurrentVersion\Run";
const VALUE: &str = "RouterX Desktop";

fn command() -> io::Result<String> {
    let exe = std::env::current_exe()?;
    let path = exe.to_str().ok_or(io::ErrorKind::InvalidData)?;
    if !exe.is_absolute() || !path.ends_with(r"\routerx.exe") || path.contains('"') {
        return Err(io::ErrorKind::InvalidInput.into());
    }
    Ok(format!("\"{path}\""))
}

fn enabled(key: &RegKey, expected: &str) -> io::Result<bool> {
    match key.get_value::<String, _>(VALUE) {
        Ok(value) if value == expected => Ok(true),
        Ok(_) => Err(io::ErrorKind::AlreadyExists.into()),
        Err(e) if e.kind() == io::ErrorKind::NotFound => Ok(false),
        Err(e) => Err(e),
    }
}

fn apply(key: &RegKey, expected: &str, requested: bool) -> io::Result<()> {
    if enabled(key, expected)? != requested {
        if requested {
            key.set_value(VALUE, &expected)?;
        } else {
            key.delete_value(VALUE)?;
        }
    }
    Ok(())
}

fn preference(request: Option<bool>) -> io::Result<bool> {
    let expected = command()?;
    let user = RegKey::predef(HKEY_CURRENT_USER);
    // Reading the menu must not create a startup entry or a registry key.
    let key = if let Some(requested) = request {
        let (key, _) = user.create_subkey_with_flags(RUN, KEY_QUERY_VALUE | KEY_SET_VALUE)?;
        apply(&key, &expected, requested)?;
        key
    } else {
        match user.open_subkey_with_flags(RUN, KEY_QUERY_VALUE) {
            Ok(key) => key,
            Err(e) if e.kind() == io::ErrorKind::NotFound => return Ok(false),
            Err(e) => return Err(e),
        }
    };
    enabled(&key, &expected)
}

fn show(app: &tauri::AppHandle) {
    if let Some(window) = app.get_webview_window("main") {
        let _ = window.show();
        let _ = window.unminimize();
        let _ = window.set_focus();
    }
}

pub fn install(app: &tauri::App) -> Result<(), Box<dyn std::error::Error>> {
    let open = MenuItem::with_id(app, "rx-open", "نمایش پنجره  /  Show", true, None::<&str>)?;
    let hide = MenuItem::with_id(app, "rx-hide", "پنهان کردن  /  Hide", true, None::<&str>)?;
    let current = preference(None);
    let startup = CheckMenuItem::with_id(
        app, "rx-startup", "اجرا هنگام ورود به ویندوز  /  Open at sign-in",
        current.is_ok(), current.unwrap_or(false), None::<&str>,
    )?;
    let quit = MenuItem::with_id(app, "rx-quit", "خروج از برنامه  /  Quit app", true, None::<&str>)?;
    let menu = Menu::with_items(app, &[&open, &hide, &startup, &quit])?;
    TrayIconBuilder::with_id("routerx")
        .icon(app.default_window_icon().ok_or("missing RouterX icon")?.clone())
        .tooltip("RouterX")
        .menu(&menu)
        .show_menu_on_left_click(false)
        .on_tray_icon_event(|tray, event| {
            if matches!(event, TrayIconEvent::Click {
                button: MouseButton::Left, button_state: MouseButtonState::Up, ..
            }) {
                show(tray.app_handle());
            }
        })
        .on_menu_event(move |app, event| match event.id().as_ref() {
            "rx-open" => show(app),
            "rx-hide" => {
                if let Some(window) = app.get_webview_window("main") {
                    let _ = window.hide();
                }
            }
            "rx-startup" => {
                let saved = startup.is_checked().ok().and_then(|want| preference(Some(want)).ok());
                if let Some(value) = saved {
                    let _ = startup.set_checked(value);
                } else {
                    let _ = startup.set_checked(preference(None).unwrap_or(false));
                    let _ = startup.set_text("ذخیره نشد  /  Could not save startup preference");
                    let _ = startup.set_enabled(false);
                }
            }
            "rx-quit" => app.exit(0),
            _ => {}
        })
        .build(app)?;
    Ok(())
}

#[test]
fn preference_is_opt_in_and_never_replaces_another_command() {
    // Use an isolated disposable key. Never register the test executable at logon.
    let root = RegKey::predef(HKEY_CURRENT_USER);
    let path = format!(r"Software\RouterX-Test-{}-{}", std::process::id(),
        std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).unwrap().as_nanos());
    let (key, _) = root.create_subkey(&path).unwrap();
    let expected = r#""C:\Program Files\RouterX\routerx.exe""#;
    assert!(!enabled(&key, expected).unwrap());
    apply(&key, expected, true).unwrap();
    assert!(enabled(&key, expected).unwrap());
    apply(&key, expected, false).unwrap();
    assert!(!enabled(&key, expected).unwrap());
    key.set_value(VALUE, &"unrelated").unwrap();
    for request in [true, false] {
        assert!(apply(&key, expected, request).is_err());
        assert_eq!(key.get_value::<String,_>(VALUE).unwrap(), "unrelated");
    }
    key.delete_value(VALUE).unwrap();
    drop(key);
    root.delete_subkey(path).unwrap();
}
