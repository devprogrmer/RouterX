package platform

import (
 "crypto/ed25519"
 "crypto/rand"
 "database/sql"
 "encoding/hex"
 "fmt"
 "sync"
 "testing"
)

func TestDeviceSeatDowngrade(t *testing.T){
 ctx:=t.Context()
 s:=database(t)
 pass:=token()
 _,err:=s.register(ctx,"seat-player",pass,"",false);must(t,err)
 session,err:=s.login(ctx,"seat-player",pass);must(t,err)
 peers:=[][32]byte{sha256Device(),sha256Device(),sha256Device()}
 var purchases [2]Settlement
 var subject int64
 must(t,s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
  subject=a.ID
  for _,p:=range peers{
   if e:=device(ctx,tx,a,hex.EncodeToString(p[:]),false);e!=nil{return e}
  }
  for i,name:=range []string{"duo","solo"}{
   if _,e:=tx.ExecContext(ctx,"INSERT INTO rx_plans VALUES($1,90000,10,$2,true)",name,2-i);e!=nil{return e}
   id,amount,e:=order(ctx,tx,a,name,"");if e!=nil{return e}
   purchases[i]=Settlement{id,name,amount}
  }
  return nil
 }))
 must(t,s.applyPayment(ctx,purchases[0],false))
 var wg sync.WaitGroup
 for _,p:=range peers{wg.Go(func(){_,_=s.Acquire(ctx,session,p)})}
 wg.Wait()
 check:=func(want int){
  t.Helper()
  var n int
  must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_leases WHERE account=$1 AND expires>clock_timestamp()",subject).Scan(&n))
  if n!=want{t.Fatalf("got %d seats, want %d",n,want)}
 }
 check(2)
 must(t,s.applyPayment(ctx,purchases[1],false))
 check(2)
 // The next purchase cannot reduce the paid term already in progress.
 checkPolicy:=func(want int,renew bool){
  t.Helper()
  must(t,s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
   p,e:=accessFor(ctx,tx,a.ID)
   if e!=nil{return e}
   if p.seats!=want{t.Fatalf("effective seats=%d, want %d",p.seats,want)}
   _,e=allowPlay(ctx,tx,a.ID,peers[0][:])
   if (e==nil)!=renew{t.Fatal("incorrect renewal decision")}
   return nil
  }))
 }
 checkPolicy(2,true)
 must(t,s.applyPayment(ctx,purchases[1],false))
 must(t,s.Migrate(ctx))
 checkPolicy(2,true)
 var contiguous bool
 must(t,s.db.QueryRowContext(ctx,`SELECT x.ends=y.starts FROM rx_paid_periods x,rx_paid_periods y
 WHERE x.sale=$1 AND y.sale=$2`,purchases[0].Order,purchases[1].Order).Scan(&contiguous))
 if !contiguous{t.Fatal("renewal gap or overlap")}
 // Advance the isolated schedule, preserving the exact shared boundary.
 _,err=s.db.ExecContext(ctx,`UPDATE rx_paid_periods SET starts=starts-interval '10 days 1 minute',
    ends=ends-interval '10 days 1 minute' WHERE account=$1`,subject)
 must(t,err)
 checkPolicy(1,false)
 if _,err=s.Acquire(ctx,session,peers[2]);err==nil{t.Fatal("admitted above reduced allowance")}
 check(2)
 must(t,s.applyPayment(ctx,purchases[1],true))
 check(0)
 _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET active_until=clock_timestamp() WHERE id=$1",subject);must(t,err)
 if _,err=s.Acquire(ctx,session,peers[0]);err==nil{t.Fatal("expired subscription admitted")}
 check(0)
}

func TestVerifiedPaymentsAndReversals(t *testing.T) {
 ctx:=t.Context()
 s:=database(t)
 pass:=token()
 _,err:=s.register(ctx,"billing-player",pass,"",false)
 must(t,err)
 session,err:=s.login(ctx,"billing-player",pass)
 must(t,err)
 var accountID int64
 peer:=sha256Device()
 var orders [4]string
 must(t,s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
    accountID=a.ID
    if err:=device(ctx,tx,a,hex.EncodeToString(peer[:]),false);err!=nil{return err}
    for i,plan:=range []string{"basic","double","triple","spare"}{
      if _,err:=tx.ExecContext(ctx,"INSERT INTO rx_plans VALUES($1,90000,10,$2,true)",plan,i+1);err!=nil{return err}
      var err error
      orders[i],_,err=order(ctx,tx,a,plan,"")
      if err!=nil{return err}
    }
    return nil
 }))
 pub,key,err:=ed25519.GenerateKey(rand.Reader)
 must(t,err)
 merchant:=token()
 event:=func(action string,idx int,receipt string,amount string)[]byte{
   body:=[]byte(fmt.Sprintf("routerx/payment/1 %s %s %s %s %s",merchant,action,orders[idx],receipt,amount))
   return append(body,ed25519.Sign(key,body)...)
 }
 post:=func(raw []byte)error{return s.ImportPayment(ctx,pub,merchant,raw)}
 sale:=event("paid",0,"receipt-a","90000")
 altered:=append([]byte(nil),sale...)
 altered[5]^=1
 for _,bad:=range [][]byte{nil,altered,sale[:65],event("paid",0,"receipt-a","89999"),event("paid",0,"receipt-a","090000"),event("credit",0,"receipt-a","90000")}{
    if post(bad)==nil{t.Fatal("invalid event accepted")}
 }
 if s.ImportPayment(ctx,pub,token(),sale)==nil || s.ImportPayment(ctx,nil,merchant,sale)==nil {t.Fatal("wrong trust domain")}
 must(t,post(sale))
 if post(event("paid",1,"receipt-a","90000"))==nil || post(event("reversed",0,"different","90000"))==nil{t.Fatal("conflicting receipt")}
 must(t,post(event("paid",1,"receipt-b","90000")))
 must(t,post(event("paid",2,"receipt-c","90000")))
 lease,err:=s.Acquire(ctx,session,peer)
 must(t,err)
 var wg sync.WaitGroup
 for range 6{
    wg.Go(func(){if err:=post(event("reversed",1,"receipt-b","90000"));err!=nil{t.Error(err)}})
 }
 wg.Wait()
 check:=func(days,seats,count int){
   t.Helper()
   var ok bool
   must(t,s.db.QueryRowContext(ctx,`SELECT seats=$2 AND
    CASE WHEN $3::int=0 THEN active_until='epoch' ELSE abs(extract(epoch FROM active_until-now())-86400*$3)<60 END
    AND (SELECT count(*) FROM rx_events WHERE subject=$1 AND kind='subscription_reversed')=$4
    AND (SELECT expires<=now() FROM rx_leases WHERE id=$5)
    FROM rx_accounts WHERE id=$1`,accountID,seats,days,count,lease.ID).Scan(&ok))
   if !ok{t.Fatal("incorrect expiry, seats, reversal count or lease after reversal")}
 }
 check(20,3,1)
 must(t,post(event("reversed",2,"receipt-c","90000")))
 check(10,1,2)
 must(t,post(event("reversed",0,"receipt-a","90000")))
 must(t,post(sale))
 check(0,1,3)
 if _,err:=s.Acquire(ctx,session,peer);err==nil{t.Fatal("revived reversed entitlement")}
 must(t,post(event("reversed",3,"receipt-d","90000")))
 must(t,post(event("paid",3,"receipt-d","90000")))
 check(0,1,4)
}
