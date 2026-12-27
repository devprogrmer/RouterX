package observe

import (
 "context"
 "io"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"

 collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
 "google.golang.org/protobuf/proto"
)

func TestTraceBoundary(t *testing.T) {
 got:=make(chan []byte,2)
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/v1/traces" || r.Header.Get("Content-Type")!="application/x-protobuf"{t.Error("wrong protocol")}
  b,_:=io.ReadAll(r.Body);got<-b
 }))
 defer srv.Close()
 ctx:=context.Background()
 p:=newPipeline(100,srv.URL)
 parent,end:=p.start(ctx,Sync)
 child,finish:=p.start(remote(ctx,Header(parent)),Reconcile)
 if Header(child)==Header(parent){t.Fatal("missing child")}
 finish(false);end(true)
 p.close()
 var batch collector.ExportTraceServiceRequest
 select{case b:=<-got:if proto.Unmarshal(b,&batch)!=nil{t.Fatal("invalid protobuf")}
 case <-time.After(time.Second):t.Fatal("no spans")}
 spans:=batch.ResourceSpans[0].ScopeSpans[0].Spans
 if len(spans)!=2 || string(spans[0].ParentSpanId)!=string(spans[1].SpanId) || string(spans[0].TraceId)!=string(spans[1].TraceId) || len(spans[0].Events)!=1 || spans[0].Events[0].Name!="failure" || spans[1].Events[0].Name!="success"{t.Fatal("incorrect correlation")}
 for _,bad:=range []string{"","secret",Header(parent)+",secret",strings.Repeat("x",8192)}{
  if Header(remote(ctx,bad))!=""{t.Fatal("bad parent accepted")}
 }
 off:=newPipeline(0,srv.URL)
 c,done:=off.start(ctx,Sync);done(true);off.close()
 if !strings.HasSuffix(Header(c),"-00") || len(got)!=0{t.Fatal("sampled disabled operation")}
}

func TestTraceIsolation(t *testing.T){
 wait:=make(chan struct{})
 entered:=make(chan struct{},1)
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  select{case entered<-struct{}{}:default:}
  <-wait
  http.Error(w,"sensitive fixture",503)
 }))
 defer srv.Close()
 p:=newPipeline(100,srv.URL)
 defer p.close()
 defer close(wait)
 for i:=0;i<32;i++{_,finish:=p.start(context.Background(),Sync);finish(true)}
 select{case <-entered:case <-time.After(2*time.Second):t.Fatal("collector was not contacted")}
 start:=time.Now()
 for i:=0;i<2048;i++{_,finish:=p.start(context.Background(),Sync);finish(false)}
 if elapsed:=time.Since(start); elapsed>time.Second || p.drops.Load()==0{t.Fatalf("queue isolation %v drops=%d",elapsed,p.drops.Load())}
 t.Logf("O01 pressure submitted=2048 elapsed=%v drops=%d",time.Since(start),p.drops.Load())
}

func TestPrivateIngress(t *testing.T){
 raw:=make(chan string,1)
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  data,_:=io.ReadAll(r.Body);raw<-string(data)
 }))
 defer srv.Close()
 stop:=install(newPipeline(100,srv.URL))
 defer stop()
 r:=httptest.NewRequest("POST","https://example.invalid/?fixture-secret",strings.NewReader("fixture-secret"))
 r.Header.Set("Authorization","Bearer fixture-secret")
 r.Header.Set("baggage","name=fixture-secret")
 r.Header.Set("traceparent","00-11111111111111111111111111111111-2222222222222222-01")
 for _,op:=range []Operation{Windows,Android}{
  recorder:=httptest.NewRecorder()
  Ingress(op,func(w http.ResponseWriter,r *http.Request){
   if strings.Contains(Header(r.Context()),"11111111111111111111111111111111"){t.Fatal("untrusted parent")}
   http.Error(w,"fixture-secret",403)
  })(recorder,r)
  if !strings.HasSuffix(recorder.Header().Get("Traceparent"),"-01") || recorder.Header().Get("Cache-Control")!="no-store"{t.Fatal("missing transient client correlation")}
 }
 stop()
 select{case b:=<-raw:
 if strings.Contains(b,"fixture-secret") || !strings.Contains(b,"failure"){t.Fatal("ingress redaction")}
 case <-time.After(time.Second):t.Fatal("no ingress events")}
}

func TestTraceSamplingAndFailure(t *testing.T){
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Error(w,"secret",503)}))
 defer srv.Close()
 half:=newPipeline(50,srv.URL)
 count:=0
 for i:=0;i<1000;i++{
  parent,finish:=half.start(context.Background(),Sync)
  child,done:=half.start(remote(context.Background(),Header(parent)),Controller)
  if Header(child)[53:]!=Header(parent)[53:]{t.Fatal("child sampling mismatch")}
  if strings.HasSuffix(Header(parent),"-01"){count++}
  done(true);finish(true)
 }
 half.close()
 if count<400 || count>600 || half.failed.Load()==0 || half.failed.Load()+half.drops.Load()!=uint64(count*2){t.Fatalf("sampling or failure accounting %d %d %d",count,half.failed.Load(),half.drops.Load())}
 t.Logf("O01 sampled=%d/1000 failed=%d drops=%d",count,half.failed.Load(),half.drops.Load())
}

func BenchmarkTrace(b *testing.B){
 for _,pct:=range []int{-1,0,100}{
 b.Run(map[int]string{-1:"disabled",0:"unsampled",100:"sampled"}[pct],func(b *testing.B){
 var p *pipeline
 if pct>=0 {p=newPipeline(pct,"http://127.0.0.1:1");defer p.close()}
 b.ReportAllocs()
 for b.Loop(){_,end:=p.start(context.Background(),Sync);end(true)}
 })
 }
}
