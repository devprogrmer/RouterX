package platform
import (
 "bytes"
 "crypto/ed25519"
 "crypto/tls"
 "crypto/x509"
 "encoding/hex"
 "encoding/json"
 "fmt"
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
func TestNativeAdmission(t *testing.T){
 s:=database(t)
 ctx:=t.Context()
 secret:=token()
 _,err:=s.register(ctx,"native-player",secret,"",false)
 must(t,err)
 session,err:=s.login(ctx,"native-player",secret)
 must(t,err)
 dir:=t.TempDir()
 must(t,exec.Command("bash","../../../lab/pki.sh",dir).Run())
 read:=func(name string)[]byte{data,err:=os.ReadFile(filepath.Join(dir,name));must(t,err);return data}
 cert,err:=tls.LoadX509KeyPair(filepath.Join(dir,"client/leaf.pem"),filepath.Join(dir,"client/key.pem"));must(t,err)
 ca,err:=x509.ParseCertificate(read("server/trust.der"));must(t,err)
 pool:=x509.NewCertPool();pool.AddCert(ca)
 pub,key,err:=ed25519.GenerateKey(nil);must(t,err)
 verify,issuer,err:=ed25519.GenerateKey(nil);must(t,err)
 application:=catalog.Fingerprint([]byte("approved"))
 rule:=catalog.Rule{Game:"match",Region:"ci",Category:"gameplay",Transport:"udp",Application:application,Target:netip.MustParseAddrPort("192.0.2.1:49100")}
 adaptive:=rule
 adaptive.Transport="adaptive"
 adaptive.Pair="test-pair"
 policy,err:=json.Marshal(catalog.Catalog{Version:3,Expires:time.Now().Unix()+3600,Rules:[]catalog.Rule{rule,adaptive}});must(t,err)
 policy=append(policy,ed25519.Sign(key,append([]byte(catalog.Domain),policy...))...)
 for name,data:=range map[string][]byte{"catalog.signed":policy,"catalog.pub":pub,"issuer.seed":issuer.Seed(),"catalog.version":[]byte("3")}{
 must(t,os.WriteFile(filepath.Join(dir,name),data,0600))
 }
 must(t,s.ConfigureCatalog(dir))
 srv:=httptest.NewUnstartedServer(s.Handler())
 srv.TLS=&tls.Config{MinVersion:tls.VersionTLS13,ClientAuth:tls.RequireAndVerifyClientCert,ClientCAs:pool}
 srv.StartTLS();defer srv.Close()
 client:=srv.Client()
 client.Transport.(*http.Transport).TLSClientConfig.Certificates=[]tls.Certificate{cert}
 call:=func(op string,p request,code int)Admission{
 t.Helper()
 buf,err:=json.Marshal(p);must(t,err)
 req,err:=http.NewRequest("POST",srv.URL+"/v1/"+op,bytes.NewReader(buf));must(t,err)
 req.Header.Set("X-RouterX","1")
 req.Header.Set("Content-Type","application/json")
 req.AddCookie(&http.Cookie{Name:cookie,Value:session})
 resp,err:=client.Do(req);must(t,err);defer resp.Body.Close()
 if resp.StatusCode!=code{t.Fatalf("%s returned %d expected %d",op,resp.StatusCode,code)}
 var v Admission
 if op=="admission" && code==200{must(t,json.NewDecoder(resp.Body).Decode(&v))}
 return v
 }
 call("device",request{Device:token()},403)
 call("device",request{},200)
 q:=request{Game:rule.Game,Region:rule.Region,Category:rule.Category,Transport:rule.Transport,Application:hex.EncodeToString(application[:])}
 call("admission",q,403)
 _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET active_until=now()+interval '60 seconds' WHERE handle='native-player'")
 must(t,err)
 wrong:=q;wrong.Category="download"
 call("admission",wrong,403)
 reply:=call("admission",q,200)
 if len(reply.Grant)<=96 || reply.Revision!=3{t.Fatal("missing proof")}
 data:=reply.Grant[:len(reply.Grant)-64]
 fingerprint:=catalog.Fingerprint(cert.Certificate[0])
 if !bytes.Equal(data[:32],fingerprint[:]) || !ed25519.Verify(verify,data,reply.Grant[len(data):]) ||
 string(data[32:])!=fmt.Sprintf("routerx/game/1 udp 192.0.2.1:49100 %d",reply.Lease.Until.Unix()){
 t.Fatal("incorrect peer, grant duration, signature or scope")
 }
 call("admission",q,403)

 // Free the previously reserved seat and issue through the same mTLS API.
 _,err=s.db.ExecContext(ctx,"DELETE FROM rx_leases WHERE id=$1",reply.Lease.ID)
 must(t,err)
 var rev int64
 must(t,s.db.QueryRowContext(ctx,"INSERT INTO rx_weights(actor,pair,weight,source,confidence) SELECT id,'test-pair',65,'local',92 FROM rx_accounts WHERE handle='native-player' RETURNING revision").Scan(&rev))
 q.Transport="adaptive"
 weighted:=call("admission",q,200)
 assertPolicy:=func(a Admission, want string){
  t.Helper()
  if len(a.Grant)<96{t.Fatal("missing policy")}
  body:=a.Grant[:len(a.Grant)-64]
  if !ed25519.Verify(verify,body,a.Grant[len(body):]) || string(body[32:])!=want{t.Fatal("wrong signed adaptive policy")}
 }
 assertPolicy(weighted,fmt.Sprintf("routerx/game/2 adaptive 192.0.2.1:49100 %d 65 %d",weighted.Lease.Until.Unix(),rev))
 _,err=s.db.ExecContext(ctx,"UPDATE rx_weights SET at=now()-interval '10 minutes' WHERE pair='test-pair'")
 must(t,err)
 _,err=s.db.ExecContext(ctx,"DELETE FROM rx_leases WHERE id=$1",weighted.Lease.ID)
 must(t,err)
 stale:=call("admission",q,200)
 assertPolicy(stale,fmt.Sprintf("routerx/game/1 adaptive 192.0.2.1:49100 %d",stale.Lease.Until.Unix()))
}
