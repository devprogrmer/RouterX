package main

import (
    "bytes"
    "crypto/ed25519"
    "encoding/hex"
    "encoding/json"
    "io"
    "os"
    "reflect"
    "slices"
    "strconv"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

// Private review records stay with the offline operator. The authority signs
// the record digest, never the underlying evidence or operator identity.
type buildReview struct {
    Game string
    catalog.Identity
    Role string
    Regions []string
    VerifiedAt,ValidUntil int64
    SourceVerified,PublisherVerified,CompatibilityReviewed bool
    EvidenceSHA256 string
    Distribution *catalog.Distribution `json:",omitempty"`
}

func checkReviews(raw []byte,dirs []string,now time.Time)error{
    var req catalog.SignInput
    if json.Unmarshal(raw,&req)!=nil{return catalog.Denied}
    var root *os.Root
    for _,title:=range req.Titles{
        for _,b:=range title.Builds{
            if root==nil{
                if len(dirs)!=1{return catalog.Denied}
                var err error
                root,err=os.OpenRoot(dirs[0])
                if err!=nil{return catalog.Denied}
                defer root.Close()
            }
            if len(b.ReviewSHA256)!=64{return catalog.Denied}
            digest,err:=hex.DecodeString(b.ReviewSHA256)
            if err!=nil{return catalog.Denied}
            f,err:=root.Open(b.ReviewSHA256+".json")
            if err!=nil{return catalog.Denied}
            data,err:=io.ReadAll(io.LimitReader(f,16385))
            f.Close()
            if err!=nil || len(data)>16384 || catalog.Fingerprint(data)!=[32]byte(digest){return catalog.Denied}
            var r buildReview
            if json.Unmarshal(data,&r)!=nil{return catalog.Denied}
            canonical,err:=json.Marshal(r)
            if err!=nil || !bytes.Equal(bytes.TrimSpace(data),canonical) || r.Game!=title.Game ||
                r.Identity!=b.Identity || r.Role!=b.Role || !slices.Equal(r.Regions,b.Regions) ||
                !reflect.DeepEqual(r.Distribution,b.Distribution) ||
                r.VerifiedAt<=0 || r.VerifiedAt>now.Unix() || r.ValidUntil<req.Expires ||
                !r.SourceVerified || !r.PublisherVerified || !r.CompatibilityReviewed{return catalog.Denied}
            evidence,err:=hex.DecodeString(r.EvidenceSHA256)
            if err!=nil || len(evidence)!=32 || [32]byte(evidence)==[32]byte{}{return catalog.Denied}
        }
    }
    return nil
}

type listing struct {
    Game,Name string
    Revision uint64
    PlayableRegions []string
}

func listLibrary(args []string,out io.Writer)error{
    raw,err:=readBounded(args[0],1<<20)
    if err!=nil{return err}
    root,err:=readBounded(args[1],ed25519.PublicKeySize)
    if err!=nil{return err}
    revision,err:=strconv.ParseUint(args[2],10,64)
    if err!=nil{return err}
    p,err:=catalog.Inspect(raw,root)
    if err!=nil || p.Version!=revision || p.Expires<=time.Now().Unix() || p.Library==nil{return catalog.Denied}
    var titles []listing
    for _,t:=range p.Library.Titles{
        regions:=[]string{}
        for _,b:=range t.Builds{
            if b.Role=="game"{regions=append(regions,b.Regions...)}
        }
        slices.Sort(regions)
        titles=append(titles,listing{t.Game,t.Name,t.Revision,slices.Compact(regions)})
    }
    return json.NewEncoder(out).Encode(struct{
        Version uint64
        Markets []catalog.Market
        Titles []listing
    }{revision,p.Library.Markets,titles})
}
