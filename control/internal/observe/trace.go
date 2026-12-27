// Package observe instruments control operations only. Its private SDK never
// reads request attributes, resource detectors, baggage or exception strings.
package observe

import (
 "bytes"
 "context"
 "net/http"
 "os"
 "strconv"
 "strings"
 "sync"
 "sync/atomic"
 "time"

 "go.opentelemetry.io/otel/propagation"
 "go.opentelemetry.io/otel/sdk/resource"
 sdk "go.opentelemetry.io/otel/sdk/trace"
 "go.opentelemetry.io/otel/trace"
 collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
 common "go.opentelemetry.io/proto/otlp/common/v1"
 resources "go.opentelemetry.io/proto/otlp/resource/v1"
 otlp "go.opentelemetry.io/proto/otlp/trace/v1"
 "google.golang.org/protobuf/proto"
)

type Operation uint8
const (
 Sync Operation=iota
 Controller
 Reconcile
 Apply
 Grant
 Delivery
 Android
 Windows
)
var names=[...]string{"client.sync","controller.sync","fleet.reconcile","relay.apply","relay.grant","controller.grant","client.android.start","client.windows.book"}

type pipeline struct{
 provider *sdk.TracerProvider
 tracer trace.Tracer
 queue chan sdk.ReadOnlySpan
 done chan struct{}
 drops atomic.Uint64
 failed atomic.Uint64
 gate sync.RWMutex
 stopped bool
}

var active atomic.Pointer[pipeline]

// Loss returns aggregate platform-local counters, without trace IDs.
func Loss()(uint64,uint64){
 if p:=active.Load();p!=nil{return p.drops.Load(),p.failed.Load()}
 return 0,0
}

// Enable once at service startup. Invalid settings leave export disabled.
// Only a host-local agent can receive data. No proxy, redirects or retry.
func Enable() func(){
 n,err:=strconv.Atoi(os.Getenv("ROUTERX_TRACE_PERCENT"))
 if err!=nil || n<1 || n>100{return func(){}}
 return install(newPipeline(n,"http://127.0.0.1:4318"))
}

func install(p *pipeline)func(){
 if !active.CompareAndSwap(nil,p){p.close();return func(){}}
 return func(){if active.CompareAndSwap(p,nil){p.close()}}
}

func newPipeline(n int,endpoint string)*pipeline{
 p:=&pipeline{queue:make(chan sdk.ReadOnlySpan,128),done:make(chan struct{})}
 p.provider=sdk.NewTracerProvider(sdk.WithResource(resource.Empty()),sdk.WithSampler(sdk.ParentBased(sdk.TraceIDRatioBased(float64(n)/100))),sdk.WithSyncer(p))
 p.tracer=p.provider.Tracer("routerx.control")
 go p.send(endpoint)
 return p
}

func (p *pipeline) close(){
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second)
 defer cancel()
 _=p.provider.Shutdown(ctx)
}

// The SDK calls ExportSpans synchronously. Only enqueue immutable snapshots.
func(p *pipeline)ExportSpans(_ context.Context,batch []sdk.ReadOnlySpan)error{
 if !p.gate.TryRLock(){p.drops.Add(uint64(len(batch)));return nil}
 defer p.gate.RUnlock()
 if p.stopped{return nil}
 for _,s:=range batch{select{case p.queue<-s:default:p.drops.Add(1)}}
 return nil
}
func(p *pipeline)Shutdown(ctx context.Context)error{
 p.gate.Lock()
 if !p.stopped{p.stopped=true;close(p.queue)}
 p.gate.Unlock()
 select{case <-p.done:return nil;case <-ctx.Done():return ctx.Err()}
}

func Start(ctx context.Context,op Operation)(context.Context,func(bool)){
 return active.Load().start(ctx,op)
}
func noop(bool){}
func(p *pipeline)start(ctx context.Context,op Operation)(context.Context,func(bool)){
 if p==nil || int(op)>=len(names){return ctx,noop}
 ctx,span:=p.tracer.Start(ctx,names[op])
 return ctx,func(success bool){
  if success{span.AddEvent("success")}else{span.AddEvent("failure")}
  span.End()
 }
}

