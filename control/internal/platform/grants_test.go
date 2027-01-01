package platform
import (
 "bytes"
 "crypto/ed25519"
 "database/sql"
 "crypto/tls"
 "crypto/x509"
 "encoding/hex"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "net/netip"
 "os"
 "os/exec"
 "path/filepath"
 "sync"
 "testing"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/catalog"
 "github.com/devprogrmer/RouterX/control/internal/transport"
)

func TestAutomaticTransport(t *testing.T) {
 pub,key,err:=ed25519.GenerateKey(nil)
 must(t,err)
 now:=time.Unix(100,0)
 app:=catalog.Fingerprint([]byte("build"))
 var rules []catalog.Rule
 for i,category:=range []string{"gameplay","authentication","matchmaking","voice"} {
  rules=append(rules,catalog.Rule{Game:"match",Region:"ci",Category:category,Application:app,
   Transport:[]string{"udp","tls","tcp","dtls"}[i],Target:netip.MustParseAddrPort(fmt.Sprintf("192.0.2.1:%d",49100+i))})
 }
 raw,err:=json.Marshal(catalog.Catalog{Version:8,Expires:200,Rules:rules})
 must(t,err)
 raw=append(raw,ed25519.Sign(key,append([]byte(catalog.Domain),raw...))...)
 p:=request{Revision:8,MinimumTransportVersion:1,Capabilities:[]string{"quic-datagram/1","tls-stream/1","quic-stream/1","dtls13-datagram/1"}}
 q:=catalog.Request{Game:"match",Region:"ci",Application:app,Peer:catalog.Fingerprint([]byte("device")),Transport:"auto"}
 for _,rule:=range rules {
  t.Run(rule.Category,func(t *testing.T){
   scope:=q
   scope.Category=rule.Category
   mode:=automaticTransport(raw,pub,8,scope,p,now)
   if mode!=rule.Transport {t.Fatalf("mode %q",mode)}
   scope.Transport=mode
   grant,e:=catalog.Issue(raw,pub,key,8,scope,now)
   must(t,e)
   if !catalog.VerifyDelivery(grant,pub,q.Peer,mode,now) ||
    string(grant[32:len(grant)-64])!=fmt.Sprintf("routerx/game/1 %s %s 200",mode,rule.Target){
    t.Fatal("wrong signed destination")
   }
  })
 }
 q.Category="gameplay"
 reject:=func(data []byte,scope catalog.Request,input request,at time.Time){
  t.Helper()
  if automaticTransport(data,pub,8,scope,input,at)!="" {t.Fatal("unexpected automatic selection")}
 }
 reject(raw,q,p,time.Unix(200,0))
 wrong:=q;wrong.Region="other";reject(raw,wrong,p,now)
 wrong=q;wrong.Application[0]^=1;reject(raw,wrong,p,now)
 wrong=q;wrong.Game="other";reject(raw,wrong,p,now)
 wrong=q;wrong.Category="download";reject(raw,wrong,p,now)
 bad:=p;bad.Revision=7;reject(raw,q,bad,now)
 bad=p;bad.MinimumTransportVersion=0;reject(raw,q,bad,now)
 bad=p;bad.MinimumTransportVersion=2;reject(raw,q,bad,now)
 bad=p;bad.Capabilities=[]string{transport.Profile("udp"),transport.Profile("udp")};reject(raw,q,bad,now)
 bad=p;bad.Capabilities=nil;reject(raw,q,bad,now)
 bad=p;bad.Target=42;reject(raw,q,bad,now)
 raw[len(raw)-1]^=1
 reject(raw,q,p,now)
}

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
 wrong=q
 wrong.Capabilities=[]string{"tls-stream/1"}
 call("admission",wrong,403)
 wrong.Capabilities=[]string{"quic-datagram/1"}
 wrong.MinimumTransportVersion=2
 call("admission",wrong,403)
 q.Capabilities=[]string{"quic-datagram/1","future/2"}
 q.MinimumTransportVersion=1
 ambiguous:=q
 ambiguous.Transport="auto"
 ambiguous.Revision=3
 ambiguous.Capabilities=[]string{"quic-datagram/1","adaptive-datagram/1"}
 call("admission",ambiguous,403)
 reply:=call("admission",q,200)
 if reply.Profile!="quic-datagram/1"{t.Fatal("negotiated profile missing")}
 q.Capabilities=nil
 q.MinimumTransportVersion=0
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
 unbound:=call("admission",q,200)
 if len(unbound.Grant)<96 || !bytes.HasPrefix(unbound.Grant[32:],[]byte("routerx/game/1 adaptive ")) {t.Fatal("unbound weight issued")}
 _,err=s.db.ExecContext(ctx,"DELETE FROM rx_leases WHERE id=$1",unbound.Lease.ID)
 must(t,err)
 _,err=s.db.ExecContext(ctx,"UPDATE rx_weights SET controller_policy=$1 WHERE revision=$2",digest(string(policy)),rev)
 must(t,err)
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

 // Create an independent test operator in the disposable database. Do not
 // depend on test order or a bootstrap administrator from another case.
 operatorPass:=token()
 _,err=s.register(ctx,"catalog-operator",operatorPass,"",false)
 must(t,err)
 _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle='catalog-operator'")
 must(t,err)
 defer s.db.Exec("UPDATE rx_accounts SET role='player' WHERE handle='catalog-operator'")
 admin,err:=s.login(ctx,"catalog-operator",operatorPass)
 if err==nil{qualifyFixtureSession(t,s,admin,"")}
 must(t,err)
 sign:=func(version uint64,until int64,rules ...catalog.Rule)[]byte{
  body,e:=json.Marshal(catalog.Catalog{Version:version,Expires:until,Rules:rules})
  must(t,e)
  return append(body,ed25519.Sign(key,append([]byte(catalog.Domain),body...))...)
 }
 replacement:=rule
 replacement.Target=netip.MustParseAddrPort("192.0.2.2:49200")
 until:=time.Now().Unix()+3600
 latest:=sign(4,until,replacement)
 if s.publishCatalog(ctx,session,latest,3)==nil{t.Fatal("player published")}
 altered:=bytes.Clone(latest)
 altered[len(altered)-1]^=1
 for _,bad:=range [][]byte{policy,altered,sign(4,until,rule,replacement),sign(4,1,rule)}{
  if s.publishCatalog(ctx,admin,bad,3)==nil{t.Fatal("invalid catalog published")}
 }
 review,err:=s.reviewCatalog(ctx,admin,latest)
 must(t,err)
 if review.Current!="3" || review.Next!="4" || review.Added!=1 || review.Removed!=2 || review.Rules!=1 || review.Games!=1{t.Fatal("incorrect rule comparison")}
 if _,err:=s.reviewCatalog(ctx,session,latest);err==nil{t.Fatal("player read operator preview")}
 results:=make(chan error,2)
 for range 2{go func(){results<-s.publishCatalog(ctx,admin,latest,3)}()}
 if (<-results==nil)==(<-results==nil){t.Fatal("expected one successful concurrent publication")}
 if s.publishCatalog(ctx,admin,sign(4,until,rule),3)==nil || s.publishCatalog(ctx,admin,policy,3)==nil{t.Fatal("accepted conflicting or older catalog")}
 if s.publishCatalog(ctx,admin,sign(5,until,rule),3)==nil{t.Fatal("stale preview replaced newer rules")}
 var count int
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_events WHERE kind='catalog_revision_4'").Scan(&count))
 if count!=1{t.Fatal("expected exactly one audit event")}
 restarted:=&Store{db:s.db}
 must(t,restarted.ConfigureCatalog(dir))
 _,err=s.db.ExecContext(ctx,"DELETE FROM rx_leases WHERE id=$1",stale.Lease.ID)
 must(t,err)
 call("admission",q,403)
 q.Transport="udp"
 automatic:=q
 automatic.Transport="auto"
 automatic.Revision=3
 automatic.MinimumTransportVersion=1
 automatic.Capabilities=[]string{"quic-datagram/1","adaptive-datagram/1"}
 call("admission",automatic,403) // stale after publication
 automatic.Revision=4
 selected:=call("admission",automatic,200)
 if selected.Profile!="quic-datagram/1" || selected.Revision!=4{t.Fatal("wrong automatic profile")}
 assertPolicy(selected,fmt.Sprintf("routerx/game/1 udp 192.0.2.2:49200 %d",selected.Lease.Until.Unix()))
 _,err=s.db.ExecContext(ctx,"DELETE FROM rx_leases WHERE id=$1",selected.Lease.ID)
 must(t,err)
 updated:=call("admission",q,200)
 if updated.Revision!=4{t.Fatal("new admission used old revision")}
 assertPolicy(updated,fmt.Sprintf("routerx/game/1 udp 192.0.2.2:49200 %d",updated.Lease.Until.Unix()))

 // One player with one seat can reserve a gameplay and voice pair. A
 // partial route must roll back both the lease and the first queued grant.
 _,err=s.db.ExecContext(ctx,"DELETE FROM rx_leases WHERE id=$1",updated.Lease.ID)
 must(t,err)
 voice:=rule
 voice.Category="voice"
 must(t,s.publishCatalog(ctx,admin,sign(5,until,replacement,voice),4))
 gameplayID:=fmt.Sprintf("%x",catalog.Fingerprint([]byte("game-relay")))
 voiceID:=fmt.Sprintf("%x",catalog.Fingerprint([]byte("voice-relay")))
 mainBinding:=deliveryRule{Relay:gameplayID,Device:fmt.Sprintf("%x",fingerprint),
  Application:q.Application,Game:q.Game,Region:q.Region,Category:"gameplay",Transport:"udp"}
 extraBinding:=mainBinding
 extraBinding.Relay=voiceID
 extraBinding.Category="voice"
 mainRoute:=mobileRoute{Relay:gameplayID,Package:"net.routerx.probe",Endpoint:"192.0.2.3:49101",Name:"relay.routerx.test"}
 extraRoute:=mainRoute
 extraRoute.Relay=voiceID
 extraRoute.Endpoint="192.0.2.4:49101"
 writeJSON:=func(name string,v any){
  data,e:=json.Marshal(v);must(t,e)
  must(t,os.WriteFile(filepath.Join(dir,name),data,0600))
 }
 writeJSON("delivery.json",[]deliveryRule{mainBinding,extraBinding})
 writeJSON("mobile.json",[]mobileRoute{mainRoute})
 pin,mobileKey,err:=ed25519.GenerateKey(nil);must(t,err)
 must(t,os.WriteFile(filepath.Join(dir,"mobile.seed"),mobileKey.Seed(),0600))
 must(t,os.WriteFile(filepath.Join(dir,"mobile.pub"),verify,0600))
 if restarted.ConfigureCatalog(dir)==nil{t.Fatal("untrusted mobile signing key")}
 must(t,os.WriteFile(filepath.Join(dir,"mobile.pub"),pin,0600))
 must(t,restarted.ConfigureCatalog(dir))
 leaf,err:=x509.ParseCertificate(cert.Certificate[0]);must(t,err)
 q.Android=true
 q.SecondCategory="voice"
 refuse:=func(r request){
  t.Helper()
  if _,e:=restarted.admit(ctx,session,leaf,r);e==nil{t.Fatal("accepted incomplete mobile scope")}
  var n int
  must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_leases WHERE device=$1",fingerprint[:]).Scan(&n))
  if n!=0{t.Fatal("rejected admission retained seat")}
 }
 refuse(q)
 writeJSON("mobile.json",[]mobileRoute{mainRoute,extraRoute})
 must(t,restarted.ConfigureCatalog(dir))
 invalid:=q;invalid.Android=false;refuse(invalid)
 invalid=q;invalid.SecondCategory="gameplay";refuse(invalid)
 invalid=q;invalid.SecondCategory="authentication";refuse(invalid)
 mobileAuto:=q
 mobileAuto.Transport="auto"
 mobileAuto.MinimumTransportVersion=1
 mobileAuto.Revision=5
 mobileAuto.Capabilities=[]string{"quic-stream/1"}
 refuse(mobileAuto)
 mobileAuto.Capabilities=[]string{"quic-datagram/1"}
 mobilePair,e:=restarted.admit(ctx,session,leaf,mobileAuto)
 must(t,e)
 if mobilePair.Profile!="quic-datagram/1" || len(mobilePair.Mobile)<=64 || len(mobilePair.SecondGrant)<=96{t.Fatal("automatic mobile pair missing")}
 _,err=s.db.ExecContext(ctx,"DELETE FROM rx_leases WHERE id=$1",mobilePair.Lease.ID)
 must(t,err)
 fleet:=startFleet(t,s)
 mainBinding.Fabric=&fabricRoute{Authority:hex.EncodeToString(fleet.root),Ingress:"entry"}
 writeJSON("delivery.json",[]deliveryRule{mainBinding,extraBinding})
 must(t,restarted.ConfigureCatalog(dir))
 refuse(q) // missing current telemetry must roll back the seat
 fleet.healthy(t)
 combined,err:=restarted.admit(ctx,session,leaf,q);must(t,err)
 if combined.Revision!=5 || len(combined.Mobile)<=64 || len(combined.SecondGrant)<=96{t.Fatal("missing dual assignment")}
 assertPolicy(combined,fmt.Sprintf("routerx/game/1 udp 192.0.2.2:49200 %d",combined.Lease.Until.Unix()))
 assertPolicy(Admission{Grant:combined.SecondGrant},fmt.Sprintf("routerx/game/1 udp 192.0.2.1:49100 %d",combined.Lease.Until.Unix()))
 body:=combined.Mobile[:len(combined.Mobile)-64]
 if !ed25519.Verify(pin,body,combined.Mobile[len(body):]) ||
  string(body)!=fmt.Sprintf("routerx/android/2 net.routerx.probe %s 192.0.2.2:49200,192.0.2.1:49100 192.0.2.3:49101,192.0.2.4:49101 relay.routerx.test %d",q.Application,combined.Lease.Until.Unix()){
  t.Fatal("incorrect paired profile")
 }
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_grant_delivery WHERE lease=$1",combined.Lease.ID).Scan(&count))
 if count!=2{t.Fatal("missing paired grant")}
 if _,err=restarted.admit(ctx,session,leaf,q);err==nil{t.Fatal("seat limit ignored")}

 // Exercise each assignment separately after the tested TLS trust boundary.
 // Neither relay chooses a device or a target in the request.
 fetch:=func(id string,expect []byte){
  t.Helper()
  cert:=&x509.Certificate{Raw:[]byte(id)}
  req:=httptest.NewRequest(http.MethodGet,"https://platform.invalid/v1/relay-grant",nil)
  req.TLS=&tls.ConnectionState{VerifiedChains:[][]*x509.Certificate{{cert}},PeerCertificates:[]*x509.Certificate{cert}}
  recorder:=httptest.NewRecorder()
  restarted.deliverGrant(recorder,req)
  code:=http.StatusOK
  if expect==nil{code=http.StatusForbidden}
  if recorder.Code!=code || !bytes.Equal(recorder.Body.Bytes(),expect) || recorder.Header().Get("Cache-Control")!="no-store"{
   t.Fatal("incorrect relay assignment or withdrawal")
  }
 }
 checkPair:=func(first,second []byte){
  t.Helper()
  fetch("game-relay",first)
  fetch("voice-relay",second)
 }
 mobileFetch:=func(want *Admission){
  t.Helper()
  req:=httptest.NewRequest(http.MethodGet,"https://platform.invalid/v1/mobile-profile",nil)
  req.TLS=&tls.ConnectionState{VerifiedChains:[][]*x509.Certificate{{leaf}},PeerCertificates:[]*x509.Certificate{leaf}}
  recorder:=httptest.NewRecorder()
  restarted.deliverMobile(recorder,req)
  if recorder.Header().Get("Cache-Control")!="no-store"{t.Fatal("cacheable profile")}
  if want==nil{
   if recorder.Code!=204 || recorder.Body.Len()!=0{t.Fatal("mobile withdrawal failed")}
   return
  }
  if recorder.Header().Get("ETag")!=`"`+hex.EncodeToString(digest(want.Lease.ID))+`"`{t.Fatal("incorrect reservation tag")}
  expected:=[]byte("RXM1")
  for _,part:=range [][]byte{want.Mobile,want.Grant,want.SecondGrant}{expected=binary.BigEndian.AppendUint16(expected,uint16(len(part)))}
  for _,part:=range [][]byte{want.Mobile,want.Grant,want.SecondGrant}{expected=append(expected,part...)}
  if recorder.Code!=200 || !bytes.Equal(recorder.Body.Bytes(),expected){t.Fatal("incorrect mobile profile")}
 }
 mobileFetch(&combined)
 fetch("unknown",nil)
 checkPair(combined.Grant,combined.SecondGrant)
 for _,change:=range []string{
  "UPDATE rx_devices SET revoked=$1 WHERE fingerprint=$2",
  "UPDATE rx_accounts SET blocked=$1 WHERE id=(SELECT account FROM rx_devices WHERE fingerprint=$2)",
 }{
  _,err=s.db.ExecContext(ctx,change,true,fingerprint[:]);must(t,err)
  checkPair(nil,nil)
 mobileFetch(nil)
  _,err=s.db.ExecContext(ctx,change,false,fingerprint[:]);must(t,err)
  checkPair(combined.Grant,combined.SecondGrant)
 }
 var subject int64
 must(t,s.db.QueryRowContext(ctx,"SELECT account FROM rx_leases WHERE id=$1",combined.Lease.ID).Scan(&subject))
 release:=func(who string,adminMode bool,ref string,accountID int64)error{
    return restarted.authorized(ctx,who,adminMode,func(tx *sql.Tx,actor account)error{
      return endPlay(ctx,tx,actor,request{Target:accountID,Reservation:ref},adminMode)
    })
 }
 firstID:=hex.EncodeToString(digest(combined.Lease.ID))
 fleet.req.Members[1].Node.State="drain"
 fleet.step(t,true)
 // The old delivery must remain available, while new reservations are fenced.
 checkPair(combined.Grant,combined.SecondGrant)
 if err=s.transaction(ctx,func(tx *sql.Tx)error{
   return reserveFabric(ctx,tx,*mainBinding.Fabric,combined.Lease.ID)
 });err==nil{t.Fatal("paused authority admitted a reservation")}
 if release(session,true,firstID,subject)==nil || release(admin,false,firstID,subject)==nil ||
    release(session,false,firstID,subject+1)==nil || release(session,false,combined.Lease.ID,subject)==nil{t.Fatal("incorrect release authority")}
 checkPair(combined.Grant,combined.SecondGrant)
 must(t,release(session,false,firstID,subject))
 fleet.step(t,false)
 if len(fleet.plan.Edges)!=1 || fleet.plan.Edges[0].To!="exit-b"{t.Fatal("maintenance did not move released path")}
 fleet.healthy(t)
 fleet.req.Members=append(fleet.req.Members[:1],fleet.req.Members[2:]...)
 fleet.step(t,false)
 if len(fleet.plan.Nodes)!=2{t.Fatal("drained exit not removed")}
 fleet.healthy(t)
 checkPair(nil,nil)
 mobileFetch(nil)
 nextSeat,e:=restarted.admit(ctx,session,leaf,q);must(t,e)
 if release(session,false,firstID,subject)==nil{t.Fatal("stale reservation accepted")}
 checkPair(nextSeat.Grant,nextSeat.SecondGrant)
 mobileFetch(&nextSeat)
 must(t,release(admin,true,hex.EncodeToString(digest(nextSeat.Lease.ID)),subject))
 checkPair(nil,nil)
 mobileFetch(nil)
 lastSeat,e:=restarted.admit(ctx,session,leaf,q);must(t,e)
 checkPair(lastSeat.Grant,lastSeat.SecondGrant)
 mobileFetch(&lastSeat)
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_events WHERE subject=$1 AND kind IN ('reservation_ended','operator_ended_reservation')",subject).Scan(&count))
 if count!=2{t.Fatal("reservation release audit mismatch")}
 endMobile:=func(cert *x509.Certificate,tags []string,origin string,want int){
    t.Helper()
    req:=httptest.NewRequest(http.MethodDelete,"https://platform.invalid/v1/mobile-profile",nil)
    if cert!=nil{
        req.TLS=&tls.ConnectionState{VerifiedChains:[][]*x509.Certificate{{cert}},PeerCertificates:[]*x509.Certificate{cert}}
    }
    req.Header.Set("X-RouterX","1")
    if origin!=""{req.Header.Set("Origin",origin)}
    if origin=="empty"{req.Header.Set("Origin","")}
    for _,v:=range tags{req.Header.Add("If-Match",v)}
    rec:=httptest.NewRecorder()
    restarted.Handler().ServeHTTP(rec,req)
    if rec.Code!=want || rec.Body.Len()!=0 || rec.Header().Get("Cache-Control")!="no-store"{
        t.Fatalf("unexpected device release status %d, want %d",rec.Code,want)
    }
 }
 tag:=`"`+hex.EncodeToString(digest(lastSeat.Lease.ID))+`"`
 endMobile(nil,[]string{tag},"",403)
 endMobile(leaf,nil,"",403)
 endMobile(leaf,[]string{"*"},"",403)
 endMobile(leaf,[]string{tag,tag},"",403)
 endMobile(leaf,[]string{tag},"empty",403)
 endMobile(leaf,[]string{tag},"https://other.invalid",403)
 endMobile(&x509.Certificate{Raw:[]byte("game-relay")},[]string{tag},"",403)
 endMobile(&x509.Certificate{Raw:[]byte("other-player")},[]string{tag},"",412)
 endMobile(leaf,[]string{`"`+firstID+`"`},"",412)
 checkPair(lastSeat.Grant,lastSeat.SecondGrant)
 endMobile(leaf,[]string{tag},"",204)
 endMobile(leaf,[]string{tag},"",412)
 checkPair(nil,nil)
 mobileFetch(nil)
 fresh,e:=restarted.admit(ctx,session,leaf,q);must(t,e)
 endMobile(leaf,[]string{tag},"",412)
 checkPair(fresh.Grant,fresh.SecondGrant)
 mobileFetch(&fresh)
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_events WHERE subject=$1 AND kind='mobile_seat_released'",subject).Scan(&count))
 if count!=1{t.Fatal("mobile release audit mismatch")}
 permission:=func(who,op,id string)error{
    return restarted.authorized(ctx,who,false,func(tx *sql.Tx,a account)error{
        _,e:=restarted.execute(ctx,tx,a,op,request{Device:id},who)
        return e
    })
 }
 var selections,offers []string
 start:=func(cert *x509.Certificate,method string,want int,tags ...string)string{
    t.Helper()
    r:=httptest.NewRequest(method,"https://platform.invalid/v1/mobile-start",nil)
    if cert!=nil {r.TLS=&tls.ConnectionState{VerifiedChains:[][]*x509.Certificate{{cert}},PeerCertificates:[]*x509.Certificate{cert}}}
    r.Header.Set("X-RouterX","1")
    for _,selection:=range selections{r.Header.Add("X-RouterX-Selection",selection)}
    for _,offer:=range offers{r.Header.Add("X-RouterX-Profile",offer)}
    for _,v:=range tags{r.Header.Add("If-Match",v)}
    rec:=httptest.NewRecorder()
    restarted.Handler().ServeHTTP(rec,r)
    if rec.Code!=want || rec.Header().Get("Cache-Control")!="no-store" {t.Fatalf("start %d, want %d",rec.Code,want)}
    if want<300 && len(offers)>0 && rec.Header().Get("X-RouterX-Profile")!="quic-datagram/1"{t.Fatal("missing negotiated profile")}
    if want!=200 {
        if rec.Body.Len()!=0 {t.Fatal("unexpected response")}
        return ""
    }
    var choices []mobileChoice
    must(t,json.Unmarshal(rec.Body.Bytes(),&choices))
    if len(choices)!=1 || choices[0].Game!=q.Game || choices[0].Region!=q.Region || !choices[0].Voice ||
        choices[0].Signer!=q.Application || choices[0].Package!=mainRoute.Package ||
        bytes.Contains(rec.Body.Bytes(),[]byte("192.0.2.")){t.Fatal("incorrect mobile choices")}
    return fmt.Sprintf("%q",choices[0].ID)
 }
 id:=mainBinding.Device
 const allow="allow-mobile-start"
 start(leaf,"GET",403)
 if permission(admin,allow,id)==nil || permission(session,allow,voiceID)==nil {t.Fatal("invalid device approval")}
 temporary,e:=s.login(ctx,"native-player",secret);must(t,e)
 must(t,permission(temporary,allow,id))
 old:=start(leaf,"GET",200)
 must(t,permission(temporary,"logout",""))
 start(leaf,"GET",403)
 must(t,permission(session,allow,id))
 if permission(session,allow,id)==nil{t.Fatal("replaced active approval")}
 start(nil,"GET",403)
 start(&x509.Certificate{Raw:[]byte("game-relay")},"GET",403)
 start(&x509.Certificate{Raw:[]byte("other-player")},"GET",403)
 cancelled:=start(leaf,"GET",200)
 must(t,permission(session,"cancel-mobile-start",id))
 start(leaf,"GET",403)
 must(t,permission(session,allow,id))
 expired:=start(leaf,"GET",200)
 _,err=s.db.ExecContext(ctx,"UPDATE rx_mobile_starts SET expires=clock_timestamp() WHERE device=$1",fingerprint[:]);must(t,err)
 start(leaf,"GET",403)
 must(t,permission(session,allow,id))
 current:=start(leaf,"GET",200)
 start(leaf,"POST",403,current)
 checkPair(fresh.Grant,fresh.SecondGrant)
 must(t,release(session,false,hex.EncodeToString(digest(fresh.Lease.ID)),subject))
 for _,staleID:=range []string{"*",old,cancelled,expired}{start(leaf,"POST",403,staleID)}
 start(leaf,"POST",403,current,current)
 start(leaf,"POST",403)
 mobileFetch(nil)
 for _,invalid:=range [][]string{{"quic-datagram/2"},{"tls-stream/1"},{"quic-datagram/1","quic-datagram/1"},{""}}{
    offers=invalid
    start(leaf,"POST",403,current)
 }
 offers=[]string{"quic-datagram/1"}
 for _,invalid:=range [][]string{{"auto/2"},{"auto/1","auto/1"},{""}}{
    selections=invalid
    start(leaf,"GET",403)
 }
 selections=[]string{"auto/1"}
 automaticID:=start(leaf,"GET",200)
 if automaticID==current{t.Fatal("automatic choice reused legacy binding")}
 start(leaf,"POST",403,current)
 selections=nil
 start(leaf,"POST",403,automaticID)
 if start(leaf,"GET",200)!=current{t.Fatal("rejection consumed start")}
 start(leaf,"POST",204,current)
 start(leaf,"GET",403)
 start(leaf,"POST",403,current)
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_events WHERE subject=$1 AND kind='mobile_start_used'",subject).Scan(&count))
 if count!=1{t.Fatal("expected exactly one mobile reservation")}
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_grant_delivery d JOIN rx_leases l ON l.id=d.lease WHERE l.device=$1 AND l.expires>clock_timestamp()",fingerprint[:]).Scan(&count))
 if count!=2{t.Fatal("expected two freshly queued grants")}
 readCurrent:=func()*mobileAssignment{
    t.Helper()
    a,err:=restarted.issuer.assigned(ctx,restarted.db,fingerprint)
    must(t,err)
    return a
 }
 before:=readCurrent()
 activeTag:=fmt.Sprintf("\"%x\"",before.reference)
 expiryOf:=func(a *mobileAssignment)string{return string(bytes.Fields(a.profile[:len(a.profile)-64])[6])}
 expiry:=expiryOf(before)
 handler:=restarted.Handler()
 changeSeat:=func(method string,cert *x509.Certificate,ref string,values ...string)*httptest.ResponseRecorder{
    req:=httptest.NewRequest(method,"https://platform.invalid/v1/mobile-profile",nil)
    req.TLS=&tls.ConnectionState{VerifiedChains:[][]*x509.Certificate{{cert}},PeerCertificates:[]*x509.Certificate{cert}}
    req.Header.Set("X-RouterX","1")
    req.Header.Set("If-Match",ref)
    for _,v:=range values{req.Header.Add("X-RouterX-Expiry",v)}
    rec:=httptest.NewRecorder()
    handler.ServeHTTP(rec,req)
    return rec
 }
 checkRenewal:=func(rec *httptest.ResponseRecorder,want int){
    t.Helper()
    if rec.Code!=want || rec.Body.Len()!=0 || rec.Header().Get("Cache-Control")!="no-store"{
        t.Fatalf("renewal returned %d, want %d with empty uncached response",rec.Code,want)
    }
 }
 renew:=func(cert *x509.Certificate,ref string,want int,values ...string){
    t.Helper()
    checkRenewal(changeSeat("POST",cert,ref,values...),want)
 }
 renew(leaf,activeTag,403)
 renew(leaf,activeTag,403,"0"+expiry)
 renew(leaf,activeTag,403,expiry,expiry)
 renew(&x509.Certificate{Raw:[]byte("game-relay")},activeTag,403,expiry)
 renew(&x509.Certificate{Raw:[]byte("other-player")},activeTag,412,expiry)
 renew(leaf,tag,412,expiry)
 renew(leaf,activeTag,412,"1")
 checkPair(before.proofs[0],before.proofs[1])
 _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET active_until=now()+interval '1 hour' WHERE id=$1",subject);must(t,err)
 // An otherwise renewable lease must be unavailable during device revocation.
 _,err=s.db.ExecContext(ctx,"UPDATE rx_devices SET revoked=true WHERE fingerprint=$1",fingerprint[:]);must(t,err)
 renew(leaf,activeTag,412,expiry)
 checkPair(nil,nil)
 mobileFetch(nil)
 _,err=s.db.ExecContext(ctx,"UPDATE rx_devices SET revoked=false WHERE fingerprint=$1",fingerprint[:]);must(t,err)
 checkPair(before.proofs[0],before.proofs[1])

 // Two retries carrying the same signed deadline can advance only one generation.
 var replies [2]*httptest.ResponseRecorder
 var ready,finished sync.WaitGroup
 ready.Add(len(replies))
 for i:=range replies{
    finished.Go(func(){
        ready.Done()
        ready.Wait()
        replies[i]=changeSeat("POST",leaf,activeTag,expiry)
    })
 }
 finished.Wait()
 if replies[0].Code==http.StatusPreconditionFailed{replies[0],replies[1]=replies[1],replies[0]}
 checkRenewal(replies[0],http.StatusNoContent)
 checkRenewal(replies[1],http.StatusPreconditionFailed)
 renew(leaf,activeTag,412,expiry)
 after:=readCurrent()
 if !bytes.Equal(before.reference,after.reference) || expiryOf(after)<=expiry ||
     bytes.Equal(before.proofs[0],after.proofs[0]) || bytes.Equal(before.proofs[1],after.proofs[1]){
    t.Fatal("failed to advance both deadlines on the same lease")
 }
 endMobile(leaf,[]string{tag},"",412)
 renew(leaf,activeTag,412,expiryOf(after))
 checkPair(after.proofs[0],after.proofs[1])
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_events WHERE subject=$1 AND kind='mobile_seat_renewed'",subject).Scan(&count))
 if count!=1 {t.Fatal("renewal audit mismatch")}
 endMobile(leaf,[]string{activeTag},"",204)
 renew(leaf,activeTag,412,expiryOf(after))
 checkPair(nil,nil)
 mobileFetch(nil)

 // Force a new, immediately renewable seat without sleeping for its last minute.
 _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET active_until=now()+interval '60 seconds' WHERE id=$1",subject);must(t,err)
 short,e:=restarted.admit(ctx,session,leaf,q);must(t,e)
 mobileFetch(&short)
 live:=readCurrent()
 liveTag:=fmt.Sprintf("%q",hex.EncodeToString(live.reference))
 if liveTag==activeTag{t.Fatal("released reference reused")}
 _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET active_until=now()+interval '1 hour' WHERE id=$1",subject);must(t,err)
 // DELETE wins the final state regardless of account lock acquisition order.
 ready.Add(2)
 finished.Go(func(){ready.Done();ready.Wait();replies[0]=changeSeat("POST",leaf,liveTag,expiryOf(live))})
 finished.Go(func(){ready.Done();ready.Wait();replies[1]=changeSeat("DELETE",leaf,liveTag)})
 finished.Wait()
 if replies[0].Code==204{checkRenewal(replies[0],204)}else{checkRenewal(replies[0],412)}
 checkRenewal(replies[1],204)
 checkPair(nil,nil)
 mobileFetch(nil)
 renew(leaf,liveTag,412,expiryOf(live))
 recovered,e:=restarted.admit(ctx,session,leaf,q);must(t,e)
 endMobile(leaf,[]string{liveTag},"",412)
 renew(leaf,liveTag,412,expiryOf(live))
 mobileFetch(&recovered)
 checkPair(recovered.Grant,recovered.SecondGrant)
 recoveredTag:=fmt.Sprintf("%q",hex.EncodeToString(digest(recovered.Lease.ID)))
 recoveredExpiry:=expiryOf(readCurrent())
 must(t,permission(session,allow,id))
 previous:=start(leaf,"GET",200)
 lastLegacy:=sign(6,until,replacement)
 must(t,s.publishCatalog(ctx,admin,lastLegacy,5))
 start(leaf,"GET",403)
 start(leaf,"POST",403,previous)
 renew(leaf,recoveredTag,412,recoveredExpiry)
 renew(leaf,activeTag,412,expiryOf(after))
 checkPair(nil,nil)
 mobileFetch(nil)

 // Adopt a signed library on top of the exact legacy publication.
 appHex:=hex.EncodeToString(application[:])
 publisher:=catalog.Fingerprint([]byte("fixture publisher"))
 previousHash:=catalog.Fingerprint(lastLegacy)
 reviewPin:=catalog.Fingerprint([]byte("fixture evidence"))
 build:=catalog.Build{ReviewSHA256:hex.EncodeToString(reviewPin[:]),Identity:catalog.Identity{Platform:"windows",Image:"match.exe",Version:"1.0",Publisher:hex.EncodeToString(publisher[:]),Application:appHex},Role:"game",Regions:[]string{"ci"}}
 input:=catalog.SignInput{Version:7,Expires:until,PreviousSHA256:hex.EncodeToString(previousHash[:]),
  Titles:[]catalog.Title{{Game:"match",Name:"Match",Revision:1,Builds:[]catalog.Build{build}}},
  Rules:[]catalog.RuleInput{{Game:"match",Region:"ci",Application:appHex,Category:"gameplay",Transport:"udp",Target:replacement.Target}}}
 libraryRequest,e:=json.Marshal(input);must(t,e)
 library,e:=catalog.SignRequest(libraryRequest,key,lastLegacy,time.Now());must(t,e)
 preview,e:=s.reviewCatalog(ctx,admin,library);must(t,e)
 if len(preview.Titles)!=1 || preview.Titles[0].Game!="match" || len(preview.Titles[0].Builds)!=1 ||
    preview.Titles[0].Builds[0].Version!="1.0" || preview.Titles[0].Builds[0].Regions[0]!="ci" {
    t.Fatal("missing approved build in operator preview")
 }
 encodedPreview,e:=json.Marshal(preview);must(t,e)
 for _,private:=range []string{appHex,build.Publisher,build.ReviewSHA256,build.Image,replacement.Target.String()} {
    if bytes.Contains(encodedPreview,[]byte(private)){t.Fatal("private catalog detail in preview")}
 }
 if _,e=s.reviewCatalog(ctx,session,library);e==nil{t.Fatal("player read title preview")}
 withdrawn:=previewTitles(&catalog.Library{Titles:input.Titles},&catalog.Library{Titles:[]catalog.Title{
     {Game:"alpha",Name:"Alpha",Revision:1,Builds:[]catalog.Build{}},
     {Game:"match",Name:"Match",Revision:2,Builds:[]catalog.Build{}},
 }})
 if len(withdrawn)!=2 || !withdrawn[0].Withdrawn || withdrawn[0].Game!="match" ||
     withdrawn[1].Withdrawn || withdrawn[0].Builds==nil {t.Fatal("withdrawal hidden by empty entries")}
 if s.publishCatalog(ctx,admin,library,6)==nil || s.decideTitle(ctx,admin,library,"match",true)==nil ||
    s.decideTitle(ctx,session,library,"match",true)==nil {t.Fatal("missing separation of duties")}
 reviewerPass:=token()
 _,e=s.register(ctx,"title-reviewer",reviewerPass,"",false);must(t,e)
 reviewer,e:=s.login(ctx,"title-reviewer",reviewerPass);must(t,e)
 qualifyFixtureSession(t,s,reviewer,"catalog-review")
 grantReviewer:=func(scope string){
  t.Helper()
  must(t,s.transaction(ctx,func(tx *sql.Tx)error{
   var target int64
   if e:=tx.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE handle='title-reviewer'").Scan(&target);e!=nil{return e}
   return assignScope(ctx,tx,request{Target:target,Scope:scope,Code:deskCode(reviewer)})
  }))
 }
 grantReviewer("catalog-review")
 if s.decideTitle(ctx,reviewer,library,"unknown",true)==nil {t.Fatal("unknown title")}
 must(t,s.decideTitle(ctx,reviewer,library,"match",true))
 if s.publishCatalog(ctx,reviewer,library,6)==nil {t.Fatal("reviewer published")}
 reviewed,e:=s.reviewCatalog(ctx,reviewer,library);must(t,e)
 if len(reviewed.Titles)!=1 || !reviewed.Titles[0].Approved {t.Fatal("decision hidden")}
 sibling:=input
 sibling.Expires--
 otherBytes,e:=json.Marshal(sibling);must(t,e)
 otherSigned,e:=catalog.SignRequest(otherBytes,key,lastLegacy,time.Now());must(t,e)
 if s.publishCatalog(ctx,admin,otherSigned,6)==nil {t.Fatal("reused decision on different candidate")}
 must(t,s.decideTitle(ctx,reviewer,library,"match",false))
 if s.publishCatalog(ctx,admin,library,6)==nil {t.Fatal("withdrawal ignored")}
 must(t,s.decideTitle(ctx,reviewer,library,"match",true))
 grantReviewer("revoke")
 if s.publishCatalog(ctx,admin,library,6)==nil {t.Fatal("revoked reviewer")}
 grantReviewer("catalog-review")
 if s.publishCatalog(ctx,admin,library,6)==nil {t.Fatal("grant renewal revived approval")}
 must(t,s.decideTitle(ctx,reviewer,library,"match",true))
 must(t,s.publishCatalog(ctx,admin,library,6))
 if s.decideTitle(ctx,reviewer,library,"match",true)==nil {t.Fatal("stale title decision")}
 grantReviewer("revoke")
 downgrade:=sign(8,until,replacement)
 if _,e=s.reviewCatalog(ctx,admin,downgrade);e==nil{t.Fatal("preview accepted library removal")}
 if s.publishCatalog(ctx,admin,downgrade,7)==nil{t.Fatal("publish accepted library removal")}
 {
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_catalog_changes WHERE authority=$1",[]byte(pub)).Scan(&count))
 if count!=4 {t.Fatalf("expected exactly four committed changes, got %d",count)}
 var before,after []byte
 began:=time.Now()
 must(t,s.db.QueryRowContext(ctx,"SELECT prior_digest,policy_digest FROM rx_catalog_changes WHERE authority=$1 AND revision=7",[]byte(pub)).Scan(&before,&after))
 elapsed:=time.Since(began)
 published:=catalog.Fingerprint(library)
 if !bytes.Equal(before,previousHash[:]) || !bytes.Equal(after,published[:]) {t.Fatal("history detached from signed bytes")}
 t.Logf("G01 history_rows=%d lookup_us=%d",count,elapsed.Microseconds())
 }
}
