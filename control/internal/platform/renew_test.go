package platform

import (
 "bytes"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/tls"
 "crypto/x509"
 "crypto/x509/pkix"
 "encoding/binary"
 "encoding/json"
 "encoding/pem"
 "math/big"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sync"
 "testing"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/join"
 "github.com/devprogrmer/RouterX/control/internal/fabric"
)

func TestManagedLifetime(t *testing.T){
 s:=database(t)
 ctx:=t.Context()
 dir:=t.TempDir()
 must(t,os.Chmod(dir,0700))
 put:=func(name string,v []byte){must(t,os.WriteFile(filepath.Join(dir,name),v,0600))}
 get:=func(name string)[]byte{v,e:=os.ReadFile(filepath.Join(dir,name));must(t,e);return v}
 now:=time.Now().UTC().Truncate(time.Second)
 pub,key,e:=ed25519.GenerateKey(rand.Reader);must(t,e)
 root:=&x509.Certificate{SerialNumber:big.NewInt(1),Subject:pkix.Name{CommonName:"test authority"},
 NotBefore:now.Add(-time.Hour),NotAfter:now.Add(48*time.Hour),IsCA:true,BasicConstraintsValid:true,KeyUsage:x509.KeyUsageCertSign}
 der,e:=x509.CreateCertificate(rand.Reader,root,root,pub,key);must(t,e)
 root,e=x509.ParseCertificate(der);must(t,e)
 s.enroller=&enrollmentAuthority{root,key}
 putCert:=func(name string,b []byte){put(name,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:b}))}
 putCert("node-ca.pem",der)
 web:=httptest.NewUnstartedServer(s.Handler())
 web.TLS=&tls.Config{MinVersion:tls.VersionTLS13}
 web.StartTLS()
 defer web.Close()
 put("enroll.url",[]byte(web.URL+"/v1/enroll"))
 putCert("join-ca.pem",web.Certificate().Raw)
 put("node.id",[]byte("renew-test"))
 must(t,join.Prepare(dir))
 must(t,s.Invite(ctx,dir))
 must(t,join.Enroll(dir))
 state:=t.TempDir()
 must(t,os.Chmod(state,0700))
 must(t,join.Refresh(ctx,dir,state))
 if _,e=os.Stat(filepath.Join(state,"renewed.pem"));!os.IsNotExist(e){t.Fatal("renewed too early")}
 // Enrollment authorizes proof of software support, never a self-selected role.
 first,e:=join.Pair(dir,state);must(t,e)
 offer:=join.Capability{Leaf:first.Certificate[0],At:time.Now().Unix()-2,WireVersion:1,IPv4:true,MaxLinks:1}
 encode:=func(c join.Capability)[]byte{
  c.Signature=ed25519.Sign(first.PrivateKey.(ed25519.PrivateKey),c.Message())
  data,e:=json.Marshal(c);must(t,e)
  return data
 }
 data:=encode(offer)
 outcomes:=make(chan error,2)
 for range 2 {go func(){outcomes<-s.acceptCapability(ctx,data)}()}
 if (<-outcomes==nil)==(<-outcomes==nil){t.Fatal("duplicate proof was not accepted exactly once")}
 rejected:=func(data []byte){
  t.Helper()
  if s.acceptCapability(ctx,data)==nil{t.Fatal("invalid node capability accepted")}
 }
 rejected(data)
 offer.At++
 valid:=encode(offer)
 rejected(bytes.Replace(valid,[]byte(`"IPv4":true`),[]byte(`"IPv4":true,"Role":"ingress"`),1))
 rejected(bytes.Replace(valid,[]byte(`"IPv6":false`),[]byte(`"IPv6":true`),1))
 for _,modify:=range []func(*join.Capability){
  func(c *join.Capability){c.At-=90},
  func(c *join.Capability){c.At+=90},
  func(c *join.Capability){c.MaxLinks=2},
  func(c *join.Capability){c.WireVersion=2},
  func(c *join.Capability){c.WireVersion=2;c.MaxLinks=17},
  func(c *join.Capability){c.IPv4=false},
 }{
  bad:=offer;modify(&bad);rejected(encode(bad))
 }
 // Use a signed IPv4-only offer to prove the live reader enforces
 // address families, independently of admission-time validation.
 must(t,s.acceptCapability(ctx,valid))
 roles:=filepath.Join(dir,"roles","renew-test")
 must(t,os.MkdirAll(roles,0700))
 put("roles/renew-test/join.csr",get("join.csr"))
 put("roles/renew-test/role.json",[]byte(`{"ID":"renew-test","Region":"lab","Role":"egress","State":"active","Pool":"lab","Overlay":"fd47:48::2","Underlay":"192.0.2.2:39155"}`))
 header,e:=json.Marshal(inventory{Generation:1,NotBefore:now.Unix()-1,Expires:now.Unix()+180,Port:39100});must(t,e)
 expectRefusal:=func(){
  t.Helper()
  if s.DiscoverLive(ctx,dir,header)==nil{t.Fatal("unqualified live discovery")}
  if _,e:=os.Lstat(filepath.Join(dir,"pairs.json"));!os.IsNotExist(e){t.Fatal("partial output")}
 }
 expectRefusal()
 rolePath:="roles/renew-test/role.json"
 originalRole:=get(rolePath)
 multiRole:=bytes.Replace(originalRole,[]byte("fd47:48::2"),[]byte("10.48.0.2"),1)
 put(rolePath,bytes.Replace(multiRole,[]byte("}"),[]byte(`,"MaxLinks":2}`),1))
 expectRefusal() // family matches but the signed v1 offer only permits one peer
 must(t,join.Announce(ctx,dir,state))
 must(t,s.DiscoverLive(ctx,dir,header))
 var multi fabric.PairRequest
 if json.Unmarshal(get("pairs.json"),&multi)!=nil || len(multi.Members)!=1 || multi.Members[0].Node.MaxLinks!=2{t.Fatal("missing approved capacity")}
 must(t,os.Remove(filepath.Join(dir,"pairs.json")))
 put(rolePath,originalRole)
 must(t,s.DiscoverLive(ctx,dir,header))
 must(t,os.Remove(filepath.Join(dir,"pairs.json")))
 // No signed output can escape when another writer holds the fence.
 authority,signer,e:=ed25519.GenerateKey(rand.Reader);must(t,e)
 put("fabric.pub",authority)
 put("proposal.json",header)
 refusePlan:=func(seed []byte,want error){
  t.Helper()
  raw,err:=s.ReconcileFabric(ctx,dir,seed)
  if raw!=nil || err!=want{t.Fatalf("unexpected reconciliation result: %v",err)}
 }
 refusePlan(signer.Seed(),denied) // callers cannot allocate generation 1
 proposal,e:=json.Marshal(inventory{NotBefore:now.Unix()-1,Expires:now.Unix()+180,Port:39100});must(t,e)
 put("proposal.json",proposal)
 refusePlan(key.Seed(),denied)
 lock,e:=s.db.BeginTx(ctx,nil);must(t,e)
 defer lock.Rollback()
 _,e=lock.ExecContext(ctx,"SELECT pg_advisory_xact_lock($1)",int64(binary.BigEndian.Uint64(authority)));must(t,e)
 refusePlan(signer.Seed(),busyHead)
 must(t,lock.Rollback())
 firstPlan,e:=s.ReconcileFabric(ctx,dir,signer.Seed());must(t,e)
 retry,e:=s.ReconcileFabric(ctx,dir,signer.Seed());must(t,e)
 if len(firstPlan)<=64 || !bytes.Equal(firstPlan,retry){t.Fatal("lost response forked the head")}
 var saved []byte
 var observed int64
 must(t,s.db.QueryRowContext(ctx,"SELECT proof,observed FROM rx_node_capabilities WHERE node='renew-test'").Scan(&saved,&observed))
 replace:=func(proof []byte,at int64){
  t.Helper()
  _,e:=s.db.ExecContext(ctx,"UPDATE rx_node_capabilities SET proof=$1,observed=$2 WHERE node='renew-test'",proof,at)
  must(t,e)
 }
 stale:=offer
 stale.At=time.Now().Unix()-61
 stale.IPv6=true
 replace(encode(stale),stale.At)
 expectRefusal()
 replace(saved,observed+1)
 expectRefusal()
 replace(saved,observed)
 // Bring only this fixture inside the six-hour renewal window.
 raw,_:=pem.Decode(get("leaf.pem"))
 cert,e:=x509.ParseCertificate(raw.Bytes);must(t,e)
 cert.NotAfter=now.Add(4*time.Hour)
 old,e:=x509.CreateCertificate(rand.Reader,cert,root,cert.PublicKey,key);must(t,e)
 putCert("leaf.pem",old)
 _,e=s.db.ExecContext(ctx,"UPDATE rx_enrollment SET current_leaf=$1,valid_until=$2 WHERE node='renew-test'",old,cert.NotAfter);must(t,e)
 offer.At=time.Now().Unix()+1
 rejected(encode(offer))
 expectRefusal()
 if join.Refresh(ctx,dir,state)==nil{t.Fatal("renewal without authorization")}
 must(t,s.AllowRenewal(ctx,dir,true))
 other:=t.TempDir()
 must(t,os.Chmod(other,0700))
 var wg sync.WaitGroup
 for _,destination:=range []string{state,other}{
  wg.Go(func(){if join.Refresh(ctx,dir,destination)!=nil{t.Error("renewal or lost-response retry refused")}})
 }
 wg.Wait()
 a,e:=os.ReadFile(filepath.Join(state,"renewed.pem"));must(t,e)
 b,e:=os.ReadFile(filepath.Join(other,"renewed.pem"));must(t,e)
 if !bytes.Equal(a,b){t.Fatal("retry forked certificate")}
 v,_:=pem.Decode(a)
 renewed,e:=x509.ParseCertificate(v.Bytes);must(t,e)
 if !renewed.NotAfter.After(now.Add(23*time.Hour)) || !bytes.Equal(renewed.RawSubjectPublicKeyInfo,cert.RawSubjectPublicKeyInfo) ||
 renewed.Subject.SerialNumber!=cert.Subject.SerialNumber{t.Fatal("short lifetime or changed identity")}
 must(t,join.Refresh(ctx,dir,state))
 must(t,s.AllowRenewal(ctx,dir,false))
 must(t,os.Remove(filepath.Join(other,"renewed.pem")))
 if join.Refresh(ctx,dir,other)==nil{t.Fatal("renewal after suspension")}
 must(t,os.Symlink(filepath.Join(dir,"leaf.pem"),filepath.Join(other,"renewed.pem")))
 if _,e=join.Pair(dir,other);e==nil{t.Fatal("followed an untrusted leaf reference")}
 if _,e=s.renew(ctx,join.Renewal{Leaf:old,At:time.Now().Unix()});e==nil{t.Fatal("unsigned renewal")}
 checkRevocation(t,s,dir,state,authority,firstPlan,der)
 // Repeating retirement must be safe and must not restore any authority.
 must(t,s.RevokeNode(ctx,dir))
 if s.AllowRenewal(ctx,dir,true)==nil || join.Announce(ctx,dir,state)==nil || s.Invite(ctx,dir)==nil{
  t.Fatal("retired identity retained authority")
 }
}
