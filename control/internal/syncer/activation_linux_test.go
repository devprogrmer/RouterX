package syncer

import (
 "context"
 "crypto/ed25519"
 "errors"
 "net"
 "sync/atomic"
 "testing"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/transport"
)

// Each attempt starts with a new authenticated, measured and published job.
// No detached report or fabricated pass can enter Create.
func TestPairCreateRecover(t *testing.T) {
 for _,fault:=range []string{"success","live-revoke","build","policy","invalidate","workload","expired","generation","target","issuer","paused","revoked","test-key","forward","reverse","second","delivery","return","commit","cancel"}{
  t.Run(fault,func(t *testing.T){exerciseEnrolledDecision(t,nil,&activationCase{fault:fault})})
 }
}

type activationCase struct {
 fault string
 inventory pairInventory
 opens,closes,issues atomic.Int32
 other net.Conn
 cancel context.CancelFunc
 revoked chan struct{}
}

type countedEndpoint struct{
 net.Conn
 owner *activationCase
}

type corruptReturn struct{countedEndpoint}
func (e corruptReturn) Write(b []byte)(int,error){
 copyOf:=append([]byte(nil),b...)
 copyOf[0]^=1
 return e.Conn.Write(copyOf)
}

func (e countedEndpoint) Close() error {
 e.owner.closes.Add(1)
 return e.Conn.Close()
}

func (a *activationCase) configure(t *testing.T,c *Controller,p pairPolicy)*pairAuthority{
 pub,key,err:=ed25519.GenerateKey(nil)
 if err!=nil{t.Fatal(err)}
 a.revoked=make(chan struct{})
 a.inventory=pairInventory{revoked:a.revoked,policy:p,build:[2]string{"entry-1","exit-2"},profile:transport.Wire}
 auth:=&pairAuthority{controller:c,root:[32]byte(pub),current:func()pairInventory{return a.inventory}}
 auth.issue=func(ctx context.Context,req activationRequest)(out [2][]byte,err error){
  a.issues.Add(1)
  if a.fault=="issuer"{return out,transport.ErrPair}
  if a.fault=="target"{req.Targets[0]=req.Targets[1]}
  if a.fault=="test-key"{_,key,err=ed25519.GenerateKey(nil);if err!=nil{return out,err}}
  for i:=range out{out[i]=ed25519.Sign(key,req.message(i))}
  switch a.fault{
  case "forward":out[0][0]^=1
  case "reverse":out[1][0]^=1
  }
  return out,nil
 }
 auth.activate=func(ctx context.Context,req activationRequest,i int,proof []byte)(net.Conn,error){
  if !ed25519.Verify(pub,req.message(i),proof){return nil,transport.ErrPair}
  if i==0{
   left,right:=net.Pipe()
   a.other=right
   a.opens.Add(1)
   return countedEndpoint{left,a},nil
  }
  a.opens.Add(1)
  end:=countedEndpoint{a.other,a}
  switch a.fault{
  case "return":return corruptReturn{end},nil
  case "second":return end,transport.ErrPair
  case "delivery":_ = a.other.Close()
  case "cancel":a.cancel()
  case "commit":a.inventory.build[1]="changed"
  }
  return end,nil
 }
 return auth
}

