//go:build linux && android_player

package platform

import (
    "context"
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
