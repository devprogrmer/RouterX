//go:build pair3

package syncer

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type optIn struct {
	Dir, Address, ID string
	Request PairRequest
}

func (o optIn) wait(ctx context.Context, client pb.FabricClient, node string) error {
	w:=o.Request.Workload()
	return awaitPair(ctx,client,node,o.ID,o.Request.Fence,[]*pb.PairCapability{{
		Profile:w.Profile, AddressFamily:w.AddressFamily,Delivery:w.Delivery,CanInitiate:node==o.Request.From,CanRespond:node==o.Request.To,
	}})
}

// Separate enrolled Sync process. SIGKILL cannot run client-side defers.
func TestOptInChild(t *testing.T) {
	if os.Getenv("RX_PAIR_CHILD")!="yes" {t.Fatal("child only")}
	var o optIn
	requirePair(t,json.NewDecoder(os.Stdin).Decode(&o))
	addr,err:=netip.ParseAddrPort(o.Address)
	if err!=nil || !addr.Addr().IsLoopback(){t.Fatal("nonlocal control")}
	id,err:=load(filepath.Join(o.Dir,"unrelated"))
	requirePair(t,err)
	id.tls.ServerName="relay.routerx.test"
	conn,err:=grpc.NewClient("passthrough:///"+o.Address,grpc.WithTransportCredentials(credentials.NewTLS(id.tls)),grpc.WithDisableRetry())
	requirePair(t,err)
	defer conn.Close()
	requirePair(t,o.wait(t.Context(),pb.NewFabricClient(conn),o.Request.To))
}

func attachBoth(t *testing.T,c *Controller, clients [2]pb.FabricClient, o optIn, crash bool) (PairJob,func()) {
	j,err:=c.BeginPair(t.Context(),o.Request)
	requirePair(t,err)
	o.ID=j.ID()
	t.Cleanup(j.Cancel)
	results:=make(chan error,2)
	go func(){results<-o.wait(t.Context(),clients[0],o.Request.From)}()
	var kill func()
	if crash {
		input,err:=json.Marshal(o)
		requirePair(t,err)
		child:=exec.CommandContext(t.Context(),os.Args[0],"-test.run=^TestOptInChild$")
		child.Env=append(os.Environ(),"RX_PAIR_CHILD=yes")
		child.Stdin=bytes.NewReader(input)
		requirePair(t,child.Start())
		kill=func(){requirePair(t,child.Process.Kill());if child.Wait()==nil{t.Fatal("expected worker death")}}
		t.Cleanup(func(){if child.ProcessState==nil{child.Process.Kill();child.Wait()}})
	} else {
		go func(){results<-o.wait(t.Context(),clients[1],o.Request.To)}()
	}
	select {
	case <-j.Ready():
	case err:=<-results:t.Fatal("early Sync exit",err)
	case <-time.After(4*time.Second):t.Fatal("missing participant")
	}
	requirePair(t,j.Start())
	return j,kill
}

func pairTLS(t *testing.T,dir string,j PairJob,wrong bool) [2]*tls.Config {
	var cfg [2]*tls.Config
	ca,err:=load(filepath.Join(dir,"server"))
	requirePair(t,err)
	j.state.mu.Lock()
	defer j.state.mu.Unlock()
	for i,name:=range []string{"client","unrelated"}{
		node,err:=load(filepath.Join(dir,name))
		requirePair(t,err)
		want:=j.state.peers[1-i].leaf.Raw
		if wrong && i==0 {want=j.state.peers[i].leaf.Raw}
		cfg[i]=&tls.Config{Certificates:node.tls.Certificates,MinVersion:tls.VersionTLS13,
			RootCAs:ca.tls.ClientCAs,NextProtos:[]string{"routerx-pair/"+j.state.request.Profile},
			VerifyConnection:func(s tls.ConnectionState)error{
				if len(s.VerifiedChains)==0 || len(s.PeerCertificates)==0 || !bytes.Equal(s.PeerCertificates[0].Raw,want){return transport.ErrPair}
				return nil
			}}
	}
	cfg[0].ServerName="relay.routerx.test"
	cfg[1].ClientAuth=tls.RequireAndVerifyClientCert
	cfg[1].ClientCAs=ca.tls.ClientCAs
	return cfg
}

