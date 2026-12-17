package actuator

import (
    "context"
    "encoding/base64"
    "fmt"
    "net"
    "net/netip"
    "os/exec"
    "strings"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/fabric"
    "golang.org/x/sys/unix"
)

const ceiling = 1320

// Outer IP, UDP, WireGuard transport header and authentication tag.
// Allow the whole final padding block, including on an IPv6 underlay.
func overlaySize(route int, v6 bool) int {
    overhead:=60
    if v6 {overhead=80}
    if route < 1280+overhead {return 0}
    return min(ceiling,(route-overhead)&^15)
}

// Linux reports the cached PMTU on a connected datagram socket. No data,
// DNS queries or keepalives are sent by this lookup.
func routeSize(peer netip.AddrPort) int {
    if !peer.Addr().IsGlobalUnicast() || peer.Addr().Is4In6() || peer.Addr().Zone()!="" || peer.Port()==0{return 0}
    family,level,option:="udp4",unix.IPPROTO_IP,unix.IP_MTU
    if peer.Addr().Is6(){family,level,option="udp6",unix.IPPROTO_IPV6,unix.IPV6_MTU}
    socket,err:=net.DialUDP(family,nil,net.UDPAddrFromAddrPort(peer))
    if err!=nil{return 0}
    defer socket.Close()
    descriptor,err:=socket.SyscallConn()
    if err!=nil{return 0}
    var size int
    var readErr error
    if err=descriptor.Control(func(fd uintptr){
        size,readErr=unix.GetsockoptInt(int(fd),level,option)
    });err!=nil || readErr!=nil{return 0}
    return overlaySize(size,peer.Addr().Is6())
}

type pathLimits struct {
    mtu int
    blocked string
}

// Use kernel endpoints after authenticated roaming. Only signed overlay
// destinations are ever rendered into the firewall. The kernel output
// selects a size, never a new address or permission.
func limits(leases []fabric.WireLease,raw string, lookup func(netip.AddrPort)int)pathLimits{
    peers:=make(map[string]netip.AddrPort,len(leases))
    for _,line:=range strings.Split(raw,"\n"){
        fields:=strings.Fields(line)
        if len(fields)!=2{continue}
        addr,err:=netip.ParseAddrPort(fields[1])
        if err==nil{peers[fields[0]]=addr}
    }
    result:=pathLimits{mtu:ceiling}
    var block strings.Builder
    for _,lease:=range leases{
        key:=base64.StdEncoding.EncodeToString(lease.PeerKey[:])
        endpoint,ok:=peers[key]
        size:=0
        if ok {size=lookup(endpoint)}
        if size>=1280 && size<=ceiling{
            result.mtu=min(result.mtu,size)
            continue
        }
        family:="ip"
        if lease.Remote.Is6(){family="ip6"}
        fmt.Fprintf(&block,"add rule inet routerx_wg path iifname \"rxwg0\" %s saddr %s drop\n",family,lease.Remote)
        fmt.Fprintf(&block,"add rule inet routerx_wg path oifname \"rxwg0\" %s daddr %s drop\n",family,lease.Remote)
    }
    result.blocked=block.String()
    return result
}

func observePaths(parent context.Context,leases []fabric.WireLease)pathLimits{
    ctx,cancel:=context.WithTimeout(parent,750*time.Millisecond)
    defer cancel()
    raw,err:=exec.CommandContext(ctx,"/usr/bin/wg","show","rxwg0","endpoints").Output()
    if err!=nil {raw=nil}
    return limits(leases,string(raw),routeSize)
}

// ExpectedSize is used by the read-only single-lease health reporter.
func ExpectedSize(ctx context.Context,lease fabric.WireLease)int{
    observed:=observePaths(ctx,[]fabric.WireLease{lease})
    if observed.blocked!=""{return 0}
    return observed.mtu
}
