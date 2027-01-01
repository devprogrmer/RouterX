use super::*;

#[test]
fn summary_and_support_are_session_bound_and_never_accept_an_arbitrary_operation() {
    let mut slot=None;
    assert!(matches!(run(&mut slot,host(),fixture(Action::Summary),&mut |_,_,_,_|panic!()),Err("denied")));
    slot=Some(Session{host:host().unwrap(),token:"c".repeat(64)});
    let mut input=fixture(Action::Ticket);
    input.text="  offline  ".into();
    let result=run(&mut slot,host(),input,&mut |_,op,body,session|{
        assert_eq!(op,"/v1/ticket");
        assert!(session.is_some());
        assert_eq!(body,br#"{"Text":"offline"}"#);
        Ok(Reply{cookie:None,body:b"true".to_vec()})
    });
    assert!(matches!(result,Ok(View::Sent)));
    assert!(matches!(run(&mut slot,host(),fixture(Action::Summary),&mut |_,op,_,_|{
        assert_eq!(op,"/v1/player-summary");
        Ok(Reply{cookie:None,body:br#"{"active":true,"until":1,"seats":11,"devices":0,"leases":0,"open":0}"#.to_vec()})
    }),Err("response")));
}

#[test]
fn usage_denial_retires_the_session_without_replaying_mutations() {
    for (action,path) in [(Action::History,"/v1/player-history"),
        (Action::Enablehistory,"/v1/history-enable"),(Action::Erasehistory,"/v1/history-erase")] {
        let mut slot=Some(Session{host:host().unwrap(),token:"c".repeat(64)});
        let mut calls=0;
        let result=run(&mut slot,host(),fixture(action),&mut |_,op,body,session|{
            calls+=1;
            assert_eq!(path,op);
            assert!(session.is_some());
            if op=="/v1/player-history" {assert_eq!(body,b"{}")}
            else {assert_eq!(body,br#"{"Consent":true}"#)}
            Err("denied")
        });
        assert!(matches!(result,Err("denied")));
        assert_eq!(calls,1);
        assert!(slot.is_none());
        assert!(matches!(run(&mut slot,host(),fixture(Action::Status),&mut |_,_,_,_|panic!()),Ok(View::Guest{..})));
    }
}

#[test]
fn explicit_notice_delivery_is_session_bound() {
    let mut slot=Some(Session{host:host().unwrap(),token:"c".repeat(64)});
    let mut pull=|_:&str,op:&'static str,_:&[u8],session:Option<&str>|{
        assert_eq!(op,"/v1/inbox");
        assert!(session.is_some());
        Ok(Reply{cookie:None,body:br#"[{"ID":7,"English":"Paid","Persian":"ok"}]"#.to_vec()})
    };
    assert!(matches!(run(&mut slot,host(),fixture(Action::Inbox),&mut pull),Ok(View::Inbox{notices}) if notices.len()==1));
    assert!(matches!(run(&mut slot,host(),fixture(Action::Ack),&mut |_,_,_,_|panic!()),Err("invalid")));
    let mut ack=fixture(Action::Ack);
    ack.target=Some(7);
    assert!(matches!(run(&mut slot,host(),ack,&mut |_,op,body,_|{
        assert_eq!(op,"/v1/ack");
        assert_eq!(body,br#"{"Target":7}"#);
        Ok(Reply{cookie:None,body:br#""2026-01-01T00:00:00Z""#.to_vec()})
    }),Ok(View::Acknowledged)));
}

fn fixture(action:Action)->Input {
    let code=if matches!(action,Action::Recover) {"a".repeat(64)} else {String::new()};
    Input{action,discount:String::new(),toman:0,version:0,consent:false,key:String::new(),target:None,text:String::new(),expected:host(),name:"player_1".into(),password:"x".repeat(12),recovery:code}
}
fn host()->Option<String>{Some("accounts.example.test".to_owned())}

#[test]
fn no_renderer_origin_no_admin_operation_no_unconfigured_request() {
    for h in ["","localhost","tauri.localhost/","http://example.test","example.test:443",
        "127.0.0.1","bad..test","-a.example","a.test?redirect","a.test\nx", "bad@a.test"] {
        assert!(!host_valid(h));
    }
    assert!(host_valid("accounts.example.test"));
    for data in [r#"{"action":"admin"}"#, r#"{"action":"login","host":"a.test"}"#] {
        assert!(serde_json::from_str::<Input>(data).is_err());
    }
    let mut slot=None;
    let view=run(&mut slot,None,fixture(Action::Login),&mut |_,_,_,_|panic!());
    assert!(matches!(view,Ok(View::Unconfigured)));
    let mut user=fixture(Action::Login);
    user.password.truncate(11);
    assert!(request(&user).is_err());
    let mut reset=fixture(Action::Recover);
    reset.recovery.clear();
    assert!(request(&reset).is_err());
}

#[test]
fn registration_and_recovery_return_only_rotated_code() {
    let mut slot=None;
    for (action,op) in [(Action::Register,"/v1/register"),(Action::Recover,"/v1/recover")] {
        let v=run(&mut slot,host(),fixture(action),&mut |_,path,body,session| {
            assert_eq!(path,op);
            assert!(session.is_none());
            let fields=serde_json::from_slice::<serde_json::Value>(body).unwrap();
            assert_eq!(fields["Name"],"player_1");
            assert_eq!(fields["Recovery"].as_str().unwrap().len(),if op=="/v1/register"{0}else{64});
            Ok(Reply{cookie:None,body:format!(r#"{{"recovery":"{}"}}"#,"b".repeat(64)).into_bytes()})
        });
        assert!(matches!(v,Ok(View::Recovery{code}) if code=="b".repeat(64)));
        assert!(slot.is_none());
    }
}

#[test]
fn login_binds_identity_before_display_and_expiry_clears_session() {
    let mut slot=None;
    let mut calls=Vec::new();
    let v=run(&mut slot,host(),fixture(Action::Login),&mut |_,op,_,session|{
        calls.push(op);
        if op=="/v1/login" {
            assert!(session.is_none());
            Ok(Reply{cookie:Some("c".repeat(64)),body:b"{}".to_vec()})
        } else {
            assert_eq!(op,"/v1/me");
            assert!(session.is_some());
            Ok(Reply{cookie:None,body:br#"{"Name":"player_1","Role":"player","Seats":2}"#.to_vec()})
        }
    }).unwrap();
    assert_eq!(calls,["/v1/login","/v1/me"]);
    assert_eq!(serde_json::to_value(v).unwrap(),serde_json::json!({
        "state":"player","host":"accounts.example.test","name":"player_1"}));
    assert!(matches!(run(&mut slot,host(),fixture(Action::Status),&mut |_,_,_,_|Err("denied")),Ok(View::Guest{..})));
    assert!(slot.is_none());
}

#[test]
fn never_forward_a_session_after_host_change_or_retain_it_after_failed_logout() {
    let mut slot=Some(Session{host:"old.example.test".into(),token:"d".repeat(64)});
    let v=run(&mut slot,host(),fixture(Action::Status),&mut |_,_,_,_|panic!());
    assert!(matches!(v,Ok(View::Guest{..})));
    assert!(slot.is_none());
    slot=Some(Session{host:host().unwrap(),token:"d".repeat(64)});
    let v=run(&mut slot,host(),fixture(Action::Logout),&mut |_,op,_,token|{
        assert_eq!(op,"/v1/logout");
        assert!(token.is_some());
        Err("unavailable")
    });
    assert!(matches!(v,Err("local")));
    assert!(slot.is_none());
}

#[test]
fn center_denied_action_checks_identity_once_without_replay() {
    let mut slot=Some(Session{host:host().unwrap(),token:"c".repeat(64)});
    let mut input=fixture(Action::Revoke);
    input.text="a".repeat(64);
    assert!(matches!(run(&mut slot,host(),input,&mut |_,_,_,_|panic!()),Err("invalid")));
    for expired in [false,true] {
        let mut input=fixture(Action::Revoke);
        input.text="b".repeat(64);
        input.consent=true;
        let mut paths=Vec::new();
        let result=run(&mut slot,host(),input,&mut |_,path,_,token|{
            paths.push(path);
            assert!(token.is_some());
            if path=="/v1/me" && !expired {
                return Ok(Reply{body:br#"{"Role":"player","Name":"player_1"}"#.to_vec(),cookie:None})
            }
            Err("denied")
        });
        assert_eq!(paths,vec!["/v1/player-revoke","/v1/me"]);
        assert_eq!(result.err(),Some(if expired {"denied"}else{"conflict"}));
    }
    let mut input=fixture(Action::Followup);
    input.target=Some(1);
    input.text="uncertain delivery".into();
    let mut requests=0;
    let result=run(&mut slot,host(),input,&mut |_,_,_,_|{requests+=1;Err("unavailable")});
    assert_eq!(requests,1);
    assert_eq!(result.err(),Some("unavailable"));
}

#[test]
fn discounted_quote_is_read_only_until_consent_and_checks_the_response_total(){
    let mut slot=Some(Session{host:host().unwrap(),token:"c".repeat(64)});
    let mut preview=fixture(Action::Quote);
    preview.text="calendar".into();
    preview.discount="saving".into();
    let quote=run(&mut slot,host(),preview,&mut |_,op,body,session|{
        assert_eq!(op,"/v1/order-quote");
        assert!(session.is_some());
        let input:serde_json::Value=serde_json::from_slice(body).unwrap();
        assert_eq!(input["Discount"],"saving");
        assert!(input.get("RequestKey").is_none());
        Ok(Reply{cookie:None,body:br#"{"toman":9001}"#.to_vec()})
    });
    assert!(matches!(quote,Ok(View::Quote{toman:9001})));
    for consent in [false,true]{
        let mut buy=fixture(Action::Renew);
        buy.text="calendar".into();
        buy.discount="saving".into();
        buy.key="d".repeat(64);
        buy.toman=9001;
        buy.consent=consent;
        let outcome=run(&mut slot,host(),buy,&mut |_,op,body,_|{
            assert!(consent);
            assert_eq!(op,"/v1/order-confirm");
            let payload:serde_json::Value=serde_json::from_slice(body).unwrap();
            assert_eq!(payload["Toman"],9001);
            let reply=serde_json::json!({"toman":9002,"order":"a".repeat(64)});
            Ok(Reply{cookie:None,body:serde_json::to_vec(&reply).unwrap()})
        });
        assert!(matches!(outcome,Err("invalid")|Err("response")));
    }
}
