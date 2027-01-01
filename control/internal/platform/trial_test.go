package platform

import (
    "bytes"
    "database/sql"
    "strings"
    "testing"
    "time"
)

func TestTrialEligibility(t *testing.T) {
    now := time.Unix(1735689600, 0).UTC()
    p := trialPolicy{enabled:true, starts:now, ends:now.Add(time.Hour), duration:time.Hour,
        daily:2, monthly:10, lifetime:20, reviewThreshold:1, retentionDays:90}
    if (trialPolicy{}).eligibility(now, trialHistory{}) != "unavailable" ||
        p.eligibility(now.Add(-time.Second), trialHistory{}) != "unavailable" ||
        p.eligibility(p.ends, trialHistory{}) != "unavailable" {
        t.Fatal("disabled or out-of-window trial")
    }
    for _, tc := range []struct{ history trialHistory; want string }{
        {trialHistory{}, "eligible"},
        {trialHistory{priorGrant:true}, "ineligible"},
        {trialHistory{purchased:true}, "ineligible"},
        {trialHistory{daily:2}, "limit"},
        {trialHistory{monthly:10}, "limit"},
        {trialHistory{lifetime:20}, "limit"},
        {trialHistory{matches:1}, "review"},
    } {
        if got := p.eligibility(now, tc.history); got != tc.want {
            t.Fatalf("got %s want %s", got, tc.want)
        }
    }
}

func TestTrialSignals(t *testing.T) {
    ctx := t.Context()
    s := database(t)
    name := "trial-"+token()[:12]
    _, err := s.register(ctx, name, token(), "", false)
    must(t, err)
    tx, err := s.db.BeginTx(ctx, nil)
    must(t, err)
    defer tx.Rollback()
    var id int64
    must(t, tx.QueryRowContext(ctx, "SELECT id FROM rx_accounts WHERE handle=$1", name).Scan(&id))
    installation, key := token(), digest(token())
    if _, err := trialEvidence(ctx, tx, id, installation, key); err != denied {
        t.Fatal("unregistered key accepted")
    }
    _, err = tx.ExecContext(ctx, "INSERT INTO rx_devices(fingerprint,account) VALUES($1,$2)", key, id)
    must(t, err)
    signals, err := trialEvidence(ctx, tx, id, installation, key)
    must(t, err)
    if bytes.Equal(signals.registeredKey, key) { t.Fatal("raw key retained") }
    for _, days := range []int{29,181} {
        if signals.retain(ctx, tx, id, days) != denied { t.Fatal("retention outside policy") }
    }
    must(t, signals.retain(ctx, tx, id, 90))
    check := func(probe trialSignals, account, want int64) {
        t.Helper()
        got, err := probe.matches(ctx, tx, account)
        must(t, err)
        if got != want { t.Fatalf("matches %d want %d", got, want) }
    }
    check(signals, id, 0)
    check(signals, id+1, 1)
    check(trialSignals{signals.installation, digest(token())}, id+1, 1)
    check(trialSignals{digest(token()), signals.registeredKey}, id+1, 1)
    check(trialSignals{digest(token()), digest(token())}, id+1, 0)
    same, err := trialEvidence(ctx, tx, id, strings.ToUpper(installation), key)
    must(t, err)
    check(same, id+1, 1)
    _, err = tx.ExecContext(ctx, "UPDATE rx_trial_signals SET expires=clock_timestamp() WHERE account=$1", id)
    must(t, err)
    check(signals, id+1, 0)
    _, err = tx.ExecContext(ctx, "UPDATE rx_devices SET revoked=true WHERE account=$1", id)
    must(t, err)
    if _, err := trialEvidence(ctx, tx, id, installation, key); err != denied {
        t.Fatal("revoked key accepted")
    }
}

