package platform

import (
 "bytes"
 "crypto"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestReleaseLifecycle(t *testing.T){
 s:=database(t)
 ctx:=t.Context()
 root:=t.TempDir()
 dir:=filepath.Join(root,"releases")
 must(t,os.Mkdir(dir,0700))
 save:=func(name string,v any){
  t.Helper()
  b,e:=json.Marshal(v)
  must(t,e)
  must(t,os.WriteFile(filepath.Join(dir,name),b,0600))
 }
 generate:=func()*rsa.PrivateKey{
  key,e:=rsa.GenerateKey(rand.Reader,3072)
  must(t,e)
  return key
 }
 update,recovery:=generate(),generate()
 modulus:=func(k *rsa.PrivateKey)string{return base64.StdEncoding.EncodeToString(k.N.Bytes())}
 trust:=releaseTrust{Channel:"hosted-lab",Floor:"20",Update:modulus(update),Recovery:modulus(update)}
 save("trust.json",trust)
 if s.ConfigureReleases(root)==nil{t.Fatal("shared authorities")}
 trust.Recovery=modulus(recovery)
 save("trust.json",trust)
 must(t,s.ConfigureReleases(root))
 sign:=func(r releaseRecord,role string,key *rsa.PrivateKey)releaseRecord{
  payload:=strings.Join([]string{"routerx-release-v1",role,r.Channel,r.Platform,r.Version,r.Sequence,r.Expires,r.InstallerHash,r.AppHash,r.ServiceHash},"|")
  hash:=sha256.Sum256([]byte(payload))
  sig,e:=rsa.SignPSS(rand.Reader,key,crypto.SHA256,hash[:],&rsa.PSSOptions{SaltLength:rsa.PSSSaltLengthEqualsHash})
  must(t,e)
  r.Signature=base64.StdEncoding.EncodeToString(sig)
  return r
 }
 record:=func(version,seq,role string,key *rsa.PrivateKey)releaseRecord{
  hash:=hex.EncodeToString(digest(version))
  must(t,os.WriteFile(filepath.Join(dir,hash),[]byte(version),0600))
  return sign(releaseRecord{Channel:"hosted-lab",Platform:"windows-x64",Version:version,Sequence:seq,
   Expires:decimal(time.Now().Unix()+3600),InstallerHash:hash,AppHash:hash,ServiceHash:hash},role,key)
 }
 pair:=releasePair{Prior:record("1.0.0","20","recovery",recovery),Next:record("1.1.0","21","update",update)}
 file:="21.json"
 save(file,pair)
 tx,e:=s.db.BeginTx(ctx,nil)
 must(t,e)
 defer tx.Rollback()
 actor:=func(role string)(account,string){
  a:=account{Role:role}
  must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
   VALUES($1,$2,$3,$4,$5) RETURNING id`,token(),digest(token()),digest(token()),digest(token()),role).Scan(&a.ID))
  raw:=token()
  _,e:=tx.ExecContext(ctx,"INSERT INTO rx_sessions VALUES($1,$2,now()+interval '1 hour')",digest(raw),a.ID)
  must(t,e)
  return a,raw
 }
 author,adminRaw:=actor("admin")
 reviewer,raw:=actor("player")
 publisherKeys,_:=fixtureCredentials(t)
 must(t,fixtureSession(ctx,tx,raw,"publisher",publisherKeys))
 visitor,visitorRaw:=actor("player")
 p:=request{Name:"prepare",Target:21,Reason:"policy",Channel:"hosted-lab"}
 attempt:=func(a account,session string,want bool){
  t.Helper()
  _,e:=s.operate(ctx,tx,a,"admin-release",p,session)
  if (e==nil)!=want{t.Fatalf("%s revision %d allowed=%v error=%v",p.Name,p.Revision,want,e)}
 }
 attempt(visitor,visitorRaw,false)
 must(t,assignScope(ctx,tx,request{Target:reviewer.ID,Scope:"publisher",Code:deskCode(raw)}))
 attempt(reviewer,raw,false)
 for _,change:=range []func(*releaseRecord){
  func(r *releaseRecord){r.Platform="android"},
  func(r *releaseRecord){r.Channel="stable"},
  func(r *releaseRecord){r.Version="0.9.9"},
  func(r *releaseRecord){r.Sequence="20"},
  func(r *releaseRecord){r.Expires="1"},
  func(r *releaseRecord){r.InstallerHash=strings.Repeat("a",64)},
 }{
  bad:=pair
  change(&bad.Next)
  bad.Next=sign(bad.Next,"update",update)
  save(file,bad)
  attempt(author,adminRaw,false)
 }
 bad:=pair
 bad.Next=sign(pair.Next,"update",recovery)
 save(file,bad)
 attempt(author,adminRaw,false)
 save(file,pair)
 attempt(author,adminRaw,true)
 attempt(author,adminRaw,false)
 _,e=tx.ExecContext(ctx,"SAVEPOINT interrupted_publish")
 must(t,e)
 publish:=p
 publish.Revision,publish.Name,publish.Percent=1,"promote",5
 _,e=s.operate(ctx,tx,reviewer,"admin-release",publish,raw)
 must(t,e)
 _,e=tx.ExecContext(ctx,"ROLLBACK TO interrupted_publish")
 must(t,e)
 decisionState,e:=currentCampaign(ctx,tx,p.Channel,false)
 must(t,e)
 if decisionState.revision!=1||decisionState.state!="prepared"{t.Fatal("interrupted promotion escaped")}
 p.Name="promote"
 p.Percent=5
 p.Revision=1
 attempt(author,adminRaw,false)
 attempt(visitor,visitorRaw,false)
 p.Percent=100
 attempt(reviewer,raw,false)
 p.Percent=5
 path:=filepath.Join(dir,pair.Next.AppHash)
 must(t,os.WriteFile(path,[]byte("altered"),0600))
 attempt(reviewer,raw,false)
 must(t,os.WriteFile(path,[]byte(pair.Next.Version),0600))
 attempt(reviewer,raw,true)
 attempt(reviewer,raw,false)
 p.Revision++
 decision:=func(sequence int64,want string){
  t.Helper()
  offer,e:=s.releaseDecision(ctx,tx,visitor.ID,request{Target:sequence,Channel:p.Channel,Platform:"windows-x64"})
  if e!=nil||offer.Version!=want{t.Fatalf("offer %q error=%v",offer.Version,e)}
 }
 if cohort(visitor.ID,p.Channel)<5{decision(20,"1.1.0")}else{decision(20,"")}
 p.Name="halt"
 p.Percent=0
 must(t,os.WriteFile(path,[]byte("altered"),0600))
 attempt(author,adminRaw,true)
 decision(20,"")
 p.Revision++
 p.Name="resume"
 attempt(reviewer,raw,false)
 must(t,os.WriteFile(path,[]byte(pair.Next.Version),0600))
 attempt(reviewer,raw,true)
 p.Name="promote"
 for _,step:=range []int{25,50,100}{
  p.Revision++
  p.Percent=step
  attempt(reviewer,raw,true)
 }
 decision(20,"1.1.0")
 decision(21,"")
 _,e=tx.ExecContext(ctx,"SAVEPOINT pending_successor")
 must(t,e)
 successor:=releasePair{Prior:sign(pair.Next,"recovery",recovery),Next:record("1.2.0","22","update",update)}
 save("22.json",successor)
 original:=p
 p.Name,p.Target,p.Percent,p.Revision="prepare",22,0,p.Revision+1
 attempt(author,adminRaw,true)
 decision(20,"1.1.0")
 p.Name,p.Revision="halt-live",p.Revision+1
 attempt(reviewer,raw,true)
 decision(20,"")
 p.Name,p.Target,p.Revision="resume",21,p.Revision+1
 attempt(reviewer,raw,true)
 p.Name,p.Target,p.Revision="prepare",22,p.Revision+1
 attempt(author,adminRaw,false)
 _,e=tx.ExecContext(ctx,"ROLLBACK TO pending_successor")
 must(t,e)
 p=original
 p.Revision++
 p.Percent=0
 p.Name="rollback"
 attempt(author,adminRaw,false)
 old:=filepath.Join(dir,pair.Prior.AppHash)
 must(t,os.WriteFile(old,[]byte("altered"),0600))
 attempt(reviewer,raw,false)
 must(t,os.WriteFile(old,[]byte(pair.Prior.Version),0600))
 attempt(reviewer,raw,true)
 decision(21,"1.0.0")
 decision(20,"")
 var count int
 must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_releases WHERE channel=$1",p.Channel).Scan(&count))
 if count!=8{t.Fatalf("unexpected history %d",count)}
 p.Revision++
 p.Name="prepare"
 attempt(author,adminRaw,false)
 p.Target=22
 pair.Next=record("1.2.0","22","update",update)
 save("22.json",pair)
 attempt(author,adminRaw,true)
 decision(21,"1.0.0")
 p.Name="cancel"
 p.Revision++
 attempt(reviewer,raw,false)
 attempt(author,adminRaw,true)
 decision(21,"1.0.0")
}

func TestReleaseClosedHTTP(t *testing.T){
 s:=database(t)
 srv:=httptest.NewTLSServer(s.Handler())
 defer srv.Close()
 // No trust directory means no preparation, publication or targeting.
 must(t,s.ConfigureReleases(t.TempDir()))
 ctx:=t.Context()
 session:=token()
 var id int64
 must(t,s.db.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
 VALUES($1,$2,$3,$4,'player') RETURNING id`,token(),digest(token()),digest(token()),digest(token())).Scan(&id))
 _,err:=s.db.ExecContext(ctx,"INSERT INTO rx_sessions VALUES($1,$2,now()+interval '1 hour')",digest(session),id)
 must(t,err)
 for _,op:=range []string{"admin-release","release-decision"}{
  for _,body:=range []string{`{"Channel":"hosted-lab","Name":"promote","Target":21,"Percent":5,"Reason":"policy","Platform":"windows-x64"}`,`{"Target":21,"target":22}`,`{"Path":"outside"}`}{
   r,e:=http.NewRequestWithContext(ctx,"POST",srv.URL+"/v1/"+op,bytes.NewBufferString(body))
   must(t,e)
   r.Header.Set("X-RouterX","1")
   r.Header.Set("Content-Type","application/json")
   r.AddCookie(&http.Cookie{Name:cookie,Value:session})
   res,e:=srv.Client().Do(r)
   must(t,e)
   res.Body.Close()
   want:=400
   if strings.Contains(body,"hosted-lab"){want=403}
   if res.StatusCode!=want{t.Fatalf("%s got %d",op,res.StatusCode)}
  }
 }
}

func TestReleaseCohorts(t *testing.T){
 seen:=map[int]bool{}
 for id:=int64(1);id<=10000;id++{
  n:=cohort(id,"hosted-lab")
  if n<0||n>=100||n!=cohort(id,"hosted-lab"){t.Fatal("unstable bucket")}
  seen[n]=true
 }
 if len(seen)!=100{t.Fatal("missing cohort")}
}
