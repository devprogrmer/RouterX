package platform

import (
    "bytes"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestOwnerReplacement(t *testing.T){exerciseRecovery(t,"api")}

func TestReplacementBrowser(t *testing.T){exerciseRecovery(t,"browser")}

func exerciseReplacement(t *testing.T,s *Store,id string,owner int64,oldPassword string,browser bool){
    t.Helper()
    ctx:=t.Context()
    must(t,s.ConfigurePrivileged(fixtureOrigin))
    oldSession,e:=s.login(ctx,"trust-owner",oldPassword)
    must(t,e)
    qualifyFixtureSession(t,s,oldSession,"")
    officerPassword:=token()
    _,e=s.register(ctx,"replacement-officer",officerPassword,"",false)
    must(t,e)
    officerSession,e:=s.login(ctx,"replacement-officer",officerPassword)
    must(t,e)
    officer,keys:=fixtureCredentials(t)
    credential,e:=json.Marshal(officer.Keys[0])
    must(t,e)
    var officerID string
    must(t,s.db.QueryRowContext(ctx,`INSERT INTO rx_identity_cases(account,user_handle,key_id,key_fingerprint,credential)
        SELECT id,$1,$2,$3,$4 FROM rx_accounts WHERE handle='replacement-officer' RETURNING case_id::text`,
        officer.Handle,officer.Keys[0].ID,digest(string(officer.Keys[0].PublicKey)),credential).Scan(&officerID))
    _,e=s.db.ExecContext(ctx,"INSERT INTO rx_identity_officers(case_id,appointed_by,status) VALUES($1,$2,'active')",officerID,owner)
    must(t,e)
    handler:=s.Handler()
    post:=func(action string,input any,c *http.Cookie,address string)*httptest.ResponseRecorder{
        data,_:=json.Marshal(input)
        r:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/"+action,bytes.NewReader(data))
        r.RemoteAddr=address+":4321"
        r.Header.Set("X-RouterX","1")
        r.Header.Set("Content-Type","application/json")
        r.Header.Set("Origin",fixtureOrigin)
        if c!=nil{r.AddCookie(c)}
        w:=httptest.NewRecorder()
        handler.ServeHTTP(w,r)
        return w
    }
    expect:=func(w *httptest.ResponseRecorder,code int){
        t.Helper()
        if w.Code!=code{t.Fatalf("replacement status %d want %d",w.Code,code)}
    }
    challenge:=func(w *httptest.ResponseRecorder)string{
        var result struct{PublicKey struct{Challenge string};Options struct{PublicKey struct{Challenge string}}}
        must(t,json.Unmarshal(w.Body.Bytes(),&result))
        if result.PublicKey.Challenge!=""{return result.PublicKey.Challenge}
        return result.Options.PublicKey.Challenge
    }
    const client="192.0.2.41"
    const reviewer="192.0.2.42"
    const alternate="192.0.2.43"
    review:=func(ref string,proof json.RawMessage)*httptest.ResponseRecorder{
        body:=map[string]any{"Action":"attest-owner-replacement","Target":ref}
        if proof!=nil{body["Response"]=proof}
        return post("security",body,&http.Cookie{Name:cookie,Value:officerSession},reviewer)
    }
    pair:=func()(*http.Cookie,string){
        w:=post("replacement",enrollmentInput{Action:"pair"},nil,alternate)
        expect(w,200)
        c:=w.Result().Cookies()[0]
        var result struct{Pairing string}
        must(t,json.Unmarshal(w.Body.Bytes(),&result))
        if c.Name!=replacementCookie || !c.HttpOnly || !c.Secure || result.Pairing!=hex.EncodeToString(digest(c.Value)){t.Fatal("unsafe pairing")}
        return c,result.Pairing
    }
    issue:=func(ref string){
        w:=review(ref,nil)
        expect(w,200)
        answer:=keys[0].answer(t,challenge(w),false,5)
        expect(review(ref,answer),200)
        expect(review(ref,answer),403)
    }
    expired,ref:=pair()
    expect(review(ref,nil),403)
    // Age only this disposable case, keeping the original duration checks.
    _,e=s.db.ExecContext(ctx,`UPDATE rx_owner_recoveries SET opened=opened-interval '49 hours',
        window_start=window_start-interval '49 hours',quorum_until=quorum_until-interval '49 hours' WHERE id=$1`,id)
    must(t,e)
    _,e=s.db.ExecContext(ctx,`UPDATE rx_recovery_recipients SET approved=approved-interval '49 hours',
        delivered=delivered-interval '49 hours' WHERE request_id=$1`,id)
    must(t,e)
    if browser{exerciseReplacementBrowser(t,s,officer,keys[0],officerPassword);return}
    issue(ref)
    password:=token()
    claim:=enrollmentInput{Action:"claim",Password:password}
    _,e=s.db.ExecContext(ctx,"UPDATE rx_replacement_grants SET expires=clock_timestamp() WHERE pairing=$1",ref)
    must(t,e)
    expect(post("replacement",claim,expired,alternate),403)
    bad,badRef:=pair()
    issue(badRef)
    w:=post("replacement",claim,bad,alternate)
    expect(w,200)
    failed:=w.Result().Cookies()[0]
    invalid:=enrollmentInput{Action:"register-primary",Response:json.RawMessage("{}")}
    expect(post("replacement",invalid,failed,alternate),403)
    expect(post("replacement",claim,bad,alternate),403)
    if _,e=s.login(ctx,"trust-owner",password);e==nil{t.Fatal("partial activation")}
    active,e:=s.login(ctx,"trust-owner",oldPassword)
    must(t,e)
    initial,ref:=pair()
    issue(ref)
    expect(post("replacement",enrollmentInput{Action:"claim",Password:oldPassword},initial,alternate),403)
    results:=make(chan *httptest.ResponseRecorder,2)
    for i:=0;i<2;i++{go func(){results<-post("replacement",claim,initial,client)}()}
    a,b:=<-results,<-results
    if a.Code!=200{a,b=b,a}
    expect(a,200);expect(b,403)
    session:=a.Result().Cookies()[0]
    if session.Value==initial.Value || session.Name!=replacementCookie{t.Fatal("unrotated grant")}
    if s.authorized(ctx,session.Value,true,func(*sql.Tx,account)error{return nil})==nil{t.Fatal("grant opened panel")}
    primary,backup:=newKeyFixture(t),newKeyFixture(t)
    step:=func(in enrollmentInput)string{
        w:=post("replacement",in,session,client)
        expect(w,200)
        return challenge(w)
    }
    nonce:=step(enrollmentInput{Action:"register-primary",Response:primary.answer(t,challenge(a),true,5)})
    step(enrollmentInput{Action:"test-primary",Response:primary.answer(t,nonce,false,5)})
    nonce=step(enrollmentInput{Action:"approve-backup",Separated:true})
    nonce=step(enrollmentInput{Action:"register-backup",Response:backup.answer(t,nonce,true,5)})
    if _,e=s.login(ctx,"trust-owner",password);e==nil{t.Fatal("untested backup activated")}
    finish:=enrollmentInput{Action:"test-backup",Response:backup.answer(t,nonce,false,5)}
    // Force a late database failure after key writes, then prove full rollback.
    _,e=s.db.ExecContext(ctx,"ALTER TABLE rx_accounts ADD CONSTRAINT reject_change CHECK (role<>'admin') NOT VALID")
    must(t,e)
    expect(post("replacement",finish,session,client),403)
    _,e=s.db.ExecContext(ctx,"ALTER TABLE rx_accounts DROP CONSTRAINT reject_change")
    must(t,e)
    if e=s.authorized(ctx,oldSession,true,func(*sql.Tx,account)error{return nil});e!=nil{t.Fatal("old session lost on rollback")}
    for i:=0;i<2;i++{go func(){results<-post("replacement",finish,session,client)}()}
    a,b=<-results,<-results
    if a.Code!=200{a,b=b,a}
    expect(a,200);expect(b,403)
    for _,c:=range a.Result().Cookies(){if c.Value!=""{t.Fatal("automatic login")}}
    expect(post("replacement",claim,initial,client),403)
    if _,e=s.login(ctx,"trust-owner",oldPassword);e==nil{t.Fatal("old password")}
    if _,e=s.IssueOwnerPermit(ctx,"trust-owner");e==nil{t.Fatal("bootstrap reopened")}
    var ok bool
    must(t,s.db.QueryRowContext(ctx,`SELECT a.role='admin' AND q.completed IS NOT NULL AND r.retired IS NULL
        AND NOT EXISTS(SELECT FROM rx_sessions WHERE account=a.id OR digest=$2)
        AND (SELECT count(*) FROM rx_privileged_keys WHERE account=a.id AND revoked IS NULL)=2
        AND (SELECT count(*) FROM rx_privileged_keys WHERE account=a.id AND revoked IS NOT NULL)=2
        AND (SELECT count(*) FROM rx_notices WHERE event LIKE 'replacement_complete-%')=4
        FROM rx_owner_recoveries q JOIN rx_accounts a ON q.owner_id=a.id JOIN rx_trustee_rosters r ON r.id=q.roster WHERE q.id=$1`,id,digest(active)).Scan(&ok))
    if !ok{t.Fatal("incomplete atomic replacement")}
    fresh,e:=s.login(ctx,"trust-owner",password)
    must(t,e)
    opts,e:=s.beginPrivilegedLogin(ctx,fresh)
    must(t,e)
    encoded,e:=json.Marshal(opts)
    must(t,e)
    var login struct{PublicKey struct{Challenge string}}
    must(t,json.Unmarshal(encoded,&login))
    expect(post("assert",map[string]any{"Response":primary.answer(t,login.PublicKey.Challenge,false,5)},&http.Cookie{Name:cookie,Value:fresh},client),200)
}
