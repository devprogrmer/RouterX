package platform

import (
    "bytes"
    "crypto/ecdsa"
    "database/sql"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "encoding/binary"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/fxamacker/cbor/v2"
)

// Synthetic ES256 authenticator. No bypass of client data, RP, signature,
// challenge, UV or counter validation in the production ceremony.
type keyFixture struct{
    id []byte
    key *ecdsa.PrivateKey
    count uint32
}
func newKeyFixture(t *testing.T)*keyFixture{
    k,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
    must(t,err)
    return &keyFixture{id:digest(token()),key:k}
}
const fixtureOrigin="https://relay.routerx.test:39509"
func(k *keyFixture) answer(t *testing.T,challenge string,register bool,flags byte)json.RawMessage{
    t.Helper()
    enc:=base64.RawURLEncoding.EncodeToString
    kind:="webauthn.get"
    if register{kind="webauthn.create";flags|=0x40}
    client,err:=json.Marshal(map[string]any{"type":kind,"origin":fixtureOrigin,"challenge":challenge,"crossOrigin":false})
    must(t,err)
    reply:=map[string]any{"clientDataJSON":enc(client)}
    k.count++
    data:=append(digest("relay.routerx.test"),flags)
    data=binary.BigEndian.AppendUint32(data,k.count)
    if register{
        data=append(data,make([]byte,16)...)
        data=binary.BigEndian.AppendUint16(data,uint16(len(k.id)))
        data=append(data,k.id...)
        pub:=k.key.PublicKey
        cose,e:=cbor.Marshal(map[int]any{1:2,3:-7,-1:1,-2:pub.X.FillBytes(make([]byte,32)),-3:pub.Y.FillBytes(make([]byte,32))})
        must(t,e)
        att,e:=cbor.Marshal(map[string]any{"fmt":"none","attStmt":map[string]any{},"authData":append(data,cose...)})
        must(t,e)
        reply["attestationObject"]=enc(att)
    }else{
        reply["authenticatorData"]=enc(data)
        h:=sha256.Sum256(client)
        signed:=sha256.Sum256(append(data,h[:]...))
        sig,e:=ecdsa.SignASN1(rand.Reader,k.key,signed[:])
        must(t,e)
        reply["signature"]=enc(sig)
    }
    raw,err:=json.Marshal(map[string]any{"id":enc(k.id),"rawId":enc(k.id),"type":"public-key","response":reply,"clientExtensionResults":map[string]any{}})
    must(t,err)
    return raw
}

func TestOwnerCeremony(t *testing.T){
    t.Run("reproof",func(t *testing.T){exerciseOwnerCeremony(t,false)})
    t.Run("rotation",func(t *testing.T){exerciseOwnerCeremony(t,true)})
}