func TestTrialClaims(t *testing.T) {
    ctx := t.Context()
    s := database(t)
    password, name := token(), "trial-"+token()[:12]
    _, err := s.register(ctx,name,password,"",false)
    must(t,err)
    raw, err := s.login(ctx,name,password)
    must(t,err)
    installation, key := token(),digest(token())
    var id int64
    must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        id=a.ID
        _, e:=tx.ExecContext(ctx,"INSERT INTO rx_devices(fingerprint,account) VALUES($1,$2)",key,id)
        return e
    }))
    claim:=func()(trialResult,error){
        var out trialResult
        e:=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
            var problem error
            out,problem=claimTrial(ctx,tx,a,installation,key)
            return problem
        })
        return out,e
    }
    checkStatus:=func(want string){
        t.Helper()
        must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
            got,e:=trialStatus(ctx,tx,a.ID)
            if e==nil && got.State!=want{t.Fatalf("trial status %s, expected %s",got.State,want)}
            return e
        }))
    }
    checkStatus("unavailable")
    before,e:=claim()
    must(t,e)
    if before.State!="unavailable"{ t.Fatal("default enabled") }
    _,err=s.db.ExecContext(ctx,`UPDATE rx_trial_policy SET enabled=true, revision=1,
        starts=now()-interval '1 hour', ends=now()+interval '1 day',daily=1,monthly=2,lifetime=3`)
    must(t,err)
    defer func(){
        _,e:=s.db.ExecContext(ctx,"UPDATE rx_trial_policy SET enabled=false")
        must(t,e)
    }()
    type outcome struct{ result trialResult; err error }
    results:=make(chan outcome,8)
    for range 8 {
        go func(){
            r,e:=claim()
            results<-outcome{r,e}
        }()
    }
    grants:=0
    for range 8 {
        got:=<-results
        must(t,got.err)
        switch got.result.State {
        case "granted": grants++
        case "active":
        default: t.Fatal(got.result.State)
        }
    }
    if grants!=1{t.Fatalf("grants %d",grants)}
    checkStatus("active")
    var sale Settlement
    must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        if _,e:=tx.ExecContext(ctx,"INSERT INTO rx_plans(code,toman,days,seats) VALUES('trial-convert',1000,7,2)");e!=nil{return e}
        ref,amount,e:=order(ctx,tx,a,"trial-convert","")
        sale=Settlement{ref,"trial-conversion",amount}
        return e
    }))
    must(t,s.applyPayment(ctx,sale,false))
    var queued bool
    must(t,s.db.QueryRowContext(ctx,`SELECT p.starts=t.ends AND p.ends-p.starts=interval '7 days'
        FROM rx_paid_periods p JOIN rx_trial_grants t USING(account) WHERE p.account=$1`,id).Scan(&queued))
    if !queued{t.Fatal("paid duration lost")}
    checkStatus("queued")
    convert:=func(consent bool)error{
        return s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
            return activatePurchased(ctx,tx,a,consent)
        })
    }
    if convert(false)==nil{t.Fatal("converted without consent")}
    must(t,convert(true))
    checkStatus("converted")
    if convert(true)==nil{t.Fatal("repeated conversion")}
    must(t,s.db.QueryRowContext(ctx,`SELECT p.starts=t.stopped AND p.ends-p.starts=interval '7 days'
        FROM rx_paid_periods p JOIN rx_trial_grants t USING(account) WHERE p.account=$1`,id).Scan(&queued))
    if !queued{t.Fatal("early conversion lost paid time")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_trial_signals SET expires=now() WHERE account=$1",id)
    must(t,err)
    must(t,s.SweepTrials(ctx))
    must(t,s.SweepTrials(ctx))
    var clean bool
    must(t,s.db.QueryRowContext(ctx,`SELECT EXISTS(SELECT FROM rx_trial_grants WHERE account=$1)
        AND NOT EXISTS(SELECT FROM rx_trial_signals WHERE account=$1)
        AND NOT EXISTS(SELECT FROM rx_notices WHERE account=$1 AND event='trial.expiring')`,id).Scan(&clean))
    if !clean{t.Fatal("retention or converted reminder")}
}

