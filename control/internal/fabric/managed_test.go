package fabric

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"testing"
	"time"
)

func TestManagedCapacity(t *testing.T){
	pub,key,err:=ed25519.GenerateKey(nil)
	if err!=nil{t.Fatal(err)}
	now:=time.Unix(100,0)
	req:=PairRequest{Generation:1,NotBefore:90,Expires:400,Port:39100}
	for i:=byte(1);i<=18;i++{
		n:=Node{ID:fmt.Sprintf("n%d",i),Region:"east",Role:"egress",State:"active",MaxLinks:1,PublicKey:[32]byte{i}}
		if i==1{n.Region="west";n.Role="ingress";n.MaxLinks=16}
		pool:="red"
		if i==18{pool="blue"}
		req.Members=append(req.Members,Member{Node:n,Pool:pool,WireKey:[32]byte{99,i},
			Overlay:netip.AddrFrom4([4]byte{10,1,1,i}),
			Underlay:netip.AddrPortFrom(netip.AddrFrom4([4]byte{192,0,2,i}),39155)})
	}
	blob,err:=BuildPairs(req,key,now)
	if err!=nil{t.Fatal(err)}
	var s Snapshot
	if json.Unmarshal(blob[:len(blob)-64],&s)!=nil || len(s.Edges)!=16 || s.Sets["n18"]!=nil{t.Fatal("pool boundary")}
	first:=req.Members[0]
	plan,err:=Reconcile(pub,blob,"n1",first.Node.PublicKey,Fence{},nil,now)
	if err!=nil || !plan.ManagedSet || len(plan.Establish)!=16{t.Fatal("incomplete set",err)}
	leases,err:=VerifyAssignment(pub,plan.Wire,first.WireKey,now)
	if err!=nil || len(leases)!=16 || len(plan.Wire)<=2048{t.Fatal("managed frame",err)}
	if _,err=VerifyLinks(pub,plan.Wire,first.WireKey,now);err==nil{t.Fatal("managed proof accepted standalone")}
	body,err:=json.Marshal(WireSet{Peers:leases})
	if err!=nil{t.Fatal(err)}
	standalone,err:=SignWireSet(body,key,now)
	if err!=nil{t.Fatal(err)}
	if _,err=VerifyAssignment(pub,standalone,first.WireKey,now);err==nil{t.Fatal("standalone set promoted")}
	if _,err=VerifyAssignment(pub,plan.Wire,req.Members[1].WireKey,now);err==nil{t.Fatal("wrong worker")}
	for _,change:=range []func([]Member){
		func(m []Member){m[1].Pool="blue"},
		func(m []Member){m[1].Node.State="drain"},
		func(m []Member){m[0].Node.MaxLinks=17},
		func(m []Member){m[2].Overlay=m[1].Overlay},
		func(m []Member){m[2].Underlay=m[1].Underlay},
		func(m []Member){m[2].WireKey=m[1].WireKey},
	}{
		bad:=req
		bad.Members=slices.Clone(req.Members)
		change(bad.Members)
		if out,e:=BuildPairs(bad,key,now);e==nil || out!=nil{t.Fatal("partial or ambiguous plan")}
	}
	slices.Reverse(req.Members)
	if out,e:=BuildPairs(req,key,now);e!=nil || !bytes.Equal(out,blob){t.Fatal("non-deterministic allocation")}
	d:=sha256.Sum256(blob)
	req.PreviousSHA256=hex.EncodeToString(d[:])
	req.Generation++
	req.Expires++
	next,err:=NextPairs(req,key,blob,now)
	if err!=nil{t.Fatal(err)}
	p,err:=Reconcile(pub,next,"n1",first.Node.PublicKey,plan.Next,nil,now)
	if err!=nil || !CanRenew(plan.Wire,p.Wire,now){t.Fatal("renewal refused",err)}
	group,err:=openManaged(pub,p.Wire,now)
	if err!=nil{t.Fatal(err)}
	group.Pool="blue"
	wrong,err:=signManaged(managedDomain,group,key)
	if err!=nil{t.Fatal(err)}
	if CanRenew(plan.Wire,wrong,now){t.Fatal("pool switch renewed")}
	if json.Unmarshal(next[:len(next)-64],&s)!=nil{t.Fatal("renewed snapshot")}
	s.Sets["n1"]=wrong
	if _,err=s.assignment(pub,"n1",now);err==nil{t.Fatal("mismatched pool")}
}
