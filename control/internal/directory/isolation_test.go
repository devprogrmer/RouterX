package directory

import (
    "crypto/ed25519"
    "encoding/json"
    "fmt"
    "net/netip"
    "os"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

// Real rows determine case coverage only. No real ID, publisher, package,
// store URL or endpoint is ever inserted in a signed test policy.
func TestReferenceIsolation(t *testing.T) {
    raw,err:=os.ReadFile("../../registry/directory.json")
    if err!=nil {t.Fatal(err)}
    d,err:=Load(raw)
    if err!=nil {t.Fatal(err)}
    pub,key,err:=ed25519.GenerateKey(nil)
    if err!=nil {t.Fatal(err)}
    now:=time.Unix(100,0)
    cases:=0
    for index,row:=range d.rows {
        for platform,source:=range map[string]string{"windows":row.Windows,"android":row.Android} {
            if source=="" {continue}
            cases++
            t.Run(row.Game+"/"+platform,func(t *testing.T){
                id:=fmt.Sprintf("fixture-%s-%d",platform,index)
                image:="fixture.exe"
                if platform=="android" {image="org.example.fixture"}
                app:=catalog.Fingerprint([]byte(id))
                identity:=catalog.Identity{Platform:platform,Image:image,Version:"1",
                    Publisher:fmt.Sprintf("%x",catalog.Fingerprint([]byte("fixture issuer"))),Application:fmt.Sprintf("%x",app)}
                build:=catalog.Build{Identity:identity,Role:"game",Regions:[]string{"test"},
                    ReviewSHA256:fmt.Sprintf("%x",catalog.Fingerprint([]byte("fixture review")))}
                request:=catalog.SignInput{Version:1,Expires:1000,
                    Titles:[]catalog.Title{{Game:id,Name:"Fixture",Revision:1,Builds:[]catalog.Build{build}}},
                    Rules:[]catalog.RuleInput{{Game:id,Region:"test",Application:identity.Application,
                        Category:"gameplay",Transport:"udp",Target:netip.MustParseAddrPort("192.0.2.1:49100")}}}
                payload,err:=json.Marshal(request)
                if err!=nil {t.Fatal(err)}
                signed,err:=catalog.SignRequest(payload,key,nil,now)
                if err!=nil {t.Fatal(err)}
                if _,err=catalog.Discover(signed,pub,1,now,identity,"test");err!=nil {t.Fatal(err)}
                identity.Publisher=identity.Application
                if _,err=catalog.Discover(signed,pub,1,now,identity,"test");err==nil {t.Fatal("publisher substitution")}
                q:=catalog.Request{Game:id,Region:"test",Category:"gameplay",Transport:"udp",Application:app,Peer:[32]byte{1}}
                if _,err=catalog.Issue(signed,pub,key,1,q,now);err!=nil {t.Fatal(err)}
                wrongTitle,wrongBuild,wrongRegion,download:=q,q,q,q
                wrongTitle.Game=row.Game
                wrongBuild.Application[0]^=1
                wrongRegion.Region="other"
                download.Category="download"
                for _,bad:=range []catalog.Request{wrongTitle,wrongBuild,wrongRegion,download} {
                    if _,err=catalog.Issue(signed,pub,key,1,bad,now);err==nil {t.Fatal("cross-scope authorization")}
                }
            })
        }
    }
    t.Logf("G01 synthetic isolation cases=%d commercial approvals=0",cases)
}
