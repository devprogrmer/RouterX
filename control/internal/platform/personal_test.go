package platform

import (
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/sha256"
    "crypto/tls"
    "crypto/x509"
    "crypto/x509/pkix"
    "database/sql"
    "net/http"
    "net/http/httptest"
    "strings"
    "encoding/hex"
    "math/big"
    "testing"
    "time"
)

func personalFixture(t *testing.T,s *Store) *x509.CertPool {
    t.Helper()
    k,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
    must(t,err)
    ca:=&x509.Certificate{SerialNumber:big.NewInt(37),Subject:pkix.Name{CommonName:"Disposable Windows enrollment"},
        IsCA:true,BasicConstraintsValid:true,MaxPathLenZero:true,
        NotBefore:time.Now().Add(-10*24*time.Hour),NotAfter:time.Now().Add(30*24*time.Hour),KeyUsage:x509.KeyUsageCertSign}
    der,err:=x509.CreateCertificate(rand.Reader,ca,ca,&k.PublicKey,k)
    must(t,err)
    leaf,err:=x509.ParseCertificate(der)
    must(t,err)
    s.personal=&tls.Certificate{Certificate:[][]byte{der},Leaf:leaf,PrivateKey:k}
    pool:=x509.NewCertPool()
    pool.AddCert(leaf)
    return pool
}

