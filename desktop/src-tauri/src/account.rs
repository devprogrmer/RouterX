//! UX2 player identity. Managed policy overrides the distributor host.
//! No process, service, entitlement or routing command consumes this session.
use serde::{Deserialize, Serialize};
use std::sync::Mutex;
use winreg::{RegKey, enums::{HKEY_LOCAL_MACHINE, KEY_READ, KEY_WOW64_64KEY}};

mod bootstrap;
mod personal;
mod https;
mod center;
mod payment;
type Result<T> = std::result::Result<T, &'static str>;

#[derive(Deserialize)]
#[serde(rename_all = "lowercase")]
pub(super) enum Action { Trial, Claimtrial, Converttrial, Status, Login, Register, Recover, Logout, Summary, History, Enablehistory, Erasehistory, Ticket, Inbox, Ack, Center, Revoke, Signout, Stopplay, Readnotice, Alerts, Followup, Renew, Checkout, Payment, Pay, Loaddraft, Savedraft, Discarddraft }

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
pub(super) struct Input {
    action: Action,
    #[serde(default)] version: i64,
    #[serde(default)] consent: bool,
    #[serde(default)] key: String,
    #[serde(default)] expected: Option<String>,
    #[serde(default)] name: String,
    #[serde(default)] password: String,
    #[serde(default)] recovery: String,
    #[serde(default)] text: String,
    #[serde(default)] target: Option<i64>,
}

#[derive(Serialize,Deserialize)]
struct GameBytes {game:String,week:String,month:String}

#[derive(Serialize,Deserialize)]
pub(super) struct UsageHistory {enabled:bool,more:bool,games:Vec<GameBytes>}

impl UsageHistory {
    fn valid(&self) -> bool {
        let decimal=|n:&str| n.len()<=40 && n.bytes().all(|b|b.is_ascii_digit())
            && !n.is_empty() && (!n.starts_with('0') || n=="0");
        self.games.len()<=20 && (!self.more || self.games.len()==20)
            && (self.enabled || self.games.is_empty())
            && self.games.iter().enumerate().all(|(i,g)| {
                (1..=63).contains(&g.game.len()) && g.game.bytes().enumerate().all(|(j,b)|
                    b.is_ascii_lowercase() || b.is_ascii_digit() || j>0 && matches!(b,b'.'|b'-'|b'_'))
                    && !self.games[..i].iter().any(|prev|prev.game==g.game)
                    && decimal(&g.week) && decimal(&g.month) && g.month!="0"
                    && (g.week.len(),&g.week)<=(g.month.len(),&g.month)
            })
    }
}

#[derive(Serialize,Deserialize)]
pub(super) struct Summary {active:bool,until:i64,seats:u8,devices:u32,leases:u32,open:u32,
    pending:Option<u32>,undelivered:Option<u32>,
    #[serde(rename="lastPayment")] last_payment:Option<String>,
    #[serde(rename="lastToman")] last_toman:Option<String>}

#[derive(Serialize,Deserialize)]
pub(super) struct Notice {
    #[serde(rename="ID")] id:i64,
    #[serde(rename="English")] english:String,
    #[serde(rename="Persian")] persian:String,
}

#[derive(Serialize)]
#[serde(tag = "state", rename_all = "lowercase")]
pub(super) enum View {
    Trial { outcome:String, until:i64 },
    History { data:UsageHistory },
    Overview { data:Summary },
    Draft { text:String, target:i64, version:i64 },
    Center { data:Box<center::Center> },
    Payment { outcome:String },
    Sent,
    Inbox { notices:Vec<Notice> },
    Acknowledged,
    Unconfigured,
    Guest { host: String },
    Player { host: String, name: String },
    Recovery { code: String },
}

// Only the native worker holds the session. Never derive Debug or Serialize.
struct Session { host: String, token: String }
static SESSION: Mutex<Option<Session>> = Mutex::new(None);

fn host_valid(host: &str) -> bool {
    host.len() <= 253 && host.contains('.') && host.bytes().last().is_some_and(|c| c.is_ascii_lowercase())
        && host.split('.').all(|part| !part.is_empty() && part.len() <= 63
            && !part.starts_with('-') && !part.ends_with('-')
            && part.bytes().all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || c == b'-'))
}

fn handle(name: &str) -> bool {
    (3..=32).contains(&name.len()) && name.bytes().enumerate().all(|(i, c)|
        c.is_ascii_lowercase() || c.is_ascii_digit() || i != 0 && matches!(c, b'_' | b'-'))
}
fn secret(value: &str) -> bool {
    value.len() == 64 && value.bytes().all(|b| b.is_ascii_hexdigit() && !b.is_ascii_uppercase())
}