func TestTrialAdministration(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    tx,err:=s.db.BeginTx(ctx,nil)
    must(t,err)
    defer tx.Rollback()
    for _,op:=range []string{"admin-trial-policy","admin-trial-review"}{
        if !protectedMutation(op)||permissions[op]!="owner"{t.Fatal("unprotected trial administration")}
    }
    owner:=account{Role:"admin"}
    player:=account{Role:"player"}
    for _,a:=range []*account{&owner,&player}{
        must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
            VALUES($1,$2,$3,$4,$5) RETURNING id`,token(),digest(token()),digest(token()),digest(token()),a.Role).Scan(&a.ID))
    }
    now:=time.Now().UTC()
    p:=request{Reason:"policy",Starts:now,Ends:now.Add(time.Hour),TrialMinutes:60,TrialDevices:2,Seats:1,
        TrialRetention:90,TrialThreshold:1,TrialDaily:5,TrialMonthly:10,TrialLifetime:100}
    must(t,tx.QueryRowContext(ctx,"SELECT version FROM rx_operator_head").Scan(&p.Version))
    if changeTrialPolicy(ctx,tx,player,p)==nil{t.Fatal("player changed policy")}
    invalid:=p
    invalid.TrialVolume,invalid.TrialUnit=9000001,"GB"
    if changeTrialPolicy(ctx,tx,owner,invalid)==nil{t.Fatal("oversized quota accepted")}
    invalid=p
    invalid.TrialWarnFirst,invalid.TrialWarnLast=95,90
    if changeTrialPolicy(ctx,tx,owner,invalid)==nil{t.Fatal("reversed warnings accepted")}
    invalid=p
    p.TrialVolume,p.TrialUnit=2,"GB"
    invalid.TrialRetention=181
    if changeTrialPolicy(ctx,tx,owner,invalid)==nil{t.Fatal("retention accepted")}
    _,err=s.operate(ctx,tx,owner,"admin-trial-policy",p,"")
    must(t,err)
    var mb,first,last int
    must(t,tx.QueryRowContext(ctx,"SELECT quota_mb,warn_first,warn_last FROM rx_trial_policy").Scan(&mb,&first,&last))
    if mb!=2000 || first!=80 || last!=95{t.Fatal("campaign volume or warning defaults")}
    _,err=tx.ExecContext(ctx,"INSERT INTO rx_trial_reviews(account,opened) VALUES($1,now())",player.ID)
    must(t,err)
    review:=request{Reason:"review",Target:player.ID,Available:true}
    must(t,tx.QueryRowContext(ctx,"SELECT version FROM rx_operator_head").Scan(&review.Version))
    _,err=s.operate(ctx,tx,owner,"admin-trial-review",review,"")
    must(t,err)
    if decideTrial(ctx,tx,owner,review)==nil{t.Fatal("review decision overwritten")}
}

func TestTrialQuota(t *testing.T){
    ctx:=t.Context()
    s:=database(t)
    var id int64
    must(t,s.db.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
        VALUES($1,$2,$3,$4,'player') RETURNING id`,token(),digest(token()),digest(token()),digest(token())).Scan(&id))
    _,err:=s.db.ExecContext(ctx,`INSERT INTO rx_trial_grants(account,revision,starts,ends,devices,seats,quota_bytes)
        VALUES($1,1,now(),now()+interval '1 hour',4,4,1000)`,id)
    must(t,err)
    type response struct { worker []byte; ceiling int64; err error }
    window:=func(worker []byte,used,want int64,final bool)response{
        r:=response{worker:worker}
        r.err=s.transaction(ctx,func(tx *sql.Tx)error{
            var e error
            r.ceiling,e=trialWindow(ctx,tx,id,worker,used,want,final)
            return e
        })
        return r
    }
    results:=make(chan response,8)
    for range 8{go func(){results<-window(digest(token()),0,300,false)}()}
    var sum int64
    var workers []response
    for range 8{
        r:=<-results
        must(t,r.err)
        sum+=r.ceiling
        if r.ceiling>0{workers=append(workers,r)}
    }
    if sum!=1000 || len(workers)!=4{t.Fatal("concurrent budget oversubscription")}
    for _,r:=range workers{
        if window(r.worker,r.ceiling+1,r.ceiling+1,false).err==nil{t.Fatal("accepted overspend")}
        for range 2{
            replay:=window(r.worker,r.ceiling,2000,false)
            must(t,replay.err)
            if replay.ceiling!=r.ceiling{t.Fatal("replayed window")}
        }
    }
    for _,r:=range workers{go func(){results<-window(r.worker,r.ceiling,r.ceiling,true)}()}
    for range workers{must(t,(<-results).err)}
    for _,r:=range workers{
        must(t,window(r.worker,r.ceiling,r.ceiling,true).err)
        if window(r.worker,0,100,false).err==nil{t.Fatal("closed incarnation reopened")}
    }
    restart:=window(digest(token()),0,100,false)
    must(t,restart.err)
    if restart.ceiling!=0{t.Fatal("new worker bypassed exhaustion")}
    var used,held int64
    must(t,s.db.QueryRowContext(ctx,"SELECT used_bytes,held_bytes FROM rx_trial_grants WHERE account=$1",id).Scan(&used,&held))
    if used!=1000 || held!=0{t.Fatal("incorrect persisted consumption")}
}