func TestPersonalEnrollment(t *testing.T) {
    s:=database(t)
    roots:=personalFixture(t,s)
    ctx:=t.Context()
    tx,err:=s.db.BeginTx(ctx,nil)
    must(t,err)
    defer tx.Rollback()
    create:=func(name string)(account,string){
        var a account
        must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
            VALUES($1,$2,$3,$4,'player') RETURNING id,role`,name,digest(token()),digest(token()),digest(token())).Scan(&a.ID,&a.Role))
        raw:=token()
        _,err:=tx.ExecContext(ctx,"INSERT INTO rx_sessions(digest,account,expires) VALUES($1,$2,now()+interval '1 hour')",digest(raw),a.ID)
        must(t,err)
        return a,raw
    }
    a,login:=create("personal_first")
    b,other:=create("personal_second")
    k,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
    must(t,err)
    proof:=func(who account,session string,key *ecdsa.PrivateKey)request{
        r,err:=s.personalProof(ctx,tx,who,session,"windows-challenge",request{})
        must(t,err)
        nonce:=r.(map[string]string)["challenge"]
        hash:=sha256.Sum256([]byte("RouterX Windows enrollment v1\n"+nonce))
        x,y,e:=ecdsa.Sign(rand.Reader,key,hash[:])
        must(t,e)
        sig:=append(x.FillBytes(make([]byte,32)),y.FillBytes(make([]byte,32))...)
        return request{Challenge:nonce,Signature:hex.EncodeToString(sig),PublicKey:hex.EncodeToString(elliptic.Marshal(key.Curve,key.X,key.Y))}
    }
    issue:=func(p request)*x509.Certificate{
        r,e:=s.personalProof(ctx,tx,a,login,"windows-enroll",p)
        must(t,e)
        der,e:=hex.DecodeString(r.(map[string]string)["certificate"])
        must(t,e)
        leaf,e:=x509.ParseCertificate(der)
        must(t,e)
        _,e=leaf.Verify(x509.VerifyOptions{Roots:roots,KeyUsages:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}})
        must(t,e)
        return leaf
    }
    reject:=func(who account,session string,p request){
        t.Helper()
        if _,e:=s.personalProof(ctx,tx,who,session,"windows-enroll",p);e==nil{t.Fatal("unexpected issuance")}
    }
    if s.authorized(ctx,token(),false,func(*sql.Tx,account)error{return nil})==nil{t.Fatal("invalid session")}
    p:=proof(a,login,k)
    reject(b,other,p)
    bad:=p
    bad.Signature=token()+token()
    reject(a,login,bad)
    _,err=tx.ExecContext(ctx,"UPDATE rx_personal_challenges SET expires=now() WHERE session_digest=$1",digest(login))
    must(t,err)
    reject(a,login,p)
    p=proof(a,login,k)
    leaf:=issue(p)
    reject(a,login,p)
    if !issue(proof(a,login,k)).Equal(leaf){t.Fatal("interrupted issuance duplicated")}
    if s.bindClient(ctx,tx,b,leaf)==nil{t.Fatal("cross-account registration")}
    must(t,s.bindClient(ctx,tx,a,leaf))
    must(t,s.bindClient(ctx,tx,a,leaf))
    reject(b,other,proof(b,other,k))
    var count int
    must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_devices WHERE account=$1 AND NOT revoked",a.ID).Scan(&count))
    if count!=1{t.Fatal("duplicate registration")}
    for i:=0;i<4;i++ {must(t,registerDevice(ctx,tx,a.ID,a.ID,digest(token()),"device_added"))}
    second,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
    must(t,err)
    reject(a,login,proof(a,login,second))
    must(t,revokeDevice(ctx,tx,a.ID,a.ID,hex.EncodeToString(digest(string(leaf.Raw)))))
    if s.bindClient(ctx,tx,a,leaf)==nil{t.Fatal("revoked leaf restored")}
    reject(a,login,proof(a,login,k))
    replacement:=issue(proof(a,login,second))
    must(t,s.bindClient(ctx,tx,a,replacement))
    // Simulate the renewal window by issuing against a backdated clock.
    current:=time.Now()
    s.personalNow=func()time.Time{return current.Add(-6*24*time.Hour-time.Minute)}
    third,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
    must(t,err)
    must(t,revokeDevice(ctx,tx,a.ID,a.ID,hex.EncodeToString(digest(string(replacement.Raw)))))
    short:=issue(proof(a,login,third))
    if s.bindClient(ctx,tx,a,short)==nil{t.Fatal("replacement cooldown ignored")}
    var charges int
    must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_device_history WHERE account=$1 AND replacement",a.ID).Scan(&charges))
    if charges!=1{t.Fatal("failed enrollment charged")}
    _,err=tx.ExecContext(ctx,"UPDATE rx_device_history SET enrolled=statement_timestamp()-interval '24 hours' WHERE account=$1 AND replacement",a.ID)
    must(t,err)
    must(t,s.bindClient(ctx,tx,a,short))
    s.personalNow=nil
    renewed:=issue(proof(a,login,third))
    if renewed.Equal(short){t.Fatal("leaf not renewed")}
    must(t,s.bindClient(ctx,tx,a,renewed))
    if s.bindClient(ctx,tx,a,short)==nil{t.Fatal("superseded leaf accepted")}
    must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_devices WHERE account=$1 AND NOT revoked",a.ID).Scan(&count))
    if count!=5{t.Fatal("renewal changed quota")}
    must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_device_history WHERE account=$1 AND replacement",a.ID).Scan(&charges))
    if charges!=2{t.Fatal("certificate renewal consumed replacement quota")}
}

func TestPersonalIngress(t *testing.T) {
    s:=database(t)
    personalFixture(t,s)
    h:=s.Handler()
    post:=func(path string)int{
        r:=httptest.NewRequest(http.MethodPost,"https://player.routerx.test/v1/"+path,strings.NewReader("{}"))
        r.Header.Set("Content-Type","application/json")
        r.Header.Set("X-RouterX","1")
        out:=httptest.NewRecorder()
        h.ServeHTTP(out,r)
        return out.Code
    }
    if post("device")!=403 || post("windows-enroll")!=403 {t.Fatal("missing credentials accepted")}
    // Make the burst independent of a wall-clock minute boundary.
    for i:=0;i<32;i++ {
        n:=post("windows-challenge")
        if n==429{return}
        if n!=403{t.Fatalf("unexpected unauthenticated status %d",n)}
    }
    t.Fatal("missing enrollment rate limit")
}
