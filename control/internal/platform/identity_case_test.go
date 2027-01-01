package platform

import (
    "bytes"
    "database/sql"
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
    var officerSession,target string
    call:=func(raw,action string,proof json.RawMessage,want int)string{
        t.Helper()
        input:=map[string]any{"Action":action}
        if target!=""{input["Target"]=target}
        if proof!=nil{input["Response"]=proof}
        data,e:=json.Marshal(input)
        must(t,e)
        req:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/security",bytes.NewReader(data))
        if raw==officerSession{req.RemoteAddr="192.0.2.125:1234"}
        req.Header.Set("Content-Type","application/json")
        req.Header.Set("X-RouterX","1")
        req.Header.Set("Origin",fixtureOrigin)
        req.AddCookie(&http.Cookie{Name:cookie,Value:raw})
        w:=httptest.NewRecorder()
        h.ServeHTTP(w,req)
        if w.Code!=want{t.Fatalf("%s status %d expected %d",action,w.Code,want)}
        if want!=200{return ""}
        var view struct{Case string;PublicKey struct{Challenge string}; Options struct{PublicKey struct{Challenge string}}}
        must(t,json.Unmarshal(w.Body.Bytes(),&view))
        if view.Case!=""{return view.Case}
        if view.PublicKey.Challenge!=""{return view.PublicKey.Challenge}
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
    _,err=s.Bootstrap(ctx,"case-owner",token())
    must(t,err)
    var owner int64
    must(t,s.db.QueryRowContext(ctx,"SELECT account FROM rx_initial_owner").Scan(&owner))
    _,err=s.register(ctx,"case-officer",password,"",false)
    must(t,err)
    officerSession,err=s.login(ctx,"case-officer",password)
    must(t,err)
    officer:=newKeyFixture(t)
    challenge=call(officerSession,"identity-start",nil,200)
    challenge=call(officerSession,"identity-register",officer.answer(t,challenge,true,5),200)
    officerID:=call(officerSession,"identity-test",officer.answer(t,challenge,false,5),200)
    target=id
    call(officerSession,"attest-in-person",nil,403)
    transition:=func(actor int64,op string,allowed bool){
        t.Helper()
        must(t,s.transaction(ctx,func(tx *sql.Tx)error{
            v,e:=changeOfficer(ctx,tx,actor,securityCommand{Action:op,Target:officerID})
            if (v!=nil)!=allowed{t.Fatalf("unexpected officer transition %s",op)}
            return e
        }))
    }
    var staff int64
    must(t,s.db.QueryRowContext(ctx,"SELECT account FROM rx_identity_cases WHERE case_id=$1",officerID).Scan(&staff))
    transition(staff,"appoint-officer",false)
    transition(owner,"appoint-officer",true)
    target=officerID
    call(officerSession,"attest-in-person",nil,403)
    target=id
    challenge=call(officerSession,"attest-in-person",nil,200)
    transition(owner,"suspend-officer",true)
    call(officerSession,"attest-in-person",nil,403)
    transition(owner,"resume-officer",true)
    call(officerSession,"attest-in-person",officer.answer(t,challenge,false,5),403)
    challenge=call(officerSession,"attest-in-person",nil,200)
    call(officerSession,"attest-in-person",k.answer(t,challenge,false,5),403)
    challenge=call(officerSession,"attest-in-person",nil,200)
    signed:=officer.answer(t,challenge,false,5)
    call(officerSession,"attest-in-person",signed,200)
    call(officerSession,"attest-in-person",signed,403)
    transition(owner,"revoke-officer",true)
    transition(owner,"resume-officer",false)
    call(officerSession,"attest-in-person",nil,403)
    var outcomes int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_identity_attestations WHERE subject_case=$1 AND officer_case=$2",id,officerID).Scan(&outcomes))
    if outcomes!=1{t.Fatal("expected one signed outcome")}
    if _,e:=s.db.ExecContext(ctx,"UPDATE rx_identity_attestations SET generation=generation+1 WHERE subject_case=$1",id);e==nil{t.Fatal("mutable attestation")}
    if e:=s.authorized(ctx,officerSession,true,func(*sql.Tx,account)error{return nil});e==nil{t.Fatal("officer gained admin rights")}
}
