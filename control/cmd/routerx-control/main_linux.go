package main

import (
	"github.com/devprogrmer/RouterX/control/internal/syncer"
	"log"
	"net"
	"os"
)

func main() {
	if len(os.Args)>1 && os.Args[1]=="catalog" {
		if len(os.Args)!=6 { log.Fatal("usage: routerx-control catalog REQUEST PUBLIC_KEY NEW_CATALOG --initial|PREVIOUS_CATALOG < SIGNING_SEED") }
		if err:=signFile(os.Args[2],os.Args[3],os.Args[4],os.Args[5:],true);err!=nil{log.Fatal(err)}
		return
	}
	if len(os.Args) > 1 && os.Args[1]=="plan" {
		if len(os.Args)!=5 && len(os.Args)!=6 {log.Fatal("usage: routerx-control plan REQUEST PUBLIC_KEY NEW_SNAPSHOT [PREVIOUS_SNAPSHOT] < SIGNING_SEED")}
		if err:=signFile(os.Args[2],os.Args[3],os.Args[4],os.Args[5:],false);err!=nil{log.Fatal(err)}
		return
	}
	if len(os.Args) != 3 {
		log.Fatal("usage: routerx-control BIND CREDENTIAL_DIR")
	}
	server, err := syncer.Server(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	listener, err := net.Listen("tcp", os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if err = server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
