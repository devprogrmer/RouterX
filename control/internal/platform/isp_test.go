package platform

import (
    "bytes"
    "crypto/ed25519"
    "crypto/tls"
    "crypto/x509"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "net/netip"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestISPMatchedWindows(t *testing.T) {
    zero:=0
    a:=ispQuality{20,40,50,&zero,&zero}
    for ms:=40;ms<=150;ms++ {
        b:=ispQuality{20,ms,ms+10,&zero,&zero}
        forward,err:= (ispReport{1,a,b}).direction()
        must(t,err)
        reverse,err:= (ispReport{1,b,a}).direction()
        must(t,err)
        if forward!=-reverse || (ms<=45 && forward!=0) || (ms>50 && forward!=1){t.Fatalf("margin or symmetry at %d",ms)}
    }
    outage:=300
    for _,bad:=range []ispQuality{{19,40,50,&zero,&zero},{21,40,50,&zero,&zero},{20,50,40,&zero,&zero},
        {20,40,50,nil,&zero},{20,40,50,&zero,&outage},{20,40,50,&zero,nil}} {
        if _,err:=(ispReport{1,a,bad}).direction();err==nil{t.Fatal("invalid or unmatched report accepted")}
    }
    for i:=int64(0);i<8;i++{
        boundary:=time.Unix(86400+i*10800-12600,0)
        d,h:=ispBucket(boundary)
        _,prev:=ispBucket(boundary.Add(-time.Second))
        if d!=1 || h!=i || prev!=(i+7)%8 {t.Fatal("wrong reporting bucket")}
    }
}

func TestISPCohorts(t *testing.T){
    ctx:=t.Context()
    s:=database(t)
    scope:=digest("synthetic signed scope")
    const day,slot int64=20000,4
    const viewer="00000000-0000-0000-0000-000000000001"
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{
        var users []string
        for i:=0;i<10;i++{
            var user string
            must(t,tx.QueryRowContext(ctx,`WITH player AS (
                INSERT INTO rx_accounts(handle,salt,digest,recovery,role) VALUES($1,$2,$3,$4,'player') RETURNING id)
                INSERT INTO rx_isp_consent(account) SELECT id FROM player RETURNING participant::text`,
                fmt.Sprintf("isp-fixture-%d",i),digest(token()),digest(token()),digest(token())).Scan(&user))
            users=append(users,user)
        }
        seed:=func(user,access string,d,h int64,vote int){
            t.Helper()
            _,err:=tx.ExecContext(ctx,"INSERT INTO rx_isp_votes(participant,day_no,slot,access,provider,scope,vote) VALUES($1,$2,$3,$4,1,$5,$6)",user,d,h,access,scope,vote)
            must(t,err)
        }
        check:=func(access string,provider int,who string,group []byte,d,h int64,want string){
            t.Helper()
            got,err:=recommendISP(ctx,tx,who,group,ispRequest{Access:access,Provider:provider},d,h)
            must(t,err)
            if got.Route!=want || (want=="local")!=(got.Participants=="") || got.Slot!=h {t.Fatalf("got %+v want %s",got,want)}
        }
        for i,user:=range users {
            if i==9 {check("fixed",1,viewer,scope,day,slot,"local")}
            for j:=int64(0);j<3;j++{
                h:=slot+j
                access:=[]string{"fixed","mobile","regional"}[j]
                vote:=1
                if j==1 {vote=-1}
                seed(user,access,day-14,h,-vote)
                seed(user,access,day-int64(i%3),h,vote)
            }
            seed(user,"fixed",day-int64(i%3),0,-1)
            seed(user,"fixed",day+1,slot,-1)
        }
        consensus:=func(want int){
            summary,err:=s.operationSummary(ctx,tx,nil,time.Unix((day*8+slot)*10800-12600,0))
            must(t,err)
            var rows []struct{Fixed int}
            must(t,json.Unmarshal(summary,&rows))
            if len(rows)!=1 || rows[0].Fixed!=want || bytes.Contains(summary,[]byte(users[0])) ||
                bytes.Contains(summary,[]byte("participant")) || bytes.Contains(summary,[]byte("provider")){
                t.Fatal("incorrect or identifying consensus")
            }
        }
        consensus(1)
        check("fixed",1,viewer,scope,day,slot,"primary")
        check("fixed",1,viewer,scope,day,0,"reserve")
        check("mobile",1,viewer,scope,day,slot+1,"reserve")
        check("regional",1,viewer,scope,day,slot+2,"primary")
        check("fixed",1,users[0],scope,day,slot,"local")
        check("mobile",1,viewer,scope,day,slot,"local")
        check("fixed",2,viewer,scope,day,slot,"local")
        check("fixed",1,viewer,digest("other policy"),day,slot,"local")
        check("fixed",1,viewer,scope,day+4,0,"local")
        for i:=0;i<3;i++ {
            _,err:=tx.ExecContext(ctx,"UPDATE rx_isp_votes SET vote=-1 WHERE participant=$1 AND slot=$2",users[i],slot)
            must(t,err)
        }
        consensus(0)
        check("fixed",1,viewer,scope,day,slot,"local")
        _,err:=tx.ExecContext(ctx,"DELETE FROM rx_isp_consent WHERE participant=$1",users[0])
        must(t,err)
        check("regional",1,viewer,scope,day,slot+2,"local")
        return nil
    }))
    must(t,s.PurgeISPVotes(ctx,time.Unix(day*86400,0)))
    var n int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_isp_votes WHERE scope=$1 AND day_no<$2",scope,day-13).Scan(&n))
    if n!=0 {t.Fatal("expired votes retained")}
}

