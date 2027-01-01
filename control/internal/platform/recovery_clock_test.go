package platform

import (
    "database/sql"
    "testing"
    "time"
)

func TestRecoveryClock(t *testing.T){
    now:=time.Date(2027,1,1,0,0,0,0,time.UTC)
    at:=func(v time.Time)sql.NullTime{return sql.NullTime{Time:v,Valid:true}}
    p:=[]recoveryRecipient{{ID:1},{ID:2},{ID:3},{ID:4}}
    for i:=range p{p[i].Delivered=at(now)}
    zero:=recoveryClock{}
    denied:=func(c recoveryClock,when time.Time){
        t.Helper()
        if next,ok:=c.advance(when,1,p);ok || next.Started.Valid{t.Fatal("unqualified recovery advanced")}
    }
    p[0].Approved=at(now)
    p[1].Approved=at(now)
    denied(zero,now)
    p[2].Approved=at(now.Add(objectionDuration-voteDuration))
    denied(zero,now)
    p[2].Approved=at(now)
    p[3].Delivered=sql.NullTime{}
    denied(zero,now)
    p[3].Delivered=at(now)
    p[2].ID=2
    denied(zero,now)
    p[2].ID=3
    c,ok:=zero.advance(now,1,p)
    if ok||!c.Started.Valid{t.Fatal("window failed to open")}
    if _,ok=c.advance(now.Add(objectionDuration-time.Microsecond),1,p);ok{t.Fatal("short objection window")}
    if _,ok=c.advance(now.Add(objectionDuration),1,p);!ok{t.Fatal("full window rejected")}
    p[1].Withdrawn=at(now.Add(time.Hour))
    denied(c,now.Add(time.Hour))
    p[3].Approved=at(now.Add(2*time.Hour))
    next,ok:=zero.advance(now.Add(2*time.Hour),1,p)
    if ok||!next.Started.Time.Equal(now.Add(2*time.Hour)){t.Fatal("restoration did not reset timer")}
    if _,ok=next.advance(now.Add(objectionDuration),1,p);ok{t.Fatal("old window reused")}
    denied(next,now.Add(voteDuration))
    p[2].Approved=at(now.Add(voteDuration))
    p[3].Approved=p[2].Approved
    next,ok=c.advance(now.Add(voteDuration),1,p)
    if ok || !next.Started.Time.Equal(now.Add(voteDuration)){t.Fatal("unobserved quorum lapse")}
}

func TestTrusteeRecovery(t *testing.T){
    ctx:=t.Context()
    s:=ownerDatabase(t)
    _,err:=s.Bootstrap(ctx,"trust-owner",token())
    must(t,err)
    var owner int64
    must(t,s.db.QueryRowContext(ctx,"SELECT account FROM rx_initial_owner").Scan(&owner))
    var roster string
    var persons [3]int64
    var cases [3]string
    for i,name:=range []string{"trust-a","trust-b","trust-c"}{
        _,err=s.register(ctx,name,token(),"",false)
        must(t,err)
        must(t,s.db.QueryRowContext(ctx,"INSERT INTO rx_identity_cases(account,user_handle,key_id,key_fingerprint,credential) SELECT id,$1,$2,$3,$4 FROM rx_accounts WHERE handle=$5 RETURNING case_id::text,account",digest(token()),digest(token()),digest(token()),digest(token()),name).Scan(&cases[i],&persons[i]))
    }
    target:=cases[0]+","+cases[1]+","+cases[2]
    propose:=func(tx *sql.Tx)error{
        result,e:=proposeRoster(ctx,tx,account{ID:owner,Role:"admin"},target)
        if e!=nil{return e}
        roster=result.(map[string]string)["ID"]
        return nil
    }
    must(t,s.transaction(ctx,propose))
    if s.transaction(ctx,func(tx *sql.Tx)error{_,e:=currentRoster(ctx,tx,owner);return e})==nil{t.Fatal("early roster")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_trustee_rosters SET proposed=clock_timestamp()-interval '168 hours' WHERE id=$1",roster)
    must(t,err)
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{_,e:=currentRoster(ctx,tx,owner);return e}))
    type result struct{id string;err error}
    done:=make(chan result,2)
    for _,actor:=range persons[:2]{
        go func(){
            var id string
            e:=s.transaction(ctx,func(tx *sql.Tx)error{
                if _,e:=lockRecovery(ctx,tx);e!=nil{return e}
                out,e:=startRecovery(ctx,tx,owner,actor,roster)
                if out!=nil{id=out.(map[string]string)["ID"]}
                return e
            })
            done<-result{id,e}
        }()
    }
    a,b:=<-done,<-done
    must(t,a.err);must(t,b.err)
    if (a.id=="")==(b.id==""){t.Fatal("concurrent recovery")}
    id:=a.id+b.id
    if s.transaction(ctx,propose)==nil{t.Fatal("roster change during recovery")}
    var count,votes int
    var initiator int64
    must(t,s.db.QueryRowContext(ctx,"SELECT initiator FROM rx_owner_recoveries WHERE id=$1",id).Scan(&initiator))
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*),count(approved) FROM rx_recovery_recipients WHERE request_id=$1",id).Scan(&count,&votes))
    if votes!=0 || count!=4{t.Fatal("wrong vote or notification count")}
    decide:=func(actor int64,op string,want bool){
        t.Helper()
        must(t,s.transaction(ctx,func(tx *sql.Tx)error{
            out,e:=trusteeDecision(ctx,tx,owner,actor,id,op)
            if (out!=nil)!=want{t.Fatalf("unexpected %s",op)}
            return e
        }))
    }
    decide(initiator,"recovery-approve",true)
    decide(initiator,"recovery-approve",false)
    decide(persons[2],"recovery-approve",true)
    var opened sql.NullTime
    must(t,s.db.QueryRowContext(ctx,"SELECT window_start FROM rx_owner_recoveries WHERE id=$1",id).Scan(&opened))
    if opened.Valid{t.Fatal("missing delivery treated as success")}
    decide(persons[2],"recovery-object",true)
    decide(initiator,"recovery-withdraw",false)
}
