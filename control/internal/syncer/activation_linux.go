package syncer

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/sha256"
 "crypto/x509"
 "encoding/json"
 "errors"
 "io"
 "net"
 "net/netip"
 "sync"
 "sync/atomic"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/fabric"
 "github.com/devprogrmer/RouterX/control/internal/join"
 "github.com/devprogrmer/RouterX/control/internal/pairview"
 "github.com/devprogrmer/RouterX/control/internal/transport"
)

// Trusted provisioning inputs. Inventory revisions must advance even when
// rolling back a build. No endpoint, key or callback comes from the operator.
type pairInventory struct {
 policy pairPolicy
 build [2]string
 profile string
 revoked <-chan struct{}
}

type pairAuthority struct {
 // One slot per directed pair. Only a verified candidate can replace
 // the current owner. Concurrent issuers never share endpoint state.
 creating sync.Mutex
 active atomic.Pointer[activePair]
 controller *Controller
 root [ed25519.PublicKeySize]byte
 current func()pairInventory
 issue func(context.Context,activationRequest)([2][]byte,error)
 // Activate a provisional endpoint only. Close must undo this candidate
 // without removing any prior route. The returned channel belongs to it.
 activate func(context.Context,activationRequest,int,[]byte)(net.Conn,error)
}

type activationRequest struct {
 Trial string
 Nodes [2]string
 Builds [2]string
 Leaves [2][32]byte
 Targets [2]netip.AddrPort
 Request PairRequest
 Revision uint64
 Delivery int32
 LowData bool
 Deadline int64
 LeaseUntil int64
}

// The signed fence commits to the complete F03 snapshot, including overlays,
// peer keys and service port. Role separation prevents swapping signatures.
func (r activationRequest) message(side int) []byte {
 b,err:=json.Marshal(r)
 if err!=nil{return nil}
 return append(append([]byte("routerx/pair-activation/1\x00"),byte(side)),b...)
}

// Copies share the spend. There is deliberately no restore from a report,
// serialized test credential or cached approval after controller restart.
type qualification struct {
 authority *pairAuthority
 spent *atomic.Bool
 inventory pairInventory
 plan pairPlan
 row pairTrial
 assignment activationRequest
 until time.Time
}

func (a *pairAuthority) qualify(ctx context.Context,job pairview.Job,j PairJob,plan pairPlan,
 open func(context.Context)([2]pairLane,error),measure func(context.Context)pairWindow)(*qualification,error){
 if j.state==nil{return nil,transport.ErrPair}
 defer j.Cancel()
 if a==nil||a.controller==nil||a.current==nil||a.issue==nil||a.activate==nil||a.root==[32]byte{}||
 a.controller.pairs==nil||j.state.registry!=a.controller.pairs||bytes.Equal(a.root[:],a.controller.pairs.service.root){return nil,transport.ErrPair}
 inv:=a.current()
 for _,v:=range inv.build{
  if len(v)==0||len(v)>128{return nil,transport.ErrPair}
  for _,ch:=range v{if ch<33||ch>126{return nil,transport.ErrPair}}
 }
 if inv.revoked==nil||inv.policy!=plan.policy||inv.profile!=job.Profile{return nil,transport.ErrPair}
 row,err:=a.controller.completeReview(ctx,job,j,plan,open,measure,func()pairPolicy{return a.current().policy})
 if err!=nil{return nil,err}
 now:=time.Now()
 report:=plan.report(a.current().policy,now,job,row)
 if report.State!="passed"||a.current()!=inv||ctx.Err()!=nil{return nil,transport.ErrPair}
 s:=a.controller.pairs.service
 raw,err:=fabric.ReadSnapshot(s.dir)
 if err!=nil{return nil,transport.ErrPair}
 snapshot,targets,err:=transport.ResolvePair(s.root,raw,row.request,now)
 if err!=nil{return nil,transport.ErrPair}
 p:=inv.policy
 request:=activationRequest{Trial:row.job,Nodes:p.nodes,Builds:inv.build,Leaves:p.leaves,Targets:targets,
  Request:row.request,Revision:p.revision,Delivery:int32(p.delivery),LowData:p.lowData,Deadline:report.Expires,LeaseUntil:min(snapshot.Expires,p.expires.Unix())}
 return &qualification{a,new(atomic.Bool),inv,plan,row,request,time.Unix(report.Expires,0)},nil
}

