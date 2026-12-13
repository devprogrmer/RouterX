package platform

import (
 "context"
 "database/sql"

 "github.com/devprogrmer/RouterX/control/internal/advisor"
)

// A logical pair must retain consistent game, region and leg ordering.
// Never mix personal identifiers, addresses or individual measurements into this table.
func comparable(w advisor.Window)bool{
 for _,s:=range []advisor.Sample{w.Primary,w.Reserve}{
  if s.Drift || s.LoadPct>=95 || s.LossPermille>=300 || s.Incidents>0 || s.RecentFailures>0{return false}
 }
 return true
}

func dampen(ctx context.Context,tx *sql.Tx,pair string,w advisor.Window,d advisor.Action)(advisor.Action,error){
 if !comparable(w) || (d.Delta>=-1 && d.Delta<=1){return d,nil}
 direction:=1
 if d.Delta<0{direction=-1}
 // Count at most one vote per completed UTC day. Ignore ties and never
 // extrapolate across transports or different three-hour periods.
 var days,opposed int
 e:=tx.QueryRowContext(ctx,`WITH votes AS (
 SELECT day_utc,sum(direction) AS preference FROM rx_route_history
 WHERE pair=$1 AND primary_transport=$2 AND reserve_transport=$3 AND slot=$4
 AND day_utc>=$5::bigint-14 AND day_utc<$5 GROUP BY day_utc HAVING sum(direction)<>0
 ) SELECT count(*),count(*) FILTER(WHERE preference*$6::bigint<0) FROM votes`,
 pair,w.Primary.Transport,w.Reserve.Transport,(w.End/10800)%8,w.End/86400,direction).Scan(&days,&opposed)
 if e!=nil{return advisor.Action{},e}
 if days>=3 && opposed*4>=days*3{
  d.Delta=direction
  d.Source+="_damped"
 }
 return d,nil
}

func recordDirection(ctx context.Context,tx *sql.Tx,pair string,revision int64,w advisor.Window,delta int)error{
 if _,e:=tx.ExecContext(ctx,"DELETE FROM rx_route_history WHERE day_utc<$1",w.End/86400-14);e!=nil{return e}
 if !comparable(w) || delta==0{return nil}
 vote:=1
 if delta<0{vote=-1}
 _,e:=tx.ExecContext(ctx,`INSERT INTO rx_route_history(revision,pair,primary_transport,reserve_transport,day_utc,slot,direction)
 VALUES($1,$2,$3,$4,$5,$6,$7)`,revision,pair,w.Primary.Transport,w.Reserve.Transport,w.End/86400,(w.End/10800)%8,vote)
 return e
}
