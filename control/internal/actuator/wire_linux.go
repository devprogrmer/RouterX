// Run inside a dedicated Fabric network namespace. The administrator owns
// the key directory. Only the exact signed QUIC adjacency is reachable.
package actuator

import(
 "context"
 "io"
 "net"
 "crypto/ecdh"
 "encoding/base64"
 "errors"
 "fmt"
 "log"
 "os"
 "os/exec"
 "os/signal"
 "path/filepath"
 "strconv"
 "strings"
 "syscall"
 "time"
 "github.com/devprogrmer/RouterX/control/internal/fabric"
)

func run(input,name string,args ...string) error{
 ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second)
 defer cancel()
 c:=exec.CommandContext(ctx,name,args...)
 c.Stdin=strings.NewReader(input)
 c.Stderr=os.Stderr
 return c.Run()
}

// Run owns one dedicated interface until cancellation, drift or lease expiry.
func Run(dir string,assignment io.Reader)(err error){
 st,err:=os.Lstat(dir)
 if err!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return errors.New("private directory required")}
 var raw []byte
 if assignment!=nil {raw,err=readAssignment(assignment)}else{raw,err=os.ReadFile(filepath.Join(dir,"wire.signed"))}
 if err!=nil{return err}
 authority,err:=os.ReadFile(filepath.Join(dir,"fabric.pub"))
 if err!=nil{return err}
 encoded,err:=os.ReadFile(filepath.Join(dir,"wire.key"))
 if err!=nil{return err}
 secret,err:=base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
 if err!=nil{return err}
 key,err:=ecdh.X25519().NewPrivateKey(secret)
 if err!=nil{return err}
 lease,err:=fabric.VerifyWire(authority,raw,[32]byte(key.PublicKey().Bytes()),time.Now())
 if err!=nil{return err}
 peer,err:=ecdh.X25519().NewPublicKey(lease.PeerKey[:])
 if err!=nil{return err}
 if _,err=key.ECDH(peer);err!=nil{return err}

 ctx,cancel:=signal.NotifyContext(context.Background(),syscall.SIGTERM,os.Interrupt)
 defer cancel()
 const ip="/usr/sbin/ip"
 const nft="/usr/sbin/nft"
 const dev="rxwg0"
 prefix,family:="/32","ip"
 if lease.Local.Is6(){prefix,family="/128","ip6"}
 // Never adopt or overwrite an unrelated link or firewall table.
 if err=run("",ip,"link","add",dev,"type","wireguard");err!=nil{return err}
 table:=false
 defer func(){
   if e:=run("",ip,"link","delete",dev);e!=nil{err=errors.Join(err,e);return}
   if table{err=errors.Join(err,run("",nft,"delete","table","inet","routerx_wg"))}
 }()
 if err=run("","/usr/bin/wg","set",dev,"listen-port",strconv.Itoa(int(lease.Listen)),
  "private-key",filepath.Join(dir,"wire.key"),"peer",base64.StdEncoding.EncodeToString(lease.PeerKey[:]),
  "allowed-ips",lease.Remote.String()+prefix,"endpoint",lease.Underlay.String(),"persistent-keepalive","20");err!=nil{return err}
 until:=time.Unix(lease.Expires,0)
 ttl:=int(time.Until(until)/time.Second)
 if ttl<1{return fabric.Invalid}
 in,out:="dport","sport"
 if lease.Ingress{in,out="sport","dport"}
 // Kernel element TTL closes the allow rule even after agent termination.
 rules:=fmt.Sprintf(`create table inet routerx_wg
add set inet routerx_wg ports { type inet_service; flags timeout; }
add element inet routerx_wg ports { %d timeout %ds }
add chain inet routerx_wg input { type filter hook input priority -10; policy accept; }
add chain inet routerx_wg output { type filter hook output priority -10; policy accept; }
add chain inet routerx_wg forward { type filter hook forward priority -10; policy accept; }
add rule inet routerx_wg input iifname "rxwg0" ip saddr %s ip daddr %s udp %s @ports accept
add rule inet routerx_wg input iifname "rxwg0" drop
add rule inet routerx_wg input ip daddr %s drop
add rule inet routerx_wg output oifname "rxwg0" ip saddr %s ip daddr %s udp %s @ports accept
add rule inet routerx_wg output oifname "rxwg0" drop
add rule inet routerx_wg output ip daddr %s drop
add rule inet routerx_wg forward iifname "rxwg0" drop
add rule inet routerx_wg forward oifname "rxwg0" drop
`,lease.Port,ttl,lease.Remote,lease.Local,in,lease.Local,lease.Local,lease.Remote,out,lease.Remote)
 // The selector is a fixed token chosen from the verified address family.
 if family=="ip6"{rules=strings.ReplaceAll(rules," ip "," ip6 ")}
 if err=run(rules,nft,"-f","-");err!=nil{return err}
 table=true
 for _,args:=range [][]string{{"addr","add",lease.Local.String()+prefix,"dev",dev},{"link","set",dev,"mtu","1320","up"},{"route","add",lease.Remote.String()+prefix,"dev",dev,"src",lease.Local.String()}}{
  if err=run("",ip,args...);err!=nil{return err}
 }
 log.Print("restricted WireGuard link ready")
 timer:=time.NewTimer(time.Until(until))
 defer timer.Stop()
 updates:=renewals(ctx,assignment)
 scan:=time.NewTicker(time.Second)
 defer scan.Stop()
 for{
 select{
 case <-ctx.Done():return nil
 case <-timer.C:return nil
 case proof,ok:=<-updates:
 if !ok{return nil}
 now:=time.Now()
 next,e:=fabric.VerifyWire(authority,proof,lease.LocalKey,now)
 if e!=nil || !lease.CanExtend(next,now){return fabric.Invalid}
 expires:=time.Unix(next.Expires,0)
 remaining:=int(time.Until(expires)/time.Second)
 if remaining<1{return fabric.Invalid}
 // One nft transaction replaces just the expiring element. No change to
 // keys, endpoints, routes, link identity or permitted traffic.
 refresh:=fmt.Sprintf("delete element inet routerx_wg ports { %d }\nadd element inet routerx_wg ports { %d timeout %ds }\n",lease.Port,lease.Port,remaining)
 if e=run(refresh,nft,"-f","-");e!=nil{return e}
 lease=next
 timer.Reset(time.Until(expires))
 log.Print("restricted WireGuard lease extended in place")
 case <-scan.C:
 device,e:=net.InterfaceByName(dev)
 if e!=nil || device.Flags&net.FlagUp==0 || device.MTU!=1320{
 log.Print("owned link drift, relinquishing assignment")
 return nil
 }
 }
 }
}