type response struct{
 http.ResponseWriter
 code int
}
func(w *response)WriteHeader(code int){
 if w.code==0{w.code=code}
 w.ResponseWriter.WriteHeader(code)
}
func(w *response)Write(b []byte)(int,error){
 if w.code==0{w.code=200}
 return w.ResponseWriter.Write(b)
}

// Public clients cannot set the correlation ID or force sampling.
func Ingress(op Operation,next http.HandlerFunc)http.HandlerFunc{
 return func(w http.ResponseWriter,r *http.Request){
  if active.Load()==nil{next(w,r);return}
  ctx,end:=Start(r.Context(),op)
  if trace.SpanContextFromContext(ctx).IsSampled(){
   w.Header().Set("Traceparent",Header(ctx))
   w.Header().Set("Cache-Control","no-store")
  }
  out:=&response{ResponseWriter:w}
  defer func(){end(out.code>=200 && out.code<300)}()
  next(out,r.WithContext(ctx))
 }
}

func Header(ctx context.Context)string{
 if !trace.SpanContextFromContext(ctx).IsValid(){return ""}
 carrier:=propagation.MapCarrier{}
 propagation.TraceContext{}.Inject(ctx,carrier)
 return carrier["traceparent"]
}
func Remote(ctx context.Context,values []string)context.Context{
 if len(values)!=1{return ctx}
 return remote(ctx,values[0])
}
func remote(ctx context.Context,value string)context.Context{
 if len(value)!=55 || !strings.HasPrefix(value,"00-"){return ctx}
 return propagation.TraceContext{}.Extract(ctx,propagation.MapCarrier{"traceparent":value})
}

func(p *pipeline)send(endpoint string){
 defer close(p.done)
 client:=http.Client{Timeout:200*time.Millisecond,Transport:&http.Transport{DisableCompression:true,MaxConnsPerHost:1,MaxResponseHeaderBytes:4096},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 defer client.CloseIdleConnections()
 ticker:=time.NewTicker(100*time.Millisecond)
 defer ticker.Stop()
 spans:=make([]*otlp.Span,0,32)
 flush:=func(){
  if len(spans)==0{return}
  if !post(&client,endpoint,spans){p.failed.Add(uint64(len(spans)))}
  clear(spans);spans=spans[:0]
 }
 for{
  select{
  case s,ok:=<-p.queue:
   if !ok{flush();return}
   a,b,c:=s.SpanContext().TraceID(),s.SpanContext().SpanID(),s.Parent().SpanID()
   item:=&otlp.Span{TraceId:a[:],SpanId:b[:],Name:s.Name(),Kind:otlp.Span_SPAN_KIND_INTERNAL,StartTimeUnixNano:uint64(s.StartTime().UnixNano()),EndTimeUnixNano:uint64(s.EndTime().UnixNano())}
   if c.IsValid(){item.ParentSpanId=c[:]}
   outcome:="failure"
   if events:=s.Events();len(events)==1 && events[0].Name=="success"{outcome="success"}
   item.Events=[]*otlp.Span_Event{{Name:outcome,TimeUnixNano:item.EndTimeUnixNano}}
   if outcome=="failure"{item.Status=&otlp.Status{Code:otlp.Status_STATUS_CODE_ERROR}}
   spans=append(spans,item)
   if len(spans)==cap(spans){flush()}
  case <-ticker.C:flush()
  }
 }
}

func post(client *http.Client,endpoint string,spans []*otlp.Span)bool{
 res:=&resources.Resource{Attributes:[]*common.KeyValue{{Key:"service.name",Value:&common.AnyValue{Value:&common.AnyValue_StringValue{StringValue:"routerx"}}}}}
 group:=&otlp.ResourceSpans{Resource:res,ScopeSpans:[]*otlp.ScopeSpans{{Scope:&common.InstrumentationScope{Name:"routerx.control"},Spans:spans}}}
 data,err:=proto.Marshal(&collector.ExportTraceServiceRequest{ResourceSpans:[]*otlp.ResourceSpans{group}})
 if err!=nil{return false}
 resp,err:=client.Post(endpoint+"/v1/traces","application/x-protobuf",bytes.NewReader(data))
 if err!=nil{return false}
 resp.Body.Close()
 return resp.StatusCode==200
}
