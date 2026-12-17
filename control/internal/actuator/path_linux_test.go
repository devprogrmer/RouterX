package actuator

import (
    "encoding/base64"
    "net/netip"
    "strings"
    "testing"

    "github.com/devprogrmer/RouterX/control/internal/fabric"
)

func TestUnderlayBounds(t *testing.T){
    for _,v6:=range []bool{false,true}{
        overhead:=60
        if v6 {overhead=80}
        for size:=0;size<=9000;size++{
            mtu:=overlaySize(size,v6)
            if size < 1280+overhead{
                if mtu!=0{t.Fatal("unsupported path allowed")}
            }else if mtu<1280 || mtu>1320 || ((mtu+15)&^15)+overhead>size{
                t.Fatalf("route %d, overlay %d, overhead %d",size,mtu,overhead)
            }
        }
    }
}

func TestRoamedPeerLimits(t *testing.T){
    a:=fabric.WireLease{PeerKey:[32]byte{1},Remote:netip.MustParseAddr("fd47:48::2")}
    b:=fabric.WireLease{PeerKey:[32]byte{2},Remote:netip.MustParseAddr("fd47:48::3")}
    leases:=[]fabric.WireLease{a,b}
    first:=base64.StdEncoding.EncodeToString(a.PeerKey[:])+"\t192.0.2.1:39155\n"
    second:=base64.StdEncoding.EncodeToString(b.PeerKey[:])+"\t[2001:db8::4]:39155\n"
    lookup:=func(addr netip.AddrPort)int{
        if addr.Addr().Is6(){return 1280}
        return 1320
    }
    if got:=limits(leases,second+first,lookup);got.mtu!=1280 || got.blocked!=""{t.Fatal("shared limit missing")}
    for _,raw:=range []string{first,first+"invalid endpoint\n",first+strings.Replace(second,"39155","bad",1)}{
        got:=limits(leases,raw,lookup)
        if got.mtu!=1320 || strings.Count(got.blocked,"fd47:48::3")!=2 || strings.Contains(got.blocked,"fd47:48::2"){
            t.Fatal("missing peer not isolated")
        }
    }
    if got:=limits(leases,first+second,func(netip.AddrPort)int{return 0});strings.Count(got.blocked,"drop")!=4{
        t.Fatal("unknown paths not fenced")
    }
}
