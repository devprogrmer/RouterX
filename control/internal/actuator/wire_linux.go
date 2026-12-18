// Run inside a dedicated Fabric network namespace. The administrator owns
// the key directory. Only the exact signed QUIC adjacency is reachable.
package actuator

import(
 "context"
 "io"
 "net"
 "crypto/ecdh"
 "encoding/base64"
 "encoding/json"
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
 if assignment!=nil {raw,err=readAssignment(assignment)}else{
   file,e:=os.Open(filepath.Join(dir,"wire.signed"))
   if e!=nil{return e}
   raw,err=io.ReadAll(io.LimitReader(file,fabric.MaxWireSet+1))
   if e=file.Close();e!=nil{return e}
 }
 if err!=nil{return err}
 authority,err:=os.ReadFile(filepath.Join(dir,"fabric.pub"))
 if err!=nil{return err}
 encoded,err:=os.ReadFile(filepath.Join(dir,"wire.key"))
 if err!=nil{return err}
 secret,err:=base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
 if err!=nil{return err}
 key,err:=ecdh.X25519().NewPrivateKey(secret)
 if err!=nil{return err}
 local:=[32]byte(key.PublicKey().Bytes())
 var leases []fabric.WireLease
 if assignment!=nil {
  leases,err=fabric.VerifyAssignment(authority,raw,local,time.Now())
  if err!=nil{return err}
 }else{
  leases,err=fabric.VerifyLinks(authority,raw,local,time.Now())
  if err!=nil{return err}
 }
 lease:=leases[0]
 for _,w:=range leases {
  peer,e:=ecdh.X25519().NewPublicKey(w.PeerKey[:])
  if e!=nil{return e}
  if _,e=key.ECDH(peer);e!=nil{return e}
 }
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
 config:=[]string{"set",dev,"listen-port",strconv.Itoa(int(lease.Listen)),"private-key",filepath.Join(dir,"wire.key")}
 keepalive:=[]string{"set",dev}
 for _,w:=range leases {
  config=append(config,"peer",base64.StdEncoding.EncodeToString(w.PeerKey[:]),
   "allowed-ips",w.Remote.String()+prefix,"endpoint",w.Underlay.String())
  keepalive=append(keepalive,"peer",base64.StdEncoding.EncodeToString(w.PeerKey[:]),"persistent-keepalive","20")
 }
 if err=run("","/usr/bin/wg",config...);err!=nil{return err}
 paths:=observePaths(ctx,leases)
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
add chain inet routerx_wg path
add rule inet routerx_wg input iifname "rxwg0" jump path
add rule inet routerx_wg output oifname "rxwg0" jump path
%s%sadd rule inet routerx_wg input iifname "rxwg0" drop
add rule inet routerx_wg input %s daddr %s drop
add rule inet routerx_wg output oifname "rxwg0" drop
add rule inet routerx_wg forward iifname "rxwg0" drop
add rule inet routerx_wg forward oifname "rxwg0" drop
`,lease.Port,ttl,paths.blocked,peerRules(leases,family,in,out),family,lease.Local)
 if err=run(rules,nft,"-f","-");err!=nil{return err}
 table=true
 if err=run("",ip,"addr","add",lease.Local.String()+prefix,"dev",dev);err!=nil{return err}
 if err=run("",ip,"link","set",dev,"mtu",strconv.Itoa(paths.mtu),"up");err!=nil{return err}
 for _,w:=range leases {
  if err=run("",ip,"route","add",w.Remote.String()+prefix,"dev",dev,"src",lease.Local.String());err!=nil{return err}
 }
 // Enabling persistent keepalive on a running interface initiates the
 // first handshake. Let ingress start after routes and policy are in place.
 // Arm the other end independently in case the ingress is behind NAT.
 first:=250*time.Millisecond
 if !lease.Ingress{first=2*time.Second}
 arm:=time.NewTimer(first)
 defer arm.Stop()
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
 case <-arm.C:
 if !time.Now().Before(until){return nil}
 if err=run("","/usr/bin/wg",keepalive...);err!=nil{return err}
 case proof,ok:=<-updates:
 if !ok{return nil}
 now:=time.Now()
 next,e:=fabric.VerifyAssignment(authority,proof,lease.LocalKey,now)
 if e!=nil || !fabric.CanRenew(raw,proof,now){return fabric.Invalid}
 expires:=time.Unix(next[0].Expires,0)
 remaining:=int(time.Until(expires)/time.Second)
 if remaining<1{return fabric.Invalid}
 // One nft transaction replaces just the expiring element. No change to
 // keys, endpoints, routes, link identity or permitted traffic.
 refresh:=fmt.Sprintf("delete element inet routerx_wg ports { %d }\nadd element inet routerx_wg ports { %d timeout %ds }\n",lease.Port,lease.Port,remaining)
 if e=run(refresh,nft,"-f","-");e!=nil{return e}
 raw,leases,lease=proof,next,next[0]
 until=expires
 timer.Reset(time.Until(until))
 log.Print("restricted WireGuard lease extended in place")
 case <-scan.C:
 device,e:=net.InterfaceByName(dev)
 if e!=nil || device.Flags&net.FlagUp==0 || device.MTU!=paths.mtu{
 log.Print("owned link drift, relinquishing assignment")
 return nil
 }
 if err=repairRoutes(ctx,leases);err!=nil{
  if ctx.Err()!=nil{return nil}
  return err
 }
 next:=observePaths(ctx,leases)
 if ctx.Err()!=nil{return nil}
 // Reduce the common MTU before lifting a peer block. Apply both
 // directions of a changed fence in a single nft transaction.
 if next.mtu < paths.mtu {
   if err=run("",ip,"link","set",dev,"mtu",strconv.Itoa(next.mtu));err!=nil{return err}
 }
 if next.blocked!=paths.blocked{
   if err=run("flush chain inet routerx_wg path\n"+next.blocked,nft,"-f","-");err!=nil{return err}
 }
 if next.mtu > paths.mtu {
   if err=run("",ip,"link","set",dev,"mtu",strconv.Itoa(next.mtu));err!=nil{return err}
 }
 paths=next
 }
 }
}

// Restore only missing signed host routes on our own interface. Never
// replace a conflicting route or change the namespace's default route.
func repairRoutes(ctx context.Context,leases []fabric.WireLease)error{
 family,prefix:="-4","/32"
 if leases[0].Local.Is6(){family,prefix="-6","/128"}
 call,cancel:=context.WithTimeout(ctx,time.Second)
 defer cancel()
 raw,err:=exec.CommandContext(call,"/usr/sbin/ip","-j",family,"route","show","dev","rxwg0").Output()
 if err!=nil{return err}
 var routes []struct{Dst,Gateway,Prefsrc string}
 if json.Unmarshal(raw,&routes)!=nil{return fabric.Invalid}
 found:=map[string]bool{}
 for _,r:=range routes{
  if r.Gateway=="" && r.Prefsrc==leases[0].Local.String(){found[strings.TrimSuffix(r.Dst,prefix)]=true}
 }
 for _,w:=range leases{
  if found[w.Remote.String()]{continue}
  if !time.Now().Before(time.Unix(w.Expires,0)){return fabric.Invalid}
  err=exec.CommandContext(call,"/usr/sbin/ip",family,"route","add",w.Remote.String()+prefix,"dev","rxwg0","src",w.Local.String()).Run()
  if err!=nil{return err}
 }
 return nil
}

// Exact peer allow rules precede the interface-wide drop. Output to a
// leased destination on a different interface always remains blocked.
func peerRules(leases []fabric.WireLease,family,in,out string) string {
 var b strings.Builder
 for _,w:=range leases {
  fmt.Fprintf(&b,`add rule inet routerx_wg input iifname "rxwg0" %s saddr %s %s daddr %s udp %s @ports accept
add rule inet routerx_wg output oifname "rxwg0" %s saddr %s %s daddr %s udp %s @ports accept
add rule inet routerx_wg output %s daddr %s drop
`,family,w.Remote,family,w.Local,in,family,w.Local,family,w.Remote,out,family,w.Remote)
 }
 return b.String()
}
