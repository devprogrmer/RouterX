package platform

import (
 "context"
 "database/sql"
 "encoding/json"
 "strings"
 "testing"
)

func TestOperatorBoundaries(t *testing.T) {
 s:=database(t)
 ctx:=t.Context()
 tx,err:=s.db.BeginTx(ctx,nil)
 must(t,err)
 defer tx.Rollback()
 makeActor:=func(role string)account{
  a:=account{Role:role}
  must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
   VALUES($1,$2,$3,$4,$5) RETURNING id`,token(),digest(token()),digest(token()),digest(token()),role).Scan(&a.ID))
  return a
 }
 root,staff,player:=makeActor("admin"),makeActor("player"),makeActor("player")
 raw:=token()
 _,err=tx.ExecContext(ctx,"INSERT INTO rx_sessions VALUES($1,$2,now()+interval '2 hours')",digest(raw),staff.ID)
 must(t,err)
 call:=func(a account,op string,p request,want bool)any{
  t.Helper()
  result,e:=s.operate(ctx,tx,a,op,p,raw)
  if (e==nil)!=want{t.Fatalf("%s allowed=%t err=%v",op,want,e)}
  return result
 }
 if assignScope(ctx,tx,request{Target:staff.ID,Scope:"subscriptions",Code:deskCode(raw)})==nil{t.Fatal("unenrolled staff accepted")}
 u,_:=fixtureCredentials(t)
 must(t,fixtureSession(ctx,tx,raw,"subscriptions",u))
 if assignScope(ctx,tx,request{Target:staff.ID,Scope:"publisher",Code:deskCode(raw)})==nil{t.Fatal("different scope accepted")}
 var base int64
 must(t,tx.QueryRowContext(ctx,"SELECT version FROM rx_operator_head").Scan(&base))
 grant:=request{Version:base,Target:staff.ID,Scope:"subscriptions",Reason:"review",Code:deskCode(raw)}
 call(staff,"admin-grant",grant,false)
 call(root,"admin-grant",grant,true)
 _,err=tx.ExecContext(ctx,"SAVEPOINT stale_grant")
 must(t,err)
 call(root,"admin-grant",grant,false)
 _,err=tx.ExecContext(ctx,"ROLLBACK TO stale_grant")
 must(t,err)
 if scope,e:=deskScope(ctx,tx,staff,token());e!=nil||scope!=""{t.Fatal("cross session")}
 v:=call(staff,"admin-overview",request{},true).(map[string]json.RawMessage)
 if v["accounts"]==nil||v["tickets"]!=nil||v["devices"]!=nil||v["payments"]!=nil{t.Fatal("projection")}
 p:=request{Target:player.ID,Days:2,Reason:"correction",Version:base+1}
 call(staff,"admin-block",p,false)
 call(staff,"admin-overview-extra",p,false)
 p.Reason="private@example.invalid"
 call(staff,"admin-subscription",p,false)
 p.Reason="correction"
 call(staff,"admin-subscription",p,true)
 _,err=tx.ExecContext(ctx,"SAVEPOINT stale_credit")
 must(t,err)
 call(staff,"admin-subscription",p,false)
 _,err=tx.ExecContext(ctx,"ROLLBACK TO stale_credit")
 must(t,err)
 call(staff,"admin-history",request{},false)
 history:=call(root,"admin-history",request{},true)
 b,e:=json.Marshal(history)
 must(t,e)
 if strings.Contains(string(b),raw)||strings.Contains(string(b),grant.Code)||!strings.Contains(string(b),"correction"){t.Fatal("audit projection")}
 grant.Scope="revoke"
 grant.Version=base+2
 call(root,"admin-grant",grant,true)
 call(staff,"admin-overview",request{},false)
 for scope,allowed:=range sections{
  grant.Version++
  grant.Scope=scope
  _,err=tx.ExecContext(ctx,"UPDATE rx_accounts SET enrolled_scope=$1 WHERE id=$2",scope,staff.ID)
  must(t,err)
  call(root,"admin-grant",grant,true)
  view:=call(staff,"admin-overview",request{},true).(map[string]json.RawMessage)
  if len(view)!=len(strings.Fields(allowed))+1{t.Fatalf("extra view for %s",scope)}
  if scope=="catalog-review" && (string(view["catalog"])!="[]" || view["head"]==nil) {
   t.Fatal("unconfigured issuer must expose only an empty catalog and the operator head")
  }
  for _,key:=range strings.Fields(allowed){if view[key]==nil{t.Fatalf("missing %s",key)}}
  if view["refund_policy"]!=nil{t.Fatal("refund settings exposed to staff")}
  call(staff,"admin-refund-policy",request{Version:base,Reason:"policy",NormalMinutes:1440,SensitiveMinutes:60},false)
  call(staff,"admin-history",request{},scope=="audit")
  call(staff,"admin-grant",grant,false)
  call(staff,"admin-publish",request{English:"test",Persian:"آزمایش"},false)
  call(staff,"admin-plan",request{Version:grant.Version+1,Plan:"scope-test",Toman:1,Days:1,Seats:1},false)
 }
 _,err=tx.ExecContext(ctx,"UPDATE rx_staff SET until_at=now() WHERE session_digest=$1",digest(raw))
 must(t,err)
 call(staff,"admin-overview",request{},false)
}

func TestOperatorConcurrentCredit(t *testing.T){
 s:=database(t)
 ctx:=t.Context()
 var player,head int64
 must(t,s.db.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
 VALUES($1,$2,$3,$4,'player') RETURNING id`,token(),digest(token()),digest(token()),digest(token())).Scan(&player))
 must(t,s.db.QueryRowContext(ctx,"SELECT version FROM rx_operator_head").Scan(&head))
 // Two independent authorized transactions use the same observed revision.
 done:=make(chan error,2)
 for range 2{
  credentials,_:=fixtureCredentials(t)
  go func(){
   done<-s.transaction(ctx,func(tx *sql.Tx)error{
    var actor int64
    if err:=tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
     VALUES($1,$2,$3,$4,'player') RETURNING id`,token(),digest(token()),digest(token()),digest(token())).Scan(&actor);err!=nil{return err}
    raw:=token()
    if _,err:=tx.ExecContext(ctx,"INSERT INTO rx_sessions VALUES($1,$2,now()+interval '1 hour')",digest(raw),actor);err!=nil{return err}
    if _,err:=tx.ExecContext(ctx,"INSERT INTO rx_staff VALUES($1,'subscriptions',now()+interval '1 hour')",digest(raw));err!=nil{return err}
    if e:=fixtureSession(ctx,tx,raw,"subscriptions",credentials);e!=nil{return e}
    _,err:=s.operate(ctx,tx,account{ID:actor,Role:"player"},"admin-subscription",request{Version:head,Target:player,Reason:"support",Days:1},raw)
    return err
   })
  }()
 }
 a,b:=<-done,<-done
 if !((a==nil&&b==denied)||(a==denied&&b==nil)){t.Fatalf("expected one winner: %v %v",a,b)}
 var once bool
 must(t,s.db.QueryRowContext(ctx,`SELECT active_until BETWEEN now()+interval '23 hours' AND now()+interval '25 hours'
 AND (SELECT count(*) FROM rx_operator_log WHERE action='admin-subscription' AND target=$1)=1
 FROM rx_accounts WHERE id=$1`,player).Scan(&once))
 if !once{t.Fatal("duplicate credit or journal")}
}

func TestOperatorRollback(t *testing.T){
 s:=database(t)
 ctx:=t.Context()
 err:=s.transaction(ctx,func(tx *sql.Tx)error{
  var id int64
  must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role) VALUES($1,$2,$3,$4,'admin') RETURNING id`,token(),digest(token()),digest(token()),digest(token())).Scan(&id))
  _,e:=s.operate(ctx,tx,account{ID:id,Role:"admin"},"admin-plan",request{Reason:"review",Plan:"rollback-test",Seats:1,Toman:123,Days:3},"")
  must(t,e)
  return context.Canceled
 })
 if err!=context.Canceled{t.Fatal(err)}
 var found bool
 must(t,s.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT FROM rx_plans WHERE code='rollback-test')").Scan(&found))
 if found{t.Fatal("partial commit")}
}