func residuals(t *testing.T) string {
	ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
	defer cancel()
	return command(t,ctx,"ip","route","show","table","all")+command(t,ctx,"ip","-6","route","show","table","all")+
		command(t,ctx,"ip","netns","list")+command(t,ctx,"wg","show","interfaces")+
		command(t,ctx,"ss","-H","-lntu")+command(t,ctx,"nft","list","tables")
}

func TestHostedPair(t *testing.T) {
	if os.Getenv("RUNNER_ENVIRONMENT")!="github-hosted" || os.Getenv("RX_PAIR_ISOLATED")!="1" {t.Fatal("hosted namespace required")}
	ifs,err:=net.Interfaces()
	if err!=nil || len(ifs)!=1 || ifs[0].Name!="lo" {t.Fatal("unexpected interface")}
	stack:=os.Getenv("RX_PAIR_STACK")
	v6:=stack=="v6" || stack=="dual6"
	for _,profile:=range []string{transport.Wire,transport.Profile("udp"),transport.Profile("tls")}{
		if stack=="nat" && profile!=transport.Wire { continue }
		t.Run(profile,func(t *testing.T){
			before:=residuals(t)
			var keys [2]string
			withPair(t,&pairFixture{
				ipv6:v6,
				prepare:func(dir string)(pub [2][32]byte){
					// Issue a dual-role leaf from the disposable node CA before enrollment.
					ext:=filepath.Join(dir,"pair.ext")
					requirePair(t,os.WriteFile(ext,[]byte("extendedKeyUsage=clientAuth,serverAuth\nsubjectAltName=DNS:relay.routerx.test\n"),0600))
					cmd:=exec.CommandContext(t.Context(),"openssl","x509","-req","-in","unrelated/leaf.csr","-CA","client.crt","-CAkey","client.key","-days","1","-extfile",ext,"-out","unrelated/leaf.pem")
					cmd.Dir=dir
					requirePair(t,cmd.Run())
					for i:=range keys{
						k,err:=ecdh.X25519().GenerateKey(rand.Reader)
						requirePair(t,err)
						keys[i]=base64.StdEncoding.EncodeToString(k.Bytes())
						copy(pub[i][:],k.PublicKey().Bytes())
					}
					return pub
				},
				run:func(c *Controller,dir,address string,clients [2]pb.FabricClient,r PairRequest,m []fabric.Member){
					r.Profile=profile
					r.Bytes=transport.MaxPairBytes
					base:=residuals(t)
					modes:=[]string{"success"}
					switch stack {
					case "v4":
						modes=append(modes,"partial","handshake","timeout","cancel","crash","udp-off")
						if profile==transport.Wire {
							modes=append(modes,"wrong-key","mtu","trace","single811","retry811","retry812","single812","saturated","recovered")
						}
						modes=append(modes,"controller")
					case "v6","dual4","dual6":
					case "nat": modes=[]string{"nat"}
					default: t.Fatal("missing stack")
					}
					for _,mode:=range modes{
						t.Run(mode,func(t *testing.T){
							t.Cleanup(func(){
								c.pairs.mu.Lock()
								n:=len(c.pairs.jobs)
								c.pairs.mu.Unlock()
								want:=base
								if mode=="controller"{want=before}
								if n!=0 || residuals(t)!=want{t.Fatal("residual lease, interface, route or listener")}
								t.Log("residual routes=0 leases=0 listeners=0")
							})
							r.Until=time.Now().Add(12*time.Second)
							j,kill:=attachBoth(t,c,clients,optIn{dir,address,"",r},mode=="crash")
							if mode=="saturated" {
								if _,e:=j.Reserve(r.Bytes); e!=nil {t.Fatal(e)}
								if _,e:=j.Reserve(1); !errors.Is(e,transport.ErrPair){t.Fatal("byte cap")}
								if other,e:=c.BeginPair(t.Context(),r); e==nil {other.Cancel();t.Fatal("slot reused")}
								j.Cancel()
								return
							}
							if mode=="nat" {pairFilter(t,true)}
							result,err:=j.compare(func(ctx context.Context)([2]pairLane,error){
								setup:=uint32(16384)
								if strings.HasPrefix(mode,"single") || strings.HasPrefix(mode,"retry"){setup=12288}
								dst,e:=j.Reserve(setup)
								requirePair(t,e)
								want:=[2]string{"192.0.2.1:39001","192.0.2.2:39002"}
								if v6 {want=[2]string{"[2001:db8::1]:39001","[2001:db8::2]:39002"}}
								if dst!=[2]netip.AddrPort{m[0].Underlay,m[1].Underlay} || dst[0].String()!=want[0] || dst[1].String()!=want[1]{t.Fatal("outside fixture")}
								var lanes [2]pairLane
								if profile==transport.Wire{
									local:=keys
									if mode=="wrong-key" {
										k,err:=ecdh.X25519().GenerateKey(rand.Reader)
										requirePair(t,err)
										local[1]=base64.StdEncoding.EncodeToString(k.Bytes())
									}
									lanes,e=wireLanes(t,ctx,dst,m,local,mode=="handshake")
								}else{
									lanes,e=secureLanes(t,ctx,dst,pairTLS(t,dir,j,mode=="handshake"),profile==transport.Profile("tls"))
								}
								if e!=nil{return lanes,e}
								if strings.HasPrefix(mode,"single") || strings.HasPrefix(mode,"retry"){
									measurePair(t,j,lanes,mode)
								}
								switch mode{
								case "udp-off":pairFilter(t,false)
								case "nat":
									fields:=strings.Fields(command(t,ctx,"ip","netns","exec","rxright","wg","show","rxright","endpoints"))
									if len(fields)!=2 || fields[1]!="192.0.2.3:39999" {t.Fatal("missing translation")}
								case "trace":tracePair(t,j,lanes)
								case "mtu":mtuPair(t,j,lanes)
								case "partial":
									send:=lanes[1].send
									lanes[1].send=func(p []byte)error{if p[1]==3{p[1]=2};return send(p)}
								case "timeout":
									lanes[1].send=func([]byte)error{return nil}
								case "crash","cancel","controller":
									switch mode{
									case "crash":kill()
									case "cancel":j.Cancel()
									case "controller":c.Stop()
									}
									select{case <-j.Done():case <-time.After(3*time.Second):t.Fatal("job survived loss")}
								}
								return lanes,nil
							})
							t.Logf("%+v",result)
							switch mode{
							case "udp-off":
								if profile==transport.Profile("tls") {
									if err!=nil || result.Payload!="complete"{t.Fatal("independent stream unavailable")}
								} else if !result.Handshake || !result.Timeout || result.Payload!="none" {t.Fatal("UDP delivered",err)}
							case "success","nat","recovered","trace","mtu","single811","retry811","retry812","single812":
								if err!=nil || result.Payload!="complete" || result.Duplicates!=[2]int{}{t.Fatal("delivery",err)}
							case "partial":
								if err!=nil || result.Payload!="partial" || result.Delivered!=[2]int{4,3} || result.Duplicates!=[2]int{0,1}{t.Fatal("accounting",err)}
							case "handshake","wrong-key":
								if mode=="wrong-key" && !result.Timeout {t.Fatal("expected unanswered handshake")}
								if err==nil || result.Handshake || result.Payload!="not attempted"{t.Fatal("accepted wrong peer")}
								if profile!=transport.Wire && !errors.Is(err,transport.ErrPair){t.Fatal("wrong rejection",err)}
							case "timeout":
								if !result.Timeout || !result.Handshake || result.Delivered!=[2]int{4,0} || result.Payload!="partial"{t.Fatal("return deadline",err)}
							default:
								if !result.Handshake || result.Payload!="canceled" || result.Delivered!=[2]int{}{t.Fatal("continued after loss",err)}
								return
							}
							requirePair(t,j.Finish())
						})
					}
				},
			})
			if strings.TrimSpace(residuals(t))!=strings.TrimSpace(before){t.Fatal("controller listener leaked")}
		})
	}
}
