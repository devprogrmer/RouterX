package main
import(
 "log"
 "net"
 "os"
 "github.com/devprogrmer/RouterX/control/internal/syncer"
)
func main(){
 if len(os.Args)!=3{log.Fatal("usage: routerx-control BIND CREDENTIAL_DIR")}
 server,err:=syncer.Server(os.Args[2])
 if err!=nil{log.Fatal(err)}
 listener,err:=net.Listen("tcp",os.Args[1])
 if err!=nil{log.Fatal(err)}
 if err=server.Serve(listener);err!=nil{log.Fatal(err)}
}