func (q *qualification) eligible(ctx context.Context)bool{
 select{case <-q.inventory.revoked:return false;default:}
 now:=time.Now()
 return ctx.Err()==nil&&now.Before(q.until)&&q.authority.current()==q.inventory&&
 q.plan.decide(q.inventory.policy,now,q.row).Recommended==q.inventory.profile
}

// Lock the actual publication and both enrolled identities. Never wait for
// an issuer, endpoint or delivery probe while holding database locks.
func (q *qualification) check(ctx context.Context)error{
 if !q.eligible(ctx){return transport.ErrPair}
 return q.authorized(ctx,true)
}

func (q *qualification) authorized(ctx context.Context,creating bool)error{
 r:=q.row.request
 // After commit, check the signed topology against the independent
 // forwarding lease. Expiry of the test job alone is not revocation.
 if !creating{
  r.Until=time.Now().Add(time.Second)
  if limit:=time.Unix(q.assignment.LeaseUntil,0);limit.Before(r.Until){r.Until=limit}
 }
 return q.authority.controller.checkPair(ctx,r,q.assignment.Targets,q.row.leaves,func()bool{
  return q.authority.current()==q.inventory && (!creating||q.eligible(ctx))
 })
}

// Revalidate cached qualification under the same head and leaf locks as
// activation. A compatibility result is never itself a forwarding grant.
func (c *Controller) checkPair(ctx context.Context,r PairRequest,want [2]netip.AddrPort,leaves [2][32]byte,current func()bool)error{
 p:=c.pairs
 s:=p.service
 raw,err:=fabric.ReadSnapshot(s.dir)
 if err!=nil{return transport.ErrPair}
 snapshot,targets,err:=transport.ResolvePair(s.root,raw,r,time.Now())
 if err!=nil||targets!=want{return transport.ErrPair}
 tx,err:=c.db.BeginTx(ctx,nil)
 if err!=nil{return err}
 defer tx.Rollback()
 var ok bool
 if tx.QueryRowContext(ctx,`SELECT snapshot=$2 FROM rx_fabric_heads WHERE authority=$1 AND generation=$3 AND NOT paused FOR SHARE`,
 []byte(s.root),raw,r.Fence.Generation).Scan(&ok)!=nil||!ok{return transport.ErrPair}
 nodes:=[2]string{r.From,r.To}
 for i,id:=range nodes{
  var leaf []byte
  if tx.QueryRowContext(ctx,`SELECT current_leaf FROM rx_enrollment WHERE node=$1 FOR SHARE`,id).Scan(&leaf)!=nil||
   sha256.Sum256(leaf)!=leaves[i]{return transport.ErrPair}
  cert,err:=x509.ParseCertificate(leaf)
  if err!=nil||time.Now().Before(cert.NotBefore)||!time.Now().Before(cert.NotAfter){return transport.ErrPair}
 }
 for _,id:=range nodes{
  if join.AuthorizeSync(ctx,tx,snapshot,id,nil)!=nil{return transport.ErrPair}
 }
 again,err:=fabric.ReadSnapshot(s.dir)
 if err!=nil||!bytes.Equal(again,raw)||!current(){return transport.ErrPair}
 p.mu.Lock()
 defer p.mu.Unlock()
 if p.stopped||p.highest!=r.Fence{return transport.ErrPair}
 return tx.Commit()
}

type activePair struct {
 owner *pairAuthority
 ends [2]net.Conn
 once sync.Once
 closeErr error
 stopped chan struct{}
}

