// Hosted integration fixture only. Move this disposable node inside the
// renewal window without changing the product clock or production lifetime.
package main

import (
 "crypto/rand"
 "crypto/tls"
 "crypto/x509"
 "encoding/pem"
 "math/big"
 "os"
 "time"
)

func main(){
 if os.Getenv("RUNNER_ENVIRONMENT")!="github-hosted" || len(os.Args)!=2{panic("hosted fixture required")}
 base:=os.Args[1]
 pair,e:=tls.LoadX509KeyPair(base+"/server/node-ca.pem",base+"/server/node-ca.key")
 if e!=nil{panic(e)}
 root,e:=x509.ParseCertificate(pair.Certificate[0])
 if e!=nil{panic(e)}
 path:=base+"/enrollment/client/"
 der,e:=os.ReadFile(path+"leaf.der")
 if e!=nil{panic(e)}
 cert,e:=x509.ParseCertificate(der)
 if e!=nil || cert.Subject.CommonName!="ci" || cert.CheckSignatureFrom(root)!=nil{panic("foreign certificate")}
 cert.SerialNumber=big.NewInt(2)
 cert.NotAfter=time.Now().Add(90*time.Minute)
 der,e=x509.CreateCertificate(rand.Reader,cert,root,cert.PublicKey,pair.PrivateKey)
 if e!=nil{panic(e)}
 if e=os.WriteFile(path+"short.der",der,0600);e!=nil{panic(e)}
 if e=os.WriteFile(path+"leaf.pem",pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:der}),0600);e!=nil{panic(e)}
}
