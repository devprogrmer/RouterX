package platform

import (
 "bytes"
 "context"
 "crypto"
 "crypto/rsa"
 "crypto/sha256"
 "database/sql"
 "encoding/base64"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "math/big"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/advisor"
)

const releaseSchema=`
CREATE TABLE IF NOT EXISTS rx_releases(
 channel text NOT NULL, revision bigint NOT NULL CHECK(revision>0),
 sequence bigint NOT NULL, version text NOT NULL, previous text NOT NULL,
 author bigint NOT NULL REFERENCES rx_accounts, actor bigint NOT NULL REFERENCES rx_accounts,
 action text NOT NULL, state text NOT NULL, percent int NOT NULL CHECK(percent IN(0,5,25,50,100)),
 reason text NOT NULL, manifest bytea NOT NULL, recorded timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(channel,revision));`

type releaseTrust struct{Channel,Floor,Update,Recovery string}
type releasePolicy struct{
 dir,channel string
 floor int64
 update,recovery *rsa.PublicKey
}
type releaseRecord struct{
 Channel,Platform,Version,Sequence,Expires,InstallerHash,AppHash,ServiceHash,Signature string
}
type releasePair struct{Prior,Next releaseRecord}

func releaseNumber(s string)int64{
 n,e:=strconv.ParseInt(s,10,64)
 if e!=nil||n<=0||decimal(n)!=s||len(s)>18{return 0}
 return n
}
func releaseKey(s string)*rsa.PublicKey{
 b,e:=base64.StdEncoding.Strict().DecodeString(s)
 if e!=nil||len(b)<384||len(b)>1024||b[0]<128||b[len(b)-1]&1==0||base64.StdEncoding.EncodeToString(b)!=s{return nil}
 return &rsa.PublicKey{N:new(big.Int).SetBytes(b),E:65537}
}
func readRelease(dir,name string,out any)error{
 f,e:=os.OpenInRoot(dir,name)
 if e!=nil{return denied}
 defer f.Close()
 info,e:=f.Stat()
 if e!=nil||!info.Mode().IsRegular()||info.Size()>16384{return denied}
 data,e:=io.ReadAll(io.LimitReader(f,16385))
 if e!=nil||len(data)>16384||!advisor.UniqueJSON(data){return denied}
 d:=json.NewDecoder(bytes.NewReader(data))
 d.DisallowUnknownFields()
 if d.Decode(out)!=nil||d.Decode(new(any))!=io.EOF{return denied}
 return nil
}

// Configure once before serving. Only independent operator provision can set
// authority pins. The portal accepts no paths, URLs, keys or package uploads.
func(s *Store) ConfigureReleases(root string)error{
 dir:=filepath.Join(root,"releases")
 if _,e:=os.Stat(dir);errors.Is(e,os.ErrNotExist){return nil}else if e!=nil{return denied}
 var t releaseTrust
 if readRelease(dir,"trust.json",&t)!=nil{return denied}
 switch t.Channel{case "preview","stable","hosted-lab":default:return denied}
 p:=&releasePolicy{dir,t.Channel,releaseNumber(t.Floor),releaseKey(t.Update),releaseKey(t.Recovery)}
 if p.floor==0||p.update==nil||p.recovery==nil||p.update.N.Cmp(p.recovery.N)==0{return denied}
 s.releases=p
 return nil
}