// Each journey uses its own store and stays within the production request budget.
func exerciseOwnerCeremony(t *testing.T,rotate bool){
    ctx:=t.Context()
    s:=database(t)
    must(t,s.ConfigurePrivileged(fixtureOrigin))
    h:=s.Handler()
    var session *http.Cookie
    call:=func(in enrollmentInput,want int)string{
        t.Helper()
        payload,err:=json.Marshal(in)
        must(t,err)
        req:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/enrollment",bytes.NewReader(payload))
        req.Header.Set("Content-Type","application/json")
        req.Header.Set("Origin",fixtureOrigin)
        req.Header.Set("X-RouterX","1")
        if session!=nil{req.AddCookie(session)}
        w:=httptest.NewRecorder()
        h.ServeHTTP(w,req)
        if w.Code!=want{t.Fatalf("%s status %d expected %d",in.Action,w.Code,want)}
        if want!=200{return ""}
        if cookies:=w.Result().Cookies();len(cookies)>0{session=cookies[0]}
        var output struct{
            Stage string
            Options struct{PublicKey struct{Challenge string}}
        }
        must(t,json.Unmarshal(w.Body.Bytes(),&output))
        if output.Stage==""{t.Fatal("missing enrollment stage")}
        return output.Options.PublicKey.Challenge
    }
    name,pass:="enroll-owner",token()
    if rotate{name="rotate-owner"}
    _,err:=s.register(ctx,name,pass,"",false)
    must(t,err)
    var id int64
    must(t,s.db.QueryRowContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle=$1 RETURNING id",name).Scan(&id))
    defer func(){_,e:=s.db.ExecContext(ctx,"UPDATE rx_accounts SET role='player' WHERE id=$1",id);must(t,e)}()
    begin:=func()string{
        p,e:=s.IssueOwnerPermit(ctx,name)
        must(t,e)
        return call(enrollmentInput{Action:"claim",Name:name,Password:pass,Permit:p.Process+"."+p.Secret},200)
    }
    primary,backup:=newKeyFixture(t),newKeyFixture(t)
    challenge:=begin()
    call(enrollmentInput{Action:"register-primary",Response:primary.answer(t,challenge,true,1)},403)
    challenge=begin()
    create:=enrollmentInput{Action:"register-primary",Response:primary.answer(t,challenge,true,5)}
    challenge=call(create,200)
    call(create,403)
    call(enrollmentInput{Action:"test-primary",Response:primary.answer(t,challenge,false,5)},200)
    challenge=call(enrollmentInput{Action:"approve-backup",Separated:true},200)
    challenge=call(enrollmentInput{Action:"register-backup",Response:backup.answer(t,challenge,true,5)},200)
    finish:=enrollmentInput{Action:"test-backup",Response:backup.answer(t,challenge,false,5)}
    call(finish,200)
    call(finish,403)
    var active int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_privileged_keys WHERE account=$1 AND revoked IS NULL",id).Scan(&active))
    if active!=2{t.Fatal("missing tested key")}
    if _,e:=s.IssueOwnerPermit(ctx,name);e==nil{t.Fatal("permit after enrollment")}
    access:=func(raw string)bool{
        return s.authorized(ctx,raw,true,func(*sql.Tx,account)error{return nil})==nil
    }
    attempt:=func() (string,string){
        raw,e:=s.login(ctx,name,pass)
        must(t,e)
        if access(raw){t.Fatal("password-only access")}
        options,e:=s.beginPrivilegedLogin(ctx,raw)
        must(t,e)
        b,e:=json.Marshal(options)
        must(t,e)
        var v struct{PublicKey struct{Challenge string}}
        must(t,json.Unmarshal(b,&v))
        if v.PublicKey.Challenge==""{t.Fatal("missing login challenge")}
        return raw,v.PublicKey.Challenge
    }
    assert:=func(raw string,proof json.RawMessage,want int)string{
        data,e:=json.Marshal(map[string]any{"Response":proof})
        must(t,e)
        req:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/assert",bytes.NewReader(data))
        req.Header.Set("X-RouterX","1")
        req.Header.Set("Content-Type","application/json")
        req.Header.Set("Origin",fixtureOrigin)
        req.AddCookie(&http.Cookie{Name:cookie,Value:raw})
        w:=httptest.NewRecorder()
        h.ServeHTTP(w,req)
        if w.Code!=want{t.Fatalf("assertion HTTP %d expected %d",w.Code,want)}
        if want!=200{return ""}
        return w.Result().Cookies()[0].Value
    }
    raw,nonce:=attempt()
    assert(raw,primary.answer(t,nonce,false,1),403)
    assert(raw,primary.answer(t,nonce,false,5),403)
    raw,nonce=attempt()
    proof:=backup.answer(t,nonce,false,5)
    verified:=assert(raw,proof,200)
    if verified==raw || access(raw) || !access(verified){t.Fatal("session rotation")}
    assert(raw,proof,403)
    manage:=func(action,target string,answer json.RawMessage,want int)[]byte{
        t.Helper()
        payload,e:=json.Marshal(map[string]any{"Action":action,"Target":target})
        if len(answer)>0{payload,e=json.Marshal(map[string]any{"Action":action,"Target":target,"Response":answer})}
        must(t,e)
        req:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/security",bytes.NewReader(payload))
        req.RemoteAddr="192.0.2.9:1234"
        req.Header.Set("X-RouterX","1")
        req.Header.Set("Content-Type","application/json")
        req.Header.Set("Origin",fixtureOrigin)
        req.AddCookie(&http.Cookie{Name:cookie,Value:verified})
        w:=httptest.NewRecorder()
        h.ServeHTTP(w,req)
        if w.Code!=want{t.Fatalf("security %s HTTP %d expected %d",action,w.Code,want)}
        return w.Body.Bytes()
    }
    var inventory struct{Keys,Sessions []securityItem}
    must(t,json.Unmarshal(manage("list","",nil,200),&inventory))
    if len(inventory.Keys)!=2 || len(inventory.Sessions)!=1{t.Fatal("security inventory")}
    var target string
    for _,k:=range inventory.Keys{if k.Backup{target=k.ID}}
    if target==""{t.Fatal("no backup")}
    var opts struct{PublicKey struct{Challenge string}}
    var answer json.RawMessage
    if !rotate{
        must(t,json.Unmarshal(manage("revoke-key",target,nil,200),&opts))
        answer=primary.answer(t,opts.PublicKey.Challenge,false,5)
        manage("revoke-key",target,answer,403)
        if !access(verified){t.Fatal("last backup lost")}
        must(t,json.Unmarshal(manage("test-key",target,nil,200),&opts))
        answer=backup.answer(t,opts.PublicKey.Challenge,false,5)
        manage("test-key",target,answer,200)
        manage("test-key",target,answer,403)
    }else{
        // Registration alone must never activate a new credential.
        var oldPrimary string
        for _,k:=range inventory.Keys{if !k.Backup{oldPrimary=k.ID}}
        if oldPrimary==""{t.Fatal("missing original primary")}
        next:=newKeyFixture(t)
        must(t,json.Unmarshal(manage("add-primary","",nil,200),&opts))
        var step struct{Stage string; Options struct{PublicKey struct{Challenge string}}}
        must(t,json.Unmarshal(manage("add-primary","",primary.answer(t,opts.PublicKey.Challenge,false,5),200),&step))
        if step.Stage!="register-primary"{t.Fatal("missing registration challenge")}
        registration:=next.answer(t,step.Options.PublicKey.Challenge,true,5)
        must(t,json.Unmarshal(manage(step.Stage,"",registration,200),&step))
        if step.Stage!="prove-primary"{t.Fatal("missing replacement proof")}
        must(t,json.Unmarshal(manage("list","",nil,200),&inventory))
        if len(inventory.Keys)!=2{t.Fatal("unproven key activated")}
        activation:=next.answer(t,step.Options.PublicKey.Challenge,false,5)
        manage(step.Stage,"",activation,200)
        manage(step.Stage,"",activation,403)
        must(t,json.Unmarshal(manage("list","",nil,200),&inventory))
        if len(inventory.Keys)!=3{t.Fatal("new primary not persisted exactly once")}
        must(t,json.Unmarshal(manage("revoke-key",oldPrimary,nil,200),&opts))
        manage("revoke-key",oldPrimary,next.answer(t,opts.PublicKey.Challenge,false,5),200)
        must(t,json.Unmarshal(manage("list","",nil,200),&inventory))
        if len(inventory.Keys)!=2 || !access(verified){t.Fatal("backup session lost during primary rotation")}
        for _,k:=range inventory.Keys{if k.ID==oldPrimary{t.Fatal("revoked primary still listed")}}
        primary=next
    }
    must(t,json.Unmarshal(manage("logout-all","",nil,200),&opts))
    answer=primary.answer(t,opts.PublicKey.Challenge,false,5)
    manage("logout-all","",answer,200)
    if access(verified){t.Fatal("forced logout failed")}
    raw,nonce=attempt()
    verified=assert(raw,backup.answer(t,nonce,false,5),200)
    _,err=s.db.ExecContext(ctx,"UPDATE rx_privileged_keys SET revoked=clock_timestamp() WHERE account=$1 AND backup",id)
    must(t,err)
    if access(verified){t.Fatal("revoked credential retained authority")}
}
