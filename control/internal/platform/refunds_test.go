package platform

import (
    "context"
    "testing"
)

func TestRefundReservation(t *testing.T){
    s:=database(t)
    ctx:=t.Context()
    tx,e:=s.db.BeginTx(ctx,nil)
    must(t,e)
    defer tx.Rollback()
    exec:=func(q string,args ...any){t.Helper();_,err:=tx.ExecContext(ctx,q,args...);must(t,err)}
    actor:=func(role,scope string)(account,string){
        t.Helper()
        a:=account{Role:role}
        raw:=token()
        must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
            VALUES($1,$2,$3,$4,$5) RETURNING id`,token(),digest(token()),digest(token()),digest(token()),role).Scan(&a.ID))
        exec("INSERT INTO rx_sessions VALUES($1,$2,now()+interval '1 hour')",digest(raw),a.ID)
        if scope!=""{exec("INSERT INTO rx_staff VALUES($1,$2,now()+interval '1 hour')",digest(raw),scope)}
        u,_:=fixtureCredentials(t)
        must(t,fixtureSession(ctx,tx,raw,scope,u))
        return a,raw
    }
    owner,ownerRaw:=actor("admin","")
    finance,financeRaw:=actor("player","billing")
    buyer,_:=actor("player","")
    exec("INSERT INTO rx_plans(code,toman,days,seats) VALUES('refund-fixture',100,1,1)")
    exec(`INSERT INTO rx_gateways(provider,enabled,priority,healthy_until) VALUES('zarinpal',true,1,now()+interval '1 hour')
        ON CONFLICT(provider) DO UPDATE SET enabled=true,healthy_until=excluded.healthy_until`)
    exec(`INSERT INTO rx_refund_policy(revision,high_toman,transaction_toman,daily_toman,monthly_toman,daily_count,monthly_count)
        VALUES(900000,100,100,100,100,1,1)`)
    p:=request{Order:token(),Toman:100,Provider:"zarinpal"}
    ref:=token()
    exec(`INSERT INTO rx_orders(id,account,plan,toman,days,seats,paid,receipt)
        VALUES($1,$2,'refund-fixture',100,1,1,now(),$3)`,p.Order,buyer.ID,"zarinpal_"+ref)
    exec("INSERT INTO rx_checkout(sale,provider,reference,dispatched) VALUES($1,'zarinpal',$2,now())",p.Order,ref)
    p.RequestKey,e=submitRefund(ctx,tx,finance,p)
    must(t,e)
    exec("INSERT INTO rx_refund_policy(revision) VALUES(900001)")
    must(t,financeRefund(ctx,tx,finance,p,financeRaw))
    wrong:=p
    wrong.Toman++
    if authorizeRefund(ctx,tx,owner,wrong,ownerRaw)==nil{t.Fatal("changed amount")}
    must(t,authorizeRefund(ctx,tx,owner,p,ownerRaw))
    c,e:=capacity(ctx,tx,900000,true)
    must(t,e)
    if c.accepts(1) || c.MonthUsed!=100 || c.DayCount!=1{t.Fatal("reservation missing",c)}
    s.gateways=map[string]exchange{"zarinpal":func(context.Context,string,params)(int,[]byte,error){
        t.Fatal("provider contacted before commit")
        return 0,nil,denied
    }}
    exec("SAVEPOINT live")
    exec("DELETE FROM rx_staff WHERE session_digest=$1",digest(financeRaw))
    if _,e=s.claimRefund(ctx,tx,owner,p,ownerRaw);e==nil{t.Fatal("revoked grant")}
    exec("ROLLBACK TO live")
    exec("UPDATE rx_refunds SET approved=now()-interval '15 minutes' WHERE request_id=$1",p.RequestKey)
    if _,e=s.claimRefund(ctx,tx,owner,p,ownerRaw);e==nil{t.Fatal("expired approval")}
    exec("ROLLBACK TO live")
    _,e=s.claimRefund(ctx,tx,owner,p,ownerRaw)
    must(t,e)
    if _,e=s.claimRefund(ctx,tx,owner,p,ownerRaw);e==nil{t.Fatal("duplicate claim")}
    exec("UPDATE rx_refunds SET day_release=now()-interval '1 year',month_release=now()-interval '1 year' WHERE request_id=$1",p.RequestKey)
    c,e=capacity(ctx,tx,900000,true)
    must(t,e)
    if c.accepts(1) || c.DayUsed!=100 || c.MonthUsed!=100{t.Fatal("uncertain operation released",c)}
}
