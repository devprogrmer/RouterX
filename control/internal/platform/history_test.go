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
  prior,e:=weight(ctx,tx,pair,0);must(t,e)
  next,e:=s.adjust(ctx,tx,owner,pair,prior.Revision,w,false);must(t,e)
  if next.Primary!=51 || next.Source!="deterministic_damped"{t.Fatal(next)}
  undo,e:=s.adjust(ctx,tx,owner,pair,next.Revision,w,true);must(t,e)
  if undo.Primary!=50{t.Fatal(undo)}
  var count int
  must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_route_history WHERE revision=$1 OR day_utc<$2",next.Revision,w.End/86400-14).Scan(&count))
  if count!=0{t.Fatal("history retained an expired or rolled back vote")}
  return nil
 }))
}
