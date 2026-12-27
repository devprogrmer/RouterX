package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"
    "strconv"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/catalog"
)

// The offline planner reads its signing seed only from a protected input
// stream. The long-running controller receives only the public key and plan.
func signFile(input, pin, output string, history []string, command string) error {
 games:=command=="catalog"
	fail:=errors.New("cannot issue signed fabric plan")
	if games { fail=errors.New("cannot issue signed game catalog") }
	st,e:=os.Stdin.Stat()
	if e!=nil || st.Mode()&os.ModeCharDevice!=0{return fail}
	raw,e:=readBounded(input,1<<20)
	if e!=nil{return fail}
	if games {
        if len(history)<1 || len(history)>2{return fail}
        if checkReviews(raw,history[1:],time.Now())!=nil{return fail}
        history=history[:1]
    }
    pub,e:=readBounded(pin,ed25519.PublicKeySize)
	if e!=nil||len(pub)!=ed25519.PublicKeySize{return fail}
	seed,e:=io.ReadAll(io.LimitReader(os.Stdin,ed25519.SeedSize+1))
	defer clear(seed)
	if e!=nil||len(seed)!=ed25519.SeedSize||bytes.Equal(seed,make([]byte,ed25519.SeedSize)){return fail}
	key:=ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	if !bytes.Equal(pub,key.Public().(ed25519.PublicKey)){return fail}
	var previous []byte
	if len(history)==1 && !(games && history[0]=="--initial"){
		previous,e=readBounded(history[0],1<<20)
		if e!=nil || len(previous)==0{return fail}
	}
	var signed []byte
    if (command=="windows-library" || command=="windows-routes") && len(history)!=0 {
        if len(history)!=2{return fail}
        signed,e=catalog.WindowsSlice(raw,key,time.Now(),history[0],history[1],command=="windows-routes")
    } else if command=="windows-library" {
        signed,e=catalog.WindowsLibrary(raw,key,time.Now())
    } else if command=="windows-booking" {
        signed,e=catalog.SignWindowsBooking(raw,key,time.Now())
    } else if command=="windows-routes" {
        signed,e=catalog.WindowsRoutes(raw,key,time.Now())
    } else if command=="wire-set" {
        if len(history)!=0{return fail}
        signed,e=fabric.SignWireSet(raw,key,time.Now())
    } else if games {
		signed,e=catalog.SignRequest(raw,key,previous,time.Now())
	} else {
		var request fabric.PairRequest
		if json.Unmarshal(raw,&request)!=nil{return fail}
		canonical,err:=json.Marshal(request)
		if err!=nil || !bytes.Equal(bytes.TrimSpace(raw),canonical){return fail}
		signed,e=fabric.NextPairs(request,key,previous,time.Now())
	}
	if e!=nil{return fail}
	// Stage a distinct generation. Do not silently overwrite the live plan.
    return stageGeneration(output,signed,fail)
}

func catalogChange(command string,args []string)error{
    base,e:=readBounded(args[0],1<<20)
    if e!=nil{return catalog.Denied}
    input,e:=readBounded(args[1],catalog.MaxPatch)
    if e!=nil{return catalog.Denied}
    root,e:=readBounded(args[2],ed25519.PublicKeySize)
    if e!=nil{return catalog.Denied}
    var result []byte
    switch command {
    case "catalog-delta": result,e=catalog.CatalogDelta(base,input,root,time.Now())
    case "catalog-apply": result,e=catalog.ApplyCatalogDelta(base,input,root,time.Now())
    default:return catalog.Denied
    }
    if e!=nil{return catalog.Denied}
    return stageGeneration(args[3],result,catalog.Denied)
}

func stageGeneration(output string,signed []byte,fail error)error{
	out,e:=os.OpenFile(output,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
	if e!=nil{return fail}
	if _,e=out.Write(signed);e==nil{e=out.Sync()}
	if closeErr:=out.Close();e!=nil||closeErr!=nil{
		_ = os.Remove(output)
		return fail
	}
	return nil
}

func readBounded(path string,limit int64)([]byte,error){
		f,e:=os.Open(path)
		if e!=nil{return nil,catalog.Denied}
		defer f.Close()
		data,e:=io.ReadAll(io.LimitReader(f,limit+1))
		if e!=nil||int64(len(data))>limit{return nil,catalog.Denied}
		return data,nil
	}

func discover(args []string,in io.Reader,out io.Writer)error{
    raw,err:=readBounded(args[0],1<<20)
    if err!=nil{return err}
    root,err:=readBounded(args[1],ed25519.PublicKeySize)
    if err!=nil{return err}
    rev,err:=strconv.ParseUint(args[2],10,64)
    if err!=nil{return err}
    var id catalog.Identity
    data,err:=io.ReadAll(io.LimitReader(in,1025))
    if err!=nil || len(data)>1024 || json.Unmarshal(data,&id)!=nil{return catalog.Denied}
    canonical,err:=json.Marshal(id)
    if err!=nil || !bytes.Equal(canonical,bytes.TrimSpace(data)){return catalog.Denied}
    match,err:=catalog.Discover(raw,root,rev,time.Now(),id,args[3])
    if err!=nil{return err}
    return json.NewEncoder(out).Encode(match)
}
