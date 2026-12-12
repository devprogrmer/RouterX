// Run inside a dedicated Fabric network namespace. The administrator owns
// the key directory. Only the exact signed QUIC adjacency is reachable.
package main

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

func main(){
 if err:=start();err!=nil{log.Fatal(err)}
}

func start()(err error){
 if len(os.Args)!=2 && !(len(os.Args)==3 && os.Args[2]=="--assigned"){return errors.New("usage: routerx-link PRIVATE_DIR")}
 dir:=os.Args[1]
 st,err:=os.Lstat(dir)
 if err!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return errors.New("private directory required")}
 var raw []byte
 if len(os.Args)==3 {raw,err=io.ReadAll(io.LimitReader(os.Stdin,2049))}else{raw,err=os.ReadFile(filepath.Join(dir,"wire.signed"))}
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
 // Never adopt or overwrite an unrelated link or firewall table.
 if err=run("",ip,"link","add",dev,"type","wireguard");err!=nil{return err}
 table:=false
 defer func(){
   if e:=run("",ip,"link","delete",dev);e!=nil{err=errors.Join(err,e);return}
   if table{err=errors.Join(err,run("",nft,"delete","table","inet","routerx_wg"))}
 }()
 if err=run("","/usr/bin/wg","set",dev,"listen-port",strconv.Itoa(int(lease.Listen)),
  "private-key",filepath.Join(dir,"wire.key"),"peer",base64.StdEncoding.EncodeToString(lease.PeerKey[:]),
  "allowed-ips",lease.Remote.String()+"/32","endpoint",lease.Underlay.String(),"persistent-keepalive","20");err!=nil{return err}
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
 if err=run(rules,nft,"-f","-");err!=nil{return err}
 table=true
 for _,args:=range [][]string{{"addr","add",lease.Local.String()+"/32","dev",dev},{"link","set",dev,"mtu","1320","up"},{"route","add",lease.Remote.String()+"/32","dev",dev,"src",lease.Local.String()}}{
  if err=run("",ip,args...);err!=nil{return err}
 }
 log.Print("restricted WireGuard link ready")
 timer:=time.NewTimer(time.Until(until))
 defer timer.Stop()
 scan:=time.NewTicker(time.Second)
 defer scan.Stop()
 for{
 select{
 case <-ctx.Done():return nil
 case <-timer.C:return nil
 case <-scan.C:
 device,e:=net.InterfaceByName(dev)
 if e!=nil || device.Flags&net.FlagUp==0 || device.MTU!=1320{
 log.Print("owned link drift, relinquishing assignment")
 return nil
 }
 }
 }
}

