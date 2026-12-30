package platform

import (
    "encoding/hex"
    "encoding/json"
    "strings"
    "testing"
    "net/http"
    "net/http/httptest"
    "io"
)

func TestPlayerCenter(t *testing.T) {
    s := database(t)
    ctx := t.Context()
    tx, err := s.db.BeginTx(ctx, nil)
    must(t, err)
    defer tx.Rollback()
    create := func(name string) (a account) {
        must(t, tx.QueryRowContext(ctx, `INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
            VALUES($1,$2,$3,$4,'player') RETURNING id,role`, name, digest(token()), digest(token()), digest(token())).Scan(&a.ID,&a.Role))
        return
    }
    a, b := create("center-first"), create("center-second")
    current, other := token(), token()
    key := digest(token())
    _, err = tx.ExecContext(ctx, "INSERT INTO rx_sessions(digest,account,expires) VALUES($1,$3,now()+interval '1 hour'),($2,$3,now()+interval '1 hour')", digest(current),digest(other),a.ID)
    must(t,err)
    must(t, registerDevice(ctx,tx,a.ID,a.ID,key,"device_added"))
    var notice int64
    must(t,tx.QueryRowContext(ctx,"INSERT INTO rx_notices(account,event,en,fa) VALUES($1,'center','Private notice','اعلان') RETURNING id",a.ID).Scan(&notice))
    run := func(who account, op string, p request, ok bool) string {
        t.Helper()
        v,e := s.execute(ctx,tx,who,op,p,current)
        if (e == nil) != ok { t.Fatalf("%s success expected %v, got %v",op,ok,e) }
        data,e := json.Marshal(v)
        must(t,e)
        return string(data)
    }
    save:=request{Text:"private draft",Consent:true}
    run(a,"player-save",request{Text:save.Text},false)
    run(a,"player-save",request{Text:save.Text,Consent:true,Target:99999999},false)
    var first,second int64
    must(t,json.Unmarshal([]byte(run(a,"player-save",save,true)),&first))
    if run(b,"player-draft",request{},true)!="{}" || !strings.Contains(run(a,"player-draft",request{},true),save.Text){t.Fatal("draft isolation")}
    run(a,"player-save",save,false)
    save.Version=first
    save.Text="updated draft"
    must(t,json.Unmarshal([]byte(run(a,"player-save",save,true)),&second))
    run(a,"player-discard",save,false)
    save.Version=second
    run(b,"player-discard",save,false)
    run(a,"player-discard",save,true)
    run(a,"player-save",save,false)
    if run(a,"player-draft",request{},true)!="{}"{t.Fatal("deleted draft recovered")}
    read := func(who account)string{return run(who,"player-center",request{},true)}
    data := read(a)
    if !strings.Contains(data,"Private notice") || strings.Contains(read(b),"Private notice") ||
        strings.Contains(data,hex.EncodeToString(key)) || strings.Contains(data,hex.EncodeToString(digest(current))) ||
        strings.Contains(data,other) { t.Fatal("account isolation or redaction") }
    var view struct {
        Devices []struct{ Ref string }
        Sessions []struct{ Ref string; Current bool }
    }
    must(t,json.Unmarshal([]byte(data),&view))
    if len(view.Devices)!=1 || len(view.Sessions)!=2 { t.Fatal("missing device or session") }
    for _,session := range view.Sessions {
        p:=request{Reservation:session.Ref,Consent:true}
        run(b,"player-signout",p,false)
        run(a,"player-signout",p,!session.Current)
        run(a,"player-signout",p,false)
    }
    p:=request{Reservation:view.Devices[0].Ref}
    run(a,"player-revoke",p,false)
    p.Consent=true
    run(b,"player-revoke",p,false)
    run(a,"player-revoke",p,true)
    run(a,"player-revoke",p,false)
    var attempts int
    must(t,tx.QueryRowContext(ctx,"SELECT attempts FROM rx_notices WHERE id=$1",notice).Scan(&attempts))
    if attempts!=0 {t.Fatal("read consumed a retry")}
    run(b,"player-read",request{Target:notice},false)
    run(a,"player-read",request{Target:notice},true)
    run(a,"player-alerts",request{Scope:"on"},false)
    run(a,"player-alerts",request{Scope:"on",Consent:true},true)
    if !strings.Contains(read(a),`"alerts":true`) || strings.Contains(read(b),`"alerts":true`) {t.Fatal("alert consent leaked")}
    run(a,"player-alerts",request{Scope:"off"},true)
    if strings.Contains(read(a),`"alerts":true`) {t.Fatal("withdrawal failed")}
    run(account{Role:"admin"},"player-center",request{},false)
}

