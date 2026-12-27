package main

import (
    "encoding/json"
    "strconv"
    "github.com/devprogrmer/RouterX/control/internal/directory"
 "github.com/devprogrmer/RouterX/control/internal/observe"
	"github.com/devprogrmer/RouterX/control/internal/syncer"
	"log"
	"net"
	"os"
)

func main() {
 defer observe.Enable()()
    if len(os.Args)>1 && (os.Args[1]=="catalog-delta" || os.Args[1]=="catalog-apply") {
        if len(os.Args)!=6 { log.Fatal("usage: catalog-delta|catalog-apply BASE NEXT_OR_PATCH PUBLIC_KEY NEW_OUTPUT") }
        if catalogChange(os.Args[1],os.Args[2:])!=nil { log.Fatal("signed catalog transition rejected") }
        return
    }
    if len(os.Args)>1 && (os.Args[1]=="directory-delta" || os.Args[1]=="directory-apply") {
        if len(os.Args)!=4 { log.Fatal("usage: directory-delta BASE NEXT or directory-apply BASE PATCH") }
        var err error
        if os.Args[1]=="directory-delta" { err=directoryDelta(os.Args[2],os.Args[3],os.Stdout)
        } else { err=updateDirectory(os.Args[2],os.Args[3]) }
        if err!=nil { log.Fatal("directory operation failed; inspect current snapshot before retry") }
        return
    }
    if len(os.Args)>1 && os.Args[1]=="directory" {
        if len(os.Args)!=7 { log.Fatal("usage: routerx-control directory FILE QUERY PLATFORM OFFSET LIMIT") }
        offset,e1:=strconv.Atoi(os.Args[5])
        limit,e2:=strconv.Atoi(os.Args[6])
        raw,err:=readBounded(os.Args[2],directory.MaxBytes)
        if err!=nil || e1!=nil || e2!=nil { log.Fatal("invalid directory request") }
        index,err:=directory.Load(raw)
        if err!=nil { log.Fatal(err) }
        page,err:=index.Search(os.Args[3],os.Args[4],offset,limit)
        if err!=nil || json.NewEncoder(os.Stdout).Encode(page)!=nil { log.Fatal("directory query failed") }
        return
    }
    if len(os.Args)>1 && (os.Args[1]=="windows-library" || os.Args[1]=="windows-routes" || os.Args[1]=="windows-booking") {
        if len(os.Args)!=5 && (len(os.Args)!=7 || os.Args[1]=="windows-booking") {log.Fatal("usage: routerx-control windows-library|windows-routes INPUT PUBLIC_KEY NEW_PROJECTION [GAME REGION] or windows-booking INPUT PUBLIC_KEY NEW_PROJECTION < SIGNING_SEED")}
        if err:=signFile(os.Args[2],os.Args[3],os.Args[4],os.Args[5:],os.Args[1]);err!=nil{log.Fatal(err)}
        return
    }
    if len(os.Args)>1 && os.Args[1]=="library" {
        if len(os.Args)!=5 {log.Fatal("usage: routerx-control library CATALOG PUBLIC_KEY REVISION")}
        if err:=listLibrary(os.Args[2:],os.Stdout);err!=nil{log.Fatal("no current signed library")}
        return
    }
    if len(os.Args)>1 && os.Args[1]=="discover" {
        if len(os.Args)!=6 {log.Fatal("usage: routerx-control discover CATALOG PUBLIC_KEY REVISION REGION < VERIFIED_IDENTITY")}
        if err:=discover(os.Args[2:],os.Stdin,os.Stdout);err!=nil{log.Fatal("no approved build match")}
        return
    }
	if len(os.Args)>1 && os.Args[1]=="wire-set" {
        if len(os.Args)!=5 {log.Fatal("usage: routerx-control wire-set REQUEST PUBLIC_KEY NEW_LEASE < SIGNING_SEED")}
        if err:=signFile(os.Args[2],os.Args[3],os.Args[4],nil,"wire-set");err!=nil{log.Fatal(err)}
        return
    }
    if len(os.Args)>1 && os.Args[1]=="catalog" {
		if len(os.Args)!=6 && len(os.Args)!=7 { log.Fatal("usage: routerx-control catalog REQUEST PUBLIC_KEY NEW_CATALOG --initial|PREVIOUS_CATALOG [REVIEW_DIR] < SIGNING_SEED") }
		if err:=signFile(os.Args[2],os.Args[3],os.Args[4],os.Args[5:],"catalog");err!=nil{log.Fatal(err)}
		return
	}
	if len(os.Args) > 1 && os.Args[1]=="plan" {
		if len(os.Args)!=5 && len(os.Args)!=6 {log.Fatal("usage: routerx-control plan REQUEST PUBLIC_KEY NEW_SNAPSHOT [PREVIOUS_SNAPSHOT] < SIGNING_SEED")}
		if err:=signFile(os.Args[2],os.Args[3],os.Args[4],os.Args[5:],"plan");err!=nil{log.Fatal(err)}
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