func TestISPConsentWithSignedDelivery(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    dir:=t.TempDir()
    must(t,exec.Command("bash","../../../lab/pki.sh",dir).Run())
    cert,err:=tls.LoadX509KeyPair(filepath.Join(dir,"client/leaf.pem"),filepath.Join(dir,"client/key.pem"))
    must(t,err)
    leaf,err:=x509.ParseCertificate(cert.Certificate[0]);must(t,err)
    data,err:=os.ReadFile(filepath.Join(dir,"server/trust.der"));must(t,err)
    ca,err:=x509.ParseCertificate(data);must(t,err)
    pool:=x509.NewCertPool();pool.AddCert(ca)
    root,key,err:=ed25519.GenerateKey(nil);must(t,err)
    _,signer,err:=ed25519.GenerateKey(nil);must(t,err)
    q:=catalog.Request{Game:"isp-title",Region:"ci",Category:"gameplay",Transport:"adaptive",
        Peer:catalog.Fingerprint(leaf.Raw),Application:catalog.Fingerprint([]byte("fixture-game"))}
    policy:=catalog.Catalog{Version:1,Expires:time.Now().Unix()+3600,Rules:[]catalog.Rule{{
        Game:q.Game,Region:q.Region,Category:q.Category,Transport:q.Transport,Application:q.Application,
        Pair:"isp-pair",Target:netip.MustParseAddrPort("192.0.2.3:49000")}}}
    raw,err:=json.Marshal(policy);must(t,err)
    raw=append(raw,ed25519.Sign(key,append([]byte(catalog.Domain),raw...))...)
    must(t,s.initializeCatalog(ctx,root,policy,raw))
    s.issuer=&issuer{signer:signer,root:root,revision:1,delivery:map[[32]byte]catalog.Request{catalog.Fingerprint([]byte("isp-relay")):q}}
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{return s.issuer.pin(ctx,tx)}))
    pass:=token()
    _,err=s.register(ctx,"isp-player",pass,"",false);must(t,err)
    session,err:=s.login(ctx,"isp-player",pass);must(t,err)
    var owner int64
    must(t,s.db.QueryRowContext(ctx,"UPDATE rx_accounts SET active_until=now()+interval '10 minutes' WHERE handle='isp-player' RETURNING id").Scan(&owner))
    _,err=s.db.ExecContext(ctx,"INSERT INTO rx_devices(fingerprint,account) VALUES($1,$2)",q.Peer[:],owner);must(t,err)
    admission,err:=s.admit(ctx,session,leaf,request{Game:q.Game,Region:q.Region,Category:q.Category,Transport:q.Transport,Application:hex.EncodeToString(q.Application[:])})
    must(t,err)
    srv:=httptest.NewUnstartedServer(s.Handler())
    srv.TLS=&tls.Config{MinVersion:tls.VersionTLS13,ClientAuth:tls.VerifyClientCertIfGiven,ClientCAs:pool}
    srv.StartTLS();defer srv.Close()
    client:=srv.Client()
    transport:=client.Transport.(*http.Transport).Clone()
    transport.TLSClientConfig.Certificates=[]tls.Certificate{cert}
    defer transport.CloseIdleConnections()
    device:=&http.Client{Transport:transport}
    call:=func(c *http.Client,op string,p any,status int)[]byte{
        t.Helper()
        body,e:=json.Marshal(p);must(t,e)
        req,e:=http.NewRequestWithContext(ctx,"POST",srv.URL+"/v1/isp/"+op,bytes.NewReader(body));must(t,e)
        req.Header.Set("X-RouterX","1")
        req.Header.Set("Content-Type","application/json")
        req.AddCookie(&http.Cookie{Name:cookie,Value:session})
        res,e:=c.Do(req);must(t,e)
        defer res.Body.Close()
        b,e:=io.ReadAll(res.Body);must(t,e)
        if res.StatusCode!=status || res.Header.Get("Cache-Control")!="no-store" {t.Fatalf("%s got %d want %d",op,res.StatusCode,status)}
        return b
    }
    p:=ispRequest{Access:"fixed",Provider:1,Lease:admission.Lease.ID}
    call(device,"advice",p,403)
    call(client,"enable",struct{}{},400)
    call(client,"enable",json.RawMessage(`{"Consent":false,"consent":true}`),400)
    call(device,"advice",p,403)
    call(client,"enable",map[string]bool{"Consent":true},200)
    call(client,"advice",p,403)
    call(device,"sample",map[string]string{"Address":"invalid"},400)
    bad:=p;bad.Lease=token()
    call(device,"advice",bad,403)
    var advice ispAdvice
    must(t,json.Unmarshal(call(device,"advice",p,200),&advice))
    if advice.Route!="local" || advice.Participants!="" {t.Fatal("sparse cohort disclosed")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_isp_consent SET enabled_at=now()-interval '5 seconds' WHERE account=$1",owner);must(t,err)
    zero:=0
    p.Report=&ispReport{time.Now().Unix()-61,ispQuality{20,30,40,&zero,&zero},ispQuality{20,80,95,&zero,&zero}}
    call(device,"sample",p,403)
    p.Report.End=time.Now().Unix()
    call(device,"sample",p,200)
    p.Report.Primary,p.Report.Reserve=p.Report.Reserve,p.Report.Primary
    call(device,"sample",p,200)
    var participant string
    must(t,s.db.QueryRowContext(ctx,"SELECT participant::text FROM rx_isp_consent WHERE account=$1",owner).Scan(&participant))
    count:=func(want int) {
        t.Helper()
        var n,total int
        must(t,s.db.QueryRowContext(ctx,"SELECT count(*),coalesce(sum(vote),0) FROM rx_isp_votes WHERE participant=$1",participant).Scan(&n,&total))
        if n!=want || total!=want {t.Fatalf("retained votes %d direction sum %d",n,total)}
    }
    count(1)
    for range 3{if !s.telemetry.votes.enter(3){t.Fatal("unexpected admission")}}
    call(device,"sample",p,429)
    call(client,"disable",struct{}{},200)
    for range 3{s.telemetry.votes.leave()}
    count(0)
    call(device,"sample",p,403)
    call(client,"enable",map[string]bool{"Consent":true},200)
    var renewed string
    must(t,s.db.QueryRowContext(ctx,"SELECT participant::text FROM rx_isp_consent WHERE account=$1",owner).Scan(&renewed))
    if renewed==participant {t.Fatal("old contribution identity reused")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_devices SET revoked=true WHERE fingerprint=$1",q.Peer[:]);must(t,err)
    call(device,"sample",p,403)
    call(client,"erase",struct{}{},200)
    var consent bool
    must(t,s.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT FROM rx_isp_consent WHERE account=$1)",owner).Scan(&consent))
    if consent {t.Fatal("consent survived erasure")}
}
