package platform

import (
 "bytes"
 "crypto/ed25519"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "database/sql"
 "encoding/hex"
 "encoding/binary"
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

func TestWindowsBooking(t *testing.T) {
 s:=database(t)
 ctx:=t.Context()
 secret:=token()
 _,err:=s.register(ctx,"windows-player",secret,"",false)
 must(t,err)
 session,err:=s.login(ctx,"windows-player",secret)
 must(t,err)
 dir:=t.TempDir()
 must(t,exec.Command("bash","../../../lab/pki.sh",dir).Run())
 cert,err:=tls.LoadX509KeyPair(filepath.Join(dir,"client/leaf.pem"),filepath.Join(dir,"client/key.pem"));must(t,err)
 raw,err:=os.ReadFile(filepath.Join(dir,"server/trust.der"));must(t,err)
 ca,err:=x509.ParseCertificate(raw);must(t,err)
 pool:=x509.NewCertPool();pool.AddCert(ca)
 pub,key,err:=ed25519.GenerateKey(nil);must(t,err)
 verify,issuer,err:=ed25519.GenerateKey(nil);must(t,err)
 peer:=sha256.Sum256(cert.Certificate[0])
 app:=sha256.Sum256([]byte("build"))
 relayCert,err:=tls.LoadX509KeyPair(filepath.Join(dir,"unrelated/leaf.pem"),filepath.Join(dir,"unrelated/key.pem"));must(t,err)
 relay:=sha256.Sum256(relayCert.Certificate[0])
 target:=netip.MustParseAddrPort("192.0.2.1:49100")
 rule:=catalog.Rule{Game:"match",Region:"ci",Category:"gameplay",Transport:"udp",Application:app,Target:target}
 until:=time.Now().Unix()+3600
 policy,err:=json.Marshal(catalog.Catalog{Version:3,Expires:until,Rules:[]catalog.Rule{rule}});must(t,err)
 policy=append(policy,ed25519.Sign(key,append([]byte(catalog.Domain),policy...))...)
 delivery,err:=json.Marshal([]deliveryRule{{Relay:hex.EncodeToString(relay[:]),Device:hex.EncodeToString(peer[:]),
 Application:hex.EncodeToString(app[:]),Game:"match",Region:"ci",Category:"gameplay",Transport:"udp"}});must(t,err)
 for name,data:=range map[string][]byte{"catalog.signed":policy,"catalog.pub":pub,"issuer.seed":issuer.Seed(),"catalog.version":[]byte("3"),"delivery.json":delivery}{
  must(t,os.WriteFile(filepath.Join(dir,name),data,0600))
 }
 must(t,s.ConfigureCatalog(dir))
 var srv *httptest.Server
 var client,relayClient *http.Client
 startServer:=func(){
 srv=httptest.NewUnstartedServer(s.Handler())
 srv.TLS=&tls.Config{MinVersion:tls.VersionTLS13,ClientAuth:tls.RequireAndVerifyClientCert,ClientCAs:pool}
 srv.StartTLS();t.Cleanup(srv.Close)
 client=srv.Client()
 client.Transport.(*http.Transport).TLSClientConfig.Certificates=[]tls.Certificate{cert}
 transport:=client.Transport.(*http.Transport).Clone()
 transport.TLSClientConfig.Certificates=[]tls.Certificate{relayCert}
 relayClient=&http.Client{Transport:transport,Timeout:5*time.Second}
 t.Cleanup(relayClient.CloseIdleConnections)
 }
 startServer()
 health,err:=client.Get(srv.URL+"/health");must(t,err);health.Body.Close()
 if health.StatusCode!=204{t.Fatal("migrated booking schema not ready")}
 fetch:=func(c *http.Client,assignment []byte){
  t.Helper()
  res,e:=c.Get(srv.URL+"/v1/relay-grant");must(t,e);defer res.Body.Close()
  got,e:=io.ReadAll(res.Body);must(t,e)
  if assignment==nil{
   if res.StatusCode!=403 || len(got)!=0 || res.Header.Get("ETag")!=""{t.Fatal("unauthorized assignment exposed")}
   return
  }
  if res.StatusCode!=200 || !bytes.Equal(got,assignment[36:]) ||
   res.Header.Get("ETag")!=fmt.Sprintf(`"%x"`,assignment[4:36]){t.Fatal("relay proof or lease reference mismatch")}
 }
 req,err:=http.NewRequest("POST",srv.URL+"/v1/device",bytes.NewBufferString("{}"));must(t,err)
 req.Header.Set("X-RouterX","1");req.Header.Set("Content-Type","application/json")
 req.AddCookie(&http.Cookie{Name:cookie,Value:session})
 resp,err:=client.Do(req);must(t,err);resp.Body.Close()
 if resp.StatusCode!=200{t.Fatal("device registration failed")}
 offer,err:=catalog.SignWindowsBooking([]byte(fmt.Sprintf("routerx/windows-booking/1 %x %x %x 3 %d udp %s 32001 192.0.2.2:443 relay.test 192.0.2.3:443 platform.test",peer,app,relay,until,target)),key,time.Now())
 must(t,err)
 call:=func(op byte,last []byte,code int)[]byte{
  t.Helper()
  body:=make([]byte,69)
  copy(body,"RXW1");body[4]=op
  if last!=nil{copy(body[5:37],last[4:36]);sum:=sha256.Sum256(last[36:]);copy(body[37:],sum[:])}
  r,e:=http.NewRequest("POST",srv.URL+"/v1/windows-booking",bytes.NewReader(append(body,offer...)));must(t,e)
  r.Header.Set("X-RouterX","1");r.Header.Set("Content-Type","application/octet-stream")
  res,e:=client.Do(r);must(t,e);defer res.Body.Close()
  got,e:=io.ReadAll(res.Body);must(t,e)
  if res.StatusCode!=code || res.Header.Get("Cache-Control")!="no-store"{t.Fatalf("operation %c returned %d, want %d",op,res.StatusCode,code)}
  if code==200{
   if len(got)<=36 || string(got[:4])!="RXW1" || !catalog.VerifyDelivery(got[36:],verify,peer,"udp",time.Now()){t.Fatal("missing verified assignment")}
  }else if len(got)!=0{t.Fatal("unexpected response data")}
  return got
 }
 call('B',nil,403)
 set:=func(value string){
  _,e:=s.db.ExecContext(ctx,"UPDATE rx_accounts SET active_until=clock_timestamp()+$1::interval WHERE handle='windows-player'",value);must(t,e)
 }
 _,historyErr:=s.db.ExecContext(ctx,"INSERT INTO rx_history_consent SELECT id FROM rx_accounts WHERE handle='windows-player'")
 must(t,historyErr)
 set("45 seconds")
 offer[0]^=1;call('B',nil,403);offer[0]^=1
 good:=offer
 for _,changed:=range [][]byte{
  bytes.Replace(good[:len(good)-64],[]byte(target.String()),[]byte("192.0.2.9:49100"),1),
  bytes.Replace(good[:len(good)-64],[]byte(hex.EncodeToString(peer[:])),[]byte(hex.EncodeToString(app[:])),1),
 }{
  offer,err=catalog.SignWindowsBooking(changed,key,time.Now());must(t,err)
  call('B',nil,403)
 }
 offer=good
 liveSeats:=func(want int){
  t.Helper()
  var got int
  must(t,s.db.QueryRowContext(ctx,`SELECT count(*) FROM rx_leases
   WHERE device=$1 AND expires>clock_timestamp()`,peer[:]).Scan(&got))
  if got!=want{t.Fatalf("got %d live device seats, want %d",got,want)}
 }
 call('P',nil,403) // Legacy offers have no explicit region.
 regional:=func(region,server string)[]byte{
  body:=bytes.Replace(good[:len(good)-64],[]byte("windows-booking/1"),[]byte("windows-booking/2"),1)
  signed,e:=catalog.SignWindowsBooking(append(body,[]byte(" "+region+" "+server)...),key,time.Now())
  must(t,e)
  return signed
 }
 offer=regional("other","alpha")
 call('P',nil,403)
 call('B',nil,403)
 offer=regional("ci","alpha")
 call('P',nil,204)
 liveSeats(0)
 fetch(relayClient,nil)
 regionSeat:=call('B',nil,200)
 offer=regional("ci","bravo")
 call('R',regionSeat,403)
 call('D',regionSeat,403)
 offer=regional("ci","alpha")
 call('D',regionSeat,204)
 liveSeats(0)
 offer=good
 first:=call('B',nil,200)
 liveSeats(1)
 fetch(client,nil)
 fetch(relayClient,first)
 call('B',nil,403)
 if !bytes.Equal(first,call('R',first,200)){t.Fatal("capped renewal changed the assignment")}
 set("15 seconds")
 call('R',first,403)
 // Extending the subscription can now advance the same seat.
 set("10 minutes")
 second:=call('R',first,200)
 if !bytes.Equal(first[4:36],second[4:36])||bytes.Equal(first,second){t.Fatal("renewal did not advance in place")}
 call('R',first,403)
 call('D',first,403)
 liveSeats(1)
 var proof []byte
 must(t,s.db.QueryRowContext(ctx,"SELECT proof FROM rx_grant_delivery WHERE relay=$1",relay[:]).Scan(&proof))
 if !bytes.Equal(second[36:],proof){t.Fatal("relay and player grants differ")}
 fetch(relayClient,second)
 call('D',second,204)
 liveSeats(0)
 call('R',second,403)
 call('D',second,403)
 liveSeats(0)
 fetch(relayClient,nil)
 third:=call('B',nil,200)
 report:=func(c *http.Client,worker byte,up,down uint64,want int){
  t.Helper()
  data:=append([]byte("RXU1"),first[4:36]...)
  data=append(data,bytes.Repeat([]byte{worker},16)...)
  data=binary.BigEndian.AppendUint64(data,up)
  data=binary.BigEndian.AppendUint64(data,down)
  res,e:=c.Post(srv.URL+"/v1/relay-usage","application/octet-stream",bytes.NewReader(data))
  must(t,e);res.Body.Close()
  if res.StatusCode!=want{t.Fatalf("usage status %d want %d",res.StatusCode,want)}
 }
 report(client,1,100,100,403)
 report(relayClient,1,10,9,204)
 report(relayClient,1,10,9,204)
 report(relayClient,1,3,8,204)
 report(relayClient,2,5,7,204)
 report(relayClient,1,11,12,204)
 report(relayClient,1,^uint64(0),0,403)
 var correct bool
 must(t,s.db.QueryRowContext(ctx,`SELECT bool_and(CASE WHEN sha256(convert_to(id,'UTF8'))=$1
 THEN received=16 AND sent=19 AND expires<=now() ELSE received=0 AND sent=0 END)
 FROM rx_leases WHERE device=$2`,first[4:36],peer[:]).Scan(&correct))
 if !correct{t.Fatal("usage misattributed")}
 var measured string
 must(t,s.db.QueryRowContext(ctx,`SELECT sum(payload)::text FROM rx_history_daily d
 JOIN rx_accounts a ON a.id=d.account WHERE a.handle='windows-player' AND game='match'`).Scan(&measured))
 if measured!="35"{t.Fatal("usage history must deduplicate restarts and late reports")}
 liveSeats(1)
 call('D',second,403)
 fetch(relayClient,third)
 set("-1 second")
 call('R',third,403)
 fetch(relayClient,nil)
 set("10 minutes")
 live:=call('R',third,200)
 fetch(relayClient,live)
 // End just this reservation while the device and subscription remain valid.
 withdraw:=func()error{
  return s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
   return endPlay(ctx,tx,a,request{Target:a.ID,Reservation:hex.EncodeToString(live[4:36])},false)
  })
 }
 must(t,withdraw())
 fetch(relayClient,nil)
 call('R',live,403)
 call('D',live,403)
 fresh:=call('B',nil,200)
 if bytes.Equal(fresh[4:36],live[4:36]){t.Fatal("withdrawn reservation reused")}
 fetch(relayClient,fresh)
 if err:=withdraw();err!=denied{t.Fatalf("replayed withdrawal returned %v",err)}
 call('R',live,403)
 call('D',live,403)
 fetch(relayClient,fresh)
 fresh=call('R',fresh,200)
 fetch(relayClient,fresh)
 // Compromise with a live seat. A stale service must fail even with its seed in memory.
 next,nextKey,e:=ed25519.GenerateKey(nil);must(t,e)
 change:=func(op string,old,replacement []byte)error{
  pins:=append(append(bytes.Clone(pub),old...),replacement...)
  return s.ChangeIssuer(ctx,op,pins)
 }
 if change("revoke-issuer",next,nil)==nil{t.Fatal("stale compare accepted")}
 fetch(relayClient,fresh)
 must(t,change("revoke-issuer",verify,nil))
 fetch(relayClient,nil)
 liveSeats(0)
 call('R',fresh,403)
 call('B',nil,403)
 if s.ConfigureCatalog(dir)==nil || change("recover-issuer",verify,verify)==nil ||
    change("recover-issuer",verify,pub)==nil {t.Fatal("unsafe recovery")}
 must(t,change("recover-issuer",verify,next))
 if change("rotate-issuer",next,verify)==nil || s.ConfigureCatalog(dir)==nil{t.Fatal("retired key reinstated")}
 call('B',nil,403)
 srv.Close()
 seedPath:=filepath.Join(dir,"issuer.seed")
 must(t,os.WriteFile(seedPath,next,0600))
 must(t,os.Chmod(seedPath,0644))
 if s.ConfigureCatalog(dir)==nil{t.Fatal("public seed accepted")}
 must(t,os.Chmod(seedPath,0600))
 must(t,os.WriteFile(seedPath,nextKey.Seed(),0600))
 must(t,os.Chmod(seedPath,0440))
 t.Setenv("CREDENTIALS_DIRECTORY",dir)
 if s.ConfigureCatalog(dir)==nil{t.Fatal("ordinary group-readable seed accepted")}
 must(t,os.Chmod(seedPath,0400))
 // A different signed policy at the same revision cannot replace persisted bytes.
 collision:=rule
 collision.Target=netip.MustParseAddrPort("192.0.2.9:49100")
 body,e:=json.Marshal(catalog.Catalog{Version:3,Expires:until,Rules:[]catalog.Rule{collision}});must(t,e)
 conflict:=append(body,ed25519.Sign(key,append([]byte(catalog.Domain),body...))...)
 must(t,os.WriteFile(filepath.Join(dir,"catalog.signed"),conflict,0600))
 if s.ConfigureCatalog(dir)==nil{t.Fatal("accepted conflicting signed revision after recovery")}
 must(t,os.WriteFile(filepath.Join(dir,"catalog.signed"),policy,0600))
 must(t,s.ConfigureCatalog(dir))
 startServer()
 oldPin:=verify
 verify=next
 recovered:=call('B',nil,200)
 if catalog.VerifyDelivery(recovered[36:],oldPin,peer,"udp",time.Now()){t.Fatal("retired pin accepted replacement")}
 fetch(relayClient,recovered)
 final,finalKey,e:=ed25519.GenerateKey(nil);must(t,e)
 must(t,change("rotate-issuer",next,final))
 fetch(relayClient,nil)
 call('B',nil,403)
 srv.Close()
 must(t,os.Chmod(seedPath,0600))
 must(t,os.WriteFile(seedPath,finalKey.Seed(),0600))
 must(t,s.ConfigureCatalog(dir))
 startServer()
 verify=final
 fresh=call('B',nil,200)
 fetch(relayClient,fresh)
 t.Log("X05 issuer revoked, stale replica denied, recovered and rotated with fresh mTLS delivery")
 _,err=s.db.ExecContext(ctx,"UPDATE rx_devices SET revoked=true WHERE fingerprint=$1",peer[:]);must(t,err)
 call('R',fresh,403)
 fetch(relayClient,nil)
}
