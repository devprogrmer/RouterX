package catalog

import (
    "bytes"
    "crypto/ed25519"
    "encoding/hex"
    "encoding/json"
    "net/netip"
    "testing"
    "fmt"
    "time"
)

func TestSignedLibrary(t *testing.T){
    pub,key,err:=ed25519.GenerateKey(nil)
    if err!=nil{t.Fatal(err)}
    now:=time.Unix(100,0)
    digest:=func(s string)string{b:=Fingerprint([]byte(s));return hex.EncodeToString(b[:])}
    game:=Identity{"windows","arena.exe","1.2",digest("studio"),digest("game")}
    launcher:=Identity{"windows","start.exe","3",digest("studio"),digest("launcher")}
    helper:=Identity{"windows","helper.exe","5",digest("studio"),digest("helper")}
    mobile:=Identity{"android","org.example.race","10",digest("other"),digest("mobile")}
    rule:=func(game,region,app string)RuleInput{
        return RuleInput{Game:game,Region:region,Application:app,Category:"gameplay",Transport:"udp",Target:netip.MustParseAddrPort("192.0.2.1:49100")}
    }
    input:=func()SignInput{
        return SignInput{Version:8,Expires:200,Rules:[]RuleInput{
            rule("arena","eu",game.Application),rule("arena","me",game.Application),rule("race","ap",mobile.Application),
        },Titles:[]Title{
            {"arena","Arena",1,[]Build{{game,"game",[]string{"eu","me"},digest("review game"),nil},{launcher,"launcher",[]string{"eu"},digest("review launcher"),nil},{helper,"helper",[]string{"me"},digest("review helper"),nil}},"",""},
            {"race","مسابقه",3,[]Build{{mobile,"game",[]string{"ap"},digest("review mobile"),nil}},"",""},
        }}
    }
    sign:=func(p SignInput,previous []byte)([]byte,error){
        t.Helper()
        b,e:=json.Marshal(p)
        if e!=nil{t.Fatal(e)}
        return SignRequest(b,key,previous,now)
    }
    raw,err:=sign(input(),nil)
    if err!=nil{t.Fatal(err)}
    eu,e:=WindowsSlice(raw,key,now,"arena","eu",false)
    if e!=nil || !bytes.Contains(eu,[]byte("start.exe")) || bytes.Contains(eu,[]byte("helper.exe")) ||
        bytes.Contains(eu,[]byte("eu,me")) || !bytes.Contains(eu,[]byte("arena game arena.exe")) {t.Fatal("regional discovery",e)}
    euRoutes,e:=WindowsSlice(raw,key,now,"arena","eu",true)
    if e!=nil || !bytes.Contains(euRoutes,fmt.Appendf(nil," %x\narena eu ",Fingerprint(eu))) ||
        bytes.Contains(euRoutes,[]byte("arena me ")) || bytes.Contains(euRoutes,[]byte("race ap ")) {t.Fatal("regional binding",e)}
    for _,out:=range [][]byte{eu,euRoutes}{
        n:=len(out)-ed25519.SignatureSize
        if n<=0 || !ed25519.Verify(pub,out[:n],out[n:]){t.Fatal("unsigned slice")}
    }
    for _,routes:=range []bool{false,true}{
        for _,scope:=range [][2]string{{"arena","ap"},{"race","ap"},{"missing","eu"},{"arena",""},{"","eu"}}{
            if _,e:=WindowsSlice(raw,key,now,scope[0],scope[1],routes);e==nil{t.Fatal("broadened scope",scope)}
        }
        if _,e:=WindowsSlice(raw,key,time.Unix(200,0),"arena","eu",routes);e==nil{t.Fatal("expired slice")}
        if _,e:=WindowsSlice(raw[:len(raw)-1],key,now,"arena","eu",routes);e==nil{t.Fatal("truncated slice")}
    }
    for _,channel:=range []string{"steam","epic","riot","ea","ubisoft","battle.net","rockstar","microsoft","standalone"} {
        request:=input()
        builds:=request.Titles[0].Builds
        builds[1].Regions=[]string{"eu","me"}
        builds[1].Distribution=&Distribution{Channel:channel,Edition:"global",Publisher:"Studio",Directory:"Arena"}
        builds[0].Distribution=&Distribution{Channel:channel,Edition:"global",Publisher:"Studio",Directory:"Arena/Bin",LauncherSHA256:launcher.Application}
        signed,e:=sign(request,nil)
        if e!=nil { t.Fatal(channel,e) }
        projection,e:=WindowsLibrary(signed,key,now)
        if e!=nil || !bytes.HasPrefix(projection,[]byte("routerx/windows-library/3 ")) ||
            !bytes.Contains(projection,[]byte("\tArena\t"+channel+"\tArena/Bin\n")) { t.Fatal("wrong location",channel) }
        builds[1].Distribution.Edition="other"
        if _,e=sign(request,nil);e==nil { t.Fatal("cross-edition launcher") }
        builds[1].Distribution.Edition="global"
        for _,path:=range []string{"../other","C:/other","a/b.","a//b","NUL","Bin\tother"} {
            builds[0].Distribution.Directory=path
            if _,e=sign(request,nil);e==nil { t.Fatal("invalid folder",path) }
        }
    }
    localized:=input()
    localized.Titles[0].Persian="بازی‌ کوچک"
    localized.Titles[0].Aliases="Arena Online"
    named,err:=sign(localized,nil)
    if err!=nil { t.Fatal(err) }
    projected,err:=WindowsLibrary(named,key,now)
    if err!=nil || !bytes.HasPrefix(projected,[]byte("routerx/windows-library/2 ")) ||
        !bytes.Contains(projected,[]byte("eu,me\tArena بازی‌ کوچک Arena Online\n")) { t.Fatal("missing signed labels",err) }
    for _,bad:=range []string{"a\tb","a\nb","a\u202eb"," leading"} {
        localized.Titles[0].Aliases=bad
        if _,err:=sign(localized,nil);err==nil { t.Fatal("invalid search text") }
    }
    export,e:=WindowsLibrary(raw,key,now)
    if e!=nil{t.Fatal(e)}
    expected:=fmt.Sprintf("routerx/windows-library/1 8 200\narena game arena.exe 1.2 %s %s eu,me\narena launcher start.exe 3 %s %s eu\narena helper helper.exe 5 %s %s me\n",
        game.Publisher,game.Application,launcher.Publisher,launcher.Application,helper.Publisher,helper.Application)
    if len(export)!=len(expected)+64 || string(export[:len(expected)])!=expected || !ed25519.Verify(pub,[]byte(expected),export[len(expected):]){t.Fatal("wrong native projection")}
    if _,e=WindowsLibrary(raw,key,time.Unix(200,0));e==nil{t.Fatal("expired export")}
    routes,e:=WindowsRoutes(raw,key,now)
    body:=fmt.Sprintf("routerx/windows-routes/1 8 200 %x\narena eu %s gameplay udp 192.0.2.1:49100\narena me %s gameplay udp 192.0.2.1:49100\n",Fingerprint(export),game.Application,game.Application)
    if e!=nil || len(routes)!=len(body)+64 || string(routes[:len(body)])!=body || !ed25519.Verify(pub,[]byte(body),routes[len(body):]){t.Fatal("wrong service projection")}
    if _,e=WindowsRoutes(raw,key,time.Unix(200,0));e==nil{t.Fatal("expired service projection")}
    for _,tc:=range []struct{id Identity;region,role string}{
        {game,"eu","game"},{game,"me","game"},{mobile,"ap","game"},{launcher,"eu","launcher"},{helper,"me","helper"},
    }{
        m,e:=Discover(raw,pub,8,now,tc.id,tc.region)
        if e!=nil || m.Role!=tc.role{t.Fatal(tc.role,e)}
        app,_:=hex.DecodeString(tc.id.Application)
        req:=Request{m.Game,tc.region,"gameplay","udp",[32]byte(app),Fingerprint([]byte("peer"))}
        if _,e=Issue(raw,pub,key,8,req,now);(e==nil)!=(tc.role=="game"){t.Fatal("wrong grant",tc.role)}
    }
    for i:=0;i<5;i++{
        other:=game
        fields:=[]*string{&other.Platform,&other.Image,&other.Version,&other.Publisher,&other.Application}
        *fields[i]+="x"
        if _,e:=Discover(raw,pub,8,now,other,"eu");e==nil{t.Fatal("identity mismatch",i)}
    }
    if _,e:=Discover(raw,pub,8,now,game,"ap");e==nil{t.Fatal("cross-region")}
    if _,e:=Discover(raw,pub,9,now,game,"eu");e==nil{t.Fatal("stale revision")}
    if _,e:=Discover(raw,pub,8,time.Unix(200,0),game,"eu");e==nil{t.Fatal("expired")}
    for _,mutate:=range []func(*SignInput){
        func(p *SignInput){p.Rules[0].Application=helper.Application},
        func(p *SignInput){p.Rules[0].Region="ap"},
        func(p *SignInput){p.Titles[1].Builds[0].Application=game.Application},
        func(p *SignInput){p.Titles[0].Builds[0].Image="../arena.exe"},
        func(p *SignInput){p.Titles[0].Builds[0].Role="updater"},
        func(p *SignInput){p.Titles[0].Builds[0].Publisher=""},
        func(p *SignInput){p.Rules=p.Rules[1:]},
    }{
        p:=input();mutate(&p)
        if _,e:=sign(p,nil);e==nil{t.Fatal("invalid library signed")}
    }
    next:=input()
    next.Version++
    next.PreviousSHA256=digest(string(raw))
    update:=&next.Titles[0].Builds[0]
    update.Publisher=digest("new publisher")
    next.Titles[0].Revision++
    if _,e:=sign(next,raw);e==nil{t.Fatal("same bytes relabeled with another publisher")}
    next.Titles[0].Revision--
    update.Application=digest("new build")
    update.ReviewSHA256=digest("review replacement")
    next.Rules[0].Application=update.Application
    next.Rules[1].Application=update.Application
    if _,e:=sign(next,raw);e==nil{t.Fatal("changed publisher without title revision")}
    next.Titles[0].Revision++
    rotated,e:=sign(next,raw)
    if e!=nil{t.Fatal(e)}
    if _,e=Discover(rotated,pub,9,now,game,"eu");e==nil{t.Fatal("old build matched")}
    if _,e=Discover(rotated,pub,9,now,update.Identity,"eu");e!=nil{t.Fatal(e)}
    next.Version++
    next.PreviousSHA256=digest(string(rotated))
    next.Titles[0].Revision++
    next.Titles[0].Builds=[]Build{}
    next.Rules=next.Rules[2:]
    retired,e:=sign(next,rotated)
    if e!=nil{t.Fatal(e)}
    for _,routes:=range []bool{false,true}{
        cleared,err:=WindowsSlice(retired,key,now,"arena","eu",routes)
        if err!=nil || len(cleared)<=ed25519.SignatureSize{t.Fatal("withdrawal",err)}
        body:=cleared[:len(cleared)-ed25519.SignatureSize]
        if bytes.Count(body,[]byte("\n"))!=1 || !bytes.HasSuffix(body,[]byte("\n")) ||
            !ed25519.Verify(pub,body,cleared[len(body):]){t.Fatal("nonempty or invalid withdrawal")}
    }
    for _,pair:=range [][2][]byte{{raw,rotated},{rotated,retired}} {
        base,target:=pair[0],pair[1]
        patch,err:=CatalogDelta(base,target,pub,now)
        if err!=nil{t.Fatal(err)}
        got,err:=ApplyCatalogDelta(base,patch,pub,now)
        if err!=nil || !bytes.Equal(got,target){t.Fatal("signed reconstruction",err)}
        t.Logf("G01 signed full=%d patch=%d",len(target),len(patch))
        if _,err=ApplyCatalogDelta(target,patch,pub,now);err==nil{t.Fatal("replay")}
        if _,err=ApplyCatalogDelta(base,patch,pub,time.Unix(200,0));err==nil{t.Fatal("expired")}
        if _,err=CatalogDelta(target,base,pub,now);err==nil{t.Fatal("rollback")}
        for _,bad:=range [][]byte{patch[:len(patch)-1],append(bytes.Clone(patch),0),make([]byte,MaxPatch+1)}{
            if _,err=ApplyCatalogDelta(base,bad,pub,now);err==nil{t.Fatal("invalid delta")}
        }
        patch[len(patch)/2]^=1
        if _,err=ApplyCatalogDelta(base,patch,pub,now);err==nil{t.Fatal("altered delta")}
    }
    if _,e=Discover(retired,pub,10,now,update.Identity,"eu");e==nil{t.Fatal("retired build matched")}
    raw[0]^=1
    if _,e=Discover(raw,pub,8,now,game,"eu");e==nil{t.Fatal("tampered catalog")}
}
