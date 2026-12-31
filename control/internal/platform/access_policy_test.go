package platform

import (
    "database/sql"
    "encoding/hex"
    "sync"
    "testing"
)

func TestPolicyReplacementAndInheritance(t *testing.T) {
    s := database(t)
    ctx := t.Context()
    tx, err := s.db.BeginTx(ctx, nil)
    must(t, err)
    defer tx.Rollback()
    var id int64
    must(t, tx.QueryRowContext(ctx, `INSERT INTO rx_accounts(handle,salt,digest,recovery,role,active_until)
        VALUES('policy_fixture',$1,$2,$3,'player',now()+interval '3 days') RETURNING id`,
        digest(token()), digest(token()), digest(token())).Scan(&id))
    exec := func(q string, args ...any) {
        t.Helper()
        _, err := tx.ExecContext(ctx,q,args...)
        must(t,err)
    }
    check := func(devices,seats int) {
        t.Helper()
        p,err := accessFor(ctx,tx,id)
        must(t,err)
        if p.devices!=devices || p.seats!=seats { t.Fatalf("devices=%d seats=%d",p.devices,p.seats) }
    }
    check(5,1)
    exec("INSERT INTO rx_plans(code,toman,days,seats) VALUES('policy-fixture',2000,2,3)")
    exec("INSERT INTO rx_access_policy(plan,devices,seats) VALUES('policy-fixture',2,4)")
    exec("INSERT INTO rx_policy_membership(account,plan,expires) VALUES($1,'policy-fixture',now()+interval '1 day')",id)
    check(2,4)
    exec("UPDATE rx_policy_membership SET expires=statement_timestamp() WHERE account=$1",id)
    check(5,1)
    sale,_,err := order(ctx,tx,account{ID:id},"policy-fixture","")
    must(t,err)
    exec("UPDATE rx_orders SET paid=clock_timestamp() WHERE id=$1",sale)
    must(t,projectPurchases(ctx,tx,id))
    exec("UPDATE rx_access_policy SET seats=1 WHERE plan='policy-fixture'")
    check(2,4)
    exec("INSERT INTO rx_access_policy(account,devices,seats,expires) VALUES($1,3,6,now()+interval '1 day')",id)
    check(3,6)
    exec("UPDATE rx_access_policy SET expires=statement_timestamp() WHERE account=$1",id)
    check(2,4)
    exec("UPDATE rx_access_policy SET expires=NULL,seats=NULL,devices=NULL,replacements=1 WHERE account=$1",id)
    check(2,4)
    add := func(key []byte) error { return registerDevice(ctx,tx,id,id,key,"device_added") }
    remove := func(key []byte) { must(t,revokeDevice(ctx,tx,id,id,hex.EncodeToString(key))) }
    first,second,third,fourth := digest(token()),digest(token()),digest(token()),digest(token())
    must(t,add(first))
    remove(first)
    must(t,add(second)) // unused second slot
    must(t,add(third))  // replacement in first slot
    if add(fourth)==nil { t.Fatal("device cap ignored") }
    exec("UPDATE rx_access_policy SET devices=1 WHERE account=$1",id)
    if _,err:=allowPlay(ctx,tx,id,second);err==nil { t.Fatal("over-limit account started play") }
    exec("UPDATE rx_devices SET suspended=true WHERE fingerprint=$1",third)
    if _,err:=allowPlay(ctx,tx,id,third);err==nil { t.Fatal("suspended device authorized") }
    _,err=allowPlay(ctx,tx,id,second)
    must(t,err)
    remove(third)
    exec("UPDATE rx_access_policy SET devices=NULL WHERE account=$1",id)
    exec("UPDATE rx_device_history SET enrolled=statement_timestamp()-interval '2 days' WHERE account=$1 AND replacement",id)
    if add(fourth)==nil { t.Fatal("rolling replacement quota ignored") }
    exec("UPDATE rx_device_history SET enrolled=statement_timestamp()-interval '30 days' WHERE account=$1 AND replacement",id)
    must(t,add(fourth))
    exec("DELETE FROM rx_access_policy WHERE account=$1",id)
    check(2,4)
    exec("UPDATE rx_accounts SET active_until=statement_timestamp() WHERE id=$1",id)
    exec("UPDATE rx_policy_membership SET expires=now()+interval '1 day' WHERE account=$1",id)
    check(5,1)
    if _,err:=reserve(ctx,tx,account{ID:id},[32]byte(fourth));err==nil { t.Fatal("expired access restored by policy") }
}

