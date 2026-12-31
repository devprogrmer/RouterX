// Only a missing key/value means unmanaged. A malformed or inaccessible
// machine policy must never silently select a different credential recipient.
use super::*;
use std::io::{self, ErrorKind};
use winreg::enums::REG_SZ;

fn machine() -> io::Result<String> {
    let key = RegKey::predef(HKEY_LOCAL_MACHINE)
        .open_subkey_with_flags(r"SOFTWARE\Policies\RouterX", KEY_READ | KEY_WOW64_64KEY)?;
    let raw = key.get_raw_value("AccountHost")?;
    if raw.vtype != REG_SZ || raw.bytes.len() > 508 || raw.bytes.len() % 2 != 0 {
        return Err(ErrorKind::InvalidData.into());
    }
    let mut units: Vec<_> = raw.bytes.chunks_exact(2)
        .map(|b| u16::from_le_bytes([b[0], b[1]])).collect();
    if units.pop() != Some(0) || units.contains(&0) {
        return Err(ErrorKind::InvalidData.into());
    }
    String::from_utf16(&units).map_err(|_| ErrorKind::InvalidData.into())
}

fn resolve(policy: io::Result<String>, package: Option<&str>) -> Option<(String,bool)> {
    let (host,managed) = match policy {
        Ok(value) => (value,true),
        Err(e) if e.kind() == ErrorKind::NotFound => (package?.to_owned(),false),
        Err(_) => return None,
    };
    host_valid(&host).then_some((host,managed))
}

fn current() -> Option<(String,bool)> {
    resolve(machine(), option_env!("RX_EMBEDDED_ACCOUNT_HOST"))
}

pub(super) fn dispatch(slot: &mut Option<Session>, input: Input) -> Result<View> {
    static SOURCE: Mutex<Option<bool>> = Mutex::new(None);
    let mut source = SOURCE.lock().map_err(|_|"unavailable")?;
    let initial = current();
    let managed = initial.as_ref().map(|v|v.1);
    if *source != managed { *slot = None; }
    *source = managed;
    let enroll = managed == Some(false) && matches!(input.action,Action::Login);
    let result = run(slot, initial.as_ref().map(|v|v.0.clone()), input,
        &mut |host,path,body,token| {
            if current() != initial { return Err("changed"); }
            https::post(host,path,body,token)
        });
    if enroll {
        if let (Ok(View::Player{name,..}),Some(s))=(&result,slot.as_ref()) {
            if let Err(e)=personal::enroll(s,name,||current()==initial) {
                if current()==initial {
                    let _=https::post(&s.host,"/v1/logout",b"{}",Some(&s.token));
                }
                *slot=None;
                return Err(match e {"limited"|"changed"=>e,_=>"enrollment"});
            }
        }
    }
    if current() != initial || matches!(result,Err("changed")) {
        *slot = None;
        return Err("changed");
    }
    result
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn missing_policy_is_distinct_from_unreadable_or_invalid_policy() {
        let package = Some("player.routerx.test");
        let absent = || Err(io::Error::from(ErrorKind::NotFound));
        assert_eq!(resolve(absent(), package),Some(("player.routerx.test".into(),false)));
        assert_eq!(resolve(Ok("org.example.test".into()), package),Some(("org.example.test".into(),true)));
        assert_eq!(resolve(absent(), None),None);
        for kind in [ErrorKind::PermissionDenied, ErrorKind::InvalidData, ErrorKind::Interrupted] {
            assert_eq!(resolve(Err(kind.into()),package),None);
        }
        for bad in ["", "a.test\0other.test","localhost","https://a.test","a.test:443","a.test/path","a.test.","a..test"] {
            assert_eq!(resolve(Ok(bad.into()),package),None);
            assert_eq!(resolve(absent(),Some(bad)),None);
        }
    }
}
