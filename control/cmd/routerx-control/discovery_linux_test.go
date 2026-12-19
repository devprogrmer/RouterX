package main

import (
    "bytes"
    "crypto/ed25519"
    "encoding/hex"
    "encoding/json"
    "net/netip"
    "os"
    "path/filepath"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestDiscoverCommand(t *testing.T){
    pub,key,err:=ed25519.GenerateKey(nil)
    if err!=nil{t.Fatal(err)}
    a,p:=catalog.Fingerprint([]byte("binary")),catalog.Fingerprint([]byte("publisher"))
    id:=catalog.Identity{Platform:"windows",Image:"fixture.exe",Version:"2",Publisher:hex.EncodeToString(p[:]),Application:hex.EncodeToString(a[:])}
    build:=catalog.Build{Identity:id,Role:"game",Regions:[]string{"eu"}}
    rule:=catalog.RuleInput{Game:"fixture",Region:"eu",Application:id.Application,Category:"gameplay",Transport:"udp",Target:netip.MustParseAddrPort("192.0.2.1:49100")}
    input:=catalog.SignInput{Version:1,Expires:time.Now().Unix()+600,Rules:[]catalog.RuleInput{rule},Titles:[]catalog.Title{{Game:"fixture",Name:"Fixture",Revision:1,Builds:[]catalog.Build{build}}}}
    b,err:=json.Marshal(input)
    if err!=nil{t.Fatal(err)}
    raw,err:=catalog.SignRequest(b,key,nil,time.Now())
    if err!=nil{t.Fatal(err)}
    dir:=t.TempDir()
    args:=[]string{filepath.Join(dir,"catalog"),filepath.Join(dir,"root"),"1","eu"}
    if err=os.WriteFile(args[0],raw,0600);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(args[1],pub,0600);err!=nil{t.Fatal(err)}
    data,err:=json.Marshal(id)
    if err!=nil{t.Fatal(err)}
    var out bytes.Buffer
    if err=discover(args,bytes.NewReader(data),&out);err!=nil{t.Fatal(err)}
    if out.String()!=`{"Game":"fixture","Name":"Fixture","Role":"game","Revision":1,"Regions":["eu"]}`+"\n"{t.Fatal("unexpected output")}
    for _,bad:=range [][]byte{append([]byte(`{"Version":"1",`),data[1:]...),append(data,'x'),bytes.Repeat([]byte(" "),1025)}{
        out.Reset()
        if discover(args,bytes.NewReader(bad),&out)==nil || out.Len()!=0{t.Fatal("invalid observation accepted")}
    }
}
