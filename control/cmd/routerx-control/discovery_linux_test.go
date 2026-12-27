package main

import (
    "bytes"
    "crypto/ed25519"
    "encoding/hex"
    "encoding/json"
    "net/netip"
    "os"
    "path/filepath"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestDiscoverCommand(t *testing.T){
    pub,key,err:=ed25519.GenerateKey(nil)
    if err!=nil{t.Fatal(err)}
    a,p:=catalog.Fingerprint([]byte("binary")),catalog.Fingerprint([]byte("publisher"))
    id:=catalog.Identity{Platform:"windows",Image:"fixture.exe",Version:"2",Publisher:hex.EncodeToString(p[:]),Application:hex.EncodeToString(a[:])}
    dir:=t.TempDir()
    now:=time.Now()
    evidence:=catalog.Fingerprint([]byte("disposable evidence"))
    review:=buildReview{Game:"fixture",Identity:id,Role:"game",Regions:[]string{"eu"},VerifiedAt:now.Unix()-10,ValidUntil:now.Unix()+3600,
        SourceVerified:true,PublisherVerified:true,CompatibilityReviewed:true,EvidenceSHA256:hex.EncodeToString(evidence[:])}
    record,err:=json.Marshal(review)
    if err!=nil{t.Fatal(err)}
    hash:=catalog.Fingerprint(record)
    reviewID:=hex.EncodeToString(hash[:])
    build:=catalog.Build{ReviewSHA256:reviewID,Identity:id,Role:"game",Regions:[]string{"eu"}}
    rule:=catalog.RuleInput{Game:"fixture",Region:"eu",Application:id.Application,Category:"gameplay",Transport:"udp",Target:netip.MustParseAddrPort("192.0.2.1:49100")}
    input:=catalog.SignInput{Version:1,Expires:time.Now().Unix()+600,Rules:[]catalog.RuleInput{rule},Titles:[]catalog.Title{{Game:"fixture",Name:"Fixture",Revision:1,Builds:[]catalog.Build{build}}}}
    b,err:=json.Marshal(input)
    if err!=nil{t.Fatal(err)}
    dirs:=[]string{dir}
    if checkReviews(b,nil,now)==nil || checkReviews(b,dirs,now)==nil{t.Fatal("missing review")}
    path:=filepath.Join(dir,reviewID+".json")
    if err=os.WriteFile(path,record,0600);err!=nil{t.Fatal(err)}
    if err=checkReviews(b,dirs,now);err!=nil{t.Fatal(err)}
    if checkReviews(b,dirs,now.Add(-time.Hour))==nil{t.Fatal("future review")}
    changed:=input
    changed.Expires=review.ValidUntil+1
    late,_:=json.Marshal(changed)
    if checkReviews(late,dirs,now)==nil{t.Fatal("catalog outlived review")}
    changed=input
    changed.Titles[0].Builds[0].Publisher=hex.EncodeToString(evidence[:])
    swapped,_:=json.Marshal(changed)
    if checkReviews(swapped,dirs,now)==nil{t.Fatal("wrong publisher")}
    if err=os.WriteFile(path,append(record,' '),0600);err!=nil{t.Fatal(err)}
    if checkReviews(b,dirs,now)==nil{t.Fatal("modified review")}
    raw,err:=catalog.SignRequest(b,key,nil,time.Now())
    if err!=nil{t.Fatal(err)}
    args:=[]string{filepath.Join(dir,"catalog"),filepath.Join(dir,"root"),"1","eu"}
    if err=os.WriteFile(args[0],raw,0600);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(args[1],pub,0600);err!=nil{t.Fatal(err)}
    base:=catalog.Fingerprint(raw)
    closed:=catalog.SignInput{Version:2,Expires:input.Expires,PreviousSHA256:hex.EncodeToString(base[:]),
        Rules:[]catalog.RuleInput{},Titles:[]catalog.Title{{Game:"fixture",Name:"Fixture",Revision:2,Builds:[]catalog.Build{}}}}
    body,err:=json.Marshal(closed)
    if err!=nil{t.Fatal(err)}
    target,err:=catalog.SignRequest(body,key,raw,now)
    if err!=nil{t.Fatal(err)}
    next,patch,staged:=filepath.Join(dir,"next"),filepath.Join(dir,"delta"),filepath.Join(dir,"staged")
    if err=os.WriteFile(next,target,0600);err!=nil{t.Fatal(err)}
    if err=catalogChange("catalog-delta",[]string{args[0],next,args[1],patch});err!=nil{t.Fatal(err)}
    if err=catalogChange("catalog-apply",[]string{args[0],patch,args[1],staged});err!=nil{t.Fatal(err)}
    if catalogChange("catalog-apply",[]string{args[0],patch,args[1],args[0]})==nil{t.Fatal("replaced base")}
    if actual,e:=os.ReadFile(staged);e!=nil || !bytes.Equal(actual,target){t.Fatal("staged generation",e)}
    data,err:=json.Marshal(id)
    if err!=nil{t.Fatal(err)}
    var out bytes.Buffer
    if err=discover(args,bytes.NewReader(data),&out);err!=nil{t.Fatal(err)}
    if out.String()!=`{"Game":"fixture","Name":"Fixture","Role":"game","Revision":1,"Regions":["eu"]}`+"\n"{t.Fatal("unexpected output")}
    for _,bad:=range [][]byte{append([]byte(`{"Version":"1",`),data[1:]...),append(data,'x'),bytes.Repeat([]byte(" "),1025)}{
        out.Reset()
        if discover(args,bytes.NewReader(bad),&out)==nil || out.Len()!=0{t.Fatal("invalid observation accepted")}
    }
}

func TestRegistryExpansion(t *testing.T){
    data,err:=os.ReadFile("../../registry/priorities.json")
    if err!=nil{t.Fatal(err)}
    var req catalog.SignInput
    if err=json.Unmarshal(data,&req);err!=nil{t.Fatal(err)}
    canonical,err:=json.Marshal(req)
    if err!=nil || !bytes.Equal(bytes.TrimSpace(data),canonical) || req.Expires!=0 || len(req.Rules)!=0{t.Fatal("unsafe template")}
    required:=map[string]bool{}
    for _,id:=range []string{"cs2","dota-2","valorant","league-of-legends","fortnite","pubg","apex-legends","call-of-duty","rainbow-six-siege","overwatch-2"}{required[id]=true}
    for _,title:=range req.Titles{
        if len(title.Builds)!=0{t.Fatal("template approved a build")}
        delete(required,title.Game)
    }
    if len(required)!=0{t.Fatal("missing priorities",required)}
    markets:=map[string]bool{"eu":true,"me":true,"tr":true,"asia":true,"na":true}
    for _,m:=range req.Markets{delete(markets,m.ID)}
    if len(markets)!=0{t.Fatal("missing markets",markets)}
    root,key,err:=ed25519.GenerateKey(nil)
    if err!=nil{t.Fatal(err)}
    if _,err=catalog.SignRequest(data,key,nil,time.Now());err==nil{t.Fatal("template issued")}
    req.Expires=time.Now().Unix()+600
    req.Markets=append(req.Markets,catalog.Market{ID:"oce",Name:"Oceania"})
    req.Titles=append(req.Titles,catalog.Title{Game:"fixture",Name:"Fixture",Revision:1,Builds:[]catalog.Build{}})
    draft,_:=json.Marshal(req)
    signed,err:=catalog.SignRequest(draft,key,nil,time.Now())
    if err!=nil{t.Fatal(err)}
    dir:=t.TempDir()
    args:=[]string{filepath.Join(dir,"signed"),filepath.Join(dir,"root"),"1"}
    if err=os.WriteFile(args[0],signed,0600);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(args[1],root,0600);err!=nil{t.Fatal(err)}
    var out bytes.Buffer
    if err=listLibrary(args,&out);err!=nil{t.Fatal(err)}
    var view struct{Titles []listing;Markets []catalog.Market}
    if json.Unmarshal(out.Bytes(),&view)!=nil || len(view.Titles)!=len(req.Titles) || len(view.Markets)!=len(req.Markets){t.Fatal("lost expansion")}
    for _,title:=range view.Titles{
        if title.PlayableRegions==nil || len(title.PlayableRegions)!=0{t.Fatal("unreviewed game playable")}
    }
    args[2]="2"
    out.Reset()
    if listLibrary(args,&out)==nil || out.Len()!=0{t.Fatal("stale library")}
    // Move just the synthetic title into service in the added market.
    child:=req
    child.Version++
    prior:=catalog.Fingerprint(signed)
    child.PreviousSHA256=hex.EncodeToString(prior[:])
    app,issuer,record:=catalog.Fingerprint([]byte("fixture")),catalog.Fingerprint([]byte("test signer")),catalog.Fingerprint([]byte("test review"))
    id:=catalog.Identity{Platform:"windows",Image:"fixture.exe",Version:"1",Application:hex.EncodeToString(app[:]),Publisher:hex.EncodeToString(issuer[:])}
    child.Titles=append([]catalog.Title(nil),req.Titles...)
    title:=&child.Titles[len(child.Titles)-1]
    title.Revision++
    title.Builds=[]catalog.Build{{Identity:id,Role:"game",Regions:[]string{"oce"},ReviewSHA256:hex.EncodeToString(record[:])}}
    child.Rules=[]catalog.RuleInput{{Game:title.Game,Region:"oce",Application:id.Application,Category:"gameplay",Transport:"udp",Target:netip.MustParseAddrPort("192.0.2.1:49100")}}
    updated,_:=json.Marshal(child)
    live,err:=catalog.SignRequest(updated,key,signed,time.Now())
    if err!=nil{t.Fatal(err)}
    if _,err=catalog.Discover(live,root,2,time.Now(),id,"oce");err!=nil{t.Fatal(err)}
    query:=catalog.Request{Game:"fixture",Region:"oce",Application:app,Peer:catalog.Fingerprint([]byte("test peer")),Category:"gameplay",Transport:"udp"}
    if _,err=catalog.Issue(live,root,key,2,query,time.Now());err!=nil{t.Fatal(err)}
    query.Game="cs2"
    if _,err=catalog.Issue(live,root,key,2,query,time.Now());err==nil{t.Fatal("unreviewed title inherited route")}
    child.Markets=child.Markets[:len(child.Markets)-1]
    updated,_=json.Marshal(child)
    if _,err=catalog.SignRequest(updated,key,signed,time.Now());err==nil{t.Fatal("unknown market")}
    req.Markets=append(req.Markets,req.Markets[0])
    draft,_=json.Marshal(req)
    if _,err=catalog.SignRequest(draft,key,nil,time.Now());err==nil{t.Fatal("duplicate market")}
}
