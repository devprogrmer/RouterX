// Package join provisions a single node without exporting private keys.
package join
import (
 "bytes"
 "crypto/ecdh"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/tls"
 "crypto/x509"
 "crypto/x509/pkix"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "encoding/pem"
 "errors"
 "io"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "time"
)
var denied=errors.New("node enrollment denied")
var nodeID=regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}$")
type Claim struct{ Voucher string; CSR []byte }

func Private(dir string)bool{
 st,e:=os.Lstat(dir)
 return e==nil && st.IsDir() && st.Mode().Perm()&0077==0
}
func Save(dir,name string,b []byte)error{
 if !Private(dir){return denied}
 f,err:=os.CreateTemp(dir,".join-")
 if err!=nil{return err}
 defer os.Remove(f.Name())
 if _,err=f.Write(b);err==nil{err=f.Sync()}
 if e:=f.Close();err==nil{err=e}
 if err!=nil{return err}
 return os.Link(f.Name(),filepath.Join(dir,name))
}

func Parse(raw []byte)(*x509.CertificateRequest,error){
 if len(raw)==0 || len(raw)>2048{return nil,denied}
 csr,e:=x509.ParseCertificateRequest(raw)
 if e!=nil || csr.PublicKeyAlgorithm!=x509.Ed25519 || csr.CheckSignature()!=nil ||
 len(csr.Extensions)!=0 || !nodeID.MatchString(csr.Subject.CommonName){return nil,denied}
 wg,e:=hex.DecodeString(csr.Subject.SerialNumber)
 if e!=nil || len(wg)!=32 || [32]byte(wg)==[32]byte{}{return nil,denied}
 return csr,nil
}

func Prepare(dir string)error{
 if !Private(dir){return denied}
 raw,e:=os.ReadFile(filepath.Join(dir,"node.id"))
 name:=strings.TrimSpace(string(raw))
 if e!=nil || !nodeID.MatchString(name){return denied}
 _,key,e:=ed25519.GenerateKey(rand.Reader)
 if e!=nil{return e}
 encoded,e:=x509.MarshalPKCS8PrivateKey(key)
 if e!=nil{return e}
 wire,e:=ecdh.X25519().GenerateKey(rand.Reader)
 if e!=nil{return e}
 req:=x509.CertificateRequest{Subject:pkix.Name{CommonName:name,SerialNumber:hex.EncodeToString(wire.PublicKey().Bytes())}}
 csr,e:=x509.CreateCertificateRequest(rand.Reader,&req,key)
 if e!=nil{return e}
 if e=Save(dir,"key.pem",pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:encoded}));e!=nil{return e}
 if e=Save(dir,"wire.key",[]byte(base64.StdEncoding.EncodeToString(wire.Bytes())+"\n"));e!=nil{return e}
 return Save(dir,"join.csr",csr)
}

func Enroll(dir string)error{
 if !Private(dir){return denied}
 read:=func(name string)[]byte{v,_:=os.ReadFile(filepath.Join(dir,name));return v}
 if _,err:=os.Lstat(filepath.Join(dir,"leaf.pem"));!errors.Is(err,os.ErrNotExist){return denied}
 dest,err:=url.Parse(strings.TrimSpace(string(read("enroll.url"))))
 if err!=nil || dest.Scheme!="https" || dest.Hostname()=="" || dest.Path!="/v1/enroll" ||
 dest.User!=nil || dest.RawQuery!="" || dest.Fragment!=""{return denied}
 claim:=Claim{strings.TrimSpace(string(read("invite.once"))),read("join.csr")}
 csr,e:=Parse(claim.CSR)
 if e!=nil || csr.Subject.CommonName!=strings.TrimSpace(string(read("node.id"))) || len(claim.Voucher)!=64{return denied}
 raw,e:=base64.StdEncoding.DecodeString(strings.TrimSpace(string(read("wire.key"))))
 if e!=nil{return denied}
 wire,e:=ecdh.X25519().NewPrivateKey(raw)
 if e!=nil || csr.Subject.SerialNumber!=hex.EncodeToString(wire.PublicKey().Bytes()){return denied}
 priv,_:=pem.Decode(read("key.pem"))
 if priv==nil{return denied}
 key,e:=x509.ParsePKCS8PrivateKey(priv.Bytes)
 signer,ok:=key.(ed25519.PrivateKey)
 if e!=nil || !ok || !signer.Public().(ed25519.PublicKey).Equal(csr.PublicKey){return denied}
 roots,nodeRoots:=x509.NewCertPool(),x509.NewCertPool()
 if !roots.AppendCertsFromPEM(read("join-ca.pem")) || !nodeRoots.AppendCertsFromPEM(read("node-ca.pem")){return denied}
 tr:=&http.Transport{TLSClientConfig:&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS13}}
 defer tr.CloseIdleConnections()
 client:=&http.Client{Transport:tr,Timeout:6*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 payload,e:=json.Marshal(claim)
 if e!=nil{return e}
 response,e:=client.Post(dest.String(),"application/json",bytes.NewReader(payload))
 if e!=nil{return denied}
 defer response.Body.Close()
 if response.StatusCode!=http.StatusOK{return denied}
 leaf,e:=io.ReadAll(io.LimitReader(response.Body,8193))
 if e!=nil || len(leaf)>8192{return denied}
 cert,e:=x509.ParseCertificate(leaf)
 if e!=nil || cert.IsCA || cert.Subject.CommonName!=csr.Subject.CommonName || cert.Subject.SerialNumber!=csr.Subject.SerialNumber ||
 !bytes.Equal(cert.RawSubjectPublicKeyInfo,csr.RawSubjectPublicKeyInfo){return denied}
 if _,e=cert.Verify(x509.VerifyOptions{Roots:nodeRoots,KeyUsages:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}});e!=nil{return denied}
 if e=Save(dir,"leaf.pem",pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:leaf}));e!=nil{return e}
 return os.Remove(filepath.Join(dir,"invite.once"))
}
// Check validates a repeat deployment without sending another invitation.
func Check(dir string)error{
 if !Private(dir){return denied}
 return CheckState(dir,"")
}
func CheckState(dir,state string)error{
 read:=func(name string)[]byte{v,_:=os.ReadFile(filepath.Join(dir,name));return v}
 pair,e:=Pair(dir,state)
 if e!=nil{return denied}
 leaf,e:=x509.ParseCertificate(pair.Certificate[0])
 if e!=nil || leaf.IsCA || leaf.Subject.CommonName!=strings.TrimSpace(string(read("node.id"))) || leaf.PublicKeyAlgorithm!=x509.Ed25519{return denied}
 roots:=x509.NewCertPool()
 if !roots.AppendCertsFromPEM(read("node-ca.pem")){return denied}
 if _,e=leaf.Verify(x509.VerifyOptions{Roots:roots,KeyUsages:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}});e!=nil{return denied}
 raw,e:=base64.StdEncoding.DecodeString(strings.TrimSpace(string(read("wire.key"))))
 if e!=nil{return denied}
 wire,e:=ecdh.X25519().NewPrivateKey(raw)
 if e!=nil || leaf.Subject.SerialNumber!=hex.EncodeToString(wire.PublicKey().Bytes()){return denied}
 return nil
}
