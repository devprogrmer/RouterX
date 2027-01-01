//go:build linux && android_player

package platform

import (
    "context"
    "database/sql"
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/tls"
    "crypto/x509"
    "encoding/hex"
    "math/big"
    "net"
    "net/http"
    "net/http/httptest"
    "sync"
    "os"
    "os/exec"
    "strconv"
    "testing"
    "time"
)

// Run only inside the ephemeral API 35 job after its single-emulator check.
// No private key, account secret, session or database is shared between runners.
func TestAndroidPlayer(t *testing.T) {
    if os.Getenv("GITHUB_ACTIONS")!="true" || os.Getenv("RX_RUNNER")!="github-hosted" ||
        os.Getenv("RX_TEST_DB")!="host=/var/run/postgresql dbname=routerx_android_player sslmode=disable" {
        t.Fatal("requires isolated Android runner")
    }
    s:=database(t)
    key,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
    must(t,err)
    leaf:=&x509.Certificate{
        SerialNumber:big.NewInt(time.Now().UnixNano()),IPAddresses:[]net.IP{net.IPv4(127,0,0,1)},
        NotBefore:time.Now().Add(-time.Minute),NotAfter:time.Now().Add(15*time.Minute),
        KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
    }
    der,err:=x509.CreateCertificate(rand.Reader,leaf,leaf,&key.PublicKey,key)
    must(t,err)
    dir,worker,relay,_:=managedFixture(t,s,"android_player")
    worker.Slots=map[string][]string{"android_player":{hex.EncodeToString(relay[:])}}
    secret:=token()
    _,err=s.register(t.Context(),"android_approver",secret,"",false);must(t,err)
    approverKeys,_:=fixtureCredentials(t)
    _,err=s.db.Exec("UPDATE rx_accounts SET role='admin' WHERE handle='android_approver'");must(t,err)
    api:=s.Handler()
    var once sync.Once
    var seedErr error
    server:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
        if r.URL.Path=="/v1/player-history" {
            if err:=seedNativeUsage(r.Context(),s,"android_player"); err!=nil {
                t.Error("could not seed consented history")
                w.WriteHeader(500)
                return
            }
        }
        if r.URL.Path=="/v1/player-summary"{
            once.Do(func(){seedErr=seedPlayerActivity(r.Context(),s,"android_player")})
            if seedErr!=nil {w.WriteHeader(500);return}
        }
        if r.URL.Path=="/v1/phone-prove"{
            recorded:=httptest.NewRecorder()
            api.ServeHTTP(recorded,r)
            if recorded.Code!=200{w.WriteHeader(recorded.Code);return}
            // The test administrator authenticates independently. No administrator
            // session or issuer material is sent to the emulator.
            ctx:=r.Context()
            admin,e:=s.login(ctx,"android_approver",secret)
            if e==nil{e=s.transaction(ctx,func(tx *sql.Tx)error{return fixtureSession(ctx,tx,admin,"",approverKeys)})}
            if e!=nil{t.Error("fixture operator login");w.WriteHeader(500);return}
            review:=request{Name:"approved",Reason:"review"}
            e=s.db.QueryRowContext(ctx,`SELECT r.reference::text,r.account,r.expires,encode(sha256(r.public_key),'hex'),h.version
                FROM rx_phone_requests r JOIN rx_accounts a ON a.id=r.account CROSS JOIN rx_operator_head h
                WHERE a.handle='android_player' AND verified_at IS NOT NULL`).Scan(&review.Pair,&review.Target,&review.Ends,&review.Device,&review.Version)
            if e==nil{e=s.authorized(ctx,admin,true,func(tx *sql.Tx,a account)error{
                if _,err:=s.operate(ctx,tx,a,"admin-phone",review,admin);err!=nil{return err}
                _,err:=s.execute(ctx,tx,a,"logout",request{},admin);return err
            })}
            if e!=nil{t.Error("fixture administrator decision");w.WriteHeader(500);return}
            if _,e=s.db.ExecContext(ctx,"UPDATE rx_accounts SET active_until=clock_timestamp()+interval '1 day' WHERE id=$1",review.Target);e!=nil{t.Error("fixture entitlement");w.WriteHeader(500);return}
            if e=s.processPhones(ctx,dir,&worker);e!=nil{t.Error("fixture worker");w.WriteHeader(500);return}
            w.Header().Set("Content-Type","application/json")
            w.Write(recorded.Body.Bytes())
            return
        }
        api.ServeHTTP(w,r)
    }))
    server.TLS=&tls.Config{MinVersion:tls.VersionTLS12,Certificates:[]tls.Certificate{{Certificate:[][]byte{der},PrivateKey:key}}}
    server.StartTLS()
    defer server.Close()
    port:=strconv.Itoa(server.Listener.Addr().(*net.TCPAddr).Port)
    endpoint:="tcp:"+port
    ctx,cancel:=context.WithTimeout(t.Context(),7*time.Minute)
    defer cancel()
    must(t,exec.CommandContext(ctx,"adb","reverse","--no-rebind",endpoint,endpoint).Run())
    defer func(){must(t,exec.CommandContext(ctx,"adb","reverse","--remove",endpoint).Run())}()
    cmd:=exec.CommandContext(ctx,"gradle","-p","../../../android",":app:connectedDebugAndroidTest",
        "-Pandroid.testInstrumentationRunnerArguments.class=net.routerx.mobile.PlayerIntegrationTest",
        "-Pandroid.testInstrumentationRunnerArguments.rxPort="+port,
        "-Pandroid.testInstrumentationRunnerArguments.rxLeaf="+hex.EncodeToString(der))
    cmd.Env=append(os.Environ(),"RX_EMBEDDED_ACCOUNT_HOST=player.example")
    cmd.Stdout,cmd.Stderr=os.Stdout,os.Stderr
    deviceErr:=cmd.Run()
    var tickets,followups,panel,sessions int
    must(t,s.db.QueryRowContext(ctx,`SELECT count(*),
        (SELECT count(*) FROM rx_thread m JOIN rx_tickets t ON t.id=m.ticket JOIN rx_accounts a ON a.id=t.account
          WHERE a.handle='android_player' AND m.message='Follow up' AND m.actor=a.id),
        (SELECT count(*) FROM rx_thread m JOIN rx_tickets t ON t.id=m.ticket JOIN rx_accounts a ON a.id=t.account
          WHERE a.handle='android_player' AND t.question='Hosted Android question'
          AND m.message='From the secure panel' AND m.actor=a.id),
        (SELECT count(*) FROM rx_sessions)
        FROM rx_tickets t JOIN rx_accounts a ON a.id=t.account
        WHERE a.handle='android_player' AND t.diagnostic IS NULL AND t.question='Hosted Android question'`).Scan(&tickets,&followups,&panel,&sessions))
    t.Logf("Fixture rows tickets=%d API=%d Compose=%d sessions=%d",tickets,followups,panel,sessions)
    must(t,deviceErr)
    if tickets!=1 || followups!=1 || panel!=1 || sessions!=0 {t.Fatal("missing player evidence or surviving session")}
    verifyNativeCenter(t,s,"android_player")
    t.Log("Android TLS registration, rotation, rejection, login, summary, one ticket, API and Compose follow-ups, zero sessions")
}
