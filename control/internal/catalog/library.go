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
    Persian string `json:",omitempty"`
    Aliases string `json:",omitempty"`
}

// SearchText is display metadata. No route or selection uses it as identity.
func (t Title) SearchText() string {
    return strings.TrimSpace(t.Name+" "+t.Persian+" "+t.Aliases)
}

func label(s string) bool {
    return s=="" || len(s)<=128 && strings.TrimSpace(s)==s &&
        strings.IndexFunc(s,func(r rune)bool{return !unicode.IsPrint(r) && r!='\u200c'})<0
}

type Identity struct {
    Platform, Image, Version, Publisher, Application string
}

type Build struct {
    Identity
    Role string
    Regions []string
    ReviewSHA256 string
    Distribution *Distribution `json:",omitempty"`
}

// Directory is relative to an ecosystem root. It never contains an
// executable, drive, account name from a device, or arbitrary path hint.
type Distribution struct {
    Channel, Edition, Publisher, Directory string
    LauncherSHA256 string `json:",omitempty"`
}

var component = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9 ._()-]{0,79}$`)
var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9]) *(\.|$)`)

func validDistribution(b Build, builds map[string]Build) bool {
    d:=b.Distribution
    if d==nil { return true }
    if !ident.MatchString(d.Edition) || !displayName(d.Publisher) { return false }
    if b.Platform=="android" {
        return (d.Channel=="google-play" || d.Channel=="standalone") && d.Directory=="" && d.LauncherSHA256==""
    }
    switch d.Channel {
    case "steam","epic","riot","ea","ubisoft","battle.net","rockstar","microsoft","standalone":
    default:return false
    }
    if len(d.Directory)>240 { return false }
    for _,part:=range strings.Split(d.Directory,"/") {
        if !component.MatchString(part) || strings.HasSuffix(part,".") || strings.HasSuffix(part," ") || reserved.MatchString(part) { return false }
    }
    if d.LauncherSHA256!="" {
        launcher,ok:=builds[d.LauncherSHA256]
        if !ok || b.Role=="launcher" || launcher.Platform!="windows" || launcher.Role!="launcher" ||
            launcher.Distribution==nil || launcher.Distribution.Channel!=d.Channel || launcher.Distribution.Edition!=d.Edition {return false}
        for _,r:=range b.Regions { if !slices.Contains(launcher.Regions,r) {return false} }
    }
    return true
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
            t.Builds==nil || !displayName(t.Name) || !label(t.Persian) || !label(t.Aliases){return false}
        games[t.Game]=true
        playable:=false
        byArtifact:=make(map[string]Build,len(t.Builds))
        for _,b:=range t.Builds { byArtifact[b.Application]=b }
        for _,b:=range t.Builds{
            if !validDistribution(b,byArtifact) { return false }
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
    type owner struct{ game,role string; id Identity; distribution Distribution }
    ownership:=func(game string,b Build)owner{
        v:=owner{game:game,role:b.Role,id:b.Identity}
        if b.Distribution!=nil { v.distribution=*b.Distribution }
        return v
    }
    owners:=map[string]owner{}
    for _,t:=range next.Library.Titles{
        titles[t.Game]=t
        for _,b:=range t.Builds{owners[b.Application]=ownership(t.Game,b)}
    }
    for _,prior:=range old.Library.Titles{
        for _,b:=range prior.Builds{
            if current,exists:=owners[b.Application];exists && current!=ownership(prior.Game,b){return false}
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
    return projectLibrary(p,key)
}

func projectLibrary(p Catalog,key ed25519.PrivateKey)([]byte,error){
    format:=1
    for _,t:=range p.Library.Titles {
        for _,b:=range t.Builds {
            if b.Platform!="windows" { continue }
            if b.Distribution!=nil { format=3 }
            if format==1 && b.Role=="game" && (t.Persian!="" || t.Aliases!="") { format=2 }
        }
    }
    out:=fmt.Appendf(nil,"routerx/windows-library/%d %d %d\n",format,p.Version,p.Expires)
    for _,title:=range p.Library.Titles{
        for _,b:=range title.Builds{
            if b.Platform!="windows"{continue}
            out=fmt.Appendf(out,"%s %s %s %s %s %s %s",title.Game,b.Role,b.Image,b.Version,b.Publisher,b.Application,strings.Join(b.Regions,","))
            if format>=2 { out=fmt.Appendf(out,"\t%s",title.SearchText()) }
            if format==3 {
                if d:=b.Distribution;d!=nil { out=fmt.Appendf(out,"\t%s\t%s",d.Channel,d.Directory)
                } else { out=append(out,'\t','-','\t','-') }
            }
            out=append(out,'\n')
        }
    }
    if len(out)>1<<20-ed25519.SignatureSize{return nil,Denied}
    return append(out,ed25519.Sign(key,out)...),nil
}

// WindowsRoutes is installed separately for the service. Bind its rows to the
// exact signed discovery projection, including the build and region list.
func WindowsRoutes(raw []byte,key ed25519.PrivateKey,now time.Time)([]byte,error){
    if len(key)!=ed25519.PrivateKeySize{return nil,Denied}
    p,err:=Inspect(raw,key.Public().(ed25519.PublicKey))
    if err!=nil || p.Library==nil || p.Expires<=now.Unix(){return nil,Denied}
    return projectRoutes(p,key)
}

// WindowsSlice narrows a verified catalog before signing either projection.
// Both commands derive the same library bytes. A missing match never falls
// back to the full catalog, even for an otherwise valid mobile title.
func WindowsSlice(raw []byte,key ed25519.PrivateKey,now time.Time,game,region string,routes bool)([]byte,error){
    if len(key)!=ed25519.PrivateKeySize || !ident.MatchString(game) || !ident.MatchString(region){return nil,Denied}
    p,err:=Inspect(raw,key.Public().(ed25519.PublicKey))
    if err!=nil || p.Library==nil || p.Expires<=now.Unix(){return nil,Denied}
    for _,title:=range p.Library.Titles {
        if title.Game!=game {continue}
        var selected []Build
        playable:=false
        for _,b:=range title.Builds {
            if b.Platform!="windows" || !slices.Contains(b.Regions,region){continue}
            b.Regions=[]string{region}
            selected=append(selected,b)
            playable=playable || b.Role=="game"
        }
        // A retired title must be able to revoke a scoped installation
        // without exposing any other active title. Unknown or unsupported
        // scopes on live titles still fail rather than changing scope.
        if !playable && len(title.Builds)!=0{return nil,Denied}
        title.Builds=selected
        p.Library.Titles=[]Title{title}
        if !routes{return projectLibrary(p,key)}
        rules:=p.Rules[:0]
        for _,r:=range p.Rules {
            if r.Game==game && r.Region==region {rules=append(rules,r)}
        }
        p.Rules=rules
        return projectRoutes(p,key)
    }
    return nil,Denied
}

func projectRoutes(p Catalog,key ed25519.PrivateKey)([]byte,error){
    library,err:=projectLibrary(p,key)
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
