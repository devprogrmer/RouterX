package fabric
import (
 "crypto/ed25519"
 "encoding/json"
 "net/netip"
 "testing"
 "time"
)
func TestBoundWireHalves(t *testing.T){
 pub,key,err:=ed25519.GenerateKey(nil);if err!=nil{t.Fatal(err)}
 now:=time.Unix(100,0)
 edge:=Edge{"first","second"}
 pack:=func(v WireLease)[]byte{
 data,err:=json.Marshal(v);if err!=nil{t.Fatal(err)}
 return append(data,ed25519.Sign(key,append([]byte(WireDomain),data...))...)
 }
 left:=WireLease{LocalKey:[32]byte{1},PeerKey:[32]byte{2},Local:netip.MustParseAddr("10.0.0.1"),Remote:netip.MustParseAddr("10.0.0.2"),Underlay:netip.MustParseAddrPort("192.0.2.2:4001"),Listen:4000,Port:4002,Ingress:true,Expires:180}
 right:=WireLease{LocalKey:left.PeerKey,PeerKey:left.LocalKey,Local:left.Remote,Remote:left.Local,Underlay:netip.MustParseAddrPort("192.0.2.1:4000"),Listen:4001,Port:4002,Expires:180}
 s:=Snapshot{Edges:[]Edge{edge},Nodes:make([]Node,2),Expires:180,Wires:[]WirePair{{edge,pack(left),pack(right)}}}
 if _,err:=s.assignment(pub,"first",now);err!=nil{t.Fatal(err)}
 right.Port++
 s.Wires[0].Reverse=pack(right)
 if _,err:=s.assignment(pub,"first",now);err==nil{t.Fatal("mismatched ACL accepted")}
 right.Port--;s.Wires[0].Reverse=pack(right)
 s.Expires--
 if _,err:=s.assignment(pub,"first",now);err==nil{t.Fatal("lease exceeds snapshot")}
 s.Expires++
 s.Edges=nil
 if _,err:=s.assignment(pub,"first",now);err==nil{t.Fatal("removed edge granted")}
}
func TestLeaseExtension(t *testing.T){
 now:=time.Unix(100,0)
 old:=WireLease{Expires:180,Port:49000,LocalKey:[32]byte{1},PeerKey:[32]byte{2}}
 next:=old
 next.Expires=300
 if !old.CanExtend(next,now)||old.CanExtend(old,now)||next.CanExtend(old,now)||old.CanExtend(next,time.Unix(180,0)){t.Fatal("incorrect lifetime boundary")}
 for _,change:=range []func(*WireLease){
  func(w *WireLease){w.Port++},
  func(w *WireLease){w.LocalKey[0]++},
  func(w *WireLease){w.PeerKey[0]++},
  func(w *WireLease){w.Listen++},
  func(w *WireLease){w.Ingress=!w.Ingress},
  func(w *WireLease){w.Underlay=netip.MustParseAddrPort("192.0.2.9:44000")},
  func(w *WireLease){w.Expires=1001},
 }{
  candidate:=next
  change(&candidate)
  if old.CanExtend(candidate,now){t.Fatal("changed scope accepted")}
 }
}

func TestOverlayFamily(t *testing.T) {
 pub,key,err:=ed25519.GenerateKey(nil)
 if err!=nil{t.Fatal(err)}
 now:=time.Unix(100,0)
 base:=WireLease{LocalKey:[32]byte{1},PeerKey:[32]byte{2},
  Local:netip.MustParseAddr("fd47:48::1"),Remote:netip.MustParseAddr("fd47:48::2"),
  Underlay:netip.MustParseAddrPort("[2001:db8::1]:4001"),Listen:4000,Port:4002,Ingress:true,Expires:180}
 verify:=func(w WireLease)error{
  t.Helper()
  body,err:=json.Marshal(w)
  if err!=nil{t.Fatal(err)}
  proof:=append(body,ed25519.Sign(key,append([]byte(WireDomain),body...))...)
  _,err=VerifyWire(pub,proof,w.LocalKey,now)
  return err
 }
 if err=verify(base);err!=nil{t.Fatal(err)}
 for _,addr:=range []string{"10.0.0.2","::ffff:10.0.0.2","fe80::1","fd47:48::2%test","2001:db8::2","fd47:48::1","::1","::"}{
  w:=base
  w.Remote=netip.MustParseAddr(addr)
  if verify(w)==nil{t.Fatal("unsafe overlay",addr)}
 }
 for _,addr:=range []string{"[::ffff:192.0.2.1]:4001","[fd47:48::1]:4001","[fd47:48::2]:4001"}{
  w:=base
  w.Underlay=netip.MustParseAddrPort(addr)
  if verify(w)==nil{t.Fatal("ambiguous underlay",addr)}
 }
}