func (l *activePair) Close()error{
 l.once.Do(func(){
  defer close(l.stopped)
  if l.owner!=nil{l.owner.active.CompareAndSwap(l,nil)}
  for _,end:=range l.ends{
   if end!=nil{l.closeErr=errors.Join(l.closeErr,end.Close())}
  }
 })
 return l.closeErr
}

// Each direction must carry fresh data over the activated channel. A
// handshake or a recorded PAIR3 frame cannot satisfy this check.
func (l *activePair) probe(ctx context.Context)error{
 limit:=time.Now().Add(time.Second)
 if d,ok:=ctx.Deadline();ok&&d.Before(limit){limit=d}
 for _,end:=range l.ends{
  if err:=end.SetDeadline(limit);err!=nil{return err}
 }
 for i,end:=range l.ends{
  var sent,got [32]byte
  rand.Read(sent[:])
  done:=make(chan error,1)
  go func(){
   n,err:=end.Write(sent[:])
   if err==nil&&n!=len(sent){err=io.ErrShortWrite}
   done<-err
  }()
  _,err:=io.ReadFull(l.ends[1-i],got[:])
  writeErr:=<-done
  if err!=nil||writeErr!=nil||got!=sent||ctx.Err()!=nil{return transport.ErrPair}
 }
 for _,end:=range l.ends{
  if err:=end.SetDeadline(time.Time{});err!=nil{return err}
 }
 return nil
}

func (q *qualification) create(parent context.Context)(*activePair,error){
 return q.activateSlot(parent,false)
}

func (q *qualification) activateSlot(parent context.Context,emptyOnly bool)(link *activePair,err error){
 if q==nil||q.spent==nil||!q.spent.CompareAndSwap(false,true){return nil,transport.ErrPair}
 if !q.authority.creating.TryLock(){return nil,transport.ErrPair}
 defer q.authority.creating.Unlock()
 if emptyOnly && q.authority.active.Load()!=nil{return nil,transport.ErrPair}
 ctx,cancel:=context.WithDeadline(parent,q.until)
 defer cancel()
 if err=q.check(ctx);err!=nil{return nil,err}
 a:=q.authority
 proof,err:=a.issue(ctx,q.assignment)
 if err!=nil{return nil,err}
 for i,sig:=range proof{
  msg:=q.assignment.message(i)
  if msg==nil||!ed25519.Verify(a.root[:],msg,sig){return nil,transport.ErrPair}
 }
 if err=q.check(ctx);err!=nil{return nil,err}
 candidate:=&activePair{owner:a,stopped:make(chan struct{})}
 defer func(){if link==nil{err=errors.Join(err,candidate.Close())}}()
 for i,sig:=range proof{
  if !q.eligible(ctx){return nil,transport.ErrPair}
  candidate.ends[i],err=a.activate(ctx,q.assignment,i,sig)
  if err!=nil{return nil,err}
  if candidate.ends[i]==nil{return nil,transport.ErrPair}
 }
 if err=candidate.probe(ctx);err!=nil{return nil,err}
 if err=q.check(ctx);err!=nil{return nil,err}
 if !q.eligible(ctx){return nil,transport.ErrPair}
 // The qualification deadline limits creation only. A healthy link
 // remains owned by its independent lease until revoked or closed.
 previous:=a.active.Swap(candidate)
 if previous!=nil{_ = previous.Close()}
 go func(){
  timer:=time.NewTimer(time.Until(time.Unix(q.assignment.LeaseUntil,0)))
  defer timer.Stop()
  tick:=time.NewTicker(time.Second)
  defer tick.Stop()
  defer candidate.Close()
  for{
   select{
   case <-candidate.stopped:return
   case <-q.inventory.revoked:return
   case <-timer.C:return
   case <-tick.C:
    live,stop:=context.WithTimeout(context.Background(),time.Second)
    err:=q.authorized(live,false)
    stop()
    if err!=nil{return}
   }
  }
 }()
 return candidate,nil
}
