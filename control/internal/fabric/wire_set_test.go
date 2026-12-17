package fabric

import (
    "crypto/ed25519"
    "encoding/json"
    "net/netip"
    "testing"
    "time"
)

func TestWireSet(t *testing.T) {
    now:=time.Unix(100,0)
    pub,key,err:=ed25519.GenerateKey(nil)
    if err!=nil{t.Fatal(err)}
    a:=WireLease{LocalKey:[32]byte{1},PeerKey:[32]byte{2},Local:netip.MustParseAddr("fd47:48::1"),
        Remote:netip.MustParseAddr("fd47:48::2"),Underlay:netip.MustParseAddrPort("192.0.2.2:4001"),
        Listen:4000,Port:4002,Ingress:true,Expires:180}
    b:=a
    b.PeerKey=[32]byte{3}
    b.Remote=netip.MustParseAddr("fd47:48::3")
    b.Underlay=netip.MustParseAddrPort("192.0.2.3:4001")
    encode:=func(peers ...WireLease)[]byte{
        t.Helper()
        raw,e:=json.Marshal(WireSet{Peers:peers})
        if e!=nil{t.Fatal(e)}
        return raw
    }
    raw,err:=SignWireSet(encode(a,b),key,now)
    if err!=nil{t.Fatal(err)}
    got,e:=VerifyLinks(pub,raw,a.LocalKey,now)
    if e!=nil || len(got)!=2 || got[0]!=a || got[1]!=b{t.Fatal("incomplete set")}
    if _,e=VerifyWire(pub,raw,a.LocalKey,now);e==nil{t.Fatal("set accepted as renewable lease")}
    if _,e=VerifyLinks(pub,raw,b.PeerKey,now);e==nil{t.Fatal("wrong local identity")}
    if _,e=VerifyLinks(pub,raw,a.LocalKey,time.Unix(180,0));e==nil{t.Fatal("expired set")}
    raw[len(raw)-1]^=1
    if _,e=VerifyLinks(pub,raw,a.LocalKey,now);e==nil{t.Fatal("changed signature")}
    for _,bad:=range [][]byte{nil,encode(a),encode(a,a),append(encode(a,b),'x'),encode(make([]WireLease,17)...)}{
        if _,e=SignWireSet(bad,key,now);e==nil{t.Fatal("invalid membership")}
    }
    for _,mutate:=range []func(*WireLease){
        func(w *WireLease){w.LocalKey[0]++},
        func(w *WireLease){w.Local=netip.MustParseAddr("fd47:48::9")},
        func(w *WireLease){w.PeerKey=a.PeerKey},
        func(w *WireLease){w.Underlay=a.Underlay},
        func(w *WireLease){w.Underlay=netip.AddrPortFrom(a.Remote,5000)},
        func(w *WireLease){w.Remote=a.Remote},
        func(w *WireLease){w.Ingress=false},
        func(w *WireLease){w.Expires++},
        func(w *WireLease){w.Port++},
        func(w *WireLease){w.Listen++},
    }{
        changed:=b
        mutate(&changed)
        body:=encode(a,changed)
        if _,e=SignWireSet(body,key,now);e==nil{t.Fatal("policy mismatch allowed")}
        signed:=append(body,ed25519.Sign(key,append([]byte(wireSetDomain),body...))...)
        if _,e=VerifyLinks(pub,signed,a.LocalKey,now);e==nil{t.Fatal("accepted unsafe signed set")}
    }
}