// The first management profile accepts canonical three-part numeric versions.
// Native packages and prereleases retain their independent installer gates.
func newer(next,prior string)bool{
 a,b:=strings.Split(next,"."),strings.Split(prior,".")
 if len(a)!=3||len(b)!=3{return false}
 order:=0
 for i:=range a{
  x,y:=releaseNumber(a[i]),releaseNumber(b[i])
  if (x==0&&a[i]!="0")||(y==0&&b[i]!="0"){return false}
  if order==0&&x!=y{if x>y{order=1}else{order=-1}}
 }
 return order==1
}
func(p *releasePolicy) authentic(r releaseRecord,role string)bool{
 if r.Channel!=p.channel||r.Platform!="windows-x64"||releaseNumber(r.Sequence)<p.floor||releaseNumber(r.Expires)<=time.Now().Unix(){return false}
 for _,v:=range []string{r.InstallerHash,r.AppHash,r.ServiceHash}{
  if len(v)!=64{return false}
  if _,e:=hex.DecodeString(v);e!=nil{return false}
 }
 key:=p.update
 if role=="recovery"{key=p.recovery}else if role!="update"{return false}
 msg:=strings.Join([]string{"routerx-release-v1",role,r.Channel,r.Platform,r.Version,r.Sequence,r.Expires,r.InstallerHash,r.AppHash,r.ServiceHash},"|")
 hash:=sha256.Sum256([]byte(msg))
 sig,e:=base64.StdEncoding.Strict().DecodeString(r.Signature)
 return e==nil&&rsa.VerifyPSS(key,crypto.SHA256,hash[:],sig,&rsa.PSSOptions{SaltLength:rsa.PSSSaltLengthEqualsHash})==nil
}
func(p *releasePolicy) artifacts(ctx context.Context,r releaseRecord)bool{
 for _,name:=range []string{r.InstallerHash,r.AppHash,r.ServiceHash}{
  f,e:=os.OpenInRoot(p.dir,strings.ToLower(name))
  if e!=nil{return false}
  info,e:=f.Stat()
  if e!=nil||!info.Mode().IsRegular()||info.Size()<=0||info.Size()>512<<20{f.Close();return false}
  h:=sha256.New()
  var n int64
  for ctx.Err()==nil{
   size,err:=io.CopyN(h,f,1<<20)
   n+=size
   if err==io.EOF{break}
   if err!=nil||n>info.Size(){f.Close();return false}
  }
  if f.Close()!=nil||ctx.Err()!=nil||n!=info.Size()||!strings.EqualFold(hex.EncodeToString(h.Sum(nil)),name){return false}
 }
 return true
}
func(p *releasePolicy) valid(ctx context.Context,pair releasePair,seq int64)bool{
 return releaseNumber(pair.Next.Sequence)==seq&&seq>releaseNumber(pair.Prior.Sequence)&&newer(pair.Next.Version,pair.Prior.Version)&&
  p.authentic(pair.Prior,"recovery")&&p.authentic(pair.Next,"update")&&p.artifacts(ctx,pair.Prior)&&p.artifacts(ctx,pair.Next)
}
func sameBuild(a,b releaseRecord)bool{
 return a.Sequence==b.Sequence&&a.Version==b.Version&&a.Channel==b.Channel&&a.Platform==b.Platform&&
  a.InstallerHash==b.InstallerHash&&a.AppHash==b.AppHash&&a.ServiceHash==b.ServiceHash
}

type campaignState struct{
 revision,sequence,author int64
 state string
 percent int
 pair releasePair
}
func currentCampaign(ctx context.Context,tx *sql.Tx,channel string,serving bool)(campaignState,error){
 var c campaignState
 var b []byte
 err:=tx.QueryRowContext(ctx,`SELECT revision,sequence,author,state,percent,manifest FROM rx_releases
 WHERE channel=$1 AND (NOT $2::boolean OR state NOT IN ('prepared','cancelled')) ORDER BY revision DESC LIMIT 1`,channel,serving).Scan(&c.revision,&c.sequence,&c.author,&c.state,&c.percent,&b)
 if err==sql.ErrNoRows{return c,nil}
 if err!=nil||json.Unmarshal(b,&c.pair)!=nil{return c,denied}
 return c,nil
}