func TestRefundPolicy(t *testing.T){
 ctx:=t.Context()
 s:=database(t)
 tx,err:=s.db.BeginTx(ctx,nil)
 must(t,err)
 defer tx.Rollback()
 if !protectedMutation("admin-refund-policy") || permissions["admin-refund-policy"]!="owner"{t.Fatal("missing proof or owner restriction")}
 root:=account{Role:"admin"}
 must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
 VALUES($1,$2,$3,$4,'admin') RETURNING id`,token(),digest(token()),digest(token()),digest(token())).Scan(&root.ID))
 var defaults bool
 must(t,tx.QueryRowContext(ctx,`SELECT normal_minutes=1440 AND sensitive_minutes=1440 AND high_toman=0
 AND transaction_toman=0 AND daily_toman=0 AND monthly_toman=0 AND daily_count=0 AND monthly_count=0
 FROM rx_refund_policy WHERE revision=0`).Scan(&defaults))
 if !defaults{t.Fatal("unsafe default policy")}
 p:=request{Reason:"policy",CalendarName:"jalali",ZoneName:"Asia/Tehran",NormalMinutes:4320,SensitiveMinutes:15,HighToman:500,TransactionToman:800,
 DailyToman:2000,MonthlyToman:3000,DailyCount:5,MonthlyCount:10}
 must(t,tx.QueryRowContext(ctx,"SELECT version FROM rx_operator_head").Scan(&p.Version))
 for _,pair:=range [][2]int{{14,14},{4321,15},{90,91},{1440,0}}{
  invalid:=p
  invalid.NormalMinutes,invalid.SensitiveMinutes=pair[0],pair[1]
  _,err=tx.ExecContext(ctx,"SAVEPOINT invalid_ttl")
  must(t,err)
  if _,e:=s.operate(ctx,tx,root,"admin-refund-policy",invalid,"");e==nil{t.Fatal("invalid duration",pair)}
  _,err=tx.ExecContext(ctx,"ROLLBACK TO invalid_ttl")
  must(t,err)
 }
 _,err=s.operate(ctx,tx,root,"admin-refund-policy",p,"")
 must(t,err)
 var logged bool
 must(t,tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT FROM rx_operator_log l JOIN rx_refund_policy r
 ON l.version=r.revision+1 WHERE l.actor=$1 AND l.action='admin-refund-policy' AND r.revision=$2
 AND r.normal_minutes=4320 AND r.sensitive_minutes=15 AND r.daily_count=5 AND r.monthly_toman=3000)`,root.ID,p.Version).Scan(&logged))
 if !logged{t.Fatal("policy history missing")}
 if _,e:=s.operate(ctx,tx,root,"admin-refund-policy",p,"");e==nil{t.Fatal("policy replay")}
}
