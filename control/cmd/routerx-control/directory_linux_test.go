package main

import (
    "bytes"
    "os"
    "path/filepath"
    "testing"
)

func TestDirectoryUpdate(t *testing.T) {
    root:=t.TempDir()
    base,next,patch:=filepath.Join(root,"base"),filepath.Join(root,"next"),filepath.Join(root,"patch")
    old:=[]byte(`[{"Game":"old","Name":"Old","Persian":"قدیم","Alias":"","Developer":"","Publisher":"Studio","Windows":"https://store.steampowered.com/app/1/","Android":""}]`)
    fresh:=bytes.ReplaceAll(old,[]byte("old"),[]byte("new"))
    write:=func(path string,data []byte) {
        t.Helper()
        if err:=os.WriteFile(path,data,0600);err!=nil { t.Fatal(err) }
    }
    check:=func(want []byte) {
        t.Helper()
        got,err:=os.ReadFile(base)
        if err!=nil || !bytes.Equal(got,want) { t.Fatal("wrong snapshot",err) }
    }
    write(base,old)
    write(next,fresh)
    var buf bytes.Buffer
    if err:=directoryDelta(base,next,&buf);err!=nil { t.Fatal(err) }
    write(patch,buf.Bytes()[:buf.Len()-1])
    if updateDirectory(base,patch)==nil { t.Fatal("truncated") }
    check(old)
    write(patch,bytes.Replace(buf.Bytes(),[]byte("Studio"),[]byte("Other"),1))
    if updateDirectory(base,patch)==nil { t.Fatal("corrupt") }
    check(old)
    write(filepath.Join(root,".directory-abandoned"),nil)
    write(patch,buf.Bytes())
    if err:=updateDirectory(base,patch);err!=nil { t.Fatal(err) }
    check(fresh)
    if updateDirectory(base,patch)==nil { t.Fatal("stale") }
    check(fresh)
}
