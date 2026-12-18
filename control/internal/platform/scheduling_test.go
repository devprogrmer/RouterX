package platform

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

type testFleet struct{
	s *Store
	root ed25519.PublicKey
	key ed25519.PrivateKey
	req fabric.PairRequest
	raw []byte
	plan fabric.Snapshot
}

func startFleet(t *testing.T,s *Store)*testFleet{
	pub,key,err:=ed25519.GenerateKey(nil)
	must(t,err)
	now:=time.Now().Unix()
	f:=&testFleet{s:s,root:pub,key:key,req:fabric.PairRequest{
		Generation:1,NotBefore:now-1,Expires:now+600,Port:39100,Schedule:true,
	}}
	for i,id:=range []string{"entry","exit-a","exit-b"}{
		role:="egress"
		if i==0{role="ingress"}
		f.req.Members=append(f.req.Members,fabric.Member{
			Node:fabric.Node{ID:id,Role:role,State:"active",Region:"ci",MaxLinks:1,PublicKey:sha256.Sum256([]byte(id))},
			Pool:"fixture",WireKey:[32]byte{byte(i+1)},Overlay:netip.AddrFrom4([4]byte{10,48,1,byte(i+1)}),
			Underlay:netip.AddrPortFrom(netip.AddrFrom4([4]byte{192,0,2,byte(i+1)}),39155),
		})
	}
	f.step(t,false)
	return f
}

func (f *testFleet) step(t *testing.T,wantPause bool){
	t.Helper()
	var parent [32]byte
	if f.raw!=nil{
		parent=sha256.Sum256(f.raw)
		f.req.PreviousSHA256=hex.EncodeToString(parent[:])
	}
	var next []byte
	var outcome error
	ctx:=t.Context()
	must(t,f.s.transaction(ctx,func(tx *sql.Tx)error{
		next,outcome=advanceHead(ctx,tx,f.key,parent,f.req,time.Now())
		if outcome==ErrDraining{return nil}
		return outcome
	}))
	if (outcome==ErrDraining)!=wantPause{t.Fatal("unexpected admission pause",outcome)}
	var paused bool
	var stored []byte
	must(t,f.s.db.QueryRowContext(ctx,"SELECT paused,snapshot FROM rx_fabric_heads WHERE authority=$1",[]byte(f.root)).Scan(&paused,&stored))
	if paused!=wantPause{t.Fatal("admission fence not committed")}
	if paused{
		if next!=nil || !bytes.Equal(stored,f.raw){t.Fatal("published despite busy route")}
		return
	}
	if !bytes.Equal(stored,next) || fabric.ValidatePublication(f.root,f.raw,next,time.Now())!=nil{t.Fatal("bad committed generation")}
	previous:=f.plan.Generation
	f.plan=fabric.Snapshot{}
	must(t,json.Unmarshal(next[:len(next)-64],&f.plan))
	if f.plan.Generation!=previous+1{t.Fatal("generation skipped")}
	f.raw=next
}

func (f *testFleet) report(t *testing.T,id,link string,load,age,stable int){
	t.Helper()
	digest:=sha256.Sum256(f.raw[:len(f.raw)-64])
	stamp:=time.Now().Unix()-int64(age)
	_,err:=f.s.db.ExecContext(t.Context(),`INSERT INTO rx_link_reports(node,digest,observed,link,load_pct,stable_since)
		VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(node) DO UPDATE SET digest=$2,observed=$3,link=$4,load_pct=$5,stable_since=$6`,
		id,digest[:],stamp,link,load,stamp-int64(stable))
	must(t,err)
}

func (f *testFleet) healthy(t *testing.T){
	for _,n:=range f.plan.Nodes{
		link:="recent"
		if len(f.plan.Sets[n.ID])==0{link="unassigned"}
		f.report(t,n.ID,link,20,0,8)
	}
}

func TestScheduledChurn(t *testing.T){
	s:=database(t)
	f:=startFleet(t,s)
	expect:=func(exit string){
		t.Helper()
		if len(f.plan.Edges)!=1 || f.plan.Edges[0].To!=exit{t.Fatalf("expected %s, got %v",exit,f.plan.Edges)}
	}
	expect("exit-a")
	f.healthy(t)
	f.report(t,"exit-a","recent",28,0,6)
	f.step(t,false)
	expect("exit-a") // small differences must not cause churn
	f.healthy(t)
	f.report(t,"exit-a","recent",70,0,6)
	f.step(t,false)
	expect("exit-b")
	f.healthy(t)
	f.report(t,"exit-b","mismatch",20,0,8)
	f.step(t,false)
	expect("exit-a")
	if f.plan.Nodes[2].State!="quarantine"{t.Fatal("fault ignored")}
	f.healthy(t)
	f.report(t,"exit-b","unassigned",10,0,1)
	f.step(t,false)
	if f.plan.Nodes[2].State!="quarantine"{t.Fatal("unstable recovery")}
	f.healthy(t)
	f.report(t,"exit-a","recent",97,0,6)
	f.step(t,false)
	expect("exit-b")
	if f.plan.Nodes[1].State!="drain"{t.Fatal("saturated exit reused")}
	f.healthy(t)
	f.report(t,"exit-b","recent",20,16,6)
	f.step(t,false)
	expect("exit-a")
	if f.plan.Nodes[2].State!="quarantine"{t.Fatal("stale peer retained")}
	f.step(t,false) // no reports for the new digest
	if len(f.plan.Edges)!=0 || len(f.plan.Sets)!=0{t.Fatal("stale generation authorized links")}
	f.healthy(t)
	f.step(t,false)
	expect("exit-a")
	// Exercise the authenticated report handler separately from time-controlled
	// database observations. A malformed load must not replace a valid sample.
	s.observation=observation{key:f.root,plan:f.raw}
	digest:=sha256.Sum256(f.raw[:len(f.raw)-64])
	post:=func(load uint8)int{
		body,err:=json.Marshal(fabric.LinkReport{Node:"entry",Generation:f.plan.Generation,
			Digest:hex.EncodeToString(digest[:]),Observed:time.Now().Unix()+1,Link:"recent",LoadPct:&load})
		must(t,err)
		r:=httptest.NewRequest("POST","https://fixture.invalid/v1/link-report",bytes.NewReader(body))
		r.Header.Set("Content-Type","application/json")
		r.TLS=&tls.ConnectionState{VerifiedChains:[][]*x509.Certificate{{{RawSubjectPublicKeyInfo:[]byte("entry")}}}}
		w:=httptest.NewRecorder()
		s.receiveLink(w,r)
		return w.Code
	}
	if post(101)!=403 || post(42)!=204{t.Fatal("load validation failed")}
}
