package platform

import (
    "bytes"
    "crypto/ecdsa"
    "crypto/ed25519"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/sha256"
    "crypto/x509"
    "crypto/x509/pkix"
    "encoding/json"
    "encoding/base64"
    "encoding/hex"
    "database/sql"
    "encoding/pem"
    "math/big"
    "os"
    "path/filepath"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestManagedPhoneEnrollment(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    player,op:="phone-player","phone-operator"
    register:=func(name string)string{
        secret:=token()
        _,err:=s.register(ctx,name,secret,"",false);must(t,err)
        session,err:=s.login(ctx,name,secret);must(t,err)
        return session
    }
    playerSession,admin:=register(player),register(op)
    _,err:=s.db.ExecContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle=$1",op)
    must(t,err)

    gen:=func()*ecdsa.PrivateKey{
        key,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);must(t,err)
        return key
    }
    ca,phone,server:=gen(),gen(),gen()
    now:=time.Now()
    root:=&x509.Certificate{SerialNumber:big.NewInt(1),Subject:pkix.Name{CommonName:"fixture"},
        NotBefore:now.Add(-time.Hour),NotAfter:now.Add(time.Hour),KeyUsage:x509.KeyUsageCertSign,
        IsCA:true,BasicConstraintsValid:true}
    rootDER,err:=x509.CreateCertificate(rand.Reader,root,root,&ca.PublicKey,ca);must(t,err)
    const name="game.test"
    issue:=func(serial int64,key *ecdsa.PrivateKey,usage x509.ExtKeyUsage)[]byte{
        cert:=&x509.Certificate{SerialNumber:big.NewInt(serial),NotBefore:root.NotBefore,
            NotAfter:root.NotAfter,DNSNames:[]string{name},ExtKeyUsage:[]x509.ExtKeyUsage{usage}}
        data,err:=x509.CreateCertificate(rand.Reader,cert,root,&key.PublicKey,ca);must(t,err)
        return data
    }
    leaf:=issue(2,phone,x509.ExtKeyUsageClientAuth)
    host:=issue(3,server,x509.ExtKeyUsageServerAuth)
    dir:=t.TempDir()
    must(t,os.WriteFile(filepath.Join(dir,"trust.der"),rootDER,0600))
    must(t,os.WriteFile(filepath.Join(dir,"leaf.pem"),pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:host}),0600))
    id:=sha256.Sum256(leaf)
    q:=catalog.Request{Peer:id,Category:"gameplay",Transport:"udp"}
    mobilePub,mobileKey,err:=ed25519.GenerateKey(rand.Reader);must(t,err)
    authority,signer,err:=ed25519.GenerateKey(rand.Reader);must(t,err)
    s.issuer=&issuer{root:mobilePub,signer:signer,mobile:&mobileIssuer{key:mobileKey,routes:map[catalog.Request]mobileRoute{q:{}}}}
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{return s.issuer.pin(ctx,tx)}))
    public,err:=x509.MarshalPKIXPublicKey(&phone.PublicKey);must(t,err)
    input:=map[string]any{"Session":admin,"Player":player,"Address":"192.0.2.1:443","Name":name,
        "Certificate":leaf,"Public":public,"PlatformCA":rootDER,"RelayCA":rootDER}
    attempt:=func(ok bool)[]byte{
        t.Helper()
        data,err:=json.Marshal(input);must(t,err)
        result,err:=s.EnrollPhone(ctx,dir,data)
        if (err==nil)!=ok || (len(result)>0)!=ok{t.Fatal("unexpected enrollment decision")}
        return result
    }
    for field,bad:=range map[string]any{"Session":playerSession,"Player":op,"Name":"wrong.test",
        "Address":"127.0.0.1:80","Public":leaf,"Certificate":host,"PlatformCA":host,"RelayCA":leaf}{
        prev:=input[field]
        input[field]=bad
        attempt(false)
        input[field]=prev
    }
    s.observation.fingerprint=id
    attempt(false)
    s.observation.fingerprint=[32]byte{}
    s.issuer.delivery=map[[32]byte]catalog.Request{id:q}
    attempt(false)
    s.issuer.delivery=nil
    otherOwner:=register("other-request")
    call:=func(session,op string,p request,ok bool)any{
        t.Helper()
        var out any
        e:=s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
            var issue error
            out,issue=s.execute(ctx,tx,a,op,p,session)
            return issue
        })
        if (e==nil)!=ok{t.Fatalf("incorrect decision for %s",op)}
        return out
    }
    const submit="submit-phone-key"
    const fetchKey="download-phone-key"
    const cancel="cancel-phone-key"
    keyRequest:=request{Device:base64.StdEncoding.EncodeToString(public)}
    call(admin,submit,keyRequest,false)
    invalid:=make([]byte,91)
    call(playerSession,submit,request{Device:base64.StdEncoding.EncodeToString(invalid)},false)
    old:=request{Pair:call(playerSession,submit,keyRequest,true).(string)}
    call(playerSession,submit,keyRequest,false)
    call(otherOwner,cancel,old,false)
    call(playerSession,fetchKey,old,false)
    call(playerSession,cancel,old,true)
    call(admin,fetchKey,old,false)
    stale:=request{Pair:call(playerSession,submit,keyRequest,true).(string)}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_phone_requests SET expires=clock_timestamp() WHERE reference::text=$1",stale.Pair)
    must(t,err)
    call(admin,fetchKey,stale,false)
    input["Personal"]=true
    input["Request"]=stale.Pair
    attempt(false)
    fresh:=request{Pair:call(playerSession,submit,keyRequest,true).(string)}
    call(playerSession,cancel,old,false)
    if !bytes.Equal(call(admin,fetchKey,fresh,true).([]byte),public){t.Fatal("different public key")}
    input["Request"]=old.Pair
    attempt(false)
    delete(input,"Request")
    attempt(false)
    input["Request"]=fresh.Pair
    result:=attempt(true)
    call(admin,fetchKey,fresh,false)
    var fields map[string][]byte
    must(t,json.Unmarshal(result,&fields))
    if len(fields)!=7 || !bytes.Equal(fields["leaf.der"],leaf) ||
       !bytes.Equal(fields["authority.pub"],authority) || !bytes.Equal(fields["catalog.pub"],mobilePub){
        t.Fatal("incorrect public policy")
    }
    attempt(false)
    var count int
    must(t,s.db.QueryRowContext(ctx,`SELECT count(*) FROM rx_events e JOIN rx_accounts a ON e.actor=a.id
        JOIN rx_accounts p ON e.subject=p.id WHERE e.kind='operator_enrolled_phone'
        AND a.handle=$1 AND p.handle=$2`,op,player).Scan(&count))
    if count!=1{t.Fatal("operator audit mismatch")}

    other:=register("other-phone")
    get:=func(session,ref string,ok bool)[]byte{
        t.Helper()
        var raw []byte
        e:=s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
            out,e:=s.execute(ctx,tx,a,"phone-setup",request{Device:ref},session)
            if e!=nil{return e}
            raw,e=json.Marshal(out)
            return e
        })
        if (e==nil)!=ok || (len(raw)!=0)!=ok{t.Fatal("unexpected setup access")}
        return raw
    }
    ref:=hex.EncodeToString(id[:])
    get(other,ref,false)
    get(admin,ref,false)
    get(playerSession,token(),false)
    var download struct{File []byte; Code string}
    must(t,json.Unmarshal(get(playerSession,ref,true),&download))
    sum:=sha256.Sum256(download.File)
    var envelope struct{Expires int64;Profile json.RawMessage}
    must(t,json.Unmarshal(download.File,&envelope))
    if download.Code!=hex.EncodeToString(sum[:16]) || !bytes.Equal(envelope.Profile,result) ||
        envelope.Expires>root.NotAfter.Unix() || envelope.Expires<=now.Unix(){t.Fatal("wrong personal file")}
    must(t,s.authorized(ctx,playerSession,false,func(tx *sql.Tx,a account)error{
        data,e:=snapshot(ctx,tx,a.ID,false)
        if e!=nil{return e}
        raw:=data["devices"]
        if !bytes.Contains(raw,[]byte(`"setup_ready":true`)) || bytes.Contains(raw,[]byte(download.Code)) ||
            bytes.Contains(raw,[]byte(name)){t.Fatal("unexpected setup projection")}
        return nil
    }))
    _,err=s.db.ExecContext(ctx,"UPDATE rx_phone_setup SET expires=now() WHERE device=$1",id[:]);must(t,err)
    get(playerSession,ref,false)
    _,err=s.db.ExecContext(ctx,"UPDATE rx_phone_setup SET expires=now()+interval '1 minute' WHERE device=$1",id[:]);must(t,err)
    must(t,s.authorized(ctx,playerSession,false,func(tx *sql.Tx,a account)error{
        return device(ctx,tx,a,ref,true)
    }))
    get(playerSession,ref,false)
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_phone_setup WHERE device=$1",id[:]).Scan(&count))
    if count!=0{t.Fatal("revocation retained setup")}

    // A replacement may retire only this player's current certificate.
    delete(input,"Personal")
    delete(input,"Request")
    freshLeaf:=func(serial int64,from,to time.Time)[]byte{
        cert:=&x509.Certificate{SerialNumber:big.NewInt(serial),NotBefore:from,NotAfter:to,
            ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
        der,e:=x509.CreateCertificate(rand.Reader,cert,root,&phone.PublicKey,ca);must(t,e)
        q.Peer=sha256.Sum256(der)
        s.issuer.mobile.routes[q]=mobileRoute{}
        return der
    }
    input["Certificate"]=freshLeaf(10,now.Add(-time.Hour),now.Add(-time.Minute))
    attempt(false)
    first:=freshLeaf(11,now.Add(-time.Minute),now.Add(time.Minute*10))
    input["Certificate"]=first
    attempt(true)
    input["Previous"]=first
    input["Certificate"]=freshLeaf(12,now.Add(-time.Minute),now.Add(time.Minute*5))
    attempt(false)
    input["Certificate"]=freshLeaf(13,now.Add(-time.Minute),now.Add(time.Minute*30))
    input["Player"]="other-phone"
    attempt(false)
    input["Player"]=player
    replacement:=attempt(true)
    attempt(false)
    var wrapper struct{Replacement []byte}
    must(t,json.Unmarshal(replacement,&wrapper))
    raw:=wrapper.Replacement
    prev:=sha256.Sum256(first)
    if len(raw)<101 || string(raw[:4])!="RXD1" || !bytes.Equal(raw[4:36],prev[:]) ||
        !ed25519.Verify(mobilePub,raw[:len(raw)-64],raw[len(raw)-64:]){t.Fatal("invalid replacement")}
    var retired bool
    must(t,s.db.QueryRowContext(ctx,"SELECT revoked FROM rx_devices WHERE fingerprint=$1",prev[:]).Scan(&retired))
    if !retired{t.Fatal("previous phone still authorized")}
    renewed:=sha256.Sum256(input["Certificate"].([]byte))
    var continuity bool
    must(t,s.db.QueryRowContext(ctx,`SELECT old.slot=fresh.slot AND NOT fresh.replacement
        AND fresh.actor=(SELECT id FROM rx_accounts WHERE handle=$3)
        FROM rx_device_history old JOIN rx_device_history fresh USING(account)
        WHERE old.fingerprint=$1 AND fresh.fingerprint=$2`,prev[:],renewed[:],op).Scan(&continuity))
    if !continuity{t.Fatal("phone key continuity or operator attribution lost")}
}

