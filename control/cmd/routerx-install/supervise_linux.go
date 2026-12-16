package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/delivery"
)

func ownedUnit(data []byte,role,base string)bool{
	return bytes.Contains(data,[]byte("\nExecStart="+base+"/current/routerx-"+role+" ")) ||
		role=="relay" && bytes.Contains(data,[]byte("\nExecStart="+base+"/current/routerx-supervise --supervise "))
}

// The worker is an already verified sibling of the installed supervisor.
// The selector cannot supply a command, address to bind or filesystem path.
func supervise(bind,dir string) error {
	bad:=errors.New("invalid relay supervision environment")
	addr,e:=netip.ParseAddrPort(bind)
	if e!=nil || !addr.Addr().IsLoopback() || addr.Addr().Zone()!="" || addr.Port()==0 ||
		os.Geteuid()==0 || dir!=os.Getenv("CREDENTIALS_DIRECTORY") || !filepath.IsAbs(dir){return bad}
	exe,e:=os.Executable()
	if e!=nil || !installedVersion.MatchString(filepath.Base(filepath.Dir(exe))) ||
		filepath.Dir(filepath.Dir(exe))!="/opt/routerx/relay"{return bad}
	path:=filepath.Join(filepath.Dir(exe),"routerx-relay")
	const runtime="/run/routerx-relay"
	for _,name:=range []string{"trust.der","leaf.der","key.der","authority.pub"}{
		target:=filepath.Join(runtime,name)
		if e=os.Symlink(filepath.Join(dir,name),target);e!=nil{
			prev,err:=os.Readlink(target)
			if err!=nil || prev!=filepath.Join(dir,name){return bad}
		}
	}
	ctx,cancel:=signal.NotifyContext(context.Background(),syscall.SIGTERM,syscall.SIGINT)
	defer cancel()
	var cmd *exec.Cmd
	var done chan struct{}
	var active []byte
	var activeTag string
	clearWorker:=func(){
		cmd=nil
		done=nil
		active=nil
		activeTag=""
		_ = os.Remove(runtime+"/game.grant")
	}
	stop:=func(){
		if cmd!=nil{
			_ = cmd.Process.Signal(syscall.SIGTERM)
			select{
			case <-done:
			case <-time.After(2*time.Second):
				_ = cmd.Process.Kill()
				<-done
			}
			fmt.Println("relay worker stopped")
		}
		clearWorker()
	}
	defer stop()
	tick:=time.NewTimer(0)
	defer tick.Stop()
	for {
		select{
		case <-ctx.Done():return nil
		case <-done:
			// A crash or signed expiry cannot hold a slot indefinitely.
			clearWorker()
			fmt.Println("relay worker exited")
		case <-tick.C:
			var tag string
			proof,err:=delivery.PullWithTag(dir,&tag)
			if ctx.Err()!=nil{return nil}
			tick.Reset(3*time.Second)
			if errors.Is(err,delivery.Withdrawn){stop();continue}
			// During a network outage the worker enforces its original expiry.
			// Never start a new process from a retained or unverified grant.
			if err!=nil || (tag==activeTag && bytes.Equal(active,proof)){continue}
			if cmd!=nil && tag!="" && tag==activeTag && udpExtension(active,proof,time.Now().Unix()){
				if e=atomic(runtime+"/game.grant",proof,0600);e!=nil{return e}
				active=proof
				fmt.Println("relay grant extended")
				continue
			}
			stop()
			if e=atomic(runtime+"/game.grant",proof,0600);e!=nil{return e}
			child:=exec.Command(path,bind,runtime)
			child.Env=[]string{"PATH=/usr/bin:/bin","ROUTERX_MANAGED_UDP=1"}
			child.Stdout=os.Stdout
			child.Stderr=os.Stderr
			child.SysProcAttr=&syscall.SysProcAttr{Pdeathsig:syscall.SIGTERM}
			if e=child.Start();e!=nil{return e}
			cmd=child
			active=proof
			activeTag=tag
			done=make(chan struct{})
			go func(stopped chan struct{}){
				_ = child.Wait()
				close(stopped)
			}(done)
			fmt.Println("relay worker started")
		}
	}
}

// Both proofs have passed delivery verification. Only the deadline and
// signature may change without replacing the worker and its UDP sockets.
func udpExtension(old,next []byte,now int64)bool{
	parse:=func(blob []byte)([]byte,int64){
		if len(blob)<=96{return nil,0}
		body:=blob[:len(blob)-64]
		fields:=bytes.Split(body[32:],[]byte(" "))
		if len(fields)!=4 || string(fields[0])!="routerx/game/1" || string(fields[1])!="udp"{return nil,0}
		expiry,e:=strconv.ParseInt(string(fields[3]),10,64)
		if e!=nil{return nil,0}
		return body[:len(body)-len(fields[3])],expiry
	}
	a,x:=parse(old)
	b,y:=parse(next)
	return x>now && y>x && bytes.Equal(a,b)
}
