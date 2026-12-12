// Issues ephemeral, isolated WireGuard assignments for hosted tests.
package main
import(
 "crypto/ecdh"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "encoding/json"
 "net/netip"
 "os"
 "path/filepath"
 "time"
 "github.com/devprogrmer/RouterX/control/internal/fabric"
)
func must[T any](v T,err error)T{
 if err!=nil{panic(err)}
 return v
}
func main(){
 pub,priv,err:=ed25519.GenerateKey(nil)
 if err!=nil{panic(err)}
 keys:=[2]*ecdh.PrivateKey{must(ecdh.X25519().GenerateKey(rand.Reader)),must(ecdh.X25519().GenerateKey(rand.Reader))}
 overlay:=[2]netip.Addr{netip.MustParseAddr("10.48.0.1"),netip.MustParseAddr("10.48.0.2")}
 endpoint:=[2]netip.AddrPort{netip.MustParseAddrPort("10.46.0.1:39155"),netip.MustParseAddrPort("10.46.0.2:39155")}
 for i,node:=range []string{"rxrelay","rxexit"}{
  dir:=filepath.Join(os.Args[1],node)
  if err=os.Mkdir(dir,0700);err!=nil{panic(err)}
  lease:=fabric.WireLease{LocalKey:[32]byte(keys[i].PublicKey().Bytes()),PeerKey:[32]byte(keys[1-i].PublicKey().Bytes()),Local:overlay[i],Remote:overlay[1-i],Underlay:endpoint[1-i],Listen:39155,Port:39100,Ingress:i==0,Expires:time.Now().Unix()+300}
  body:=must(json.Marshal(lease))
  signed:=append(body,ed25519.Sign(priv,append([]byte(fabric.WireDomain),body...))...)
  for name,data:=range map[string][]byte{"fabric.pub":pub,"wire.key":[]byte(base64.StdEncoding.EncodeToString(keys[i].Bytes())+"\n"),"wire.signed":signed}{
   if err=os.WriteFile(filepath.Join(dir,name),data,0600);err!=nil{panic(err)}
  }
 }
}
