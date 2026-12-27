package catalog

import (
    "bytes"
    "compress/zlib"
    "crypto/ed25519"
    "io"
    "time"
)

// The patch is only a transport encoding. Authorization always uses the
// original signed bytes and the authenticated immediate predecessor.
const patchHeader = "routerx/catalog-delta/1\n"
const MaxPatch = (1 << 20) + 4096

func transition(base, next []byte, root ed25519.PublicKey, now time.Time) bool {
    old,err:=Inspect(base,root)
    if err!=nil || old.Library==nil { return false }
    current,err:=Inspect(next,root)
    return err==nil && current.Library!=nil && current.Expires>now.Unix() &&
        Successor(old,base,current)
}

func CatalogDelta(base,next []byte,root ed25519.PublicKey,now time.Time)([]byte,error){
    if !transition(base,next,root,now){return nil,Denied}
    var out bytes.Buffer
    out.WriteString(patchHeader)
    sum:=Fingerprint(base)
    out.Write(sum[:])
    w,err:=zlib.NewWriterLevelDict(&out,zlib.DefaultCompression,base)
    if err!=nil{return nil,Denied}
    _,err=w.Write(next)
    if w.Close()!=nil || err!=nil || out.Len()>MaxPatch{return nil,Denied}
    return out.Bytes(),nil
}

func ApplyCatalogDelta(base,patch []byte,root ed25519.PublicKey,now time.Time)([]byte,error){
    if len(base)>1<<20 || len(patch)>MaxPatch || !bytes.HasPrefix(patch,[]byte(patchHeader)){return nil,Denied}
    sum:=Fingerprint(base)
    payload:=patch[len(patchHeader):]
    if !bytes.HasPrefix(payload,sum[:]){return nil,Denied}
    source:=bytes.NewReader(payload[len(sum):])
    r,err:=zlib.NewReaderDict(source,base)
    if err!=nil{return nil,Denied}
    next,err:=io.ReadAll(io.LimitReader(r,(1<<20)+1))
    if r.Close()!=nil || err!=nil || source.Len()!=0 || !transition(base,next,root,now){return nil,Denied}
    return next,nil
}
