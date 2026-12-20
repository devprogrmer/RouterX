package catalog

import (
    "crypto/ed25519"
    "encoding/hex"
    "fmt"
    "reflect"
    "regexp"
    "slices"
    "strings"
    "time"
    "unicode"
)

// Library is optional for legacy catalogs only. A retired title retains its
// revision and an empty Builds array. Reintroduction must advance that floor.
type Library struct {
    Titles []Title
    Markets []Market `json:",omitempty"`
    PreviousSHA256 string `json:",omitempty"`
}

type Market struct { ID, Name string }

type Title struct {
    Game, Name string
    Revision uint64
    Builds []Build
}

type Identity struct {
    Platform, Image, Version, Publisher, Application string
}

type Build struct {
    Identity
    Role string
    Regions []string
    ReviewSHA256 string
}

type Match struct {
    Game, Name, Role string
    Revision uint64
    Regions []string
}

var windowsImage = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,119}\.exe$`)
var androidPackage = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$`)
var buildVersion = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+-]{0,63}$`)

func pin(s string) bool {
    if len(s)!=64 || strings.ToLower(s)!=s {return false}
    b,err:=hex.DecodeString(s)
    return err==nil && [32]byte(b)!=[32]byte{}
}

func displayName(s string)bool{
    return len(s)>0 && len(s)<=128 && strings.TrimSpace(s)==s && strings.IndexFunc(s,func(r rune)bool{return !unicode.IsPrint(r)})<0
}

func validLibrary(p Catalog) bool {
    l:=p.Library
    if l==nil{return true}
    if len(l.Titles)==0 || (l.PreviousSHA256!="" && !pin(l.PreviousSHA256)){return false}
    markets:=map[string]bool{}
    for _,m:=range l.Markets{
        if !ident.MatchString(m.ID) || markets[m.ID] || !displayName(m.Name){return false}
        markets[m.ID]=true
    }
    type binding struct{ game,region,app string }
    apps:=map[string]bool{}
    games:=map[string]bool{}
    required:=map[binding]bool{}
    for _,t:=range l.Titles{
        if !ident.MatchString(t.Game) || games[t.Game] || t.Revision==0 || t.Revision>p.Version ||
            t.Builds==nil || !displayName(t.Name){return false}
        games[t.Game]=true
        playable:=false
        for _,b:=range t.Builds{
            if !pin(b.Application) || apps[b.Application] || !pin(b.Publisher) || !buildVersion.MatchString(b.Version) ||
                len(b.Regions)==0 || !pin(b.ReviewSHA256){return false}
            apps[b.Application]=true
            switch b.Platform{
            case "windows":
                if !windowsImage.MatchString(b.Image){return false}
            case "android":
                if len(b.Image)>255 || !androidPackage.MatchString(b.Image){return false}
            default:return false
            }
            if b.Role!="game" && b.Role!="launcher" && b.Role!="helper"{return false}
            for i,region:=range b.Regions{
                if !ident.MatchString(region) || (len(markets)>0 && !markets[region]) || (i>0 && region<=b.Regions[i-1]){return false}
                if b.Role=="game"{
                    required[binding{t.Game,region,b.Application}]=true
                    playable=true
                }
            }
        }
        if len(t.Builds)>0 && !playable{return false}
    }
    for _,r:=range p.Rules{
        k:=binding{r.Game,r.Region,hex.EncodeToString(r.Application[:])}
        if _,ok:=required[k];!ok{return false}
        if r.Category=="gameplay"{required[k]=false}
    }
    for _,missing:=range required{if missing{return false}}
    return true
}

// Successor compares already authenticated documents at signing and publication.
// The previous digest also binds a candidate to one specific publication branch.
func Successor(old Catalog,raw []byte,next Catalog)bool{
    if next.Version<=old.Version{return false}
    if next.Library==nil{return old.Library==nil}
    if raw==nil{return old.Version==0 && next.Library.PreviousSHA256==""}
    sum:=Fingerprint(raw)
    if next.Version!=old.Version+1 || next.Library.PreviousSHA256!=hex.EncodeToString(sum[:]){return false}
    if old.Library==nil{return true}
    if len(old.Library.Markets)>0 && len(next.Library.Markets)==0{return false}
    titles:=map[string]Title{}
    // The same artifact cannot silently change its signer, platform, title
    // or role. Region-only corrections are allowed at a higher revision.
    type owner struct{ game,role string; id Identity }
    owners:=map[string]owner{}
    for _,t:=range next.Library.Titles{
        titles[t.Game]=t
        for _,b:=range t.Builds{owners[b.Application]=owner{t.Game,b.Role,b.Identity}}
    }
    for _,prior:=range old.Library.Titles{
        for _,b:=range prior.Builds{
            if current,exists:=owners[b.Application];exists && current!=(owner{prior.Game,b.Role,b.Identity}){return false}
        }
        t,ok:=titles[prior.Game]
        if !ok || t.Revision<prior.Revision || (t.Revision==prior.Revision && !reflect.DeepEqual(prior,t)){return false}
    }
    return true
}

// Discover only classifies an exact observation. The caller must independently
// verify the publisher and measure the image. No observation authorizes a grant.
func Discover(raw []byte,root ed25519.PublicKey,revision uint64,now time.Time,id Identity,region string)(Match,error){
    p,err:=Inspect(raw,root)
    if err!=nil || p.Version!=revision || p.Expires<=now.Unix() || p.Library==nil{return Match{},Denied}
    for _,t:=range p.Library.Titles{
        for _,b:=range t.Builds{
            if b.Identity==id && slices.Contains(b.Regions,region){
                return Match{t.Game,t.Name,b.Role,t.Revision,b.Regions},nil
            }
        }
    }
    return Match{},Denied
}

// WindowsLibrary is a discovery-only projection. Never distribute targets,
// relay selectors or private review evidence to an installed-image scanner.
func WindowsLibrary(raw []byte,key ed25519.PrivateKey,now time.Time)([]byte,error){
    if len(key)!=ed25519.PrivateKeySize{return nil,Denied}
    p,err:=Inspect(raw,key.Public().(ed25519.PublicKey))
    if err!=nil || p.Library==nil || p.Expires<=now.Unix(){return nil,Denied}
    out:=fmt.Appendf(nil,"routerx/windows-library/1 %d %d\n",p.Version,p.Expires)
    for _,title:=range p.Library.Titles{
        for _,b:=range title.Builds{
            if b.Platform!="windows"{continue}
            // All fields have restricted ASCII alphabets in validLibrary.
            out=fmt.Appendf(out,"%s %s %s %s %s %s %s\n",title.Game,b.Role,b.Image,b.Version,b.Publisher,b.Application,strings.Join(b.Regions,","))
        }
    }
    if len(out)>1<<20-ed25519.SignatureSize{return nil,Denied}
    return append(out,ed25519.Sign(key,out)...),nil
}

// WindowsRoutes is installed separately for the service. Bind its rows to the
// exact signed discovery projection, including the build and region list.
func WindowsRoutes(raw []byte,key ed25519.PrivateKey,now time.Time)([]byte,error){
    library,err:=WindowsLibrary(raw,key,now)
    if err!=nil{return nil,Denied}
    p,err:=Inspect(raw,key.Public().(ed25519.PublicKey))
    if err!=nil{return nil,Denied}
    games:=make(map[string]bool)
    for _,title:=range p.Library.Titles{
        for _,b:=range title.Builds{
            if b.Platform=="windows" && b.Role=="game"{games[b.Application]=true}
        }
    }
    out:=fmt.Appendf(nil,"routerx/windows-routes/1 %d %d %x\n",p.Version,p.Expires,Fingerprint(library))
    for _,r:=range p.Rules{
        app:=hex.EncodeToString(r.Application[:])
        if games[app]{
            out=fmt.Appendf(out,"%s %s %s %s %s %s\n",r.Game,r.Region,app,r.Category,r.Transport,r.Target)
        }
    }
    if len(out)>1<<20-ed25519.SignatureSize{return nil,Denied}
    return append(out,ed25519.Sign(key,out)...),nil
}
