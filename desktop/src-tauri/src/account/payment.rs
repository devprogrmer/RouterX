use super::*;
use serde_json::{Value,json};

// No URL, provider reference or launch command comes from the webview.
// Only the authenticated checkout-open response can reach the OS boundary.
fn destination(value:&str)->bool {
    let Some((host,path))=value.strip_prefix("https://").and_then(|s|s.split_once("/pay/")) else{return false};
    host_valid(host) && (16..=128).contains(&path.len())
        && path.bytes().all(|c|c.is_ascii_alphanumeric() || matches!(c,b'_'|b'-'))
}

fn open_default(value:&str)->Result<()> {
    if !destination(value){return Err("response")}
    #[link(name="shell32")]
    unsafe extern "system" {
        fn ShellExecuteW(owner:*mut std::ffi::c_void,verb:*const u16,file:*const u16,
            parameters:*const u16,directory:*const u16,show:i32)->*mut std::ffi::c_void;
    }
    let link:Vec<u16>=value.encode_utf16().chain([0]).collect();
    let open=[111u16,112,101,110,0];
    // SAFETY: both UTF-16 strings live for the synchronous call, are terminated
    // and contain no interior NUL. There are no parameters or working directory.
    let result=unsafe{ShellExecuteW(std::ptr::null_mut(),open.as_ptr(),link.as_ptr(),
        std::ptr::null(),std::ptr::null(),1)};
    if result as isize<=32{return Err("browser")}
    Ok(())
}

pub(super) fn execute(input:&Input,host:&str,session:&Session,send:&mut SendRequest<'_>)->Result<View>{
    checkout(input,host,session,send,open_default)
}

fn checkout(input:&Input,host:&str,session:&Session,send:&mut SendRequest<'_>,launch:impl FnOnce(&str)->Result<()>)->Result<View>{
    if session.host!=host || input.expected.as_deref()!=Some(host){return Err("changed")}
    let order=&input.text;
    if !secret(order) || matches!(input.action,Action::Pay) && !input.consent{return Err("invalid")}
    let mut call=|path:&'static str,body:Value|->Result<Value>{
        let response=send(host,path,&serde_json::to_vec(&body).map_err(|_|"invalid")?,Some(&session.token))?;
        serde_json::from_slice(&response.body).map_err(|_|"response")
    };
    let status=call("/v1/checkout-status",json!({"Order":order}))?;
    let state=status["State"].as_str().ok_or("response")?;
    if !matches!(state,"reserved"|"continue"|"pending_verification"|"expired"|"successful"|"reversed"|"failed"|"cancelled"){return Err("response")}
    if matches!(input.action,Action::Payment){
        return Ok(View::Payment{outcome:state.to_owned()})
    }
    if state!="continue"{return Err("conflict")}
    let attempt=status["Continuation"].as_str().filter(|s|s.len()==36 && s.bytes().enumerate().all(|(i,c)|
        if matches!(i,8|13|18|23){c==b'-'}else{c.is_ascii_hexdigit()})).ok_or("response")?;
    let ticket=call("/v1/checkout-ticket",json!({"Order":order,"RequestKey":attempt}))?;
    let code=ticket["Code"].as_str().filter(|s|secret(s)).ok_or("response")?;
    let reply=call("/v1/checkout-open",json!({"Order":order,"RequestKey":attempt,"Code":code}))?;
    let link=reply["URL"].as_str().filter(|s|destination(s)).ok_or("response")?;
    launch(link)?;
    Ok(View::Sent)
}

#[cfg(test)]
mod checks{
    use super::*;
    #[test]
    fn checkout_rechecks_session_and_never_replays(){
        let host="accounts.example.test";
        let session=Session{host:host.into(),token:"b".repeat(64)};
        let mut input:Input=serde_json::from_value(json!({"action":"pay","consent":true,"expected":host,"text":"a".repeat(64)})).unwrap();
        let safe="https://gateway.invalid/pay/abcdefghijklmnop";
        for bad in ["http://gateway.invalid/pay/abcdefghijklmnop","https://other@x.invalid/pay/abcdefghijklmnop",
            "file:///pay/abcdefghijklmnop","https://gateway.invalid/pay/abcdefghijklmnop?next=x"]{assert!(!destination(bad))}
        let mut paths=Vec::new();
        let result=checkout(&input,host,&session,&mut |_,path,_,token|{
            assert_eq!(token,Some(session.token.as_str()));
            paths.push(path);
            let value=match path{
                "/v1/checkout-status"=>json!({"State":"continue","Continuation":"11111111-1111-4111-8111-111111111111"}),
                "/v1/checkout-ticket"=>json!({"Code":"c".repeat(64)}),
                "/v1/checkout-open"=>json!({"URL":safe}),
                _=>panic!()
            };
            Ok(Reply{body:value.to_string().into_bytes(),cookie:None})
        },|url|{assert_eq!(url,safe);Ok(())});
        assert!(matches!(result,Ok(View::Sent)));
        assert_eq!(paths,["/v1/checkout-status","/v1/checkout-ticket","/v1/checkout-open"]);
        assert!(matches!(checkout(&input,host,&session,&mut |_,_,_,_|Err("denied"),|_|panic!()),Err("denied")));
        assert!(matches!(checkout(&input,host,&session,&mut |_,_,_,_|Ok(Reply{body:br#"{"State":"expired"}"#.to_vec(),cookie:None}),|_|panic!()),Err("conflict")));
        input.expected=None;
        assert!(matches!(checkout(&input,host,&session,&mut |_,_,_,_|panic!(),|_|panic!()),Err("changed")));
    }
}
