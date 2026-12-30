package platform

import (
    "context"
    "encoding/json"
    "testing"
    "time"
)

// The native fixtures run against a disposable database. Use the actual order
// path and durable delivery queue without contacting a payment provider.
func seedPlayerActivity(ctx context.Context,s *Store,handle string)error{
    tx,err:=s.db.BeginTx(ctx,nil)
    if err!=nil{return err}
    defer tx.Rollback()
    var a account
    if err=tx.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE handle=$1 AND role='player'",handle).Scan(&a.ID);err!=nil{return err}
    if _,err=tx.ExecContext(ctx,"INSERT INTO rx_plans(code,toman,days,seats) VALUES('native-review',12000,30,1)");err!=nil{return err}
    if _,_,err=order(ctx,tx,a,"native-review","");err!=nil{return err}
    // A second disposable session and an enrolled device let native clients
    // exercise owner actions without ever exposing certificate bytes.
    key:=digest(token())
    if err=registerDevice(ctx,tx,a.ID,a.ID,key,"device_added");err!=nil{return err}
    if _,err=tx.ExecContext(ctx,"INSERT INTO rx_sessions(digest,account,expires) VALUES($1,$2,now()+interval '2 hours')",digest(token()),a.ID);err!=nil{return err}
    if _,err=tx.ExecContext(ctx,"INSERT INTO rx_leases(id,account,device,expires) VALUES($1,$2,$3,now()+interval '30 minutes')",token(),a.ID,key);err!=nil{return err}
    if err=notice(ctx,tx,a.ID,"review","Order created","سفارش ثبت شد");err!=nil{return err}
    return tx.Commit()
}

// Native clients poll once after consent. Populate only the enabled player's
// projection on that read so the real Handler performs the UTC aggregation.
// Signed booking and worker accounting are exercised in windows_booking_test.
func seedNativeUsage(ctx context.Context, s *Store, handle string) error {
    _, err := s.db.ExecContext(ctx, `INSERT INTO rx_history_daily(account,day,game,payload)
        SELECT c.account, (statement_timestamp() AT TIME ZONE 'UTC')::date-age, 'arena', amount
        FROM rx_history_consent c JOIN rx_accounts a ON a.id=c.account
        CROSS JOIN (VALUES (0,10),(6,4),(7,5),(29,20),(30,100)) AS samples(age,amount)
        WHERE a.handle=$1 AND a.role='player'`, handle)
    return err
}

