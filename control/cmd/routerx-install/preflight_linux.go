package main

import (
    "bytes"
    "crypto/ed25519"
    "crypto/sha256"
    "encoding/hex"
    "io"
    "os"
    "path/filepath"
    "strings"
)

// Called on the protected controller after the executable and release key
// have both been checked against pins supplied independently of the bundle.
// The target installer still verifies its own inputs before activation.
func verifyBundle(args []string) bool {
    if len(args)!=3 || !filepath.IsAbs(args[0]) || !filepath.IsAbs(args[1]) || !revisionPattern.MatchString(args[2]){
        return false
    }
    dir,keyPath,revision:=args[0],args[1],args[2]
    st,e:=os.Lstat(dir)
    if e!=nil || !st.IsDir(){return false}
    pubInfo,e:=os.Lstat(keyPath)
    if e!=nil || !pubInfo.Mode().IsRegular(){return false}
    pub,e:=bounded(keyPath,32)
    if e!=nil || len(pub)!=32{return false}
    expected:=map[string]bool{
        "routerx-control":true,"routerx-install":true,"routerx-link":true,
        "routerx-node-agent":true,"routerx-platform":true,"routerx-relay":true,"revision":true,
    }
    entries,e:=os.ReadDir(dir)
    if e!=nil || len(entries)!=len(expected)+2{return false}
    for _,entry:=range entries{
        if !expected[entry.Name()] && entry.Name()!="SHA256SUMS" && entry.Name()!="SHA256SUMS.sig"{return false}
        info,e:=entry.Info()
        if e!=nil || !info.Mode().IsRegular() || info.Size()==0 || info.Size()>128<<20{return false}
    }
    manifest,e1:=bounded(filepath.Join(dir,"SHA256SUMS"),1024)
    sig,e2:=bounded(filepath.Join(dir,"SHA256SUMS.sig"),64)
    rev,e3:=bounded(filepath.Join(dir,"revision"),41)
    if e1!=nil || e2!=nil || e3!=nil || !bytes.Equal(rev,[]byte(revision+"\n")) ||
        !ed25519.Verify(pub,manifest,sig){return false}
    for _,line:=range strings.Split(strings.TrimSuffix(string(manifest),"\n"),"\n"){
        sum,name,ok:=strings.Cut(line,"  ")
        if !ok || !expected[name] || len(sum)!=64{return false}
        file,e:=os.Open(filepath.Join(dir,name))
        if e!=nil{return false}
        hash:=sha256.New()
        n,readErr:=io.Copy(hash,io.LimitReader(file,(128<<20)+1))
        closeErr:=file.Close()
        if readErr!=nil || closeErr!=nil || n<1 || n>128<<20 || hex.EncodeToString(hash.Sum(nil))!=sum{return false}
        delete(expected,name)
    }
    return len(expected)==0
}
