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
 sign:=func(domain string,v any)[]byte{
 data:=must(json.Marshal(v));return append(data,ed25519.Sign(priv,append([]byte(domain),data...))...)
 }
 keys:=[2]*ecdh.PrivateKey{must(ecdh.X25519().GenerateKey(rand.Reader)),must(ecdh.X25519().GenerateKey(rand.Reader))}
 overlay:=[2]netip.Addr{netip.MustParseAddr("10.48.0.1"),netip.MustParseAddr("10.48.0.2")}
 endpoint:=[2]netip.AddrPort{netip.MustParseAddrPort("10.46.0.1:39155"),netip.MustParseAddrPort("10.46.0.2:39155")}
 now:=time.Now().Unix()
 edge:=fabric.Edge{From:"rxrelay",To:"rxexit"}
 s:=fabric.Snapshot{Generation:1,NotBefore:now-1,Expires:now+600,Edges:[]fabric.Edge{edge}}
 var wire [2][]byte
 for i,node:=range []string{"rxrelay","rxexit"}{
 dir:=filepath.Join(root,node)
 if err=os.MkdirAll(filepath.Join(dir,"state"),0700);err!=nil{panic(err)}
 identity:=[]string{"client","unrelated"}[i]
 for _,name:=range []string{"leaf.pem","key.pem","trust.der"}{write(node+"/"+name,must(os.ReadFile(filepath.Join(root,identity,name))))}
 leaf:=must(x509.ParseCertificate(must(os.ReadFile(filepath.Join(root,identity,"leaf.der")))))
 s.Nodes=append(s.Nodes,fabric.Node{ID:node,Region:"lab",Role:[]string{"ingress","egress"}[i],State:"active",MaxLinks:1,PublicKey:sha256.Sum256(leaf.RawSubjectPublicKeyInfo)})
 proof:=fabric.WireLease{LocalKey:[32]byte(keys[i].PublicKey().Bytes()),PeerKey:[32]byte(keys[1-i].PublicKey().Bytes()),Local:overlay[i],Remote:overlay[1-i],Underlay:endpoint[1-i],Listen:39155,Port:39100,Ingress:i==0,Expires:s.Expires}
 wire[i]=sign(fabric.WireDomain,proof)
 write(node+"/fabric.pub",pub)
 write(node+"/wire.key",[]byte(base64.StdEncoding.EncodeToString(keys[i].Bytes())+"\n"))
 }
 s.Wires=[]fabric.WirePair{{Edge:edge,Forward:wire[0],Reverse:wire[1]}}
 write("server/fabric.pub",pub)
 write("server/snapshot.signed",sign(fabric.Domain,s))
 write("server/old.signed",sign(fabric.Domain,s))
 s.Generation++;s.Nodes[0].State="quarantine";s.Edges=nil;s.Wires=nil
 write("server/quarantine.signed",sign(fabric.Domain,s))
}
