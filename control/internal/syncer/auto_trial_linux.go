package syncer

import (
 "bytes"
 "context"
 "errors"
 "net"
 "time"
)

func (a *Auto) trial(ctx context.Context,k AutoPath,cfg AutoConfig,p pairPolicy)(*autoEvidence,error){
 now:=time.Now()
 plan,err:=freezePair(p,now)
 if err!=nil{return nil,ErrExpired}
 until,_:=ctx.Deadline()
 if p.expires.Before(until){until=p.expires}
 req:=k.request(p.fence,until)
 j,err:=a.controller.BeginPair(ctx,req)
 if err!=nil{return nil,ErrUnavailable}
 // The existing pair registry enforces both live leaves and offer roles.
 // Join the two invitations on every exit including failed attachment.
 invited:=make(chan error,2)
 join,stop:=context.WithCancel(ctx)
 for i:=range 2{
  go func(){invited<-cfg.Adapter.Invite(join,req,j.ID(),i)}()
 }
 remaining:=2
 defer func(){
  j.Cancel()
  stop()
  for range remaining{<-invited}
 }()
 select{
 case <-j.Ready():
 case <-j.Done():return nil,ErrUnavailable
 case <-invited:remaining--;return nil,ErrPairLeg
 case <-ctx.Done():return nil,ctx.Err()
 }
 if j.Start()!=nil{return nil,ErrUnavailable}
 targets,err:=j.Reserve(1024)
 if err!=nil{return nil,ErrUnavailable}
 var link AutoLink
 var lanes [2]pairLane
 var cleanup func()bool
 defer func(){
  if cleanup!=nil{cleanup()}
  for _,c:=range link.Ends{if c!=nil{c.Close()}}
 }()
 open:=func(life context.Context)([2]pairLane,error){
  var e error
  link,e=cfg.Adapter.OpenPair(life,req,j.ID(),targets)
  if e!=nil{return lanes,e}
  if link.Counters==nil{return lanes,ErrPairLeg}
  for i,c:=range link.Ends{
   if c==nil||c.SetDeadline(until)!=nil{return lanes,ErrPairLeg}
   lanes[i]=framedLane(c)
  }
  cleanup=context.AfterFunc(life,func(){for _,c:=range link.Ends{c.SetDeadline(time.Now())}})
  return lanes,nil
 }
 var measurement error
 row,err:=plan.compareTrial(j,open,func(life context.Context)pairWindow{
  w,e:=autoMeasure(life,j.ID(),lanes,link.Counters)
  measurement=e
  return w
 })
 if measurement!=nil{return nil,measurement}
 if err!=nil{return nil,ErrUnavailable}
 if row.result.Timeout{return nil,context.DeadlineExceeded}
 metrics,reason:=plan.gate(row,time.Now())
 if reason!="eligible"{return nil,errors.Join(ErrPairLeg,errors.New(reason))}
 fresh:=row.window.first.Add(maxAge)
 if until.Before(fresh){fresh=until}
 return &autoEvidence{policy:p,request:req,targets:targets,first:row.window.first,until:fresh,metrics:metrics},nil
}

// compareTrial has already reserved the remaining byte allowance. Echo
// exact frames on both ends. Never accept caller-supplied RTT or pass bits.
func autoMeasure(ctx context.Context,job string,lanes [2]pairLane,counters func()(uint32,uint32,uint32))(pairWindow,error){
 w:=pairWindow{job:job,first:time.Now()}
 _,_,base:=counters()
 for i:=range pairRounds{
  if err:=ctx.Err();err!=nil{return w,err}
  sent:=frame("m"+job,0,i)
  start:=time.Now()
  for side:=range 2{
   if lanes[side].send(sent)!=nil{return w,ErrPairLeg}
   reply,err:=lanes[1-side].receive(ctx)
   if err!=nil{
    var timeout net.Error
    if errors.As(err,&timeout)&&timeout.Timeout(){return w,context.DeadlineExceeded}
    return w,ErrPairLeg
   }
   if !bytes.Equal(sent,reply){return w,ErrPairLeg}
  }
  w.rttUS[i]=uint32(max(1,time.Since(start).Microseconds()))
  w.attempts++
  w.payloadBytes+=2*messageSize
 }
 w.last=time.Now()
 busy,capacity,end:=counters()
 if end<base{return w,ErrPairLeg}
 w.busy,w.capacity,w.wireBytes=busy,capacity,end-base
 return w,nil
}
