package platform

import (
    "crypto/ed25519"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "net/netip"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestAndroidTCPAssignment(t *testing.T) {
    root, key, err := ed25519.GenerateKey(nil)
    must(t, err)
    _, signer, err := ed25519.GenerateKey(nil)
    must(t, err)
    mobile, private, err := ed25519.GenerateKey(nil)
    must(t, err)
    now := time.Unix(100, 0)
    pin := func(s string) string { return fmt.Sprintf("%x",catalog.Fingerprint([]byte(s))) }
    req := catalog.Request{Game:"race",Region:"eu",Category:"gameplay",Transport:"tcp",
        Peer:catalog.Fingerprint([]byte("phone")), Application:catalog.Fingerprint([]byte("apk"))}
    app := hex.EncodeToString(req.Application[:])
    route := mobileRoute{Package:"org.example.race", Endpoint:"192.0.2.3:49101", Name:"relay.routerx.test"}
    v := issuer{root:root,signer:signer,revision:1,mobile:&mobileIssuer{key:private,
        routes:map[catalog.Request]mobileRoute{req:route}}}
    identity := catalog.Identity{Platform:"android",Image:route.Package,Version:"42",Publisher:pin("studio"),Application:app}
    build := catalog.Build{Identity:identity,Role:"game",Regions:[]string{"eu"},ReviewSHA256:pin("review")}
    rule := catalog.Rule{Game:req.Game,Region:req.Region,Category:req.Category,Transport:req.Transport,
        Application:req.Application,Target:netip.MustParseAddrPort("192.0.2.1:49100")}
    policy := catalog.Catalog{Version:1,Expires:200,Rules:[]catalog.Rule{rule},
        Library:&catalog.Library{Titles:[]catalog.Title{{Game:req.Game,Name:"Race",Revision:1,Builds:[]catalog.Build{build}}}}}
    signed := func() []byte {
        raw,e:=json.Marshal(policy)
        must(t,e)
        return append(raw,ed25519.Sign(key,append([]byte(catalog.Domain),raw...))...)
    }
    raw:=signed()
    proof,err:=catalog.Issue(raw,root,signer,1,req,now)
    must(t,err)
    issue:=func(data,grant []byte)([]byte,error){
        return v.mobileProfile([]catalog.Request{req},[][]byte{grant},now,data)
    }
    profile,err:=issue(raw,proof)
    must(t,err)
    body:=profile[:len(profile)-64]
    if !ed25519.Verify(mobile,body,profile[len(body):]) ||
        string(body)!=fmt.Sprintf("routerx/android/tcp1 %s %s:42:%s %s %s %s 200",
            route.Package,identity.Publisher,app,rule.Target,route.Endpoint,route.Name){
        t.Fatal("wrong TCP assignment")
    }
    for _,body:=range []string{"udp 192.0.2.1:49100","tcp 192.0.2.1:49102"}{
        other:=append(req.Peer[:],"routerx/game/1 "+body+" 200"...)
        if _,e:=issue(raw,append(other,ed25519.Sign(signer,other)...));e==nil{t.Fatal("cross-scope delivery")}
    }
    policy.Library=nil
    if _,e:=issue(signed(),proof);e==nil{t.Fatal("legacy signer-only assignment")}
}