fn request(input: &Input) -> Result<(&'static str, Vec<u8>)> {
    if !handle(&input.name) || !(12..=256).contains(&input.password.len()) {return Err("invalid")}
    let path=match input.action {
        Action::Register if input.recovery.is_empty() => "/v1/register",
        Action::Recover if secret(&input.recovery) => "/v1/recover",
        Action::Login if input.recovery.is_empty() => "/v1/login",
        _ => return Err("invalid"),
    };
    #[derive(Serialize)]
    #[serde(rename_all="PascalCase")]
    struct Credentials<'a> {name:&'a str, password:&'a str, recovery:&'a str}
    let bytes=serde_json::to_vec(&Credentials{
        name:&input.name, password:&input.password, recovery:&input.recovery
    }).map_err(|_|"invalid")?;
    Ok((path, bytes))
}

struct Reply { body:Vec<u8>, cookie:Option<String> }
type SendRequest<'a> = dyn FnMut(&str, &'static str, &[u8], Option<&str>) -> Result<Reply> + 'a;

fn identity(host:&str, token:&str, send:&mut SendRequest<'_>) -> Result<String> {
    #[derive(Deserialize)]
    struct Account { #[serde(rename="Name")] name:String, #[serde(rename="Role")] role:String }
    let reply=send(host, "/v1/me", b"{}", Some(token))?;
    let me:Account=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
    if me.role!="player" || !handle(&me.name) {return Err("response")}
    Ok(me.name)
}

fn run(slot:&mut Option<Session>, host:Option<String>, input:Input, send:&mut SendRequest<'_>) -> Result<View> {
    if slot.as_ref().is_some_and(|s| Some(&s.host)!=host.as_ref()) { *slot=None; }
    let Some(host)=host else {return Ok(View::Unconfigured)};
    match input.action {
        Action::Trial | Action::Claimtrial | Action::Converttrial => {
            let session=slot.as_ref().ok_or("denied")?;
            if input.expected.as_ref()!=Some(&host){return Err("changed")}
            let (path,body)=match input.action {
                Action::Trial=>("/v1/trial-status",serde_json::json!({})),
                Action::Claimtrial if input.consent && secret(&input.key)=>
                    ("/v1/trial-windows",serde_json::json!({"Consent":true,"RequestKey":input.key})),
                Action::Converttrial if input.consent=>
                    ("/v1/trial-activate-paid",serde_json::json!({"Consent":true})),
                _=>return Err("invalid")
            };
            let reply=send(&host,path,&serde_json::to_vec(&body).map_err(|_|"invalid")?,Some(&session.token))?;
            if matches!(input.action,Action::Converttrial){
                return if matches!(serde_json::from_slice::<bool>(&reply.body),Ok(true)){Ok(View::Sent)}else{Err("response")}
            }
            #[derive(Deserialize)]
            #[serde(rename_all="PascalCase")]
            struct TrialReply {state:String,until:i64}
            let trial:TrialReply=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
            if !(0..=253402300799).contains(&trial.until) || !matches!(trial.state.as_str(),
                "available"|"unavailable"|"review"|"declined"|"active"|"queued"|"granted"|"ineligible"|"expired"|"converted"|"limit"){
                return Err("response")
            }
            Ok(View::Trial{outcome:trial.state,until:trial.until})
        }
        Action::Status => {
            let Some(session)=slot else {return Ok(View::Guest{host})};
            match identity(&host,&session.token,send) {
                Ok(name)=>Ok(View::Player{host,name}),
                Err("denied")=>{*slot=None;Ok(View::Guest{host})},
                Err(e)=>Err(e)
            }
        }
        Action::Payment | Action::Pay => payment::execute(&input,&host,slot.as_ref().ok_or("denied")?,send),
        Action::Center | Action::Revoke | Action::Signout | Action::Stopplay | Action::Readnotice | Action::Alerts | Action::Followup | Action::Renew | Action::Checkout | Action::Loaddraft | Action::Savedraft | Action::Discarddraft => center::execute(&input,&host,slot.as_ref().ok_or("denied")?,send),
        Action::History | Action::Enablehistory | Action::Erasehistory => {
            let session=slot.as_ref().ok_or("denied")?;
            if input.expected.as_ref()!=Some(&host) {return Err("changed")}
            let (path,expected)=match input.action {
                Action::Enablehistory=>("/v1/history-enable",Some(true)),
                Action::Erasehistory=>("/v1/history-erase",Some(false)),
                _=>("/v1/player-history",None),
            };
            let body:&[u8]=if expected.is_some(){br#"{"Consent":true}"#}else{b"{}"};
            // Consent confirms the named operation, including irreversible
            // withdrawal. Only the endpoint determines the new opt-in state.
            let reply=match send(&host,path,body,Some(&session.token)) {
                Err("denied")=>{*slot=None;return Err("denied")},
                other=>other?,
            };
            let data:UsageHistory=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
            if !data.valid() || expected.is_some_and(|flag|flag!=data.enabled){return Err("response")}
            Ok(View::History{data})
        }
        Action::Summary | Action::Ticket | Action::Inbox | Action::Ack => {
            let session=slot.as_ref().ok_or("denied")?;
            if input.expected.as_ref()!=Some(&host) {return Err("changed")}
            if matches!(input.action,Action::Inbox) {
                let reply=send(&host,"/v1/inbox",b"{}",Some(&session.token))?;
                let notices:Vec<Notice>=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
                if notices.len()>20 || notices.iter().enumerate().any(|(i,n)|
                    !(1..=9_007_199_254_740_991).contains(&n.id) ||
                    notices[..i].iter().any(|old|old.id==n.id) ||
                    [&n.english,&n.persian].iter().any(|s|s.trim().is_empty() || s.len()>512)) {
                    return Err("response")
                }
                return Ok(View::Inbox{notices})
            }
            if matches!(input.action,Action::Ack) {
                let target=input.target.filter(|id|(1..=9_007_199_254_740_991).contains(id)).ok_or("invalid")?;
                let bytes=serde_json::to_vec(&serde_json::json!({"Target":target})).map_err(|_|"invalid")?;
                let reply=send(&host,"/v1/ack",&bytes,Some(&session.token))?;
                let stamp:String=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
                if stamp.is_empty(){return Err("response")}
                return Ok(View::Acknowledged)
            }
            if matches!(input.action,Action::Ticket) {
                let text=input.text.trim();
                if text.is_empty() || text.len()>3000 || text.contains('\0') {return Err("invalid")}
                let body=serde_json::to_vec(&serde_json::json!({"Text":text})).map_err(|_|"invalid")?;
                let reply=send(&host,"/v1/ticket",&body,Some(&session.token))?;
                if !matches!(serde_json::from_slice::<bool>(&reply.body),Ok(true)){return Err("response")}
                return Ok(View::Sent)
            }
            let reply=send(&host,"/v1/player-summary",b"{}",Some(&session.token))?;
            let data:Summary=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
            if !(1..=10).contains(&data.seats) || !(0..=253402300799).contains(&data.until) {
                return Err("response")
            }
            match (data.last_payment.as_deref(), data.last_toman.as_deref()) {
                (None,None)=>{},
                (Some("paid"|"pending"|"reversed"),Some(amount)) if amount.parse::<i64>().is_ok_and(|n|n>0 && n.to_string()==amount)=>{},
                _=>return Err("response"),
            }
            Ok(View::Overview{data})
        }
        Action::Logout => {
            if let Some(session)=slot.take() {
                match send(&host,"/v1/logout",b"{}",Some(&session.token)) {
                    Ok(reply) if matches!(serde_json::from_slice::<bool>(&reply.body),Ok(true))=>{},
                    Err("denied")=>{},
                    _=>return Err("local"),
                }
            }
            Ok(View::Guest{host})
        }
        _ if slot.is_some()=>Err("busy"),
        _=>{
            // The player must have seen the same policy host before submitting.
            if input.expected.as_ref()!=Some(&host){return Err("changed")}
            let (path, body)=request(&input)?;
            let reply=send(&host,path,&body,None)?;
            if matches!(input.action,Action::Login) {
                let token=reply.cookie.filter(|s|secret(s)).ok_or("response")?;
                let name=identity(&host,&token,send)?;
                if name!=input.name {return Err("response")}
                *slot=Some(Session{host:host.clone(),token});
                Ok(View::Player{host,name})
            } else {
                #[derive(Deserialize)]
                struct Recovery { recovery:String }
                let code=serde_json::from_slice::<Recovery>(&reply.body).map_err(|_|"response")?.recovery;
                if !secret(&code) {return Err("response")}
                Ok(View::Recovery{code})
            }
        }
    }
}

#[tauri::command]
pub(super) async fn account(window:tauri::WebviewWindow,input:Input) -> Result<View> {
    if window.label()!="main" || !window.url().is_ok_and(|url|super::local_startup(&url)) {
        return Err("denied")
    }
    tauri::async_runtime::spawn_blocking(move||{
        let mut session=SESSION.try_lock().map_err(|_|"busy")?;
        bootstrap::dispatch(&mut session,input)
    }).await.map_err(|_|"unavailable")?
}

#[cfg(test)]
mod tests;