func TestPlayerCenterHTTPS(t *testing.T) {
    s:=database(t)
    ctx:=t.Context()
    handler:=s.Handler()
    // Drop a response only after the real handler commits a draft. The next
    // client reads the result without retrying or submitting the message.
    server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
        if r.URL.Path=="/v1/player-save" && r.Header.Get("X-Fixture-Loss")=="1" {
            reply:=httptest.NewRecorder()
            handler.ServeHTTP(reply,r)
            if reply.Code!=http.StatusOK { t.Error("draft not committed before response loss") }
            panic(http.ErrAbortHandler)
        }
        handler.ServeHTTP(w,r)
    }))
    defer server.Close()
    password:=token()
    _,err:=s.register(ctx,"center-live",password,"",false)
    must(t,err)
    raw,err:=s.login(ctx,"center-live",password)
    must(t,err)
    call:=func(op,body string,status int)string {
        t.Helper()
        req,err:=http.NewRequestWithContext(ctx,"POST",server.URL+"/v1/"+op,strings.NewReader(body))
        must(t,err)
        req.Header.Set("X-RouterX","1")
        req.Header.Set("Content-Type","application/json")
        req.AddCookie(&http.Cookie{Name:cookie,Value:raw})
        resp,err:=server.Client().Do(req)
        must(t,err)
        defer resp.Body.Close()
        if resp.StatusCode!=status {t.Fatalf("%s returned %d, expected %d",op,resp.StatusCode,status)}
        data,err:=io.ReadAll(resp.Body)
        must(t,err)
        return string(data)
    }
    call("player-alerts",`{"scope":"on"}`,403)
    call("player-alerts",`{"scope":"on","consent":true}`,200)
    call("ticket",`{"text":"Account history"}`,200)
    call("player-save",`{"text":"resume on sign-in","consent":true}`,200)
    body:=call("player-center","{}",200)
    if !strings.Contains(body,"Account history") || !strings.Contains(body,`"alerts":true`) {t.Fatal("missing ticket or preference")}
    firstSession:=raw
    secondSession,err:=s.login(ctx,"center-live",password)
    must(t,err)
    var saved struct{ Version int64 }
    must(t,json.Unmarshal([]byte(call("player-draft","{}",200)),&saved))
    if saved.Version<=0 {t.Fatal("missing draft revision")}
    payload,err:=json.Marshal(request{Text:"resume on sign-in after lost response",Consent:true,Version:saved.Version})
    must(t,err)
    dropped,err:=http.NewRequestWithContext(ctx,"POST",server.URL+"/v1/player-save",strings.NewReader(string(payload)))
    must(t,err)
    dropped.Header.Set("X-RouterX","1")
    dropped.Header.Set("X-Fixture-Loss","1")
    dropped.Header.Set("Content-Type","application/json")
    dropped.AddCookie(&http.Cookie{Name:cookie,Value:raw})
    if resp,e:=server.Client().Do(dropped);e==nil{resp.Body.Close();t.Fatal("expected lost response")}
    raw=secondSession
    if !strings.Contains(call("player-draft","{}",200),"after lost response"){t.Fatal("second session missed committed draft")}
    call("player-save",string(payload),403)
    if !strings.Contains(call("player-center","{}",200),`"alerts":true`){t.Fatal("consent not shared")}
    call("player-alerts",`{"scope":"off"}`,200)
    call("logout","{}",200)
    raw=firstSession
    if !strings.Contains(call("player-center","{}",200),`"alerts":false`){t.Fatal("withdrawal not shared")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_sessions SET expires=now() WHERE digest=$1",digest(raw))
    must(t,err)
    call("player-center","{}",403)
    raw,err=s.login(ctx,"center-live",password)
    must(t,err)
    if !strings.Contains(call("player-draft","{}",200),"resume on sign-in"){t.Fatal("draft lost after reauthentication")}
    if !strings.Contains(call("player-center","{}",200),"Account history") {t.Fatal("history lost after reauthentication")}
}
