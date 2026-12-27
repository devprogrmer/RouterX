// One-pass planning by default. Explicit watch mode owns the restricted
// link child inside the node's dedicated Fabric namespace.
package main
import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
 "github.com/devprogrmer/RouterX/control/internal/join"
 "bytes"
 "strings"
 "github.com/devprogrmer/RouterX/control/internal/actuator"
 "context"
 "errors"
 "log"
 "os"
 "os/exec"
 "os/signal"
 "path/filepath"
 "syscall"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/fabric"
 "github.com/devprogrmer/RouterX/control/internal/syncer"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/status"
)

func main(){
 defer observe.Enable()()
 if len(os.Args)==4 && os.Args[1]=="--announce" {
  if join.Announce(context.Background(),os.Args[2],os.Args[3])!=nil{log.Fatal("capability registration denied")}
  return
 }
 if len(os.Args)==3 && os.Args[1]=="--check-identity"{
  dir:=os.Args[2]
  state:=""
  if dir=="/etc/routerx/node-agent"{state="/var/lib/private/routerx-node-agent"}
  if !join.Private(dir) || join.CheckState(dir,state)!=nil{log.Fatal("invalid node identity")}
  return
 }
 if len(os.Args)==3 && (os.Args[1]=="--prepare" || os.Args[1]=="--enroll"){
  action:=join.Prepare
  if os.Args[1]=="--enroll"{action=join.Enroll}
  if action(os.Args[2])!=nil{log.Fatal("node identity operation denied")}
  return
 }
 if len(os.Args)==3 && os.Args[1]=="--link-child" {
 if err:=actuator.Run(os.Args[2],os.Stdin);err!=nil{if errors.Is(err,fabric.Invalid){log.Fatal("link policy denied")};log.Fatalf("restricted link activation failed (%T)",err)}
 return
 }
 if len(os.Args)==4 && os.Args[3]=="--managed"{
 read:=func(name string)string{
 data,err:=os.ReadFile(filepath.Join(os.Args[1],name))
 if err!=nil || len(data)>255{log.Fatal("missing node configuration")}
 return strings.TrimSpace(string(data))
 }
 // DynamicUser may expose StateDirectory via a systemd-owned symlink.
 // Accept only this unit's conventional private and non-symlink paths.
 state,err:=filepath.EvalSymlinks(os.Args[2])
 if err!=nil || (state!="/var/lib/private/routerx-node-agent" && state!="/var/lib/routerx-node-agent"){log.Fatal("unexpected managed state directory")}
 os.Args=[]string{os.Args[0],os.Args[1],state,read("node.id"),read("controller"),read("tls.name"),"--watch"}
 }
 if len(os.Args)!=6 && !(len(os.Args)==7 && os.Args[6]=="--watch"){
 log.Fatal("usage: routerx-node-agent CREDENTIAL_DIR PRIVATE_STATE NODE_ID CONTROL_ADDR TLS_NAME [--watch]")
 }
 ctx,cancel:=signal.NotifyContext(context.Background(),syscall.SIGTERM,os.Interrupt)
 defer cancel()
 pull:=func()(fabric.Plan,error){return syncer.Pull(ctx,os.Args[1],os.Args[2],os.Args[3],os.Args[4],os.Args[5],nil)}
 if len(os.Args)==6{
 p,err:=pull()
 if err!=nil{log.Fatal("assignment refused")}
 log.Printf("accepted generation=%d expires=%d requested_links=%d",p.Next.Generation,p.Until,len(p.Establish))
 return
 }
 if _,e:=os.Stat(filepath.Join(os.Args[1],"enroll.url"));e==nil{
 // Advertise even before the first assignment. Never hold a link pull
 // or credential renewal behind an unavailable registration endpoint.
 go func(){
  tick:=time.NewTicker(20*time.Second)
  defer tick.Stop()
  for {
   if join.Announce(ctx,os.Args[1],os.Args[2])!=nil && ctx.Err()==nil {log.Print("capability registration unavailable")}
   select{case <-ctx.Done():return;case <-tick.C:}
  }
 }()
 // Renewal never holds up a signed link reconciliation. The next pull
 // opens the new leaf without restarting or removing kernel interfaces.
 go func(){
  ticker:=time.NewTicker(5*time.Minute)
  defer ticker.Stop()
  for{
   if join.Refresh(ctx,os.Args[1],os.Args[2])!=nil && ctx.Err()==nil{log.Print("node certificate renewal unavailable")}
   select{case <-ctx.Done():return;case <-ticker.C:}
  }
 }()
 }
 linkDir:=os.Args[1]
 if os.Getenv("CREDENTIALS_DIRECTORY")==linkDir && os.Getenv("RUNTIME_DIRECTORY")=="/run/routerx-node-agent"{
 // systemd may grant the service access using an ACL on a root-owned
 // credentials directory. Keep actuator inputs private, without copying keys.
 dir,err:=os.MkdirTemp("/run/routerx-node-agent","link-")
 if err!=nil{log.Fatal("private link runtime unavailable")}
 defer os.Remove(dir)
 for _,file:=range []string{"fabric.pub","wire.key"}{
 name:=filepath.Join(dir,file)
 if err=os.Symlink(filepath.Join(linkDir,file),name);err!=nil{log.Fatal("credential reference failed")}
 defer os.Remove(name)
 }
 linkDir=dir
 }
 report,reportErr:=syncer.Reporter(ctx,os.Args[1],os.Args[2],os.Args[3],os.Args[5])
 if reportErr!=nil{log.Print("invalid observation settings, reporting disabled")}
 if err:=watch(ctx,linkDir,pull,report);err!=nil{log.Fatal("agent stopped")}
}

