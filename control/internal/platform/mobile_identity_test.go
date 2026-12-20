package platform

import (
    "encoding/hex"
    "testing"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestMobileBuildSelection(t *testing.T){
    app:=catalog.Fingerprint([]byte("apk"))
    signer:=catalog.Fingerprint([]byte("signer"))
    digest:=hex.EncodeToString(app[:])
    cert:=hex.EncodeToString(signer[:])
    q:=catalog.Request{Game:"match",Region:"eu",Application:app}
    const pkg="org.example.match"
    p:=catalog.Catalog{}
    if got,ok:=mobileIdentity(p,q,pkg);!ok || got!=digest{t.Fatal("legacy selector")}
    b:=catalog.Build{Identity:catalog.Identity{Image:pkg,Version:"42",Platform:"android",Application:digest,Publisher:cert},Role:"game",Regions:[]string{"eu"}}
    p.Library=&catalog.Library{Titles:[]catalog.Title{{Game:"match",Builds:[]catalog.Build{b}}}}
    if got,ok:=mobileIdentity(p,q,pkg);!ok || got!=cert+":42:"+digest{t.Fatal("wrong installed identity")}
    if _,ok:=mobileIdentity(p,q,pkg+".other");ok{t.Fatal("other package")}
    for _,change:=range []func(*catalog.Build){
        func(x *catalog.Build){x.Role="launcher"},
        func(x *catalog.Build){x.Role="helper"},
        func(x *catalog.Build){x.Platform="windows"},
        func(x *catalog.Build){x.Regions=[]string{"ap"}},
        func(x *catalog.Build){x.Application=cert},
    }{
        candidate:=b
        change(&candidate)
        p.Library.Titles[0].Builds[0]=candidate
        if _,ok:=mobileIdentity(p,q,pkg);ok{t.Fatal("non-game or mismatched build")}
    }
}
