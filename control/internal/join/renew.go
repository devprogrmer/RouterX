package join

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "encoding/json"
 "encoding/pem"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "time"
)

type Renewal struct{
 Leaf []byte
 At int64
 Signature []byte
}

func(r Renewal)Message()[]byte{
 return []byte(fmt.Sprintf("RouterX/node-renew/v1\n%d\n%x",r.At,sha256.Sum256(r.Leaf)))
}

// Keep the systemd credentials read-only. Only a public leaf is persisted.
// Never follow an untrusted file reference in the agent state directory.
func Pair(dir,state string)(tls.Certificate,error){
 path:=filepath.Join(dir,"leaf.pem")
 if state!=""{
  name:=filepath.Join(state,"renewed.pem")
  info,e:=os.Lstat(name)
  if e==nil{
   if !info.Mode().IsRegular() || info.Size()>8192 || info.Mode().Perm()&0077!=0{return tls.Certificate{},denied}
   f,e:=os.OpenInRoot(state,"renewed.pem")
   if e!=nil{return tls.Certificate{},denied}
   defer f.Close()
   st,e:=f.Stat()
   if e!=nil || !os.SameFile(info,st) || st.Mode().Perm()&0077!=0{return tls.Certificate{},denied}
   raw,e:=io.ReadAll(io.LimitReader(f,8193))
   if e!=nil || len(raw)>8192{return tls.Certificate{},denied}
   key,e:=os.ReadFile(filepath.Join(dir,"key.pem"))
   if e!=nil{return tls.Certificate{},denied}
   return tls.X509KeyPair(raw,key)
  }else if !errors.Is(e,os.ErrNotExist){return tls.Certificate{},denied}
 }
 return tls.LoadX509KeyPair(path,filepath.Join(dir,"key.pem"))
}

func Refresh(ctx context.Context,dir,state string)error{
 if !Private(state){return denied}
 if e:=CheckState(dir,state);e!=nil{return e}
 pair,e:=Pair(dir,state)
 if e!=nil{return e}
 old,e:=x509.ParseCertificate(pair.Certificate[0])
 if e!=nil{return e}
 now:=time.Now()
 if old.NotAfter.After(now.Add(6*time.Hour)){return nil}
 key,ok:=pair.PrivateKey.(ed25519.PrivateKey)
 if !ok{return denied}
 request:=Renewal{Leaf:old.Raw,At:now.Unix()}
 request.Signature=ed25519.Sign(key,request.Message())
 data,e:=json.Marshal(request)
 if e!=nil{return e}
 read:=func(name string)[]byte{v,_:=os.ReadFile(filepath.Join(dir,name));return v}
 dest,e:=url.Parse(strings.TrimSpace(string(read("enroll.url"))))
 if e!=nil || dest.Scheme!="https" || dest.Hostname()=="" || dest.Path!="/v1/enroll" ||
 dest.User!=nil || dest.RawQuery!="" || dest.Fragment!=""{return denied}
 dest.Path="/v1/renew"
 roots,nodeRoots:=x509.NewCertPool(),x509.NewCertPool()
 if !roots.AppendCertsFromPEM(read("join-ca.pem")) || !nodeRoots.AppendCertsFromPEM(read("node-ca.pem")){return denied}
 tr:=&http.Transport{TLSClientConfig:&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS13}}
 defer tr.CloseIdleConnections()
 client:=&http.Client{Transport:tr,Timeout:5*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,dest.String(),bytes.NewReader(data))
 if e!=nil{return denied}
 req.Header.Set("Content-Type","application/json")
 response,e:=client.Do(req)
 if e!=nil{return denied}
 defer response.Body.Close()
 if response.StatusCode!=http.StatusOK{return denied}
 raw,e:=io.ReadAll(io.LimitReader(response.Body,2049))
 if e!=nil || len(raw)>2048{return denied}
 cert,e:=x509.ParseCertificate(raw)
 if e!=nil || cert.IsCA || cert.Subject.CommonName!=old.Subject.CommonName ||
 cert.Subject.SerialNumber!=old.Subject.SerialNumber || !bytes.Equal(cert.RawSubjectPublicKeyInfo,old.RawSubjectPublicKeyInfo) ||
 !cert.NotAfter.After(old.NotAfter) || cert.NotAfter.After(time.Now().Add(24*time.Hour+time.Minute)){return denied}
 if _,e=cert.Verify(x509.VerifyOptions{Roots:nodeRoots,KeyUsages:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}});e!=nil{return denied}
 f,e:=os.CreateTemp(state,".renew-")
 if e!=nil{return e}
 defer os.Remove(f.Name())
 e=pem.Encode(f,&pem.Block{Type:"CERTIFICATE",Bytes:raw})
 if e==nil{e=f.Sync()}
 if err:=f.Close();e==nil{e=err}
 if e!=nil{return e}
 if e=os.Rename(f.Name(),filepath.Join(state,"renewed.pem"));e!=nil{return e}
 d,e:=os.Open(state)
 if e!=nil{return e}
 defer d.Close()
 return d.Sync()
}
