package syncer

import (
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "crypto/tls"
 "errors"
 "fmt"
 "io"
 "net"
 "net/netip"
 "path/filepath"
 "sync/atomic"
 "testing"
 "time"

 pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
 "github.com/devprogrmer/RouterX/control/internal/fabric"
 "github.com/devprogrmer/RouterX/control/internal/transport"
)

type autoFixture struct{
 clients [2]pb.FabricClient
 server,client *tls.Config
 started,echoes,live,invites atomic.Int32
 hold atomic.Bool
 fail,corrupt atomic.Bool
}
type autoSocket struct{net.Conn;count *atomic.Uint32}
func (s autoSocket) Write(p []byte)(int,error){
 n,err:=s.Conn.Write(p)
 s.count.Add(uint32(n))
 return n,err
}

func autoOffers()[]*pb.PairCapability{
 return []*pb.PairCapability{{Profile:transport.Profile("tls"),AddressFamily:4,
 Delivery:pb.PairDelivery_PAIR_DELIVERY_STREAM,CanInitiate:true,CanRespond:true}}
}
func (x *autoFixture) Invite(ctx context.Context,r PairRequest,id string,side int)error{
 x.invites.Add(1)
 defer x.invites.Add(-1)
 return awaitPair(ctx,x.clients[side],[2]string{r.From,r.To}[side],id,r.Fence,autoOffers())
}

// Real mutually authenticated loopback endpoints using ephemeral fixture
// keys. Count encrypted writes underneath TLS, excluding setup.
func (x *autoFixture) sockets(ctx context.Context)(AutoLink,error){
 var empty AutoLink
 listener,err:=net.Listen("tcp4","127.0.0.1:0")
 if err!=nil{return empty,err}
 defer listener.Close()
 raw,err:=new(net.Dialer).DialContext(ctx,"tcp4",listener.Addr().String())
 if err!=nil{return empty,err}
 back,err:=listener.Accept()
 if err!=nil{raw.Close();return empty,err}
 var count atomic.Uint32
 left,right:=tls.Client(autoSocket{raw,&count},x.client),tls.Server(autoSocket{back,&count},x.server)
 result:=make(chan error,1)
 go func(){result<-right.HandshakeContext(ctx)}()
 err=left.HandshakeContext(ctx)
 if err!=nil{raw.Close()}
 if other:=<-result;err!=nil||other!=nil{raw.Close();back.Close();return empty,ErrPairLeg}
 x.live.Add(2)
 return AutoLink{Ends:[2]net.Conn{countedAuto{left,x},countedAuto{right,x}},
  Counters:func()(uint32,uint32,uint32){return 1,4,count.Load()}},nil
}

type countedAuto struct{net.Conn;x *autoFixture}
func (s countedAuto)Close()error{s.x.live.Add(-1);return s.Conn.Close()}

func (x *autoFixture) OpenPair(ctx context.Context,r PairRequest,id string,targets [2]netip.AddrPort)(AutoLink,error){
 if id==""||targets[0]==targets[1]||r.Profile!=transport.Profile("tls"){return AutoLink{},ErrPairLeg}
 x.started.Add(1)
 for x.hold.Load(){
  select{case <-ctx.Done():return AutoLink{},ctx.Err();case <-time.After(5*time.Millisecond):}
 }
 if x.fail.Load(){return AutoLink{},ErrPairLeg}
 return x.sockets(ctx)
}
func (x *autoFixture) OpenClient(ctx context.Context,k AutoPath,f fabric.Fence,v AutoClient)(net.Conn,error){
 if k.From!="entry"||f.Generation<7||v.Peer!=sha256.Sum256(x.client.Certificates[0].Certificate[0]){
  return nil,ErrIneligible
 }
 link,err:=x.sockets(ctx)
 if err!=nil{return nil,err}
 x.echoes.Add(1)
 wrong:=x.corrupt.Load()
 go func(){
  c:=link.Ends[1]
  defer c.Close()
  c.SetDeadline(time.Now().Add(2*time.Second))
  b:=make([]byte,messageSize)
  if _,e:=io.ReadFull(c,b);e==nil{
   if wrong{b[0]^=1}
   c.Write(b)
  }
 }()
 return link.Ends[0],nil
}

