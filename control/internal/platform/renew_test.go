package platform

import (
 "bytes"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/tls"
 "crypto/x509"
 "crypto/x509/pkix"
 "encoding/pem"
 "math/big"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sync"
 "testing"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/join"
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
 // Bring only this fixture inside the six-hour renewal window.
 raw,_:=pem.Decode(get("leaf.pem"))
 cert,e:=x509.ParseCertificate(raw.Bytes);must(t,e)
 cert.NotAfter=now.Add(4*time.Hour)
 old,e:=x509.CreateCertificate(rand.Reader,cert,root,cert.PublicKey,key);must(t,e)
 putCert("leaf.pem",old)
 _,e=s.db.ExecContext(ctx,"UPDATE rx_enrollment SET current_leaf=$1,valid_until=$2 WHERE node='renew-test'",old,cert.NotAfter);must(t,e)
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
}
