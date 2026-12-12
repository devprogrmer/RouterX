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
