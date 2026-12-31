package platform

import (
    "bytes"
    "context"
    "crypto/rand"
    "encoding/binary"
    "errors"
    "os"
    "path/filepath"
    "sync"
    "sync/atomic"
    "testing"
    "time"
)

func TestGatewayFileCredentials(t *testing.T) {
    root := t.TempDir()
    dir := filepath.Join(root,"service")
    check := func(err error) { t.Helper(); if err != nil { t.Fatal(err) } }
    check(os.Mkdir(dir,0700))
    r := fileCredentials{dir}
    ctx := context.Background()
    ref := credentialRef("zibal")
    path := filepath.Join(dir,ref)
    a,b := make([]byte,32),make([]byte,32)
    _,err := rand.Read(a); check(err)
    _,err = rand.Read(b); check(err)
    expiry := time.Now().Add(time.Hour)
    put := func(name string, key []byte, until time.Time) {
        t.Helper()
        buf := binary.BigEndian.AppendUint64([]byte("RX-FIXTURE-1/"+name+"\n"),uint64(until.Unix()))
        tmp,err := os.CreateTemp(dir,"stage-"); check(err)
        _,err = tmp.Write(append(buf,key...)); check(err)
        check(tmp.Chmod(0400)); check(tmp.Close())
        check(os.Rename(tmp.Name(),filepath.Join(dir,name)))
    }
    reject := func(r fileCredentials, name string) {
        t.Helper()
        _,err := r.WithCredential(ctx,name,func([]byte)error{ t.Fatal("invalid credential reached transport"); return nil })
        if err != denied { t.Fatal("expected generic denial") }
    }
    accept := func(name string) {
        t.Helper()
        var borrowed []byte
        until,err := r.WithCredential(ctx,name,func(key []byte)error{
            if !bytes.Equal(key,a){t.Fatal("unexpected material")}
            borrowed=key
            return nil
        })
        check(err)
        if until.Unix()!=expiry.Unix() || len(borrowed)!=32 || !bytes.Equal(borrowed,make([]byte,32)){t.Fatal("expiry or cleanup")}
    }
    reject(r,ref)
    reject(r,"../"+ref)
    for provider := range processors { name:=credentialRef(provider); put(name,a,expiry); accept(name) }
    put(ref,a,time.Now().Add(-time.Minute)); reject(r,ref)
    put(ref,nil,expiry); reject(r,ref)
    put(ref,make([]byte,32),expiry); reject(r,ref)
    accept(credentialRef("vandar"))
    put(ref,a,expiry)
    check(os.Chmod(path,0644)); reject(r,ref)
    check(os.Chmod(path,0400))
    check(os.Chmod(dir,0755)); reject(r,ref)
    check(os.Chmod(dir,0700))
    alias:=filepath.Join(root,"alias")
    check(os.Symlink(dir,alias)); reject(fileCredentials{alias},ref)
    check(os.Remove(path))
    check(os.Symlink(filepath.Join(dir,credentialRef("vandar")),path)); reject(r,ref)
    check(os.Remove(path))
    check(os.Link(filepath.Join(dir,credentialRef("vandar")),path)); reject(r,ref)
    check(os.Remove(path))
    put(ref,a,expiry)
    check(os.WriteFile(filepath.Join(dir,"unfinished"),b[:3],0400)); accept(ref)
    if _,err:=r.WithCredential(ctx,ref,func([]byte)error{return errors.New("fixture failure")});err!=denied{t.Fatal("transport error exposed")}
    var wg sync.WaitGroup
    var invalid atomic.Bool
    for range 4 {
        wg.Add(1)
        go func(){
            defer wg.Done()
            for range 100 {
                _,_ = r.WithCredential(ctx,ref,func(key []byte)error{
                    if !bytes.Equal(key,a) && !bytes.Equal(key,b){invalid.Store(true)}
                    return nil
                })
            }
        }()
    }
    for range 30 { put(ref,b,expiry); put(ref,a,expiry) }
    wg.Wait()
    if invalid.Load(){t.Fatal("partial rotation")}
    accept(ref)
    check(os.Remove(path)); reject(r,ref)
    accept(credentialRef("vandar"))
}
