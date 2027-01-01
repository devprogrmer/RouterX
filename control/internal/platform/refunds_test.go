package platform

import (
    "context"
    "crypto/ed25519"
    "crypto/rand"
    "database/sql"
    "sync/atomic"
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
    p:=request{RefundReason:"service",Order:token(),Toman:100,Provider:"zarinpal"}
    ref:=token()
    exec(`INSERT INTO rx_orders(id,account,plan,toman,days,seats,paid,receipt)
        VALUES($1,$2,'refund-fixture',100,1,1,now(),$3)`,p.Order,buyer.ID,"zarinpal_"+ref)
    exec("INSERT INTO rx_checkout(sale,provider,reference,dispatched) VALUES($1,'zarinpal',$2,now())",p.Order,ref)
    exec("SAVEPOINT ordinary")
    if _,err:=submitRefund(ctx,tx,owner,p);err==nil{t.Fatal("single owner enabled by default")}
    exec("ROLLBACK TO ordinary")
    exec(`INSERT INTO rx_refund_policy(revision,high_toman,transaction_toman,daily_toman,monthly_toman,daily_count,monthly_count,single_owner)
        VALUES(900001,200,150,500,1000,5,10,true)`)
    invalid:=p
    invalid.RefundReason=""
    if _,err:=submitRefund(ctx,tx,owner,invalid);err==nil{t.Fatal("missing refund reason")}
    own:=p
    own.RequestKey,e=submitRefund(ctx,tx,owner,own)
    must(t,e)
    if authorizeRefund(ctx,tx,owner,own,ownerRaw)==nil{t.Fatal("single-owner request treated as dual")}
    must(t,authorizeRefundMode(ctx,tx,owner,own,ownerRaw,true))
    other:=p
    other.Order=token()
    secondRef:=token()
    exec(`INSERT INTO rx_orders(id,account,plan,toman,days,seats,paid,receipt)
        VALUES($1,$2,'refund-fixture',100,1,1,now(),$3)`,other.Order,buyer.ID,"zarinpal_"+secondRef)
    exec("INSERT INTO rx_checkout(sale,provider,reference,dispatched) VALUES($1,'zarinpal',$2,now())",other.Order,secondRef)
    other.RequestKey,e=submitRefund(ctx,tx,owner,other)
    must(t,e)
    if authorizeRefundMode(ctx,tx,owner,other,ownerRaw,true)==nil{t.Fatal("split refund reached high threshold")}
    exec("ROLLBACK TO ordinary")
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

func TestRefundConcurrentLimits(t *testing.T){
    ctx:=t.Context()
    s:=ownerDatabase(t)
    exec:=func(q string,args ...any){t.Helper();_,err:=s.db.ExecContext(ctx,q,args...);must(t,err)}
    actor:=func(role,scope string)(account,string){
        t.Helper()
        a:=account{Role:role}
        raw:=token()
        must(t,s.db.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
            VALUES($1,$2,$3,$4,$5) RETURNING id`,token(),digest(token()),digest(token()),digest(token()),role).Scan(&a.ID))
        exec("INSERT INTO rx_sessions VALUES($1,$2,now()+interval '1 hour')",digest(raw),a.ID)
        if scope!=""{exec("INSERT INTO rx_staff VALUES($1,$2,now()+interval '1 hour')",digest(raw),scope)}
        qualifyFixtureSession(t,s,raw,scope)
        return a,raw
    }
    owner,raw:=actor("admin","")
    finance,desk:=actor("player","billing")
    buyer,_:=actor("player","")
    exec("INSERT INTO rx_plans(code,toman,days,seats) VALUES('refund-race',100,1,1)")
    exec(`INSERT INTO rx_gateways(provider,enabled,priority,healthy_until)
        VALUES('zarinpal',true,1,now()+interval '1 hour')`)
    makeRequest:=func()request{
        t.Helper()
        p:=request{RefundReason:"service",Order:token(),Toman:100,Provider:"zarinpal"}
        ref:=token()
        exec(`INSERT INTO rx_orders(id,account,plan,toman,days,seats,paid,receipt)
            VALUES($1,$2,'refund-race',100,1,1,now(),$3)`,p.Order,buyer.ID,"zarinpal_"+ref)
        exec("INSERT INTO rx_checkout(sale,provider,reference,dispatched) VALUES($1,'zarinpal',$2,now())",p.Order,ref)
        must(t,s.transaction(ctx,func(tx *sql.Tx)error{
            var e error
            p.RequestKey,e=submitRefund(ctx,tx,finance,p)
            if e!=nil{return e}
            return financeRefund(ctx,tx,finance,p,desk)
        }))
        return p
    }
    first:=makeRequest()
    exec(`INSERT INTO rx_refund_policy(revision,high_toman,transaction_toman,daily_toman,monthly_toman,daily_count,monthly_count)
        VALUES(1,100,100,100,100,1,1)`)
    approve:=func(p request)error{
        return s.transaction(ctx,func(tx *sql.Tx)error{return authorizeRefund(ctx,tx,owner,p,raw)})
    }
    if approve(first)==nil{t.Fatal("retroactive approval of unset limits")}
    exec("UPDATE rx_refunds SET requested=now()-interval '25 hours',expires=now()-interval '1 hour' WHERE request_id=$1",first.RequestKey)
    must(t,s.ExpireRefunds(ctx))
    must(t,s.ExpireRefunds(ctx))
    var ended bool
    must(t,s.db.QueryRowContext(ctx,`SELECT state='expired' AND sensitive AND
        (SELECT count(*) FROM rx_notices WHERE event='refund.expired.'||request_id::text)=1
        FROM rx_refunds WHERE request_id=$1`,first.RequestKey).Scan(&ended))
    if !ended{t.Fatal("expiry or notification")}
    requests:=[]request{makeRequest(),makeRequest()}
    done:=make(chan int,2)
    start:=make(chan struct{})
    for i,p:=range requests{
        go func(){
            <-start
            if e:=approve(p);e!=nil{
                if e!=denied{t.Errorf("approve: %v",e)}
                done<-0
            }else{done<-i+1}
        }()
    }
    close(start)
    a,b:=<-done,<-done
    if (a==0)==(b==0){t.Fatal("expected exactly one approved reservation",a,b)}
    winner,other:=requests[a+b-1],requests[2-a-b]
    var calls atomic.Int32
    s.gateways=map[string]exchange{"zarinpal":func(context.Context,string,params)(int,[]byte,error){
        calls.Add(1)
        return 0,nil,context.DeadlineExceeded
    }}
    for range 2{
        go func(){
            var c checkout
            e:=s.transaction(ctx,func(tx *sql.Tx)error{
                var err error
                c,err=s.claimRefund(ctx,tx,owner,winner,raw)
                return err
            })
            if e!=nil{done<-0;return}
            if s.sendClaimedRefund(ctx,c)!="uncertain"{t.Error("unexpected settlement")}
            done<-1
        }()
    }
    a,b=<-done,<-done
    if a+b!=1 || calls.Load()!=1{t.Fatal("dispatch race",a,b,calls.Load())}
    exec("UPDATE rx_refunds SET requested=now()-interval '25 hours',expires=now()-interval '1 hour' WHERE request_id=$1",winner.RequestKey)
    must(t,s.ExpireRefunds(ctx))
    if approve(other)==nil{t.Fatal("unresolved exposure released")}
    var receipt string
    must(t,s.db.QueryRowContext(ctx,"SELECT receipt FROM rx_orders WHERE id=$1",winner.Order).Scan(&receipt))
    pub,key,e:=ed25519.GenerateKey(rand.Reader)
    must(t,e)
    merchant:=token()
    post:=func(action,amount string)error{
        body:=[]byte("routerx/payment/1 "+merchant+" "+action+" "+winner.Order+" "+receipt+" "+amount)
        return s.ImportPayment(ctx,pub,merchant,append(body,ed25519.Sign(key,body)...))
    }
    if post("reversed","99")==nil{t.Fatal("signed amount mismatch")}
    must(t,post("reversed","100"))
    must(t,post("paid","100"))
    must(t,post("reversed","100"))
    var final bool
    must(t,s.db.QueryRowContext(ctx,`SELECT r.state='confirmed' AND r.closed IS NOT NULL AND o.reversed IS NOT NULL AND
        (SELECT count(*) FROM rx_notices WHERE account=r.buyer AND event='refund.confirmed.'||r.request_id::text)=1
        FROM rx_refunds r JOIN rx_orders o ON o.id=r.sale WHERE request_id=$1`,winner.RequestKey).Scan(&final))
    if !final || calls.Load()!=1{t.Fatal("reconciliation changed provider calls or lost terminal state")}
}
