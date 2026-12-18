package syncer

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/actuator"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

func handshake(raw string,expected [32]byte,now int64)string{
	parts:=strings.Fields(raw)
	if len(parts)!=2 || parts[0]!=base64.StdEncoding.EncodeToString(expected[:]){return "mismatch"}
	stamp,e:=strconv.ParseInt(parts[1],10,64)
	if e!=nil || stamp<0 || stamp>now{return "mismatch"}
	if stamp==0{return "pending"}
	if now-stamp>150{return "quiet"}
	return "recent"
}

func inspectLink(ctx context.Context,proof []byte,now time.Time) string {
	device,e:=net.InterfaceByName("rxwg0")
	if len(proof)==0{
		if e==nil{return "unexpected"}
		// A lookup error alone does not establish that the device is absent.
		list,err:=net.Interfaces()
		if err!=nil{return ""}
		for _,d:=range list{if d.Name=="rxwg0"{return "unexpected"}}
		return "unassigned"
	}
	if e!=nil || device.Flags&net.FlagUp==0{return "absent"}
	// Pull has authenticated the complete proof before this read-only check.
	leases:=fabric.AssignedLeases(proof)
	if len(leases)==0 || leases[0].Expires<=now.Unix(){return ""}
	if device.MTU!=actuator.ExpectedSize(ctx,leases...){return "mismatch"}
	key,e:=exec.CommandContext(ctx,"/usr/bin/wg","show","rxwg0","public-key").Output()
	if e!=nil{return ""}
	if strings.TrimSpace(string(key))!=base64.StdEncoding.EncodeToString(leases[0].LocalKey[:]){return "mismatch"}
	raw,e:=exec.CommandContext(ctx,"/usr/bin/wg","show","rxwg0","latest-handshakes").Output()
	if e!=nil{return ""}
	return peerHealth(string(raw),leases,now.Unix())
}

func peerHealth(raw string,leases []fabric.WireLease,now int64)string{
	expected:=make(map[string][32]byte,len(leases))
	for _,w:=range leases{expected[base64.StdEncoding.EncodeToString(w.PeerKey[:])]=w.PeerKey}
	result:="recent"
	for _,row:=range strings.Split(strings.TrimSpace(raw),"\n"){
		fields:=strings.Fields(row)
		if len(fields)!=2{return "mismatch"}
		key,ok:=expected[fields[0]]
		if !ok{return "mismatch"}
		delete(expected,fields[0])
		switch handshake(row,key,now){
		case "recent":
		case "quiet": if result=="recent"{result="quiet"}
		case "pending": result="pending"
		default:return "mismatch"
		}
	}
	if len(expected)!=0{return "mismatch"}
	return result
}

// Linux one-minute runnable/blocked task load per available processor.
// An unreadable sample must never be treated as an idle host.
func hostLoad() *uint8 {
	raw,err:=os.ReadFile("/proc/loadavg")
	fields:=strings.Fields(string(raw))
	if err!=nil || len(fields)==0{return nil}
	n,err:=strconv.ParseFloat(fields[0],64)
	if err!=nil || !(n>=0){return nil}
	pct:=uint8(min(100.0,n*100/float64(runtime.NumCPU())))
	return &pct
}

// Reporter is optional. Drop observations on backpressure. A slow or offline
// platform must never delay reconciliation, quarantine or lease expiry.
func Reporter(ctx context.Context,dir,state,node,name string)(func(fabric.Plan),error){
	raw,e:=os.ReadFile(filepath.Join(dir,"health.addr"))
	if errors.Is(e,os.ErrNotExist){return nil,nil}
	address,parseErr:=netip.ParseAddrPort(strings.TrimSpace(string(raw)))
	if e!=nil || parseErr!=nil || address.Port()==0 || address.Addr().Zone()!="" ||
		address.Addr().IsUnspecified() || address.Addr().IsMulticast() || name=="" || len(raw)>128 {
		return nil,errors.New("invalid health destination")
	}
	work:=make(chan fabric.Plan,1)
	go func(){
		for{
			select{
			case <-ctx.Done():return
			case plan:=<-work:
				func(){
					call,cancel:=context.WithTimeout(ctx,2*time.Second)
					defer cancel()
					now:=time.Now()
					if plan.Until<=now.Unix(){return}
					link:=inspectLink(call,plan.Wire,now)
					if link==""{return}
					id,err:=loadState(dir,state)
					if err!=nil{return}
					id.tls.ServerName=name
					client:=http.Client{Transport:&http.Transport{TLSClientConfig:id.tls,DisableKeepAlives:true},
						CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
					report:=fabric.LinkReport{Node:node,Generation:plan.Next.Generation,
						Digest:hex.EncodeToString(plan.Next.Digest[:]),Observed:now.Unix(),Link:link,LoadPct:hostLoad()}
					body,err:=json.Marshal(report)
					if err!=nil{return}
					request,err:=http.NewRequestWithContext(call,http.MethodPost,"https://"+address.String()+"/v1/link-report",bytes.NewReader(body))
					if err!=nil{return}
					request.Header.Set("Content-Type","application/json")
					response,err:=client.Do(request)
					if err==nil{response.Body.Close()}
				}()
			}
		}
	}()
	return func(plan fabric.Plan){select{case work<-plan:default:}},nil
}
