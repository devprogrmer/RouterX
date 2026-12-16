package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

// The offline planner reads its signing seed only from a protected input
// stream. The long-running controller receives only the public key and plan.
func plan(input, pin, output string, history []string) error {
	fail:=errors.New("cannot issue signed fabric plan")
	read:=func(path string,limit int64)([]byte,error){
		f,e:=os.Open(path)
		if e!=nil{return nil,fail}
		defer f.Close()
		data,e:=io.ReadAll(io.LimitReader(f,limit+1))
		if e!=nil||int64(len(data))>limit{return nil,fail}
		return data,nil
	}
	raw,e:=read(input,1<<20)
	if e!=nil{return fail}
	var request fabric.PairRequest
	if json.Unmarshal(raw,&request)!=nil{return fail}
	canonical,e:=json.Marshal(request)
	if e!=nil || !bytes.Equal(bytes.TrimSpace(raw),canonical){return fail}
	pub,e:=read(pin,ed25519.PublicKeySize)
	if e!=nil||len(pub)!=ed25519.PublicKeySize{return fail}
	seed,e:=io.ReadAll(io.LimitReader(os.Stdin,ed25519.SeedSize+1))
	defer clear(seed)
	if e!=nil||len(seed)!=ed25519.SeedSize||bytes.Equal(seed,make([]byte,ed25519.SeedSize)){return fail}
	key:=ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	if !bytes.Equal(pub,key.Public().(ed25519.PublicKey)){return fail}
	var previous []byte
	if len(history)==1{
		previous,e=read(history[0],1<<20)
		if e!=nil || len(previous)==0{return fail}
	}
	signed,e:=fabric.NextPairs(request,key,previous,time.Now())
	if e!=nil{return fail}
	// Stage a distinct generation. Do not silently overwrite the live plan.
	out,e:=os.OpenFile(output,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
	if e!=nil{return fail}
	if _,e=out.Write(signed);e==nil{e=out.Sync()}
	if closeErr:=out.Close();e!=nil||closeErr!=nil{
		_ = os.Remove(output)
		return fail
	}
	return nil
}
