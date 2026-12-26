//go:build pair3

package syncer

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/transport"
	"github.com/quic-go/quic-go"
	"golang.org/x/sys/unix"
)

func requirePair(t *testing.T, err error) {
	t.Helper()
	if err != nil { t.Fatal(err) }
}

func command(t *testing.T, ctx context.Context, args ...string) string {
	t.Helper()
	out, err := exec.CommandContext(ctx, args[0], args[1:]...).Output()
	if err != nil { t.Fatalf("%s %s: %v",args[0],args[1],err) }
	return string(out)
}

// The test owns both ends. Close on control loss even if a read is blocked.
// Cleanup also covers partial setup, before a second endpoint exists.
func own(t *testing.T, ctx context.Context, c io.Closer) {
	stop := context.AfterFunc(ctx, func(){ c.Close() })
	t.Cleanup(func(){ stop(); c.Close() })
}

func secureLanes(t *testing.T, ctx context.Context, dst [2]netip.AddrPort, cfg [2]*tls.Config, stream bool) ([2]pairLane,error) {
	var lanes [2]pairLane
	if stream {
		listener, err := net.ListenTCP("tcp",net.TCPAddrFromAddrPort(dst[1]))
		requirePair(t,err)
		own(t,ctx,listener)
		d := net.Dialer{LocalAddr:net.TCPAddrFromAddrPort(dst[0])}
		raw, err := d.DialContext(ctx,"tcp",dst[1].String())
		requirePair(t,err)
		// Each row reuses the same signed port tuple. Abort only at teardown.
		requirePair(t,raw.(*net.TCPConn).SetLinger(0))
		own(t,ctx,raw)
		accepted, err := listener.AcceptTCP()
		requirePair(t,err)
		requirePair(t,accepted.SetLinger(0))
		own(t,ctx,accepted)
		if accepted.RemoteAddr().String()!=dst[0].String(){t.Fatal("unexpected initiator")}
		ends := [2]*tls.Conn{tls.Client(raw,cfg[0]),tls.Server(accepted,cfg[1])}
		done := make(chan error,1)
		go func(){done<-ends[1].HandshakeContext(ctx)}()
		first := ends[0].HandshakeContext(ctx)
		if err:=errors.Join(first,<-done);err!=nil{return lanes,err}
		for i,c:=range ends {lanes[i]=framedLane(c)}
		return lanes,nil
	}
	var sockets [2]*net.UDPConn
	for i,addr:=range dst {
		conn,err:=net.ListenUDP("udp",net.UDPAddrFromAddrPort(addr))
		requirePair(t,err)
		own(t,ctx,conn)
		sockets[i]=conn
	}
	options:=&quic.Config{EnableDatagrams:true,MaxIncomingStreams:-1,MaxIncomingUniStreams:-1,
		HandshakeIdleTimeout:2*time.Second,MaxIdleTimeout:5*time.Second,Versions:[]quic.Version{quic.Version1}}
	server,err:=quic.Listen(sockets[1],cfg[1],options)
	requirePair(t,err)
	t.Cleanup(func(){server.Close()})
	client,err:=quic.Dial(ctx,sockets[0],net.UDPAddrFromAddrPort(dst[1]),cfg[0],options)
	if err!=nil{return lanes,err}
	t.Cleanup(func(){client.CloseWithError(0,"")})
	peer,err:=server.Accept(ctx)
	if err!=nil{return lanes,err}
	t.Cleanup(func(){peer.CloseWithError(0,"")})
	for i,c:=range []*quic.Conn{client,peer}{
		d:=c.ConnectionState().SupportsDatagrams
		if !d.Local || !d.Remote || c.RemoteAddr().String()!=dst[1-i].String(){return lanes,transport.ErrPair}
		lanes[i]=pairLane{c.SendDatagram,c.ReceiveDatagram}
	}
	return lanes,nil
}

