package fabric

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"net/netip"
	"slices"
	"testing"
	"time"
)

func TestBuildPairs(t *testing.T){
	pub,key,e:=ed25519.GenerateKey(nil)
	if e!=nil{t.Fatal(e)}
	now:=time.Unix(100,0)
	member:=func(i byte,id,region,role string)Member{
		return Member{
			Node:Node{ID:id,Region:region,Role:role,PublicKey:[32]byte{i},MaxLinks:1,State:"active"},
			Pool:"game",WireKey:[32]byte{99,i},Overlay:netip.AddrFrom4([4]byte{10,1,1,i}),
			Underlay:netip.AddrPortFrom(netip.AddrFrom4([4]byte{192,0,2,i}),45000+uint16(i)),
		}
	}
	request:=PairRequest{Generation:2,NotBefore:90,Expires:480,Port:49000,Members:[]Member{
		member(1,"a","west","ingress"), member(2,"b","east","ingress"),
		member(3,"c","east","egress"), member(4,"d","south","egress"),
		member(5,"e","west","egress"),
	}}
	request.Members[4].Node.State="drain"
	blob,e:=BuildPairs(request,key,now)
	if e!=nil{t.Fatal(e)}
	var snapshot Snapshot
	if json.Unmarshal(blob[:len(blob)-64],&snapshot)!=nil || !slices.Equal(snapshot.Edges,[]Edge{{"b","c"},{"a","d"}}){t.Fatal("region preference or drain ignored")}
	for _,m:=range request.Members{
		p,e:=Reconcile(pub,blob,m.Node.ID,m.Node.PublicKey,Fence{},nil,now)
		if e!=nil{t.Fatal(e)}
		if m.Node.State=="drain"{
			if len(p.Wire)!=0{t.Fatal("draining exit assigned")}
			continue
		}
		w,e:=VerifyWire(pub,p.Wire,m.WireKey,now)
		if e!=nil||w.Local!=m.Overlay||w.Listen!=m.Underlay.Port(){t.Fatal("wrong signed half")}
	}
	reordered:=request
	reordered.Members=slices.Clone(request.Members)
	slices.Reverse(reordered.Members)
	if second,e:=BuildPairs(reordered,key,now);e!=nil||!bytes.Equal(blob,second){t.Fatal("order changed assignment")}
	for i,mutate:=range []func(*PairRequest){
		func(q *PairRequest){q.Members[2].Pool="other"},
		func(q *PairRequest){q.Members[3].Node.State="quarantine"},
		func(q *PairRequest){q.Members[2].Overlay=q.Members[0].Overlay},
		func(q *PairRequest){q.Members[3].WireKey=q.Members[0].WireKey},
		func(q *PairRequest){q.Members[1].Underlay=q.Members[0].Underlay},
		func(q *PairRequest){q.Members[1].Node.PublicKey=q.Members[0].Node.PublicKey},
		func(q *PairRequest){q.Expires=100},
		func(q *PairRequest){q.Port=0},
	}{
		q:=request
		q.Members=slices.Clone(request.Members)
		mutate(&q)
		if out,err:=BuildPairs(q,key,now);err==nil||out!=nil{t.Fatalf("invalid input %d accepted",i)}
	}
}
