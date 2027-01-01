package platform

import (
    "bytes"
    "database/sql"
    "encoding/json"
    "errors"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestIdentityCase(t *testing.T){exerciseIdentityCase(t,false)}
func TestInvitationBrowser(t *testing.T){exerciseIdentityCase(t,true)}

func exerciseIdentityCase(t *testing.T,browser bool){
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
    ownerPassword:=token()
    _,err=s.Bootstrap(ctx,"case-owner",ownerPassword)
    must(t,err)
    rawOwner,loginErr:=s.login(ctx,"case-owner",ownerPassword)
    must(t,loginErr)
    if e:=s.authorized(ctx,rawOwner,true,func(*sql.Tx,account)error{return nil});e==nil{t.Fatal("password-only administrator")}
    var owner int64
    must(t,s.db.QueryRowContext(ctx,"SELECT account FROM rx_initial_owner").Scan(&owner))
    var deniedCount int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_events WHERE actor=$1 AND subject=$1 AND kind='privileged_session_denied'",owner).Scan(&deniedCount))
    if deniedCount!=1{t.Fatal("password-only denial missing from history")}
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
    if browser{
        exerciseInvitationBrowser(t,s,owner,id,k,password)
        return
    }
    exerciseInvitations(t,s,owner,staff,id,k,first,second,officerSession)
    transition(owner,"revoke-officer",true)
    transition(owner,"resume-officer",false)
    call(officerSession,"attest-in-person",nil,403)
    var outcomes int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_identity_attestations WHERE subject_case=$1 AND officer_case=$2",id,officerID).Scan(&outcomes))
    if outcomes!=1{t.Fatal("expected one signed outcome")}
    if _,e:=s.db.ExecContext(ctx,"UPDATE rx_identity_attestations SET generation=generation+1 WHERE subject_case=$1",id);e==nil{t.Fatal("mutable attestation")}
    if e:=s.authorized(ctx,officerSession,true,func(*sql.Tx,account)error{return nil});e==nil{t.Fatal("officer gained admin rights")}
}

func exerciseInvitations(t *testing.T,s *Store,owner,officer int64,caseID string,k *keyFixture,first,second,other string){
    t.Helper()
    ctx:=t.Context()
    manage:=func(actor int64,action,target string,want bool)string{
        t.Helper()
        var output any
        must(t,s.transaction(ctx,func(tx *sql.Tx)error{
            var e error
            output,e=manageInvitation(ctx,tx,account{ID:actor,Role:"admin"},securityCommand{Action:action,Target:target})
            return e
        }))
        if (output!=nil)!=want{t.Fatalf("unexpected invitation result %s",action)}
        if item,ok:=output.(map[string]string);ok{return item["ID"]}
        return ""
    }
    manage(officer,"invite-publisher",caseID,false)
    manage(owner,"invite-owner",caseID,false)
    id:=manage(owner,"invite-publisher",caseID,true)
    manage(owner,"invite-billing",caseID,false)
    invoke:=func(raw,action string,proof json.RawMessage)(any,error){
        var output any
        r:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/security",nil)
        r.Header.Set("Origin",fixtureOrigin)
        e:=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
            var err error
            output,err=s.redeemInvitation(ctx,tx,a,raw,securityCommand{Action:action,Target:id,Response:proof,Separated:action=="staff-approve-backup"},r)
            return err
        })
        return output,e
    }
    call:=func(raw,action string,proof json.RawMessage,want bool)string{
        t.Helper()
        result,e:=invoke(raw,action,proof)
        must(t,e)
        if (result!=nil)!=want{t.Fatalf("unexpected response %s",action)}
        if !want{return ""}
        data,e:=json.Marshal(result)
        must(t,e)
        var view struct{Stage string;PublicKey struct{Challenge string};Options struct{PublicKey struct{Challenge string}}}
        must(t,json.Unmarshal(data,&view))
        if view.PublicKey.Challenge!=""{return view.PublicKey.Challenge}
        return view.Options.PublicKey.Challenge
    }
    call(other,"accept-invite",nil,false)
    manage(owner,"revoke-invite",id,true)
    call(first,"accept-invite",nil,false)
    id=manage(owner,"invite-publisher",caseID,true)
    _,e:=s.db.ExecContext(ctx,"UPDATE rx_staff_invitations SET expires=clock_timestamp() WHERE id=$1",id)
    must(t,e)
    call(first,"accept-invite",nil,false)
    id=manage(owner,"invite-publisher",caseID,true)
    challenge:=call(first,"accept-invite",nil,true)
    call(first,"accept-invite",newKeyFixture(t).answer(t,challenge,false,5),false)
    type outcome struct{raw string;value any;err error}
    results:=make(chan outcome,2)
    ready:=make(chan struct{})
    for _,raw:=range []string{first,second}{
        proof:=k.answer(t,call(raw,"accept-invite",nil,true),false,5)
        go func(){<-ready;v,e:=invoke(raw,"accept-invite",proof);results<-outcome{raw,v,e}}()
    }
    close(ready)
    a,b:=<-results,<-results
    must(t,a.err);must(t,b.err)
    if (a.value==nil)==(b.value==nil){t.Fatal("expected exactly one invitation claim")}
    if a.value==nil{a=b}
    call(a.raw,"accept-invite",nil,false)
    manage(owner,"revoke-invite",id,true)
    call(a.raw,"staff-register-primary",nil,false)
    id=manage(owner,"invite-publisher",caseID,true)
    challenge=call(first,"accept-invite",nil,true)
    challenge=call(first,"accept-invite",k.answer(t,challenge,false,5),true)
    primary,backup:=newKeyFixture(t),newKeyFixture(t)
    challenge=call(first,"staff-register-primary",primary.answer(t,challenge,true,5),true)
    call(first,"staff-test-primary",primary.answer(t,challenge,false,5),true)
    challenge=call(first,"staff-approve-backup",nil,true)
    challenge=call(first,"staff-register-backup",backup.answer(t,challenge,true,5),true)
    var keys int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_privileged_keys WHERE account=(SELECT recipient FROM rx_staff_invitations WHERE id=$1)",id).Scan(&keys))
    if keys!=0{t.Fatal("access before backup proof")}
    // Fail after all activation writes, just before the transaction commits.
    // The same session and unconsumed assertion must still work after rollback.
    proof:=backup.answer(t,challenge,false,5)
    abort:=errors.New("abort invitation activation")
    r:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/security",nil)
    r.Header.Set("Origin",fixtureOrigin)
    e=s.authorized(ctx,first,false,func(tx *sql.Tx,a account)error{
        out,err:=s.redeemInvitation(ctx,tx,a,first,securityCommand{Action:"staff-test-backup",Target:id,Response:proof},r)
        if err!=nil{return err}
        if view,ok:=out.(ceremonyView);!ok || view.Stage!="complete"{return errors.New("activation did not reach commit")}
        return abort
    })
    if e!=abort{t.Fatalf("expected precommit abort, got %v",e)}
    var intact bool
    must(t,s.db.QueryRowContext(ctx,`SELECT i.activated IS NULL AND i.revoked IS NULL
        AND a.privileged_enrolled_at IS NULL AND a.enrolled_scope IS NULL
        AND NOT EXISTS(SELECT FROM rx_privileged_keys WHERE account=a.id)
        AND NOT EXISTS(SELECT FROM rx_notices WHERE event=$2)
        FROM rx_staff_invitations i JOIN rx_accounts a ON a.id=i.recipient WHERE i.id=$1`,id,"enrolled-"+id).Scan(&intact))
    if !intact{t.Fatal("partial invitation activation survived rollback")}
    call(first,"staff-test-backup",proof,true)
    var enrolledScope string
    must(t,s.db.QueryRowContext(ctx,"SELECT enrolled_scope FROM rx_accounts WHERE id=(SELECT recipient FROM rx_staff_invitations WHERE id=$1)",id).Scan(&enrolledScope))
    if enrolledScope!="publisher"{t.Fatal("invitation scope lost")}
    var notices int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_notices WHERE event=$1","enrolled-"+id).Scan(&notices))
    if notices!=2{t.Fatal("missing enrollment notices")}
    if _,e=invoke(first,"accept-invite",nil);e==nil{t.Fatal("stale session survived activation")}
}
