// Ephemeral hosted fixture. No private key leaves the runner.
package main
import (
 "crypto/ecdh"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/sha256"
 "crypto/x509"
 "encoding/base64"
 "encoding/hex"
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
 v6:=len(os.Args)==3 && os.Args[2]=="ipv6"
 if v6{
  overlay=[2]netip.Addr{netip.MustParseAddr("fd47:48::1"),netip.MustParseAddr("fd47:48::2")}
 }
 now:=time.Now().Unix()
 request:=fabric.PairRequest{Generation:1,NotBefore:now-1,Expires:now+480,Port:39100}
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
 if v6 || (len(os.Args)==3 && os.Args[2]=="standalone"){
  for _,m:=range request.Members{
   plan:=must(fabric.Reconcile(pub,snapshot,m.Node.ID,m.Node.PublicKey,fabric.Fence{},nil,time.Now()))
   if plan.WireIPv6!=v6 || len(plan.Wire)==0{panic("missing signed link")}
   write(m.Node.ID+"/wire.signed",plan.Wire)
  }
  return
 }
 write("server/snapshot.signed",snapshot)
 write("server/old.signed",snapshot)
 request.Generation++
 request.Expires=now+800
 digest:=sha256.Sum256(snapshot)
 request.PreviousSHA256=hex.EncodeToString(digest[:])
 spare:=request.Members[1]
 spare.Node.ID="earlier"
 spare.Node.PublicKey=sha256.Sum256([]byte("disposable-member"))
 spare.Overlay=netip.MustParseAddr("10.48.0.3")
 spare.Underlay=netip.MustParseAddrPort("10.46.0.3:39155")
 spare.WireKey=[32]byte(must(ecdh.X25519().GenerateKey(rand.Reader)).PublicKey().Bytes())
 request.Members=append(request.Members,spare)
 write("expanded.json",must(json.Marshal(request)))
 next:=must(fabric.NextPairs(request,priv,snapshot,time.Now()))
 request.Generation++
 digest=sha256.Sum256(next)
 request.PreviousSHA256=hex.EncodeToString(digest[:])
 request.Members[0].Node.State="quarantine"
 write("server/quarantine.signed",must(fabric.NextPairs(request,priv,next,time.Now())))
}
