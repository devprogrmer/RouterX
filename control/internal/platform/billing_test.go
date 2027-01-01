package platform

import (
    "database/sql"
    "testing"
    "time"
)

func TestBillingLifecycle(t *testing.T){
    for months,want:=range map[int]string{1:"2024-02-29",3:"2024-04-30",6:"2024-07-31",12:"2025-01-31"}{
        if addTerm(time.Date(2024,1,31,0,0,0,0,time.UTC),months).Format(time.DateOnly)!=want{t.Fatal(months)}
    }
    s:=database(t)
    ctx:=t.Context()
    makePlayer:=func(name,ref string)account{
        t.Helper()
        _,err:=s.register(ctx,name,token(),ref,false)
        must(t,err)
        var a account
        must(t,s.db.QueryRowContext(ctx,"SELECT id,role FROM rx_accounts WHERE handle=$1",name).Scan(&a.ID,&a.Role))
        return a
    }
    inviter:=makePlayer("reward-owner","")
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{
        _,err:=s.execute(ctx,tx,inviter,"dashboard",request{},"")
        return err
    }))
    var code string
    must(t,s.db.QueryRowContext(ctx,"SELECT code FROM rx_codes WHERE account=$1",inviter.ID).Scan(&code))
    if _,err:=s.register(ctx,"reward-owner",token(),code,false);err==nil{t.Fatal("self invitation")}
    buyer:=makePlayer("reward-buyer",code)
    second:=makePlayer("reward-second",code)
    _,err:=s.db.ExecContext(ctx,`INSERT INTO rx_plans VALUES('calendar',10001,1,2,true,3);
        INSERT INTO rx_discounts VALUES('saving',10,now()+interval '1 day'),('ended',5,now()-interval '1 day')`)
    must(t,err)
    // A quote is read-only. Cancel, invalid code, changed price and expiry
    // before consent must not create orders or consume a code.
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{
        if _,e:=tx.ExecContext(ctx,"INSERT INTO rx_discounts VALUES('shortquote',10,now()+interval '1 day')");e!=nil{return e}
        p:=request{Plan:"calendar",Discount:"shortquote"}
        result,e:=s.execute(ctx,tx,buyer,"order-quote",p,"")
        if e!=nil{return e}
        if result.(map[string]any)["toman"]!=int64(9001){t.Fatal("wrong Toman quote")}
        if _,e=quotePlan(ctx,tx,buyer,"calendar","unknown");e==nil{t.Fatal("invalid code")}
        p.RequestKey,p.Consent,p.Toman="quote-test",true,9002
        if _,e=s.execute(ctx,tx,buyer,"order-confirm",p,"");e==nil{t.Fatal("accepted changed total")}
        p.Toman=9001
        if _,e=tx.ExecContext(ctx,"UPDATE rx_discounts SET expires=clock_timestamp() WHERE code='shortquote'");e!=nil{return e}
        if _,e=s.execute(ctx,tx,buyer,"order-confirm",p,"");e==nil{t.Fatal("accepted expired quote")}
        var n int
        if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_orders WHERE account=$1",buyer.ID).Scan(&n);e!=nil{return e}
        if n!=0{t.Fatal("quote or failed confirmation created order")}
        return nil
    }))
    place:=func(a account,promo,key string)(Settlement,error){
        var v Settlement
        err:=s.transaction(ctx,func(tx *sql.Tx)error{
            var e error
            v.Order,v.Toman,e=placeOrder(ctx,tx,a,"calendar",promo,key)
            return e
        })
        v.Receipt="test_"+v.Order
        return v,err
    }
    if _,err=place(buyer,"ended","bad");err==nil{t.Fatal("expired code")}
    v,err:=place(buyer,"saving","retry")
    must(t,err)
    again,err:=place(buyer,"saving","retry")
    must(t,err)
    if v!=again || v.Toman!=9001{t.Fatal("retry or integer discount")}
    if _,err=place(buyer,"saving","reuse");err==nil{t.Fatal("reused code")}
    if _,err=place(buyer,"","retry");err==nil{t.Fatal("changed payload")}
    expect:=func(query string,want int){
        t.Helper()
        var n int
        must(t,s.db.QueryRowContext(ctx,query).Scan(&n))
        if n!=want{t.Fatalf("%s: %d != %d",query,n,want)}
    }
    expect("SELECT count(*) FROM rx_campaign WHERE enabled",0)
    policy:=request{Available:true,Toman:9001,Plan:"calendar",Inviter:3,Invited:2,Monthly:1,
        Starts:time.Now().Add(-time.Hour),Ends:time.Now().Add(time.Hour)}
    if s.transaction(ctx,func(tx *sql.Tx)error{return configureCampaign(ctx,tx,buyer,policy)})==nil{t.Fatal("role")}
    // Isolate the fixture policy from the singleton operator bootstrap test.
    admin:=account{ID:inviter.ID,Role:"admin"}
    set:=func(){
        must(t,s.transaction(ctx,func(tx *sql.Tx)error{return configureCampaign(ctx,tx,admin,policy)}))
    }
    set()
    must(t,s.applyPayment(ctx,v,false))
    must(t,s.applyPayment(ctx,v,false))
    expect("SELECT count(*) FROM rx_rewards",1)
    expect("SELECT count(*) FROM rx_credits WHERE removed IS NULL AND seconds IN (172800,259200)",2)
    expect("SELECT count(*) FROM rx_accounts WHERE handle='reward-buyer' AND active_until>now()+interval '90 days' AND seats=2",1)
    other,err:=place(second,"","cap")
    must(t,err)
    must(t,s.applyPayment(ctx,other,false))
    expect("SELECT count(*) FROM rx_rewards",1)
    must(t,s.applyPayment(ctx,v,true))
    must(t,s.applyPayment(ctx,v,true))
    must(t,s.applyPayment(ctx,v,false))
    expect("SELECT count(*) FROM rx_credits WHERE removed IS NULL AND source LIKE 'referral:%'",0)
    expect("SELECT count(*) FROM rx_accounts WHERE handle IN ('reward-owner','reward-buyer') AND active_until>now()",0)
    expect("SELECT count(*) FROM rx_notices n JOIN rx_accounts a ON a.id=n.account WHERE a.handle='reward-buyer'",4)
    policy.Available=false
    set()
    expect("SELECT count(*) FROM rx_campaign WHERE enabled",0)
    third:=makePlayer("reward-late",code)
    testNoReward:=func(key string){
        trial,e:=place(third,"",key)
        must(t,e)
        must(t,s.applyPayment(ctx,trial,false))
        expect("SELECT count(*) FROM rx_rewards",1)
    }
    testNoReward("disabled")
    policy.Available=true
    policy.Monthly=2
    policy.Ends=time.Now().Add(-time.Minute)
    set()
    testNoReward("expired")
    policy.Ends=time.Now().Add(time.Hour)
    policy.Toman=10002
    set()
    testNoReward("below-minimum")
    policy.Available=false
    set()
}
