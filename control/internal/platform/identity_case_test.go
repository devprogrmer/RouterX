package platform

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestIdentityCase(t *testing.T){
    ctx:=t.Context()
    s:=ownerDatabase(t)
    must(t,s.ConfigurePrivileged(fixtureOrigin))
    h:=s.Handler()
    password:=token()
    _,err:=s.register(ctx,"identity-candidate",password,"",false)
    must(t,err)
    first,err:=s.login(ctx,"identity-candidate",password)
    must(t,err)
    second,err:=s.login(ctx,"identity-candidate",password)
    must(t,err)
    call:=func(raw,action string,proof json.RawMessage,want int)string{
        t.Helper()
        input:=map[string]any{"Action":action}
        if proof!=nil{input["Response"]=proof}
        data,e:=json.Marshal(input)
        must(t,e)
        req:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/security",bytes.NewReader(data))
        req.Header.Set("Content-Type","application/json")
        req.Header.Set("X-RouterX","1")
        req.Header.Set("Origin",fixtureOrigin)
        req.AddCookie(&http.Cookie{Name:cookie,Value:raw})
        w:=httptest.NewRecorder()
        h.ServeHTTP(w,req)
        if w.Code!=want{t.Fatalf("%s status %d expected %d",action,w.Code,want)}
        if want!=200{return ""}
        var view struct{Case string; Options struct{PublicKey struct{Challenge string}}}
        must(t,json.Unmarshal(w.Body.Bytes(),&view))
        if view.Case!=""{return view.Case}
        return view.Options.PublicKey.Challenge
    }
    k:=newKeyFixture(t)
    challenge:=call(first,"identity-start",nil,200)
    call(first,"identity-register",k.answer(t,challenge,true,1),403)
    challenge=call(first,"identity-start",nil,200)
    registration:=k.answer(t,challenge,true,5)
    call(second,"identity-register",registration,403)
    challenge=call(first,"identity-register",registration,200)
    if call(first,"identity-status",nil,200)!=""{t.Fatal("unverified key persisted")}
    proof:=k.answer(t,challenge,false,5)
    call(second,"identity-test",proof,403)
    id:=call(first,"identity-test",proof,200)
    if !checkoutAttempt.MatchString(id){t.Fatal("missing identity case")}
    call(first,"identity-test",proof,403)
    call(second,"identity-start",nil,403)
    if call(second,"identity-status",nil,200)!=id{t.Fatal("case not durable")}
    var unchanged bool
    must(t,s.db.QueryRowContext(ctx,"SELECT role='player' AND privileged_enrolled_at IS NULL AND NOT EXISTS(SELECT FROM rx_staff JOIN rx_sessions ON digest=session_digest WHERE account=a.id) FROM rx_accounts a WHERE handle='identity-candidate'").Scan(&unchanged))
    if !unchanged{t.Fatal("personal registration elevated access")}
}