type child struct {
 cmd *exec.Cmd
 done chan error
 proof []byte
 input *os.File
}

// Only compare proofs from verified, generation-fenced pulls. The actuator
// authenticates again before changing its expiration timer.
func extension(old,next []byte)bool{
 return fabric.CanRenew(old,next,time.Now())
}

func(c *child)send(proof []byte)error{
 if err:=c.input.SetWriteDeadline(time.Now().Add(time.Second));err!=nil{return err}
 if err:=actuator.WriteAssignment(c.input,proof);err!=nil{return err}
 c.proof=proof
 return nil
}
func(c *child)stop()error{
 if c.cmd==nil{return nil}
 defer c.input.Close()
 if err:=c.cmd.Process.Signal(syscall.SIGTERM);err!=nil && !errors.Is(err,os.ErrProcessDone){return err}
 err:=<-c.done
 *c=child{}
 return err
}
func(c *child)apply(dir string,proof []byte)error{
 if bytes.Equal(c.proof,proof){return nil}
 if extension(c.proof,proof){return c.send(proof)}
 if err:=c.stop();err!=nil{return err}
 if len(proof)==0{return nil}
 exe,err:=os.Executable()
 if err!=nil{return err}
 cmd:=exec.Command(exe,"--link-child",dir)
 cmd.SysProcAttr=&syscall.SysProcAttr{Pdeathsig:syscall.SIGTERM}
 reader,writer,err:=os.Pipe()
 if err!=nil{return err}
 defer reader.Close()
 cmd.Stdin=reader
 cmd.Stderr=os.Stderr
 if err=cmd.Start();err!=nil{writer.Close();return err}
 done:=make(chan error,1)
 *c=child{cmd:cmd,done:done,input:writer}
 go func(){done<-cmd.Wait()}()
 return c.send(proof)
}
func watch(ctx context.Context,dir string,pull func()(fabric.Plan,error),report func(fabric.Plan))(err error){
 var current child
 defer func(){err=errors.Join(err,current.stop())}()
 tick:=time.NewTimer(0)
 defer tick.Stop()
 backoff:=2*time.Second
 var accepted uint64
 for {
 select{
 case <-ctx.Done():return nil
 case <-current.done:
 _=current.input.Close()
 current=child{}
 log.Print("restricted link exited, reconciling")
 case <-tick.C:
 // Never extend a lease on a failed pull. Kernel ACL timeout is
 // independent of gRPC, child process and parent liveness.
 p,e:=pull()
 if ctx.Err()!=nil{return nil}
 if e!=nil{
 // A verified controller denial withdraws the whole signed set, even
 // when the revoked peer ignores its own shutdown. Outages retain only
 // the outstanding kernel lease and cannot extend it.
 if code:=status.Code(e);code==codes.PermissionDenied || code==codes.Unauthenticated{
  if err:=current.stop();err!=nil{return err}
 }
 log.Printf("assignment unavailable (%T)",e)
 tick.Reset(backoff)
 backoff=min(30*time.Second,2*backoff)
 continue
 }
 backoff=2*time.Second
 if p.Next.Generation!=accepted{
 log.Printf("accepted generation=%d wire=%t",p.Next.Generation,len(p.Wire)>0)
 accepted=p.Next.Generation
 }
 if e=current.apply(dir,p.Wire);e!=nil{return e}
 if report!=nil{report(p)}
 tick.Reset(3*time.Second)
 }
 }
}
