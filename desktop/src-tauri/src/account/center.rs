use super::*;
use serde_json::json;

macro_rules! record {
    ($name:ident { $($key:ident : $ty:ty),+ }) => {
        #[derive(Serialize,Deserialize)]
        #[serde(deny_unknown_fields)]
        pub(in crate) struct $name { $($key:$ty),+ }
    }
}
record!(Device {r#ref:String});
record!(Login {r#ref:String,current:bool,expires:i64});
record!(Play {r#ref:String,device:String,expires:i64});
record!(Plan {code:String,toman:String,days:i32,months:i32,seats:u8});
record!(Order {id:String,plan:String,toman:String,created:i64,state:String});
record!(Message {ticket:i64,message:String,staff:bool,created:i64});
record!(Ticket {id:i64,question:String,reply:Option<String>,closed:bool,opened:i64});
record!(Alert {id:i64,en:String,fa:String,seen:bool});
record!(Center {alerts:bool,active:bool,until:i64,seats:u8,devices:Vec<Device>,
    sessions:Vec<Login>,leases:Vec<Play>,plans:Vec<Plan>,orders:Vec<Order>,
    notices:Vec<Alert>,tickets:Vec<Ticket>,messages:Vec<Message>});

fn valid_id(n:i64)->bool {(1..=9_007_199_254_740_991).contains(&n)}
fn amount(s:&str)->bool {s.parse::<u64>().is_ok_and(|n| n>0 && n<=1_000_000_000 && n.to_string()==s)}
impl Center {
    fn valid(&self)->bool {
        (1..=10).contains(&self.seats) && (0..=253402300799).contains(&self.until)
        && self.devices.len()<=5 && self.sessions.len()<=50 && self.leases.len()<=10
        && self.plans.len()<=50 && self.orders.len()<=20 && self.notices.len()<=50
        && self.tickets.len()<=50 && self.messages.len()<=100
        && self.devices.iter().all(|d|secret(&d.r#ref))
        && self.sessions.iter().filter(|s|s.current).count()==1
        && self.sessions.iter().all(|s|secret(&s.r#ref))
        && self.leases.iter().all(|p|secret(&p.r#ref)&&secret(&p.device))
        && self.plans.iter().all(|p|amount(&p.toman)&&!p.code.is_empty()&&p.code.len()<=128)
        && self.orders.iter().all(|o|secret(&o.id)&&amount(&o.toman)&&matches!(o.state.as_str(),"pending"|"reserved"|"paid"|"reversed"))
        && self.notices.iter().all(|n|valid_id(n.id)&&n.en.len()<=512&&n.fa.len()<=512)
        && self.tickets.iter().all(|t|valid_id(t.id)&&t.question.len()<=3000&&t.reply.as_ref().is_none_or(|r|r.len()<=3000))
        && self.messages.iter().all(|m|valid_id(m.ticket)&&m.message.len()<=3000)
    }
}

pub(super) fn execute(input:&Input,host:&str,session:&Session,send:&mut SendRequest<'_>)->Result<View>{
    if input.expected.as_deref()!=Some(host) {return Err("changed")}
    let token=Some(session.token.as_str());
    let text=input.text.trim();
    let target=input.target.unwrap_or_default();
    let confirmed=input.consent && secret(text);
    let (path,body)=match input.action {
        Action::Center=>{
            let reply=send(host,"/v1/player-center",b"{}",token)?;
            let data:Center=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
            if !data.valid(){return Err("response")}
            return Ok(View::Center{data:Box::new(data)})
        }
        Action::Loaddraft=>{
            let reply=send(host,"/v1/player-draft",b"{}",token)?;
            let draft:serde_json::Value=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
            if draft==json!({}){return Ok(View::Draft{text:String::new(),target:0,version:0})}
            let text=draft["text"].as_str().filter(|s|!s.trim().is_empty() && s.len()<=3000).ok_or("response")?.to_owned();
            let target=draft["target"].as_i64().filter(|n|*n==0 || valid_id(*n)).ok_or("response")?;
            let version=draft["version"].as_i64().filter(|n|valid_id(*n)).ok_or("response")?;
            return Ok(View::Draft{text,target,version})
        }
        Action::Savedraft if input.consent && (target==0 || valid_id(target)) && input.version>=0 && !text.is_empty() && text.len()<=3000 =>
            ("/v1/player-save",json!({"Text":text,"Target":target,"Version":input.version,"Consent":true})),
        Action::Discarddraft if input.consent && valid_id(input.version) =>
            ("/v1/player-discard",json!({"Version":input.version,"Consent":true})),
        Action::Revoke if confirmed=>("/v1/player-revoke",json!({"Reservation":text,"Consent":true})),
        Action::Signout if confirmed=>("/v1/player-signout",json!({"Reservation":text,"Consent":true})),
        Action::Stopplay if confirmed=>("/v1/player-stop",json!({"Reservation":text,"Consent":true})),
        Action::Readnotice if valid_id(target)=>("/v1/player-read",json!({"Target":target})),
        Action::Alerts if text=="off" || (text=="on" && input.consent)=>("/v1/player-alerts",json!({"Scope":text,"Consent":input.consent})),
        Action::Followup if valid_id(target) && !text.is_empty() && text.len()<=3000 && !text.contains('\0') =>
            ("/v1/follow-up",json!({"Target":target,"Text":text})),
        Action::Quote if !text.is_empty() && text.len()<=128 && (3..=32).contains(&input.discount.len())=>
            ("/v1/order-quote",json!({"Plan":text,"Discount":input.discount})),
        Action::Renew if !input.discount.is_empty() && input.consent && secret(&input.key) &&
            input.discount.len()<=32 && !text.is_empty() && text.len()<=128 && (1..=1000000000).contains(&input.toman)=>
            ("/v1/order-confirm",json!({"Plan":text,"Discount":input.discount,"RequestKey":input.key,"Toman":input.toman,"Consent":true})),
        Action::Renew if input.discount.is_empty() && input.toman==0 && input.consent && !text.is_empty() && text.len()<=128 && secret(&input.key)=>
            ("/v1/order",json!({"Plan":text,"RequestKey":input.key})),
        Action::Checkout if confirmed=>("/v1/checkout",json!({"Order":text,"Platform":"windows"})),
        _=>return Err("invalid")
    };
    let bytes=serde_json::to_vec(&body).map_err(|_|"invalid")?;
    let reply=match send(host,path,&bytes,token){
        Err("denied")=>{
            // Only check identity. Replaying a write after an ambiguous result is unsafe.
            identity(host,&session.token,send)?;
            return Err("conflict")
        }
        other=>other?,
    };
    let value:serde_json::Value=serde_json::from_slice(&reply.body).map_err(|_|"response")?;
    if matches!(input.action,Action::Quote){
        let toman=value["toman"].as_u64().filter(|n|(1..=1000000000).contains(n)).ok_or("response")?;
        return Ok(View::Quote{toman})
    }
    let accepted=match input.action {
        Action::Savedraft=>value.as_i64().is_some_and(valid_id),
        Action::Renew=>(input.toman==0 || value["toman"].as_u64()==Some(input.toman)) && value["order"].as_str().is_some_and(secret) && value["toman"].as_u64().is_some_and(|n|n>0),
        Action::Checkout=>value.as_str().is_some_and(|p|!p.is_empty()),
        _=>value.as_bool()==Some(true),
    };
    if !accepted{return Err("response")}
    Ok(View::Sent)
}
