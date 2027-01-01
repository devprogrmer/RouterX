package platform

import (
 "github.com/devprogrmer/RouterX/control/internal/transport"
 "context"
 "bytes"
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
 mobile *mobileIssuer
 root ed25519.PublicKey
 signer ed25519.PrivateKey
 revision uint64
 delivery map[[32]byte]catalog.Request
 fabricRoutes map[[32]byte]fabricRoute
}

// ConfigureCatalog is called before starting HTTP. Optional credential files
// are injected by the operator. They cannot be supplied by an API caller.
func(s *Store)ConfigureCatalog(dir string)error{
 read:=func(name string)([]byte,error){return os.ReadFile(filepath.Join(dir,name))}
 seed,e1:=privateSeed(dir,"issuer.seed")
 defer clear(seed)
 root,e2:=read("catalog.pub")
 raw,e3:=read("catalog.signed")
 ver,e4:=read("catalog.version")
 revision,e5:=strconv.ParseUint(strings.TrimSpace(string(ver)),10,64)
 if e1!=nil || e2!=nil || e3!=nil || e4!=nil || e5!=nil || revision==0 || len(seed)!=32 || len(root)!=32 || len(raw)>1<<20 || len(raw)<=64{return denied}

 policy,e:=catalog.Inspect(raw,root)
 if e!=nil || policy.Version!=revision{return denied}
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
 defer cancel()

 routes:=make(map[[32]byte]fabricRoute)
 deliveries,err:=loadDelivery(dir,routes)
 if err!=nil{return denied}
 v:=&issuer{root:root,signer:ed25519.NewKeyFromSeed(seed),revision:revision,delivery:deliveries,fabricRoutes:routes}
 v.mobile,err=loadMobile(dir,v)
 if err!=nil{return denied}
 if bytes.Equal(root,v.signer.Public().(ed25519.PublicKey)){return denied}
 if err=s.initializeCatalog(ctx,root,policy,raw);err!=nil{return denied}
 if err=s.transaction(ctx,func(tx *sql.Tx)error{return v.pin(ctx,tx)});err!=nil{return denied}
 s.issuer=v
 return nil
}

type Admission struct{
 Profile string `json:",omitempty"`
 Mobile []byte `json:",omitempty"`
 SecondGrant []byte `json:",omitempty"`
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
 if p.Android && (v.mobile==nil || (p.Transport!="udp" && p.Transport!="auto" && p.Transport!="tcp") || p.Category!="gameplay"){return Admission{},denied}
 if p.SecondCategory!="" && (!p.Android || p.SecondCategory==p.Category){return Admission{},denied}
 out:=Admission{}
 err=s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
  return s.issueGame(ctx,tx,a,leaf,p,req,&out)
 })
 if err!=nil{return Admission{},denied}
 return out,nil
}

// Auto is an admission request, never a signed transport. Offer order cannot
// choose between two authorized profiles. Issuance still checks the exact rule.
func automaticTransport(raw []byte, root ed25519.PublicKey, revision int64, q catalog.Request, p request, now time.Time) string {
 if revision<1 || p.Revision!=revision || p.Target!=0 || p.MinimumTransportVersion!=transport.Version || len(p.Capabilities)==0{return ""}
 policy,err:=catalog.Inspect(raw,root)
 if err!=nil || policy.Version!=uint64(revision) || policy.Expires<=now.Unix(){return ""}
 selected:=""
 for _,r:=range policy.Rules{
  if r.Game!=q.Game || r.Region!=q.Region || r.Application!=q.Application || r.Category!=q.Category{continue}
  if p.Android && r.Transport!="udp"{continue}
  if transport.Game(r.Transport,p.Capabilities,p.MinimumTransportVersion)!=transport.Compatible{continue}
  if selected!=""{return ""}
  selected=r.Transport
 }
 return selected
}

// Hold the account lock through reservation, both deliveries and the audit.
func(s *Store)issueGame(ctx context.Context,tx *sql.Tx,a account,leaf *x509.Certificate,p request,req catalog.Request,out *Admission)error{
 v,scopeErr:=s.issuer.forPhone(ctx,tx,req.Peer)
 if scopeErr!=nil || (v!=s.issuer && !p.Android) || v.authorize(ctx,tx)!=nil{return denied}
 var latest []byte
 var revision int64
 if e:=tx.QueryRowContext(ctx,"SELECT revision,policy FROM rx_catalog WHERE authority=$1 AND expires>clock_timestamp() FOR SHARE",[]byte(v.root)).Scan(&revision,&latest);e!=nil || revision<1 || uint64(revision)<v.revision{return denied}
 if req.Transport=="auto"{
  req.Transport=automaticTransport(latest,v.root,revision,req,p,time.Now())
  if req.Transport==""{return denied}
 }
 // Even a compatible peer must still pass catalog, device and seat checks.
 if !s.transportDecisions.Record(transport.Game(req.Transport,p.Capabilities,p.MinimumTransportVersion)){
  return denied
 }
 if p.Capabilities!=nil {out.Profile=transport.Profile(req.Transport)}
 seat,err:=reserve(ctx,tx,a,req.Peer)
 if err!=nil{return err}
 // Bound unused one-shot starts. Only an active device can roll this forward.
 if p.deviceStart{
  if err=tx.QueryRowContext(ctx,`UPDATE rx_leases SET expires=least(expires,clock_timestamp()+interval '120 seconds')
   WHERE id=$1 RETURNING expires`,seat.ID).Scan(&seat.Until);err!=nil{return err}
 }
 bound:=seat.Until
 if leaf.NotAfter.Before(bound){bound=leaf.NotAfter}
 lookup:=func(pair string)(int,int64,error){
  w,err:=weight(ctx,tx,pair,0)
  if err!=nil{return 0,0,err}
  if w.Revision==0 || !bytes.Equal(w.policy,digest(string(latest))) || w.At.After(time.Now()) || time.Since(w.At)>5*time.Minute{return 50,0,nil}
  return w.Primary,w.Revision,nil
 }
 out.Revision=uint64(revision)
 requests:=[]catalog.Request{req}
 if p.SecondCategory!=""{
  second:=req
  second.Category=p.SecondCategory
  requests=append(requests,second)
 }
 now:=time.Now()
 proofs:=make([][]byte,len(requests))
 for i,scope:=range requests{
  signed,e:=catalog.IssueWithWeights(latest,v.root,v.signer,out.Revision,scope,now,bound,lookup)
  if e!=nil{return e}
  if e=queueGrant(ctx,tx,v,scope,seat.ID,revision,signed);e!=nil{return e}
  proofs[i]=signed
 }
 if p.Android{
  profile,e:=v.mobileProfile(requests,proofs,now,latest)
  if e!=nil{return e}
  if e=queueMobile(ctx,tx,v,requests,seat.ID,profile);e!=nil{return e}
  out.Mobile=profile
 }
 out.Lease=seat;out.Grant=proofs[0]
 if len(proofs)==2{out.SecondGrant=proofs[1]}
 return audit(ctx,tx,a.ID,a.ID,"game_admitted")
}
