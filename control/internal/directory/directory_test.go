package directory

import (
    "bytes"
    "encoding/json"
    "fmt"
    "os"
    "reflect"
    "sync"
    "testing"
    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestDirectory(t *testing.T) {
    raw, err := os.ReadFile("../../registry/directory.json")
    if err != nil { t.Fatal(err) }
    raw=bytes.TrimSpace(raw)
    d, err := Load(raw)
    if err != nil { t.Fatal(err) }
    data, err := os.ReadFile("../../registry/priorities.json")
    var seed catalog.SignInput
    if err != nil || json.Unmarshal(data,&seed)!=nil || len(seed.Titles)!=len(d.rows) { t.Fatal("template drift") }
    ids:=map[string]string{}
    labels:=map[string]Entry{}
    for _,r:=range d.rows { ids[r.Game]=r.Name; labels[r.Game]=r }
    for _,s:=range seed.Titles {
        if labels[s.Game].Persian!=s.Persian || labels[s.Game].Alias!=s.Aliases { t.Fatal("template labels",s.Game) }
        if ids[s.Game]!=s.Name || len(s.Builds)!=0 { t.Fatal(s.Game) }
        delete(ids,s.Game)
    }
    for _,q:=range []string{"کانتر","كانتر","Cs2","  counter-STRIKE  "} {
        p,err:=d.Search(q,"windows",0,10)
        if err!=nil || p.Total!=1 || p.Items[0].Game!="cs2" || p.Routable { t.Fatal(q,p,err) }
    }
    for _,os:=range []string{"android","windows"} {
        p,err:=d.Search("Albion",os,0,1)
        if err!=nil || p.Total!=1 { t.Fatal(os,p) }
    }
    for _,bad:=range [][]byte{raw[:len(raw)-1],append(bytes.Clone(raw),'1'),bytes.Replace(raw,[]byte("{"),[]byte(`{"Rules":[],`),1),bytes.Replace(raw,[]byte("{"),[]byte(`{"Game":"hidden",`),1),bytes.ReplaceAll(raw,[]byte("https:"),[]byte("http:")),bytes.ReplaceAll(raw,[]byte("dota-2"),[]byte("cs2"))} {
        if _,err:=Load(bad);err==nil { t.Fatal("accepted corrupt directory") }
    }
    if _,err:=d.Search("","linux",0,2);err==nil { t.Fatal("filter") }
    if _,err:=d.Search("","",-1,2);err==nil { t.Fatal("offset") }
    if _,err:=d.Search("","",0,101);err==nil { t.Fatal("limit") }
    var wg sync.WaitGroup
    for i:=range 16 {
        wg.Go(func(){
            a,err:=d.Search("","",i,2)
            if err!=nil || len(a.Items)!=2 || a.Items[0].Game>=a.Items[1].Game { t.Error("page") }
        })
    }
    wg.Wait()
}

func fixture(n int) []byte {
    rows:=make([]Entry,n)
    for i:=range rows {
        id:=fmt.Sprintf("fixture-%05d",i)
        rows[i]=Entry{id,id,"نمونه "+id,"alias "+id,"studio","publisher","https://store.steampowered.com/app/"+fmt.Sprint(i+1)+"/",""}
    }
    data,_:=json.Marshal(rows)
    return data
}

func TestIndexedSearchMatchesScan(t *testing.T) {
    var rows []Entry
    if err:=json.Unmarshal(fixture(1027),&rows);err!=nil { t.Fatal(err) }
    for i:=range rows {
        if i%3!=0 { rows[i].Android=fmt.Sprintf("https://play.google.com/store/apps/details?id=com.fixture.g%d",i) }
        if i%3==1 { rows[i].Windows="" }
        if i%5==0 { rows[i].Alias="بازیکن‌ کوچک" }
    }
    data,err:=json.Marshal(rows)
    if err!=nil { t.Fatal(err) }
    d,err:=Load(data)
    if err!=nil || d.words!=17 { t.Fatal("missing index",err) }
    scan:=*d
    scan.words=0
    for _,q:=range []string{"","x","fi","fix","IXtuRe-01026","بازيكن  كوچك","نمونه","fixture-00063","-00064","09","publisher","missing","000 alias"} {
        for _,platform:=range []string{"","windows","android"} {
            for _,off:=range []int{0,7,63,1024,2000} {
                got,e:=d.Search(q,platform,off,13)
                want,err:=scan.Search(q,platform,off,13)
                if e!=nil || err!=nil || !reflect.DeepEqual(got,want) { t.Fatalf("%q %s %d",q,platform,off) }
            }
        }
    }
}

func BenchmarkDirectory(b *testing.B) {
    for _,n:=range []int{100,500,1000,5000,10000,50000} {
        b.Run(fmt.Sprint(n),func(b *testing.B){
            data:=fixture(n)
            d,err:=Load(data)
            if err!=nil { b.Fatal(err) }
            b.Run("load",func(b *testing.B){
                for b.Loop(){ if _,err:=Load(data);err!=nil { b.Fatal(err) } }
                b.ReportMetric(float64(len(data)),"bytes/file")
            })
            q:=fmt.Sprintf("fixture-%05d",n-1)
            if n==500 || n==50000 {
                next:=bytes.Replace(data,[]byte("alias "+q),[]byte("updated alias"),1)
                patch,err:=Delta(data,next)
                if err!=nil || bytes.Equal(data,next) || len(patch)>=len(next) { b.Fatal("delta",err) }
                b.Run("delta",func(b *testing.B){
                    for b.Loop(){
                        got,err:=Delta(data,next)
                        if err!=nil || !bytes.Equal(got,patch) { b.Fatal("delta generation",err) }
                    }
                    b.ReportMetric(float64(len(next))/float64(len(patch)),"full/delta")
                })
                b.Run("apply",func(b *testing.B){
                    for b.Loop(){
                        got,err:=Apply(data,patch)
                        if err!=nil || !bytes.Equal(got,next) { b.Fatal("apply",err) }
                    }
                    b.ReportMetric(float64(len(patch)),"bytes/delta")
                })
                scan:=*d
                scan.words=0
                b.Run("linear",func(b *testing.B){
                    for b.Loop(){ p,err:=scan.Search(q,"windows",0,20);if err!=nil||p.Total!=1 { b.Fatal(err) } }
                })
            }
            b.Run("search",func(b *testing.B){
                for b.Loop(){ p,err:=d.Search(q,"windows",0,20);if err!=nil||p.Total!=1 { b.Fatal(err) } }
            })
            b.Run("filter",func(b *testing.B){
                for b.Loop(){ p,err:=d.Search("","windows",0,20);if err!=nil||p.Total!=n { b.Fatal(err) } }
            })
            b.Run("parallel",func(b *testing.B){
                b.RunParallel(func(pb *testing.PB){
                    for pb.Next(){ p,err:=d.Search(q,"",0,20);if err!=nil||p.Total!=1 { b.Error("parallel search") } }
                })
            })
        })
    }
}
