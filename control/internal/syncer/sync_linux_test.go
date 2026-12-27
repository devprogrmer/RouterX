package syncer

import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
 "net/http"
 "io"
 collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
 otlp "go.opentelemetry.io/proto/otlp/trace/v1"
 "google.golang.org/protobuf/proto"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/transport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestTLSDistribution(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("bash", "../../../lab/pki.sh", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	put := func(path string, data []byte) {
		if e := os.WriteFile(path, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	for _, name := range []string{"client", "server", "unrelated"} {
		put(filepath.Join(dir, name, "fabric.pub"), pub)
	}
	serverDir := filepath.Join(dir, "server")
	clientDir := filepath.Join(dir, "client")
	id, err := load(clientDir)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	snapshot := fabric.Snapshot{Generation: 9, NotBefore: now - 1, Expires: now + 60, Nodes: []fabric.Node{
		{ID: "entry", Region: "ci", Role: "ingress", PublicKey: id.key, State: "active", MaxLinks: 2},
		{ID: "exit", Region: "ci", Role: "egress", PublicKey: [32]byte{3}, State: "active", MaxLinks: 2},
	}, Edges: []fabric.Edge{{From: "entry", To: "exit"}}}
	publish := func() {
		data, e := json.Marshal(snapshot)
		if e != nil {
			t.Fatal(e)
		}
		put(filepath.Join(serverDir, "snapshot.signed"), append(data, ed25519.Sign(priv, append([]byte(fabric.Domain), data...))...))
	}
	publish()
	server, err := Server(serverDir)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go server.Serve(listener)
	defer server.Stop()
	state := t.TempDir()
	if err = os.Chmod(state, 0700); err != nil {
		t.Fatal(err)
	}
	sync := func(who, node string) (fabric.Plan, error) {
		return Pull(context.Background(), filepath.Join(dir, who), state, node, listener.Addr().String(), "relay.routerx.test", nil)
	}
	rows := transport.WireInventory()
	_, err = pull(context.Background(), clientDir, state, "entry", listener.Addr().String(), "relay.routerx.test", nil,
		[]string{transport.Plan, transport.Wire}, rows[0], rows[0])
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatal("duplicate pair inventory", err)
	}
	legacy := t.TempDir()
	if err := os.Chmod(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := pull(context.Background(), clientDir, legacy, "entry", listener.Addr().String(), "relay.routerx.test", nil,
		[]string{transport.Plan, transport.Wire}); err != nil {
		t.Fatal("legacy report refused", err)
	}
	for _, offer := range [][]string{nil,{"plan/2"},{"plan/1","plan/1"},{"plan/1","wireguard/0"}} {
    _,err=pull(context.Background(),clientDir,state,"entry",listener.Addr().String(),"relay.routerx.test",nil,offer)
    if status.Code(err)!=codes.FailedPrecondition{t.Fatal("bad version offer accepted",offer,err)}
 }
 if _,err=os.Stat(filepath.Join(state,"generation"));!os.IsNotExist(err){t.Fatal("rejected offer mutated generation")}
 // Capture only the existing successful exchange with a disposable OTLP receiver.
 sink,err:=net.Listen("tcp","127.0.0.1:4318")
 if err!=nil{t.Fatal(err)}
 received:=make(chan []*otlp.Span,4)
 receiver:=&http.Server{Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  body,e:=io.ReadAll(io.LimitReader(r.Body,16384))
  var req collector.ExportTraceServiceRequest
  if e!=nil || proto.Unmarshal(body,&req)!=nil || len(req.ResourceSpans)!=1{t.Error("OTLP request");return}
  received<-req.ResourceSpans[0].ScopeSpans[0].Spans
 })}
 go receiver.Serve(sink)
 defer receiver.Close()
 t.Setenv("ROUTERX_TRACE_PERCENT","100")
 stop:=observe.Enable()
 plan, err := sync("client", "entry")
 stop()
 seen:=map[string]*otlp.Span{}
 timeout:=time.After(2*time.Second)
 for len(seen)<4{
  select{case batch:=<-received:for _,span:=range batch{seen[span.Name]=span}
  case <-timeout:t.Fatal("incomplete trace",len(seen))}
 }
 root:=seen["client.sync"]
 if root==nil || len(root.TraceId)!=16 || len(root.ParentSpanId)!=0{t.Fatal("missing client root")}
 for name,parent:=range map[string]string{"controller.sync":"client.sync","fleet.reconcile":"controller.sync","relay.apply":"client.sync"}{
  s:=seen[name]
  if s==nil || seen[parent]==nil || string(s.TraceId)!=string(root.TraceId) || string(s.ParentSpanId)!=string(seen[parent].SpanId) || len(s.Attributes)!=0 || len(s.Events)!=1 || s.Events[0].Name!="success"{t.Fatal("broken trace",name)}
 }
 t.Log("O01 mTLS correlated four spans and four structured events")
	if err != nil || len(plan.Establish) != 1 || plan.Establish[0].Peer != "exit" {
		t.Fatalf("bad plan %v %v", plan, err)
	}
	if _, err = sync("unrelated", "entry"); status.Code(err) != codes.PermissionDenied {
		t.Fatal("wrong client", err)
	}
	if _, err = sync("client", "exit"); status.Code(err) != codes.PermissionDenied {
		t.Fatal("wrong role", err)
	}
	snapshot.Generation = 8
	publish()
	if _, err = sync("client", "entry"); err != fabric.Invalid {
		t.Fatal("rollback accepted", err)
	}
	req:=fabric.PairRequest{Generation:10,NotBefore:now-1,Expires:now+120,Port:39100}
	for i,name:=range []string{"entry","west","east"}{
		n:=fabric.Node{ID:name,Region:name,State:"active",MaxLinks:1,Role:"egress",PublicKey:[32]byte{byte(i+1)}}
		if i==0{n.Role="ingress";n.MaxLinks=2;n.PublicKey=id.key}
		req.Members=append(req.Members,fabric.Member{Node:n,Pool:"lab",WireKey:[32]byte{byte(i+4)},
			Overlay:netip.AddrFrom16([16]byte{0xfd,15:byte(i+1)}),
			Underlay:netip.AddrPortFrom(netip.AddrFrom4([4]byte{192,0,2,byte(i+1)}),39155)})
	}
	blob,err:=fabric.BuildPairs(req,priv,time.Now())
	if err!=nil{t.Fatal(err)}
	put(filepath.Join(serverDir,"snapshot.signed"),blob)
	for _,offer:=range [][]string{
		{"plan/1","wireguard/1","wireguard-ipv6/1"},
		{"plan/1","wireguard/1","wireguard-set/1"},
		{"plan/1","wireguard/1","wireguard-ipv6/1","wireguard-set/2"},
	}{
		_,err=pull(context.Background(),clientDir,state,"entry",listener.Addr().String(),"relay.routerx.test",nil,offer)
		if status.Code(err)!=codes.FailedPrecondition{t.Fatal("incompatible set accepted",offer,err)}
	}
	p,err:=sync("client","entry")
	if err!=nil || !p.ManagedSet || !p.WireIPv6 || len(p.Establish)!=2{t.Fatal("managed negotiation",err)}
}