func TestSupportAndRelief(t *testing.T){
    s:=database(t)
    ctx:=t.Context()
    tx,err:=s.db.BeginTx(ctx,nil)
    must(t,err)
    defer tx.Rollback()
    makeActor:=func(name,role string)account{
        var a account
        must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
            VALUES($1,$2,$3,$4,$5) RETURNING id,role`,name,digest(token()),digest(token()),digest(token()),role).Scan(&a.ID,&a.Role))
        return a
    }
    staff:=makeActor("support-fixture","admin")
    player:=makeActor("support-buyer","player")
    other:=makeActor("support-other","player")
    run:=func(a account,op string,p request,want bool)any{
        t.Helper()
        v,e:=s.execute(ctx,tx,a,op,p,"")
        if (e==nil)!=want{t.Fatalf("%s allowed=%v err=%v",op,want,e)}
        return v
    }
    run(player,"ticket",request{Text:"Connection",Diagnostic:"connect_timeout"},false)
    run(player,"ticket",request{Text:"Connection",Diagnostic:"untrusted-payload",Consent:true},false)
    run(player,"ticket",request{Text:"Connection",Diagnostic:"connect_timeout",Consent:true},true)
    var ticket int64
    must(t,tx.QueryRowContext(ctx,"SELECT id FROM rx_tickets WHERE account=$1 AND diagnostic='connect_timeout'",player.ID).Scan(&ticket))
    p:=request{Target:ticket,Text:"Please retry"}
    run(other,"follow-up",p,false)
    run(player,"admin-reply",p,false)
    run(staff,"admin-resolve",p,false)
    run(staff,"admin-reply",p,true)
    p.Text="Still offline"
    run(player,"follow-up",p,true)
    run(staff,"admin-reply",request{Target:ticket,Text:"Restored"},true)
    visible:=func(a account,want string){
        t.Helper()
        views,e:=snapshot(ctx,tx,a.ID,false)
        must(t,e)
        if string(views["messages"])==want{t.Fatal("unexpected conversation visibility")}
    }
    visible(player,"[]")
    views,err:=snapshot(ctx,tx,other.ID,false)
    must(t,err)
    if string(views["messages"])!="[]" || string(views["tickets"])!="[]" || string(views["notices"])!="[]"{t.Fatal("foreign support data")}
    run(staff,"admin-resolve",p,true)
    run(staff,"admin-resolve",p,false)
    run(player,"follow-up",p,false)
    var id int64
    must(t,tx.QueryRowContext(ctx,"SELECT min(id) FROM rx_notices WHERE account=$1",player.ID).Scan(&id))
    // Compare two authenticated accounts with different order and notice histories.
    _,err=tx.ExecContext(ctx,"INSERT INTO rx_plans(code,toman,days,seats) VALUES('review-plan',100,1,1)")
    must(t,err)
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_orders(id,account,plan,toman,days,seats,paid,created)
        VALUES($1,$2,'review-plan',100,1,1,NULL,now()-interval '1 hour'),($3,$2,'review-plan',100,1,1,now(),now())`,token(),player.ID,token())
    must(t,err)
    run(staff,"player-summary",request{},false)
    consent:=request{Consent:true}
    for _,op:=range []string{"history-enable","history-erase","player-history"}{
        run(staff,op,consent,false)
        run(player,op,request{Consent:true,Target:other.ID},false)
        if op!="player-history"{run(player,op,request{},false)}
    }
    if run(player,"player-history",request{},true).(usageHistory).Enabled{t.Fatal("history enabled by default")}
    run(player,"history-enable",consent,true)
    run(other,"history-enable",consent,true)
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_history_daily(account,day,game,payload)
        SELECT $1,(statement_timestamp() AT TIME ZONE 'UTC')::date-age,'alpha',amount
        FROM (VALUES(0,10),(6,4),(7,5),(29,20),(30,100),(31,200)) AS sample(age,amount)`,player.ID)
    must(t,err)
    read:=func(a account)usageHistory{return run(a,"player-history",request{},true).(usageHistory)}
    h:=read(player)
    if !h.Enabled || h.More || len(h.Games)!=1 || h.Games[0]!=(gameUsage{"alpha","14","39"}) || len(read(other).Games)!=0{
        t.Fatal("UTC usage boundaries or account isolation")
    }
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_history_daily(account,day,game,payload)
        SELECT $1,(statement_timestamp() AT TIME ZONE 'UTC')::date,'game-'||n,1 FROM generate_series(1,21) n`,player.ID)
    must(t,err)
    if h=read(player);!h.More || len(h.Games)!=20 || h.Games[0].Game!="alpha"{t.Fatal("unbounded history")}
    run(player,"history-erase",consent,true)
    if read(player).Enabled || !read(other).Enabled{t.Fatal("withdrawal scope")}
    run(player,"history-enable",consent,true)
    if len(read(player).Games)!=0{t.Fatal("erased history resurfaced")}
    for _,actor:=range []account{player,other}{
        raw,e:=json.Marshal(run(actor,"player-summary",request{},true))
        must(t,e)
        var counts map[string]any
        must(t,json.Unmarshal(raw,&counts))
        pending,ok:=counts["pending"].(float64)
        undelivered,found:=counts["undelivered"].(float64)
        if !ok || !found || len(counts)!=8 && len(counts)!=10 {t.Fatal("unexpected summary fields")}
        if actor.ID==player.ID {
            if counts["lastToman"]!="100" || counts["lastPayment"]!="paid" {t.Fatal("missing last payment")}
            if pending!=1 || undelivered<1 {t.Fatal("missing account activity")}
        } else if len(counts)!=8 || pending!=0 || undelivered!=0 {t.Fatal("foreign account activity")}
    }
    n:=request{Target:id}
    run(player,"ack",n,false)
    for i:=1;i<=5;i++{
        run(player,"inbox",request{},true)
        run(player,"inbox",request{},true)
        var tries int
        must(t,tx.QueryRowContext(ctx,"SELECT attempts FROM rx_notices WHERE id=$1",id).Scan(&tries))
        if tries!=i{t.Fatal("retry interval")}
        _,err=tx.ExecContext(ctx,"UPDATE rx_notices SET retry_at=now() WHERE id=$1",id)
        must(t,err)
    }
    run(player,"inbox",request{},true)
    run(other,"retry-notice",n,false)
    run(player,"retry-notice",n,true)
    run(player,"inbox",request{},true)
    run(other,"ack",n,false)
    ack:=run(player,"ack",n,true)
    if ack!=run(player,"ack",n,true){t.Fatal("ack replay")}
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_plans VALUES('relief-test',3000,2,1,true)`)
    must(t,err)
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_orders(id,account,plan,toman,days,seats,paid)
        VALUES($1,$2,'relief-test',3000,2,1,now()-interval '1 day')`,token(),player.ID)
    must(t,err)
    must(t,projectPurchases(ctx,tx,player.ID))
    var before time.Time
    must(t,tx.QueryRowContext(ctx,"SELECT active_until FROM rx_accounts WHERE id=$1",player.ID).Scan(&before))
    var incident int64
    must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_incidents(revision,actor,en,fa,updated)
        VALUES(1,$1,'Delay','تأخیر',now()-interval '1 hour') RETURNING id`,staff.ID).Scan(&incident))
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_incidents(id,revision,actor,en,fa,updated)
        VALUES($1,2,$2,'Monitoring','پایش',now()-interval '10 minutes'),($1,3,$2,'Resolved','رفع شد',now())`,incident,staff.ID)
    must(t,err)
    policy:=request{Incident:incident,Target:player.ID,MinimumSeconds:3601,Seconds:420,Available:true}
    run(staff,"admin-preview-relief",policy,false)
    run(player,"admin-relief",policy,false)
    run(staff,"admin-relief",policy,true)
    run(staff,"admin-preview-relief",policy,false)
    policy.MinimumSeconds=3600
    run(staff,"admin-relief",policy,true)
    policy.Target=other.ID
    run(staff,"admin-preview-relief",policy,false)
    policy.Target=player.ID
    policy.Revision=2
    run(staff,"admin-approve-relief",policy,false)
    run(staff,"admin-preview-relief",policy,true)
    policy.Seconds=600
    run(staff,"admin-relief",policy,true)
    run(staff,"admin-approve-relief",policy,false)
    policy.Revision=3
    run(staff,"admin-preview-relief",policy,true)
    run(staff,"admin-approve-relief",policy,true)
    run(staff,"admin-approve-relief",policy,false)
    policy.Available=false
    run(staff,"admin-relief",policy,true)
    run(staff,"admin-preview-relief",policy,false)
    var after time.Time
    must(t,tx.QueryRowContext(ctx,"SELECT active_until FROM rx_accounts WHERE id=$1",player.ID).Scan(&after))
    if after.Sub(before)!=600*time.Second{t.Fatal("wrong compensation")}
    var total int
    must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_notices WHERE account=$1 AND event LIKE 'incident:%'",player.ID).Scan(&total))
    if total!=1{t.Fatal("credit notification")}
    adminViews,e:=snapshot(ctx,tx,staff.ID,true)
    must(t,e)
    if string(adminViews["affected"])=="[]"{t.Fatal("lost approval history")}

}

