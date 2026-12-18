package platform

import (
    "bytes"
    "context"
    "crypto/x509"
    "encoding/json"
    "io"
    "os"
    "path/filepath"
    "slices"
    "strings"

    "github.com/devprogrmer/RouterX/control/internal/join"
    "github.com/devprogrmer/RouterX/control/internal/fabric"
)

// The deployment authority keeps one immutable directory per approval.
// The online service cannot set a role through an advertisement. Replacing
// an enrollment under the same name also requires a fresh operator pin.
func approvalFile(dir, name string) ([]byte,error) {
    info,err:=os.Lstat(filepath.Join(dir,name))
    if err!=nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077!=0 || info.Size()>2048 {return nil,denied}
    f,err:=os.OpenInRoot(dir,name)
    if err!=nil{return nil,denied}
    defer f.Close()
    st,err:=f.Stat()
    if err!=nil || !os.SameFile(info,st){return nil,denied}
    data,err:=io.ReadAll(io.LimitReader(f,2049))
    if err!=nil || len(data)>2048 {return nil,denied}
    return data,nil
}

func (s *Store) DiscoverLive(ctx context.Context, dir string, raw []byte) error {
    return discoverLive(ctx,s.db,dir,raw,savePairs(dir))
}

func discoverLive(ctx context.Context, db linkReader, dir string, raw []byte, emit func(fabric.PairRequest)error) error {
    var header inventory
    if !join.Private(dir) || len(raw)>1024 || json.Unmarshal(raw,&header)!=nil || header.Members!=nil {
        return denied
    }
    canonical,err:=json.Marshal(header)
    if err!=nil || !bytes.Equal(canonical,bytes.TrimSpace(raw)){return denied}
    roles:=filepath.Join(dir,"roles")
    if !join.Private(roles){return denied}
    root,err:=os.Open(roles)
    if err!=nil{return denied}
    defer root.Close()
    entries,err:=root.ReadDir(1025)
    if (err!=nil && err!=io.EOF) || len(entries)==0 || len(entries)>1024 {return denied}
    pins:=make(map[string]*x509.CertificateRequest,len(entries))
    for _,entry:=range entries{
        path:=filepath.Join(roles,entry.Name())
        if ctx.Err()!=nil || !entry.IsDir() || !join.Private(path){return denied}
        request,err:=approvalFile(path,"join.csr")
        if err!=nil{return denied}
        csr,err:=join.Parse(request)
        if err!=nil || csr.Subject.CommonName!=entry.Name(){return denied}
        data,err:=approvalFile(path,"role.json")
        var role approvedMember
        if err!=nil || json.Unmarshal(data,&role)!=nil || role.ID!=entry.Name() ||
            (role.Role!="ingress" && role.Role!="egress") ||
            (role.State!="active" && role.State!="drain" && role.State!="quarantine") ||
            !role.Overlay.IsValid() || !role.Underlay.IsValid(){return denied}
        canonical,err:=json.Marshal(role)
        if err!=nil || !bytes.Equal(canonical,bytes.TrimSpace(data)){return denied}
        pins[role.ID]=csr
        header.Members=append(header.Members,role)
    }
    // Deterministic output independent of filesystem directory ordering.
    slices.SortFunc(header.Members,func(a,b approvedMember)int{return strings.Compare(a.ID,b.ID)})
    data,err:=json.Marshal(header)
    if err!=nil{return denied}
    return discover(ctx,db,dir,data,pins,emit)
}