func TestAutoQualification(t *testing.T){
 var fixture *pairFixture
 fixture=&pairFixture{
  prepare:func(string)[2][32]byte{return [2][32]byte{{1},{2}}},
  run:func(c *Controller,dir,_ string,clients [2]pb.FabricClient,r PairRequest,_ []fabric.Member){
   ctx:=t.Context()
   must:=func(err error){t.Helper();if err!=nil{t.Fatal(err)}}
   wait:=func(label string,ok func()bool){
    t.Helper()
    limit:=time.Now().Add(5*time.Second)
    for !ok(){if time.Now().After(limit){t.Fatal(label)};time.Sleep(5*time.Millisecond)}
   }
   a:=c.Auto
   client,err:=load(filepath.Join(dir,"client"));must(err)
   server,err:=load(filepath.Join(dir,"server"));must(err)
   client.tls.ServerName="relay.routerx.test"
   server.tls.ClientAuth=tls.RequireAndVerifyClientCert
   x:=&autoFixture{clients:clients,server:server.tls,client:client.tls}
   key,signer,err:=ed25519.GenerateKey(nil);must(err)
   k:=AutoPath{r.From,r.To,transport.Profile("tls"),4}
   cfg:=AutoConfig{Revision:1,GameKey:[32]byte(key),Adapter:x}
   owner,release:=context.WithCancel(ctx)
   defer release()
   must(a.Watch(owner,k,cfg))
   for i:=range maxAutoPaths-1{
    unused:=k
    unused.From=fmt.Sprintf("other-%d",i)
    must(a.Watch(owner,unused,cfg))
   }
   if !errors.Is(a.Watch(owner,AutoPath{"overflow",k.To,k.Profile,4},cfg),ErrLimited){t.Fatal("unbounded inventory")}
   v:=AutoClient{Platform:"android",Mode:"tls",Minimum:1,Peer:sha256.Sum256(client.tls.Certificates[0].Certificate[0]),
    Game:netip.MustParseAddrPort("192.0.2.1:49100"),Offers:[]string{transport.Profile("tls"),transport.Profile("tcp")}}
   expiry:=time.Now().Unix()+120
   proof:=func(mode string)[]byte{
    b:=fmt.Appendf(v.Peer[:],"routerx/game/1 %s %s %d",mode,v.Game,expiry)
    return append(b,ed25519.Sign(signer,b)...)
   }
   v.Proof,v.Primary=proof("tls"),proof("tcp")
   report:=func(i int,offers []*pb.PairCapability){
    _,e:=clients[i].Sync(ctx,&pb.NodeReport{NodeId:[2]string{k.From,k.To}[i],
     Capabilities:[]string{transport.Plan,transport.Wire,transport.WireIPv6,transport.ManagedSet},PairCapabilities:offers})
    must(e)
   }
   check:=func(input AutoClient,want error){
    t.Helper()
    got,e:=a.Connect(ctx,k,input)
    if !errors.Is(e,want)||e!=nil && got!=(AutoResult{}){t.Fatal("unexpected qualification",got,e,want)}
   }
   report(0,autoOffers())
   check(v,ErrIneligible)
   x.hold.Store(true)
   report(1,autoOffers())
   wait("enrollment did not trigger trial",func()bool{return x.started.Load()==1})
   report(1,autoOffers())
   for i:=range 7{
    bad:=v
    switch i{
    case 0:bad.Primary=nil
    case 1:bad.Minimum=2
    case 2:bad.Game=netip.MustParseAddrPort("192.0.2.2:49100")
    case 3:bad.Offers=nil
    case 4:bad.Platform="unknown"
    case 5:bad.Peer[0]^=1
    case 6:bad.Mode="udp";bad.Proof=proof("udp");bad.Offers=[]string{transport.Profile("udp")}
    }
    check(bad,ErrIneligible)
   }
   const n=12
   replies:=make(chan error,n)
   for i:=range n{
    go func(){
     input:=v
     if i%2==0{input.Platform="windows"}
     result,e:=a.Connect(ctx,k,input)
     if e==nil && (result.Reused||result.Pair.Returns!=pairRounds||result.Fence!=r.Fence||result.ClientRTT<=0){e=ErrPairLeg}
     replies<-e
    }()
   }
   wait("waiters not coalesced",func()bool{a.mu.Lock();defer a.mu.Unlock();f:=a.routes[k].flight;return f!=nil&&f.waiters==n})
   x.hold.Store(false)
   for range n{must(<-replies)}
   if x.started.Load()!=1||x.echoes.Load()!=n{t.Fatal("shared client evidence or duplicate trials")}
   result,err:=a.Connect(ctx,k,v);must(err)
   if !result.Reused||result.Revision!=1||x.echoes.Load()!=n+1{t.Fatal("cache scope")}
   t.Logf("AUTO2 paths=%d simultaneous=%d trials=%d independent_echoes=%d returns=%d p95_us=%d client_rtt_us=%d",maxAutoPaths,n,x.started.Load(),x.echoes.Load(),result.Pair.Returns,result.Pair.P95US,result.ClientRTT.Microseconds())
   x.corrupt.Store(true)
   check(v,ErrClientLeg)
   x.corrupt.Store(false)
   _,err=c.db.ExecContext(ctx,"UPDATE rx_fabric_heads SET paused=true");must(err)
   check(v,ErrUnavailable)
   _,err=c.db.ExecContext(ctx,"UPDATE rx_fabric_heads SET paused=false");must(err)
   if x.echoes.Load()!=n+2{t.Fatal("paused controller probed client")}
   // Exercise real expiry in the hosted test rather than mutating cached evidence.
   time.Sleep(time.Until(result.ValidUntil)+time.Millisecond)
   x.hold.Store(true)
   pending,cancel:=context.WithCancel(ctx)
   go func(){_,e:=a.Connect(pending,k,v);replies<-e}()
   wait("expired evidence reused",func()bool{return x.started.Load()==2})
   cancel()
   if !errors.Is(<-replies,context.Canceled){t.Fatal("abandoned request")}
   idle:=func()bool{
    a.mu.Lock();defer a.mu.Unlock()
    c.pairs.mu.Lock();defer c.pairs.mu.Unlock()
    return len(a.active)==0&&len(c.pairs.jobs)==0&&x.live.Load()==0&&x.invites.Load()==0
   }
   wait("abandoned work retained",idle)
   x.hold.Store(false)
   x.fail.Store(true)
   check(v,ErrPairLeg)
   for range 20{check(v,ErrLimited)}
   if x.started.Load()!=3{t.Fatal("retry storm")}
   x.fail.Store(false)
   cfg.Revision++
   must(a.Watch(owner,k,cfg))
   wait("material change",func()bool{return x.started.Load()==4})
   result,err=a.Connect(ctx,k,v);must(err)
   if result.Revision!=2{t.Fatal("wrong policy")}
   report(1,nil)
   check(v,ErrIneligible)
   report(1,autoOffers())
   wait("capability restoration",func()bool{return x.started.Load()==5})
   check(v,nil)
   fresh:=fixture.advance()
   check(v,ErrUnavailable)
   report(0,autoOffers())
   check(v,ErrIneligible)
   report(1,autoOffers())
   wait("new generation",func()bool{return x.started.Load()==6})
   result,err=a.Connect(ctx,k,v);must(err)
   if result.Fence!=fresh||result.Fence==r.Fence{t.Fatal("cross-generation reuse")}
   t.Logf("AUTO2 generation=%d revision=%d uncached after generation change",fresh.Generation,result.Revision)
   x.hold.Store(true)
   cfg.Revision++
   must(a.Watch(owner,k,cfg))
   wait("replacement not started",func()bool{return x.started.Load()==7})
   release()
   wait("cleanup",idle)
   check(v,ErrUnavailable)
   t.Logf("AUTO2 attempts=%d limited=20 live=%d invitations=%d expired cancellation and recovery passed",x.started.Load(),x.live.Load(),x.invites.Load())
  },
 }
 withPair(t,fixture)
}
