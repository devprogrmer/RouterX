package main

import (
    "io"
    "os"
    "path/filepath"
    "syscall"

    "github.com/devprogrmer/RouterX/control/internal/directory"
)

// Cooperating writers lock the parent directory across read, compare and
// replacement. Readers observe either complete file. Never follow a base link.
func updateDirectory(path, patchPath string) error {
    parent:=filepath.Dir(path)
    dir,err:=os.Open(parent)
    if err!=nil { return err }
    defer dir.Close()
    if err=syscall.Flock(int(dir.Fd()),syscall.LOCK_EX);err!=nil { return err }
    info,err:=os.Lstat(path)
    if err!=nil { return err }
    if !info.Mode().IsRegular() { return os.ErrInvalid }
    base,err:=readBounded(path,directory.MaxBytes)
    if err!=nil { return err }
    patch,err:=readBounded(patchPath,directory.MaxBytes)
    if err!=nil { return err }
    result,err:=directory.Apply(base,patch)
    if err!=nil { return err }
    f,err:=os.CreateTemp(parent,".directory-*")
    if err!=nil { return err }
    defer os.Remove(f.Name())
    if _,err=f.Write(result);err==nil { err=f.Sync() }
    closeErr:=f.Close()
    if err!=nil { return err }
    if closeErr!=nil { return closeErr }
    if err=os.Rename(f.Name(),path);err!=nil { return err }
    return dir.Sync()
}

func directoryDelta(basePath,nextPath string,out io.Writer) error {
    base,err:=readBounded(basePath,directory.MaxBytes)
    if err!=nil { return err }
    next,err:=readBounded(nextPath,directory.MaxBytes)
    if err!=nil { return err }
    patch,err:=directory.Delta(base,next)
    if err!=nil { return err }
    _,err=out.Write(patch)
    return err
}