func verifyNativeCenter(t *testing.T,s *Store,handle string){
    t.Helper()
    var ok bool
    must(t,s.db.QueryRowContext(t.Context(),`SELECT NOT native_alerts
        AND (SELECT count(*) FROM rx_orders WHERE account=a.id AND paid IS NULL AND request_key IS NOT NULL)=1
        AND NOT EXISTS(SELECT FROM rx_checkout c JOIN rx_orders o ON o.id=c.sale WHERE o.account=a.id)
        AND (SELECT count(*) FROM rx_devices WHERE account=a.id AND revoked)=1
        AND NOT EXISTS(SELECT FROM rx_leases WHERE account=a.id AND expires>clock_timestamp())
        AND NOT EXISTS(SELECT FROM rx_support_drafts WHERE account=a.id)
        AND (SELECT count(*) FROM rx_events WHERE subject=a.id AND kind IN
            ('reservation_ended','device_revoked','player_session_revoked','native_alerts_on','native_alerts_off'))=5
        FROM rx_accounts a WHERE handle=$1`,handle).Scan(&ok))
    if !ok{t.Fatal("missing native renewal, consent, draft erasure or revocation evidence")}
    t.Log("U05 one pending order intent, no checkout, session and device revoked, play ended, alerts withdrawn and draft deleted")
}