func (a *activationCase) check(t *testing.T,q *qualification){
 if q==nil{t.Fatal("no qualification")}
 c:=q.authority.controller
 ctx,cancel:=context.WithCancel(t.Context())
 defer cancel()
 a.cancel=cancel
 switch a.fault{
 case "invalidate":close(a.revoked)
 case "build":a.inventory.build[0]="changed"
 case "policy":a.inventory.policy.revision++
 case "workload":a.inventory.profile=transport.Profile("tls")
 case "expired":q.until=time.Now().Add(-time.Second)
 case "generation","paused","revoked":
  sql:="UPDATE rx_fabric_heads SET paused=true"
  if a.fault=="generation"{sql="UPDATE rx_fabric_heads SET generation=generation+1"}
  if a.fault=="revoked"{sql="UPDATE rx_enrollment SET current_leaf=NULL WHERE node='exit'"}
  if _,err:=c.db.ExecContext(ctx,sql);err!=nil{t.Fatal(err)}
 }
 // The old assignment remains selected during staging. Verify actual
 // payload continuity across candidate failures, not just a stored ID.
 prior:=&activePair{stopped:make(chan struct{})}
 prior.ends[0],prior.ends[1]=net.Pipe()
 defer prior.Close()
 q.authority.active.Store(prior)
 if err:=prior.probe(t.Context());err!=nil{t.Fatal(err)}
 start:=time.Now()
 // Two copies race to spend one qualification. One must lose before
 // contacting the signer, even when the winner rolls back.
 type attempt struct{link *activePair;err error}
 attempts:=make(chan attempt,2)
 for range 2{
  copyOf:=*q
  go func(){
   link,err:=copyOf.create(ctx)
   attempts<-attempt{link,err}
  }()
 }
 first,second:=<-attempts,<-attempts
 if first.link==nil{first,second=second,first}
 if second.link!=nil||!errors.Is(second.err,transport.ErrPair)&&!errors.Is(first.err,transport.ErrPair){t.Fatal("double spend")}
 link,err:=first.link,first.err
 took:=time.Since(start)
 if took>3*time.Second{t.Fatal("recovery deadline exceeded",took)}
 copied:=*q
 if _,again:=copied.create(ctx);!errors.Is(again,transport.ErrPair){t.Fatal("replay",again)}
 if a.fault=="success"||a.fault=="live-revoke"{
  if err!=nil||link==nil{t.Fatal(err)}
  defer link.Close()
  if q.authority.active.Load()!=link{t.Fatal("not selected")}
  select{case <-prior.stopped:default:t.Fatal("previous endpoints not retired")}
  // A later failed qualification must never own the established link.
  // A fresh job fails before both participants join. It shares the
  // same enrollment, controller, fence and pair as the working session.
  retry,err:=c.BeginPair(ctx,q.row.request)
  if err!=nil{t.Fatal(err)}
  if retry.Start()==nil{t.Fatal("unpaired retest")}
  retry.Cancel()
  select{case <-retry.Done():default:t.Fatal("retest still live")}
  bad:=q.row
  bad.result.Payload="partial"
  if q.plan.decide(a.inventory.policy,time.Now(),bad).Recommended!=""{t.Fatal("failed retest accepted")}
  if err:=link.probe(ctx);err!=nil{t.Fatal("healthy session lost",err)}
  revoking:=time.Now()
  if a.fault=="live-revoke"{
   if _,err:=c.db.ExecContext(ctx,"UPDATE rx_fabric_heads SET paused=true");err!=nil{t.Fatal(err)}
  }else{close(a.revoked)}
  select{case <-link.stopped:case <-time.After(3*time.Second):t.Fatal("revocation not applied")}
  t.Logf("PAIR6 fault=%s revoke_us=%d",a.fault,time.Since(revoking).Microseconds())
  if err:=link.Close();err!=nil{t.Fatal(err)}
  if err:=link.Close();err!=nil{t.Fatal("non-idempotent cleanup",err)}
  if q.authority.active.Load()!=nil{t.Fatal("revoked slot retained")}
 }else{
  if link!=nil||err==nil{t.Fatal("fault admitted")}
  if q.authority.active.Load()!=prior{t.Fatal("previous assignment displaced")}
  if err:=prior.probe(t.Context());err!=nil{t.Fatal("rollback lost previous delivery",err)}
 }
 switch a.fault{
 case "success","live-revoke","second","delivery","return","cancel","commit":
  if a.opens.Load()!=2{t.Fatal("did not reach both endpoints",err)}
 default:
  if a.opens.Load()!=0{t.Fatal("unauthorized activation")}
 }
 c.pairs.mu.Lock()
 left:=len(c.pairs.jobs)
 c.pairs.mu.Unlock()
 if left!=0{t.Fatal("pair slots leaked",left)}
 if a.issues.Load()>1{t.Fatal("duplicate signing request")}
 if a.opens.Load()!=a.closes.Load(){t.Fatal("resource leak")}
 t.Logf("PAIR6 fault=%s elapsed_us=%d opened=%d closed=%d",a.fault,took.Microseconds(),a.opens.Load(),a.closes.Load())
}
