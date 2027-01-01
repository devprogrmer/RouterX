package platform

import (
    "context"
    "testing"
)

type alertFixture struct{ result string; calls int }

func (f *alertFixture) deliver(_ context.Context,key string,recipient int64,en,fa string)(string,error){
    if len(key)!=36 || recipient<=0 || en!="Review the inbox." || fa!="صندوق را بررسی کنید."{return "",denied}
    f.calls++
    return f.result,nil
}

func TestAlertFallback(t *testing.T){
    ctx:=t.Context()
    s:=ownerDatabase(t)
    if !protectedMutation("admin-notice-policy") || !protectedMutation("admin-notice-test"){t.Fatal("unprotected route")}
    _,e:=s.Bootstrap(ctx,"notice-owner",token())
    must(t,e)
    exec:=func(q string){t.Helper();_,e:=s.db.ExecContext(ctx,q);must(t,e)}
    exec(`INSERT INTO rx_notice_routes(revision,channel,fallback,audience,quiet_start,quiet_end,repeat_minutes,reminders,en,fa)
        VALUES(1,'email','push','owner',0,1439,10,1,'Review the inbox.','صندوق را بررسی کنید.')`)
    email,push:=&alertFixture{"failed",0},&alertFixture{"delivered",0}
    s.alertChannels=map[string]alertTransport{"email":email,"push":push}
    for range 2{exec("SELECT rx_critical_alert('test','one','Synthetic event','رویداد آزمایشی')")}
    must(t,s.DeliverAlerts(ctx))
    must(t,s.DeliverAlerts(ctx))
    if email.calls!=1 || push.calls!=1{t.Fatal("fallback replay",email.calls,push.calls)}
    var ok bool
    must(t,s.db.QueryRowContext(ctx,`SELECT
        (SELECT count(*) FROM rx_notices WHERE event='critical.test.one')=1 AND
        (SELECT count(*) FROM rx_notices WHERE event LIKE 'delivery.failure.%')=1 AND
        (SELECT count(*) FROM rx_notice_history WHERE status='failed')=1 AND
        (SELECT count(*) FROM rx_notice_history WHERE status='delivered' AND channel='push')=1 AND
        NOT EXISTS(SELECT FROM rx_refunds)`).Scan(&ok))
    if !ok{t.Fatal("missing audit or financial side effect")}
    email.result="submitted"
    exec("SELECT rx_critical_alert('test','two','Synthetic event','رویداد آزمایشی')")
    must(t,s.DeliverAlerts(ctx))
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*)=1 FROM rx_notice_delivery WHERE status='submitted'").Scan(&ok))
    if !ok || push.calls!=1{t.Fatal("submission is not delivery")}
    exec(`INSERT INTO rx_notice_routes(revision,channel,fallback,audience,quiet_start,quiet_end,repeat_minutes,reminders,en,fa,schedule_minute,daily,weekly,monthly)
        VALUES(2,'inbox','inbox','owner',0,0,10,0,'Review the inbox.','صندوق را بررسی کنید.',0,true,true,true)`)
    must(t,s.DeliverAlerts(ctx))
    must(t,s.DeliverAlerts(ctx))
    must(t,s.db.QueryRowContext(ctx,`SELECT count(*)=3 FROM rx_notice_delivery WHERE NOT critical AND status='inbox'`).Scan(&ok))
    if !ok{t.Fatal("optional report schedule missing or duplicated")}
}