func TestPolicyConcurrentRegistration(t *testing.T) {
    s:=database(t)
    ctx:=t.Context()
    password:=token()
    _,err:=s.register(ctx,"policy-race",password,"",false)
    must(t,err)
    session,err:=s.login(ctx,"policy-race",password)
    must(t,err)
    var id int64
    must(t,s.db.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE handle='policy-race'").Scan(&id))
    _,err=s.db.ExecContext(ctx,"INSERT INTO rx_access_policy(account,devices) VALUES($1,1)",id)
    must(t,err)
    var wg sync.WaitGroup
    for range 6 {
        wg.Go(func(){
            err:=s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
                return registerDevice(ctx,tx,a.ID,a.ID,digest(token()),"device_added")
            })
            if err!=nil && err!=denied { t.Error(err) }
        })
    }
    wg.Wait()
    var n int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_device_history WHERE account=$1",id).Scan(&n))
    if n!=1 { t.Fatalf("concurrent enrollment committed %d devices",n) }
}

func TestQueuedSubscriptionPeriods(t *testing.T) {
    s:=database(t)
    ctx:=t.Context()
    password:=token()
    _,err:=s.register(ctx,"policy-queue",password,"",false)
    must(t,err)
    session,err:=s.login(ctx,"policy-queue",password)
    must(t,err)
    var id int64
    var orders []Settlement
    must(t,s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
        id=a.ID
        for i,code:=range []string{"queue-first","queue-second","queue-third"} {
            if _,e:=tx.ExecContext(ctx,"INSERT INTO rx_plans(code,toman,days,seats) VALUES($1,1000,30,$2)",code,i+2);e!=nil{return e}
            sale,amount,e:=order(ctx,tx,a,code,"")
            if e!=nil{return e}
            orders=append(orders,Settlement{sale,code,amount})
        }
        return nil
    }))
    must(t,s.applyPayment(ctx,orders[0],false))
    var wg sync.WaitGroup
    for _,purchase:=range orders[1:] {
        for range 2 {
            wg.Go(func(){
                if err:=s.applyPayment(ctx,purchase,false);err!=nil{t.Error(err)}
            })
        }
    }
    wg.Wait()
    check:=func(want int){
        t.Helper()
        var count int
        var consecutive bool
        must(t,s.db.QueryRowContext(ctx,`SELECT count(*),bool_and(
            (previous IS NULL OR previous=starts) AND ends-starts=interval '720 hours')
            FROM (SELECT starts,ends,lag(ends) OVER(ORDER BY starts) previous
            FROM rx_paid_periods WHERE account=$1) q`,id).Scan(&count,&consecutive))
        if count!=want || !consecutive { t.Fatal("duplicate, gap or overlapping subscription") }
        must(t,s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
            p,e:=accessFor(ctx,tx,a.ID)
            if e!=nil{return e}
            if p.seats!=2{return denied}
            return nil
        }))
    }
    check(3)
    // Rebuild from original settlement evidence as on a legacy migration.
    _,err=s.db.ExecContext(ctx,"DELETE FROM rx_paid_periods WHERE account=$1",id)
    must(t,err)
    must(t,s.Migrate(ctx))
    check(3)
    must(t,s.applyPayment(ctx,orders[1],true))
    must(t,s.applyPayment(ctx,orders[1],false))
    check(2)
}
