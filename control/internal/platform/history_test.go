package platform

import (
 "database/sql"
 "testing"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/advisor"
)

func TestHistoryDamping(t *testing.T) {
 s:=database(t)
 ctx:=t.Context()
 p:=advisor.Sample{Transport:1,Samples:100,MedianMS:40,TailMS:55}
 r:=advisor.Sample{Transport:2,Samples:100,MedianMS:100,TailMS:120}
 w:=advisor.Window{Primary:p,Reserve:r,End:time.Now().Unix()}
 must(t,s.transaction(ctx,func(tx *sql.Tx)error{
  var id int64
  must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role) VALUES('history-admin',$1,$2,$3,'admin') RETURNING id`,
    digest(token()),digest(token()),digest(token())).Scan(&id))
  owner:=account{ID:id,Role:"admin"}
  const pair="history-pair"
  seed:=func(days int64,offset int64,vote int){
   var rev int64
   must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_weights(actor,pair,weight,source,confidence,at)
      VALUES($1,$2,50,'deterministic',100,now()-interval '2 hours') RETURNING revision`,id,pair).Scan(&rev))
   sample:=w
   sample.End=w.End-days*86400+offset
   must(t,recordDirection(ctx,tx,pair,rev,sample,vote))
  }
  seed(1,0,-1)
  seed(1,0,-1)
  seed(2,0,-1)
  seed(16,0,-1)
  seed(4,10800,-1)
  decision:=advisor.Action{Delta:3,Confidence:100,Source:"deterministic"}
  check:=func(name string,sample advisor.Window,d advisor.Action,expected int){
   t.Helper()
   actual,e:=dampen(ctx,tx,name,sample,d)
   must(t,e)
   if actual.Delta!=expected{t.Fatalf("delta %d expected %d",actual.Delta,expected)}
  }
  check(pair,w,decision,3)
  seed(3,0,-1)
  check(pair,w,decision,1)
  check("other-pair",w,decision,3)
  reversed:=w
  reversed.Primary.Transport=3
  check(pair,reversed,decision,3)
  failed:=w
  failed.Reserve.LoadPct=97
  check(pair,failed,decision,3)
  check(pair,w,advisor.Action{Delta:-5,Source:"model"},-5)
  check(pair,w,advisor.Action{Delta:0,Source:"hold"},0)
  // Move to the next slot within each historical day, including 21:00 UTC.
  offset:=int64(10800)
  if w.End/10800%8==7{offset-=86400}
  // The earlier offset fixture may be in this slot. Start a clean series.
  _,e:=tx.ExecContext(ctx,"DELETE FROM rx_route_history WHERE pair=$1 AND slot=$2",pair,(w.End/10800+1)%8)
  must(t,e)
  seed(5,offset,-1)
  seed(4,offset,-1)
  seed(3,offset,-1)
  seed(0,offset,1) // incomplete day must never participate
  baseline,e:=advisor.Evaluate(ctx,nil,w,time.Unix(w.End,0))
  must(t,e)
  unchanged,forecast,e:=anticipate(ctx,tx,pair,w,baseline)
  must(t,e)
  if forecast!=nil || unchanged!=baseline{t.Fatal("stale forecast")}
  seed(1,offset,1)
  // Freeze history before scoring independent next-window observations.
  hits,falseAlarms,misses,correct:=0,0,0,0
  baselineLoss,adaptiveLoss:=0,0
  for _,tc:=range []struct{reverse,decline bool}{
   {false,true},{false,true},{false,false},{true,true},{true,false},
  }{
   current:=w
   if tc.reverse{
    current.Primary.MedianMS,current.Reserve.MedianMS=r.MedianMS,p.MedianMS
    current.Primary.TailMS,current.Reserve.TailMS=r.TailMS,p.TailMS
   }
   base,err:=advisor.Evaluate(ctx,nil,current,time.Unix(current.End,0));must(t,err)
   adaptive,f,err:=anticipate(ctx,tx,pair,current,base);must(t,err)
   if f==nil || f.Days!=4 || f.AgreementPct!=75 || f.Preferred!="reserve" || f.StartUTC!=(w.End/10800+1)*10800{t.Fatal(f)}
   held:=current
   held.End=f.StartUTC
   if tc.decline{
    held.Primary.MedianMS,held.Reserve.MedianMS=current.Reserve.MedianMS,current.Primary.MedianMS
    held.Primary.TailMS,held.Reserve.TailMS=current.Reserve.TailMS,current.Primary.TailMS
   }
   outcome,err:=advisor.Evaluate(ctx,nil,held,time.Unix(held.End,0));must(t,err)
   alarm,decline:=f.AtRisk!="",base.Delta*outcome.Delta<0
   switch{
   case alarm && decline:hits++
   case alarm:falseAlarms++
   case decline:misses++
   default:correct++
   }
   // Distance in weight points from the held-out deterministic adjustment.
   baselineLoss+=max(base.Delta-outcome.Delta,outcome.Delta-base.Delta)
   adaptiveLoss+=max(adaptive.Delta-outcome.Delta,outcome.Delta-adaptive.Delta)
  }
  if hits!=2 || falseAlarms!=1 || misses!=1 || correct!=1 || baselineLoss!=18 || adaptiveLoss!=16{
   t.Fatalf("hits=%d false=%d missed=%d quiet=%d loss=%d/%d",hits,falseAlarms,misses,correct,baselineLoss,adaptiveLoss)
  }
  for _,sample:=range []advisor.Window{reversed,failed}{
   got,f,err:=anticipate(ctx,tx,pair,sample,baseline);must(t,err)
   if f!=nil || got!=baseline{t.Fatal("ineligible forecast")}
  }
  prior,e:=weight(ctx,tx,pair,0);must(t,e)
  w.Evidence=advisor.Evidence{RouteAt:w.End,HealthAt:w.End,IncidentAt:w.End,ConfigAt:w.End,ISPAt:w.End,Participants:10,Days:3,Recent:3,PrimaryVotes:8,ReserveVotes:1,PrimaryUp:true,ReserveUp:true}
  next,e:=s.adjust(ctx,tx,owner,pair,prior.Revision,w,false);must(t,e)
  if next.Forecast==nil || next.Forecast.AtRisk!="primary" || next.Primary!=51 || next.Source!="deterministic_damped"{t.Fatal(next)}
  undo,e:=s.adjust(ctx,tx,owner,pair,next.Revision,w,true);must(t,e)
  if undo.Forecast!=nil || undo.Primary!=50{t.Fatal(undo)}
  var count int
  must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_route_history WHERE revision=$1 OR day_utc<$2",next.Revision,w.End/86400-14).Scan(&count))
  if count!=0{t.Fatal("history retained an expired or rolled back vote")}
  return nil
 }))
}