func (s *Store) releaseAction(ctx context.Context,tx *sql.Tx,a account,role string,q request)(any,error){
 policy:=s.releases
 if policy==nil||q.Channel!=policy.channel||q.Target<=0||q.Target>9007199254740991||
  (role!="owner"&&role!="publisher")||q.Name!="promote"&&q.Percent!=0{return nil,denied}
 switch q.Reason{case "policy","review","correction","abuse","support":default:return nil,denied}
 if _,err:=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(7358429)");err!=nil{return nil,err}
 c,err:=currentCampaign(ctx,tx,q.Channel,false)
 if err!=nil||c.revision!=q.Revision{return nil,denied}
 if q.Name=="prepare"{
  if role!="owner"||q.Target<=c.sequence{return nil,denied}
  var highest int64
  if tx.QueryRowContext(ctx,"SELECT coalesce(max(sequence),0) FROM rx_releases WHERE channel=$1",q.Channel).Scan(&highest)!=nil||q.Target<=highest{return nil,denied}
  var pair releasePair
  if readRelease(policy.dir,decimal(q.Target)+".json",&pair)!=nil||!policy.valid(ctx,pair,q.Target){return nil,denied}
  if c.revision!=0{
   switch c.state{
   case "active":
    if c.percent!=100||!sameBuild(pair.Prior,c.pair.Next){return nil,denied}
   case "reverted","cancelled":
    if !sameBuild(pair.Prior,c.pair.Prior){return nil,denied}
   default:return nil,denied
   }
  }
  c.pair,c.author,c.sequence,c.state,c.percent=pair,a.ID,q.Target,"prepared",0
 }else{
  if q.Target!=c.sequence{return nil,denied}
  publishing:=role=="publisher"&&a.ID!=c.author
  switch q.Name{
  case "promote":
   if !publishing||(c.state!="active"&&c.state!="prepared")||q.Percent<=c.percent||
    map[int]int{0:5,5:25,25:50,50:100}[c.percent]!=q.Percent{return nil,denied}
   c.state,c.percent="active",q.Percent
  case "halt-live":
   // Stop the serving build even when a newer draft exists. Supersede
   // the draft without ever lowering the channel's sequence high-water mark.
   if c.state!="prepared"&&c.state!="cancelled"{return nil,denied}
   serving,e:=currentCampaign(ctx,tx,q.Channel,true)
   if e!=nil||serving.state!="active"{return nil,denied}
   serving.revision=c.revision
   c=serving
   q.Target=c.sequence
   c.state="halted"
  case "halt":
   if c.state!="active"{return nil,denied}
   c.state="halted"
  case "resume":
   if !publishing||c.state!="halted"{return nil,denied}
   c.state="active"
  case "cancel":
   if role!="owner"||c.state!="prepared"{return nil,denied}
   c.state="cancelled"
  case "rollback":
   if !publishing||(c.state!="halted"&&c.state!="active")||!policy.authentic(c.pair.Prior,"recovery")||!policy.artifacts(ctx,c.pair.Prior){return nil,denied}
   c.state,c.percent="reverted",0
  default:return nil,denied
  }
  if c.state=="active"&&!policy.valid(ctx,c.pair,c.sequence){return nil,denied}
 }
 manifest,err:=json.Marshal(c.pair)
 if err!=nil{return nil,err}
 _,err=tx.ExecContext(ctx,`INSERT INTO rx_releases(channel,revision,sequence,version,previous,author,actor,action,state,percent,reason,manifest)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,q.Channel,c.revision+1,q.Target,c.pair.Next.Version,c.pair.Prior.Version,c.author,a.ID,q.Name,c.state,c.percent,q.Reason,manifest)
 if err!=nil{return nil,err}
 return true,logOperation(ctx,tx,a.ID,"release-"+q.Name,request{Target:q.Target,Reason:q.Reason},q.Channel+" / "+c.pair.Next.Version+" / "+decimal(int64(c.percent))+"%")
}

func cohort(account int64,channel string)int{
 h:=sha256.Sum256([]byte("routerx/rollout/"+channel+"/"+decimal(account)))
 return int(binary.BigEndian.Uint32(h[:4])%100)
}

// A targeting decision never installs, serves or executes a package.
func(s *Store) releaseDecision(ctx context.Context,tx *sql.Tx,id int64,q request)(releaseRecord,error){
 var empty releaseRecord
 p:=s.releases
 if p==nil||q.Channel!=p.channel||q.Platform!="windows-x64"||q.Target<=0{return empty,denied}
 c,e:=currentCampaign(ctx,tx,q.Channel,true)
 if e!=nil{return empty,e}
 if c.state=="active"&&cohort(id,q.Channel)<c.percent&&releaseNumber(c.pair.Prior.Sequence)==q.Target{
  if !p.authentic(c.pair.Prior,"recovery")||!p.authentic(c.pair.Next,"update")||releaseNumber(c.pair.Next.Sequence)!=c.sequence||q.Target>=c.sequence{return empty,denied}
  return c.pair.Next,nil
 }
 if c.state=="reverted"&&q.Target==c.sequence{
  if !p.authentic(c.pair.Prior,"recovery")||releaseNumber(c.pair.Prior.Sequence)>=q.Target{return empty,denied}
  return c.pair.Prior,nil
 }
 return empty,nil
}
