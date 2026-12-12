package main

import (
 "log"
 "os"
 "github.com/devprogrmer/RouterX/control/internal/actuator"
)
func main(){
 if len(os.Args)!=2{log.Fatal("usage: routerx-link PRIVATE_DIR")}
 if err:=actuator.Run(os.Args[1],nil);err!=nil{log.Fatal("link activation failed")}
}
