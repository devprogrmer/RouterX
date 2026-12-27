package platform

import (
    "bytes"
    "crypto/ed25519"
    "crypto/rand"
    "crypto/tls"
    "crypto/x509"
    "encoding/hex"
    "encoding/json"
    "math/big"
    "net/http"
    "net/http/httptest"
    "os"
    "strings"
    "testing"
    "time"

    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/credentials"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
    "google.golang.org/protobuf/types/known/wrapperspb"
)

func TestCommercialV1(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    contract,err:=os.ReadFile("../../../api/routerx/v1/accounts.proto")
    must(t,err)
    if strings.Count(string(contract),"  rpc ")!=len(accountMethods){t.Fatal("RPC count")}
    for name:=range accountMethods {
        if !strings.Contains(string(contract),"rpc "+name+"("){t.Fatal(name)}
    }
    pub,key,err:=ed25519.GenerateKey(rand.Reader)
    must(t,err)
    leaf:=&x509.Certificate{SerialNumber:big.NewInt(10),NotBefore:time.Now().Add(-time.Hour),
        NotAfter:time.Now().Add(time.Hour),ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
        KeyUsage:x509.KeyUsageDigitalSignature}
    der,err:=x509.CreateCertificate(rand.Reader,leaf,leaf,pub,key)
    must(t,err)
    cert,err:=x509.ParseCertificate(der)
    must(t,err)
    roots:=x509.NewCertPool()
    roots.AddCert(cert)
    srv:=httptest.NewUnstartedServer(s.Handler())
    srv.EnableHTTP2=true
    srv.TLS=&tls.Config{ClientAuth:tls.VerifyClientCertIfGiven,ClientCAs:roots,MinVersion:tls.VersionTLS13}
    srv.StartTLS()
    defer srv.Close()
    trust:=x509.NewCertPool()
    trust.AddCert(srv.Certificate())
    conn,err:=grpc.NewClient(strings.TrimPrefix(srv.URL,"https://"),grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
        RootCAs:trust,Certificates:[]tls.Certificate{{Certificate:[][]byte{der},PrivateKey:key}},MinVersion:tls.VersionTLS13})))
    must(t,err)
    defer conn.Close()
    rpc:=func(op,session,body string,want codes.Code)string{
        t.Helper()
        c:=ctx
        if session!=""{c=metadata.AppendToOutgoingContext(c,"authorization","Bearer "+session)}
        var headers metadata.MD
        out:=new(wrapperspb.BytesValue)
        err:=conn.Invoke(c,"/routerx.v1.Accounts/"+op,wrapperspb.Bytes([]byte(body)),out,grpc.Header(&headers))
        if status.Code(err)!=want {t.Fatalf("%s: %v want %v",op,err,want)}
        if want==codes.OK && op=="Login" {
            h:=headers.Get("rx-session")
            if len(h)!=1 || len(h[0])!=64{t.Fatal("session metadata")}
            return h[0]
        }
        return string(out.Value)
    }
    https:=func(op,session string,want int){
        t.Helper()
        req,err:=http.NewRequestWithContext(ctx,"POST",srv.URL+"/v1/"+op,bytes.NewBufferString("{}"))
        must(t,err)
        req.AddCookie(&http.Cookie{Name:cookie,Value:session})
        req.Header.Set("X-RouterX","1")
        req.Header.Set("Content-Type","application/json")
        res,err:=srv.Client().Do(req)
        must(t,err)
        defer res.Body.Close()
        if res.StatusCode!=want {t.Fatalf("%s %d",op,res.StatusCode)}
    }
    rpc("Unknown","","{}",codes.Unimplemented)
    rpc("Login","",`{"Name":"first","name":"second"}`,codes.InvalidArgument)
    rpc("Me","","{}",codes.PermissionDenied)
    body:=`{"Name":"rpc-player","Password":"`+token()+`"}`
    var recovery struct{Recovery string}
    must(t,json.Unmarshal([]byte(rpc("Register","",body,codes.OK)),&recovery))
    session:=rpc("Login","",body,codes.OK)
    https("me",session,200)
    https("device",session,403)
    rpc("AdminBlock",session,"{}",codes.PermissionDenied)
    rpc("RegisterDevice",session,"{}",codes.OK)
    // Simulate an existing v1 installation before the additive index.
    _,err=s.db.ExecContext(ctx,"DROP INDEX rx_active_devices")
    must(t,err)
    must(t,s.Migrate(ctx))
    must(t,s.Migrate(ctx))
    var count int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM pg_class WHERE oid='rx_active_devices'::regclass").Scan(&count))
    if count!=1{t.Fatal("migration")}
    https("me",session,200)
    other:=`{"Name":"rpc-other","Password":"`+token()+`"}`
    rpc("Register","",other,codes.OK)
    foreign:=rpc("Login","",other,codes.OK)
    device:=`{"Device":"`+hex.EncodeToString(digest(string(der)))+`"}`
    rpc("RevokeDevice",foreign,device,codes.PermissionDenied)
    rpc("RevokeDevice",session,device,codes.OK)
    rpc("RegisterDevice",foreign,"{}",codes.PermissionDenied)
    reset:=`{"Name":"rpc-player","Password":"`+token()+`","Recovery":"`+recovery.Recovery+`"}`
    rpc("Recover","",reset,codes.OK)
    rpc("Recover","",reset,codes.PermissionDenied)
    https("me",session,403)
    rpc("Login","",body,codes.PermissionDenied)
    https("logout",foreign,200)
    rpc("Me",foreign,"{}",codes.PermissionDenied)
}
