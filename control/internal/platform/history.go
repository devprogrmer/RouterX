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
 v,err:=dailyVotes(ctx,tx,pair,w,(w.End/10800)%8)
 if err!=nil{return advisor.Action{},err}
 if v.preference()*direction<0{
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

// One majority per completed UTC day. The cutoff is the observation day
// even when the target slot starts tomorrow.
type votes struct { days,primary int; latest int64 }

func dailyVotes(ctx context.Context,tx *sql.Tx,pair string,w advisor.Window,slot int64)(votes,error){
 var v votes
 err:=tx.QueryRowContext(ctx,`WITH days AS (
 SELECT day_utc,sum(direction) AS preference FROM rx_route_history
 WHERE pair=$1 AND primary_transport=$2 AND reserve_transport=$3 AND slot=$4
 AND day_utc>=$5::bigint-14 AND day_utc<$5 GROUP BY day_utc HAVING sum(direction)<>0
 ) SELECT count(*),count(*) FILTER(WHERE preference>0),coalesce(max(day_utc),0) FROM days`,
 pair,w.Primary.Transport,w.Reserve.Transport,slot,w.End/86400).Scan(&v.days,&v.primary,&v.latest)
 return v,err
}

func (v votes) preference()int{
 if v.days<3{return 0}
 if v.primary*4>=v.days*3{return 1}
 if (v.days-v.primary)*4>=v.days*3{return -1}
 return 0
}

type Forecast struct {
 StartUTC int64
 Preferred string
 Days,AgreementPct int
 AtRisk string
}

// Warn only about a relative reversal. History may reduce an increase,
// never initiate a move, reverse it or override incident handling.
func anticipate(ctx context.Context,tx *sql.Tx,pair string,w advisor.Window,d advisor.Action)(advisor.Action,*Forecast,error){
 if !comparable(w) || d.Delta==0{return d,nil,nil}
 target:=w.End/10800+1
 v,err:=dailyVotes(ctx,tx,pair,w,target%8)
 if err!=nil{return d,nil,err}
 sign:=v.preference()
 if sign==0 || v.latest<w.End/86400-2{return d,nil,nil}
 f:=&Forecast{StartUTC:target*10800,Preferred:"primary",Days:v.days,AgreementPct:100*max(v.primary,v.days-v.primary)/v.days}
 if sign<0{f.Preferred="reserve"}
 if sign*d.Delta<0{
  f.AtRisk="primary"
  if d.Delta<0{f.AtRisk="reserve"}
  if d.Delta>1 || d.Delta< -1{
   d.Delta= -sign
   d.Source+="_damped"
  }
 }
 return d,f,nil
}
