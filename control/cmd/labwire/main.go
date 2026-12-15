// Ephemeral hosted fixture. No private key leaves the runner.
package main
import (
 "crypto/ecdh"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/sha256"
 "crypto/x509"
 "encoding/base64"
 "encoding/json"
 "net/netip"
 "os"
 "path/filepath"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/fabric"
)
func must[T any](v T,err error)T{if err!=nil{panic(err)};return v}
func main(){
 root:=os.Args[1]
 pub,priv,err:=ed25519.GenerateKey(nil);if err!=nil{panic(err)}
 write:=func(path string,data []byte){if e:=os.WriteFile(filepath.Join(root,path),data,0600);e!=nil{panic(e)}}
 keys:=[2]*ecdh.PrivateKey{must(ecdh.X25519().GenerateKey(rand.Reader)),must(ecdh.X25519().GenerateKey(rand.Reader))}
 overlay:=[2]netip.Addr{netip.MustParseAddr("10.48.0.1"),netip.MustParseAddr("10.48.0.2")}
 endpoint:=[2]netip.AddrPort{netip.MustParseAddrPort("10.46.0.1:39155"),netip.MustParseAddrPort("10.46.0.2:39155")}
 now:=time.Now().Unix()
 request:=fabric.PairRequest{Generation:1,NotBefore:now-1,Expires:now+600,Port:39100}
 for i,node:=range []string{"rxrelay","rxexit"}{
 dir:=filepath.Join(root,node)
 if err=os.MkdirAll(filepath.Join(dir,"state"),0700);err!=nil{panic(err)}
 identity:=[]string{"client","unrelated"}[i]
 for _,name:=range []string{"leaf.pem","key.pem","trust.der"}{write(node+"/"+name,must(os.ReadFile(filepath.Join(root,identity,name))))}
 leaf:=must(x509.ParseCertificate(must(os.ReadFile(filepath.Join(root,identity,"leaf.der")))))
 n:=fabric.Node{ID:node,Region:"lab",Role:[]string{"ingress","egress"}[i],State:"active",MaxLinks:1,PublicKey:sha256.Sum256(leaf.RawSubjectPublicKeyInfo)}
 request.Members=append(request.Members,fabric.Member{Node:n,Pool:"lab",WireKey:[32]byte(keys[i].PublicKey().Bytes()),Overlay:overlay[i],Underlay:endpoint[i]})
 write(node+"/fabric.pub",pub)
 write(node+"/wire.key",[]byte(base64.StdEncoding.EncodeToString(keys[i].Bytes())+"\n"))
 }
 write("server/fabric.pub",pub)
 write("pair.json",must(json.Marshal(request)))
 write("ephemeral.seed",priv.Seed())
 snapshot:=must(fabric.BuildPairs(request,priv,time.Now()))
 write("server/snapshot.signed",snapshot)
 write("server/old.signed",snapshot)
 request.Generation++
 request.Members[0].Node.State="quarantine"
 write("server/quarantine.signed",must(fabric.BuildPairs(request,priv,time.Now())))
}
