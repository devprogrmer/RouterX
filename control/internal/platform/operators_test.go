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
