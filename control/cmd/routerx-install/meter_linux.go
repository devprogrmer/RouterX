package main
import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "errors"
 "time"
 "github.com/devprogrmer/RouterX/control/internal/delivery"
)

// os/exec drains the child's pipe, including a final snapshot on normal stop.
// No network wait on the forwarding or withdrawal path.
type meter struct{
 out chan<- [68]byte
 report [68]byte
 used int
 last [16]byte
}
func newMeter(tag string,out chan<- [68]byte)*meter{
 m:=&meter{out:out}
 copy(m.report[:],"RXU1")
 hex.Decode(m.report[4:36],[]byte(tag[1:65]))
 rand.Read(m.report[36:52])
 return m
}
func(m *meter)Write(b []byte)(int,error){
 n:=len(b)
 for len(b)>0{
  k:=copy(m.report[52+m.used:],b)
  b=b[k:]
  m.used+=k
  if m.used==16{
   m.used=0
   next:=[16]byte(m.report[52:])
   if next!=m.last{
    select{case m.out<-m.report:m.last=next;default:}
   }
  }
 }
 return n,nil
}

func sendUsage(ctx context.Context,dir string,in <-chan [68]byte){
 pending:=make(map[[52]byte][68]byte)
 timer:=time.NewTicker(2*time.Second)
 defer timer.Stop()
 for{
  select{
  case <-ctx.Done():return
  case r:=<-in:
   key:=[52]byte(r[:52])
   if _,ok:=pending[key];ok || len(pending)<128{pending[key]=r}
  case <-timer.C:
   for key,r:=range pending{
    err:=delivery.Report(dir,r[:])
    if err==nil || errors.Is(err,delivery.Withdrawn){delete(pending,key)}
    break
   }
  }
 }
}