// A WireGuard interface keeps its UDP socket in its birth namespace.
// Move only the inner interface. No forwarding or default route is needed.
func overlaySocket(t *testing.T, ns string, local,remote netip.Addr) *net.UDPConn {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	original,err:=os.Open("/proc/thread-self/ns/net")
	requirePair(t,err)
	defer original.Close()
	target,err:=os.Open("/run/netns/"+ns)
	requirePair(t,err)
	defer target.Close()
	requirePair(t,unix.Setns(int(target.Fd()),unix.CLONE_NEWNET))
	defer func(){if unix.Setns(int(original.Fd()),unix.CLONE_NEWNET)!=nil{panic("namespace restore failed")}}()
	addr:=func(ip netip.Addr)*net.UDPAddr{return net.UDPAddrFromAddrPort(netip.AddrPortFrom(ip,39100))}
	c,err:=net.DialUDP("udp4",addr(local),addr(remote))
	requirePair(t,err)
	raw,err:=c.SyscallConn()
	requirePair(t,err)
	var setErr error
	requirePair(t,raw.Control(func(fd uintptr){
		setErr=unix.SetsockoptInt(int(fd),unix.IPPROTO_IP,unix.IP_MTU_DISCOVER,unix.IP_PMTUDISC_DO)
	}))
	requirePair(t,setErr)
	return c
}

func wireLanes(t *testing.T, ctx context.Context, dst [2]netip.AddrPort, members []fabric.Member, keys [2]string, silent bool) ([2]pairLane,error) {
	var lanes [2]pairLane
	for i,name:=range []string{"rxleft","rxright"} {
		local,remote:=members[i],members[1-i]
		command(t,ctx,"ip","netns","add",name)
		t.Cleanup(func(){command(t,context.Background(),"ip","netns","del",name)})
		command(t,ctx,"ip","link","add",name,"type","wireguard")
		peer:=base64.StdEncoding.EncodeToString(remote.WireKey[:])
		set:=exec.CommandContext(ctx,"wg","set",name,"private-key","/dev/stdin","listen-port",strconv.Itoa(int(dst[i].Port())),
			"peer",peer,"endpoint",dst[1-i].String(),"allowed-ips",remote.Overlay.String()+"/32")
		set.Stdin=strings.NewReader(keys[i]+"\n")
		requirePair(t,set.Run())
		command(t,ctx,"ip","link","set",name,"netns",name)
		t.Cleanup(func(){command(t,context.Background(),"ip","-n",name,"link","del",name)})
		command(t,ctx,"ip","-n",name,"addr","add",local.Overlay.String()+"/32","dev",name)
		command(t,ctx,"ip","-n",name,"link","set",name,"up")
		command(t,ctx,"ip","-n",name,"route","add",remote.Overlay.String()+"/32","dev",name)
		c:=overlaySocket(t,name,local.Overlay,remote.Overlay)
		own(t,ctx,c)
		lanes[i]=pairLane{framedLane(c).send,func(window context.Context)([]byte,error){
			until,_:=window.Deadline()
			if err:=c.SetReadDeadline(until);err!=nil{return nil,err}
			var buf [messageSize+1]byte
			n,err:=c.Read(buf[:])
			return buf[:n],err
		}}
	}
	if silent {command(t,ctx,"ip","-n","rxright","link","set","rxright","down")}
	// Warm-up is covered by the setup debit and excluded from sample counts.
	if err:=lanes[0].send([]byte{1});err!=nil{return lanes,err}
	window,cancel:=context.WithTimeout(ctx,2*time.Second)
	defer cancel()
	p,err:=lanes[1].receive(window)
	if err!=nil{return lanes,err}
	if !bytes.Equal(p,[]byte{1}){return lanes,transport.ErrPair}
	for i,name:=range []string{"rxleft","rxright"}{
		fields:=strings.Fields(command(t,ctx,"ip","netns","exec",name,"wg","show",name,"latest-handshakes"))
		if len(fields)!=2 || fields[0]!=base64.StdEncoding.EncodeToString(members[1-i].WireKey[:]) || fields[1]=="0"{return lanes,transport.ErrPair}
	}
	return lanes,nil
}
