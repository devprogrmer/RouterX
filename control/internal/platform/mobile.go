package platform

import (
    "bytes"
    "crypto/ed25519"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "net/netip"
    "os"
    "path/filepath"
    "regexp"
    "strings"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

// Android endpoints come from operator assignments. The caller cannot choose
// a package, certificate digest, server name or network address for a route.
type mobileRoute struct {
    Relay, Package, Endpoint, Name string
}

type mobileIssuer struct {
    key ed25519.PrivateKey
    routes map[catalog.Request]mobileRoute
}

var androidPackage = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)
var mobileDNSLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func loadMobile(dir string, v *issuer) (*mobileIssuer,error) {
    file:=func(name string)([]byte,error){return os.ReadFile(filepath.Join(dir,name))}
    doc,e:=file("mobile.json")
    if os.IsNotExist(e){return nil,nil}
    var rows []mobileRoute
    if e!=nil || len(doc)>1<<20 || json.Unmarshal(doc,&rows)!=nil ||
        len(rows)==0 || len(rows)>len(v.delivery){return nil,denied}
    canon,e:=json.Marshal(rows)
    if e!=nil || !bytes.Equal(canon,bytes.TrimSpace(doc)){return nil,denied}
    seed,e:=privateSeed(dir,"mobile.seed")
    defer clear(seed)
    pin,ep:=file("mobile.pub")
    if e!=nil || ep!=nil || len(seed)!=32 || bytes.Equal(seed,make([]byte,32)) ||
        bytes.Equal(pin,v.root) || bytes.Equal(pin,v.signer.Public().(ed25519.PublicKey)){return nil,denied}
    signer:=ed25519.NewKeyFromSeed(seed)
    if !bytes.Equal(pin,signer.Public().(ed25519.PublicKey)){return nil,denied}
    out:=&mobileIssuer{key:signer,routes:make(map[catalog.Request]mobileRoute)}
    for _,row:=range rows {
        id,e:=deliveryID(row.Relay)
        req,ok:=v.delivery[id]
        _,duplicate:=out.routes[req]
        addr,err:=netip.ParseAddrPort(row.Endpoint)
        if e!=nil || !ok || duplicate || (req.Transport!="udp" && req.Transport!="tcp") ||
            err!=nil || addr.String()!=row.Endpoint || !addr.Addr().IsGlobalUnicast() ||
            addr.Addr().Zone()!="" || addr.Addr().Is4In6() || addr.Port()==0 ||
            len(row.Package)>255 || !androidPackage.MatchString(row.Package) ||
            len(row.Name)>253 || !strings.Contains(row.Name,".") {return nil,denied}
        if _,err:=netip.ParseAddr(row.Name);err==nil{return nil,denied}
        for _,label:=range strings.Split(row.Name,"."){
            if !mobileDNSLabel.MatchString(label){return nil,denied}
        }
        out.routes[req]=row
    }
    return out,nil
}

// Legacy catalogs select a certificate. A library selector instead names
// artifact bytes. Never interpret a missing build as a legacy certificate.
func mobileIdentity(policy catalog.Catalog,q catalog.Request,pkg string)(string,bool){
    app:=hex.EncodeToString(q.Application[:])
    if policy.Library==nil{return app,true}
    for _,title:=range policy.Library.Titles{
        if title.Game!=q.Game{continue}
        for _,b:=range title.Builds{
            if b.Application!=app || b.Platform!="android" || b.Image!=pkg || b.Role!="game"{continue}
            for _,r:=range b.Regions{
                if r==q.Region{return b.Publisher+":"+b.Version+":"+app,true}
            }
        }
        break
    }
    return "",false
}

func (v *issuer) mobileProfile(requests []catalog.Request,proofs [][]byte,now time.Time,raw []byte)([]byte,error){
    if v.mobile==nil || len(requests)<1 || len(requests)>2 || len(requests)!=len(proofs){return nil,denied}
    primary:=requests[0]
    first:=v.mobile.routes[primary]
    policy,err:=catalog.Inspect(raw,v.root)
    if err!=nil || policy.Version<v.revision || policy.Expires<=now.Unix(){return nil,denied}
    identity,ok:=mobileIdentity(policy,primary,first.Package)
    if !ok{return nil,denied}
    version:=fmt.Sprint(len(requests))
    if primary.Transport=="tcp"{
        if len(requests)!=1 || policy.Library==nil || primary.Category!="gameplay"{return nil,denied}
        version="tcp1"
    }else if primary.Transport!="udp"{return nil,denied}
    var games,relays []string
    var firstGame,firstRelay netip.AddrPort
    var expiry string
    for i,req:=range requests{
        route,ok:=v.mobile.routes[req]
        blob:=proofs[i]
        if !ok || req.Transport!=primary.Transport || req.Peer!=primary.Peer || req.Game!=primary.Game || req.Region!=primary.Region ||
            req.Application!=primary.Application || route.Package!=first.Package || route.Name!=first.Name ||
            !catalog.VerifyDelivery(blob,v.signer.Public().(ed25519.PublicKey),primary.Peer,req.Transport,now){return nil,denied}
        fields:=strings.Split(string(blob[32:len(blob)-64])," ")
        game,e:=netip.ParseAddrPort(fields[2])
        relay,err:=netip.ParseAddrPort(route.Endpoint)
        if e!=nil || err!=nil {return nil,denied}
        // A delivery proof authenticates a device and target. Also bind that
        // target to the exact approved build, region and gameplay selector.
        if req.Transport=="tcp" {
            matched:=false
            for _,r:=range policy.Rules{
                if r.Game==req.Game && r.Region==req.Region && r.Application==req.Application &&
                    r.Category==req.Category && r.Transport==req.Transport && r.Target==game {
                    matched=true
                    break
                }
            }
            if !matched{return nil,denied}
        }
        if i==0{
            firstGame,firstRelay,expiry=game,relay,fields[3]
        }else if game==firstGame || relay==firstRelay || expiry!=fields[3] ||
            game.Addr().Is4()!=firstGame.Addr().Is4() || relay.Addr().Is4()!=firstRelay.Addr().Is4(){
            return nil,denied
        }
        games=append(games,game.String())
        relays=append(relays,relay.String())
    }
    body:=[]byte(fmt.Sprintf("routerx/android/%s %s %s %s %s %s %s",version,
        first.Package,identity,strings.Join(games,","),
        strings.Join(relays,","),first.Name,expiry))
    if len(body)>2048-ed25519.SignatureSize{return nil,denied}
    return append(body,ed25519.Sign(v.mobile.key,body)...),nil
}
