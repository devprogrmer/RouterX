package platform

import (
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "fmt"
 "net/http/httptest"
 "slices"
 "strings"
 "testing"
 "time"
)

func TestMonitoringBudget(t *testing.T){
 s:=database(t)
 ctx:=t.Context()
 now:=time.Now().Truncate(time.Second)
 _,err:=s.db.ExecContext(ctx,"INSERT INTO rx_link_reports(node,digest,observed,link) VALUES('private-old',$1,$2,'quiet'),('private-current',$1,$3,'recent')",digest("private"),now.Unix()-86401,now.Unix()-86400)
 must(t,err)
 must(t,s.PurgeTelemetry(ctx,now))
 var n int
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_link_reports WHERE node LIKE 'private-%'").Scan(&n))
 if n!=1{t.Fatal("retention boundary",n)}
 must(t,s.PurgeTelemetry(ctx,now.Add(time.Second)))
 must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_link_reports WHERE node LIKE 'private-%'").Scan(&n))
 if n!=0{t.Fatal("expired reports survived")}
 cert:=&x509.Certificate{Raw:[]byte("private-identity")}
 s.observation.fingerprint=sha256.Sum256(cert.Raw)
 handler:=s.Handler()
 scrape:=func()int{
  req:=httptest.NewRequest("GET","https://fixture.invalid/metrics",nil)
  req.TLS=&tls.ConnectionState{PeerCertificates:[]*x509.Certificate{cert},VerifiedChains:[][]*x509.Certificate{{cert}}}
  req.Header.Set("Authorization","private-token")
  w:=httptest.NewRecorder()
  handler.ServeHTTP(w,req)
  if w.Code==429 && w.Header().Get("Retry-After")=="1"{return 429}
  if w.Code!=200 || w.Body.Len()>16384 || strings.Contains(w.Body.String(),"private"){return -1}
  seen:=map[string]bool{}
  for line:=range strings.SplitSeq(w.Body.String(),"\n"){
   if line=="" || line[0]=='#'{continue}
   name,_,ok:=strings.Cut(line," ")
   if !ok || seen[name] || !strings.HasPrefix(name,"routerx_"){return -2}
   if strings.Contains(name,"{") && !strings.HasPrefix(name,"routerx_transport_decisions_total{result="){return -3}
   seen[name]=true
  }
  if len(seen)!=21{return -4}
  return 200
 }
 durations:=make([]time.Duration,256)
 for i:=range durations{
  start:=time.Now()
  if got:=scrape();got!=200{t.Fatal("healthy scrape",got)}
  durations[i]=time.Since(start)
 }
 slices.Sort(durations)
 if durations[243]>=2*time.Second{t.Fatal("scrape p95 exceeded")}
 if !s.telemetry.read.enter(2)||!s.telemetry.read.enter(2){t.Fatal("initial capacity")}
 if scrape()!=429{t.Fatal("missing backpressure")}
 s.telemetry.read.leave();s.telemetry.read.leave()
 results:=make(chan int,2048)
 begin:=make(chan struct{})
 for range 32{go func(){<-begin;for range 64{results<-scrape()}}()}
 start:=time.Now()
 close(begin)
 var accepted,rejected int
 for range 2048{switch code:=<-results;code{case 200:accepted++;case 429:rejected++;default:t.Fatal("burst",code)}}
 if accepted==0 || rejected==0 || s.telemetry.read.active.Load()!=0 || scrape()!=200{t.Fatal("admission or recovery",accepted,rejected)}
 if s.telemetry.read.rejected.Load()!=uint64(rejected+1){t.Fatal("unaccounted requests")}
 t.Logf("O02 healthy=256 p50=%v p95=%v p99=%v burst=2048 accepted=%d rejected=%d elapsed=%v series=21",durations[127],durations[243],durations[253],accepted,rejected,time.Since(start))
}

func TestLinkBackpressure(t *testing.T){
 s:=database(t)
 for range 3{if !s.telemetry.links.enter(3){t.Fatal("early refusal")}}
 req:=httptest.NewRequest("POST","https://fixture.invalid/v1/link-report",strings.NewReader("{}"))
 req.TLS=&tls.ConnectionState{VerifiedChains:[][]*x509.Certificate{{{}}}}
 req.Header.Set("Content-Type","application/json")
 w:=httptest.NewRecorder()
 s.receiveLink(w,req)
 if w.Code!=429 || w.Header().Get("Retry-After")!="1"{t.Fatal(fmt.Sprint("link admission ",w.Code))}
 for range 3{s.telemetry.links.leave()}
 w=httptest.NewRecorder()
 s.receiveLink(w,req)
 if w.Code!=400{t.Fatal("normal validation did not resume")}
}
