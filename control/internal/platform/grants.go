package platform

import (
 "context"
 "crypto/ed25519"
 "crypto/x509"
 "database/sql"
 "encoding/hex"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/catalog"
)

type issuer struct{
 root ed25519.PublicKey
 signer ed25519.PrivateKey
 revision uint64
 policy []byte
}

// ConfigureCatalog is called before starting HTTP. Optional credential files
// are injected by the operator. They cannot be supplied by an API caller.
func(s *Store)ConfigureCatalog(dir string)error{
 read:=func(name string)([]byte,error){return os.ReadFile(filepath.Join(dir,name))}
 seed,e1:=read("issuer.seed")
 root,e2:=read("catalog.pub")
 raw,e3:=read("catalog.signed")
 ver,e4:=read("catalog.version")
 revision,e5:=strconv.ParseUint(strings.TrimSpace(string(ver)),10,64)
 if e1!=nil || e2!=nil || e3!=nil || e4!=nil || e5!=nil || revision==0 || len(seed)!=32 || len(root)!=32 || len(raw)>1<<20 || len(raw)<=64{return denied}
 if !ed25519.Verify(root,append([]byte(catalog.Domain),raw[:len(raw)-64]...),raw[len(raw)-64:]){return denied}
 s.issuer=&issuer{root,ed25519.NewKeyFromSeed(seed),revision,raw}
 clear(seed)
 return nil
}

type Admission struct{
 Lease Lease
 Grant []byte
 Revision uint64
}

// A policy miss, expired certificate or signing failure rolls back the seat.
// Signatures are returned only after the seat and audit event are committed.
func(s *Store)admit(ctx context.Context,session string,leaf *x509.Certificate,p request)(Admission,error){
 v:=s.issuer
 if v==nil || p.Device!=""{return Admission{},denied}
 app,err:=hex.DecodeString(p.Application)
 if err!=nil || len(app)!=32{return Admission{},denied}
 req:=catalog.Request{Peer:catalog.Fingerprint(leaf.Raw),Game:p.Game,Region:p.Region,
 Transport:p.Transport,Category:p.Category,Application:[32]byte(app)}
 out:=Admission{Revision:v.revision}
 err=s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
 seat,err:=reserve(ctx,tx,a,req.Peer)
 if err!=nil{return err}
 bound:=seat.Until
 if leaf.NotAfter.Before(bound){bound=leaf.NotAfter}
 lookup:=func(pair string)(int,int64,error){
  w,err:=weight(ctx,tx,pair,0)
  if err!=nil{return 0,0,err}
  if w.Revision==0 || w.At.After(time.Now()) || time.Since(w.At)>5*time.Minute{return 50,0,nil}
  return w.Primary,w.Revision,nil
 }
 signed,err:=catalog.IssueWithWeights(v.policy,v.root,v.signer,v.revision,req,time.Now(),bound,lookup)
 if err!=nil{return err}
 out.Lease=seat;out.Grant=signed
 return audit(ctx,tx,a.ID,a.ID,"game_admitted")
 })
 if err!=nil{return Admission{},denied}
 return out,nil
}