func TestManagedPhoneDecisions(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    register:=func(name string)string{
        secret:=token()
        _,err:=s.register(ctx,name,secret,"",false);must(t,err)
        session,err:=s.login(ctx,name,secret);must(t,err)
        return session
    }
    player,other,admin:=register("proof-player"),register("proof-other"),register("proof-admin")
    _,err:=s.db.ExecContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle='proof-admin'")
    must(t,err)
    key,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);must(t,err)
    der,err:=x509.MarshalPKIXPublicKey(&key.PublicKey);must(t,err)
    call:=func(raw,op string,p request,ok bool)any{
        t.Helper()
        var result any
        e:=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
            var issue error
            result,issue=s.operate(ctx,tx,a,op,p,raw)
            return issue
        })
        if (e==nil)!=ok{t.Fatalf("unexpected %s decision: %v",op,e)}
        return result
    }
    for _,decision:=range []string{"rejected","cancelled","approved"}{
        p:=request{Device:base64.StdEncoding.EncodeToString(der)}
        call(admin,"phone-challenge",p,false)
        p.Challenge=call(player,"phone-challenge",p,true).(map[string]string)["challenge"]
        sum:=sha256.Sum256([]byte("RouterX managed phone v1\n"+p.Challenge))
        sig,e:=ecdsa.SignASN1(rand.Reader,key,sum[:]);must(t,e)
        call(player,"phone-prove",p,false)
        p.Signature=base64.StdEncoding.EncodeToString(sig)
        call(other,"phone-prove",p,false)
        ref:=call(player,"phone-prove",p,true).(string)
        call(player,"phone-prove",p,false)
        review:=request{Pair:ref,Name:decision,Reason:"review",Device:hex.EncodeToString(digest(string(der)))}
        must(t,s.db.QueryRowContext(ctx,`SELECT account,expires,version FROM rx_phone_requests CROSS JOIN rx_operator_head
          WHERE reference::text=$1 AND verified_at IS NOT NULL`,ref).Scan(&review.Target,&review.Ends,&review.Version))
        call(other,"admin-phone",review,false)
        bad:=review;bad.Device=token();call(admin,"admin-phone",bad,false)
        bad=review;bad.Ends=bad.Ends.Add(time.Second);call(admin,"admin-phone",bad,false)
        bad=review;bad.Target++;call(admin,"admin-phone",bad,false)
        call(admin,"admin-phone",review,true)
        review.Version++
        call(admin,"admin-phone",review,false)
        var status string
        must(t,s.db.QueryRowContext(ctx,`SELECT decision FROM rx_phone_requests WHERE reference::text=$1
            AND decided_by IS NOT NULL AND (approved_until IS NOT NULL)=(decision='approved')`,ref).Scan(&status))
        if status!=decision{t.Fatal("decision was not durable")}
        call(player,"cancel-phone-key",request{Pair:ref},true)
    }
}
