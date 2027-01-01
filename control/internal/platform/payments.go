package platform

import (
 "context"
 "crypto/ed25519"
 "database/sql"
 "regexp"
 "strconv"
 "strings"
 "time"
)

var paymentID=regexp.MustCompile("^[a-f0-9]{64}$")
var receiptID=regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")

// ImportPayment consumes an attestation from a dedicated settlement authority.
// The trust key and environment binding come only from the operator's protected
// configuration. This method has no player or admin HTTP entry point.
func (s *Store) ImportPayment(ctx context.Context,key ed25519.PublicKey,merchant string,raw []byte)error{
 if len(key)!=ed25519.PublicKeySize || !paymentID.MatchString(merchant) ||
    len(raw)<=ed25519.SignatureSize || len(raw)>512{return denied}
 n:=len(raw)-ed25519.SignatureSize
 if !ed25519.Verify(key,raw[:n],raw[n:]){return denied}
 fields:=strings.Split(string(raw[:n])," ")
 if len(fields)!=6 || fields[0]!="routerx/payment/1" || fields[1]!=merchant ||
    (fields[2]!="paid" && fields[2]!="reversed") ||
    !paymentID.MatchString(fields[3]) || !receiptID.MatchString(fields[4]){return denied}
 amount,err:=strconv.ParseInt(fields[5],10,64)
 if err!=nil || amount<=0 || strconv.FormatInt(amount,10)!=fields[5]{return denied}
 return s.applyPayment(ctx,Settlement{fields[3],fields[4],amount},fields[2]=="reversed")
}

func (s *Store) applyPayment(ctx context.Context,v Settlement,reverse bool)error{
 return s.transaction(ctx,func(tx *sql.Tx)error{
    // Match the lock order of admission, registration and account changes.
    var account,amount int64
    var sponsor *int64
    if err:=tx.QueryRowContext(ctx,`SELECT id,invited_by FROM rx_accounts WHERE id=(
        SELECT account FROM rx_orders WHERE id=$1) FOR UPDATE`,v.Order).Scan(&account,&sponsor);err!=nil{return denied}
    var receipt sql.NullString
    var paid,reversed bool
    if err:=tx.QueryRowContext(ctx,`SELECT toman,receipt,paid IS NOT NULL,reversed IS NOT NULL
       FROM rx_orders WHERE id=$1 AND account=$2 FOR UPDATE`,v.Order,account).Scan(&amount,&receipt,&paid,&reversed);err!=nil || amount!=v.Toman{return denied}
    if receipt.Valid && receipt.String!=v.Receipt{return denied}
    // Terminal reversal wins even when delivery precedes the paid event.
    if reversed || (paid && !reverse){return nil}
    action:="subscription_paid"
    query:="UPDATE rx_orders SET paid=clock_timestamp(),receipt=$1 WHERE id=$2"
    if reverse{
        query="UPDATE rx_orders SET reversed=clock_timestamp(),receipt=$1 WHERE id=$2"
        action="subscription_reversed"
    }
    if _,err:=tx.ExecContext(ctx,query,v.Receipt,v.Order);err!=nil{return err}
    if err:=billingEvent(ctx,tx,account,sponsor,v.Order,reverse);err!=nil{return err}
    if !reverse || paid {
        if err:=projectPurchases(ctx,tx,account);err!=nil{return err}
        // Paid changes govern future admissions. Existing signed leases retain their bounded expiry.
        if reverse{
            if _,err:=tx.ExecContext(ctx,"UPDATE rx_leases SET expires=now() WHERE account=$1 AND expires>now()",account);err!=nil{return err}
        }
        if sponsor!=nil{
            kind:="referral_purchase"
            if reverse{kind="referral_reversal"}
            if err:=audit(ctx,tx,account,*sponsor,kind);err!=nil{return err}
        }
    }
    if reverse{
        if _,err:=tx.ExecContext(ctx,`WITH done AS (
            UPDATE rx_refunds SET state='confirmed',closed=clock_timestamp()
            WHERE sale=$1 AND buyer=$2 AND toman=$3 AND provider||'_'||reference=$4 AND state='uncertain'
            RETURNING request_id,requester,owner_id,buyer,finance
        ) INSERT INTO rx_notices(account,event,en,fa)
          SELECT DISTINCT recipient,'refund.confirmed.'||request_id::text,'Refund confirmed.','بازپرداخت تأیید شد.'
          FROM done CROSS JOIN LATERAL unnest(ARRAY[requester,owner_id,buyer,finance]) AS recipients(recipient)
          WHERE recipient IS NOT NULL ON CONFLICT(account,event) DO NOTHING`,v.Order,account,amount,v.Receipt);err!=nil{return err}
    }
    return audit(ctx,tx,account,account,action)
 })
}

// A refund can remove the middle of a stack of extensions. Rebuild expiry
// from non-reversed purchases in settlement order, preserving gaps and the
// seat count on the last valid order. One plan day is 24 hours.
func projectPurchases(ctx context.Context,tx *sql.Tx,account int64)error{
 return rebuildPeriods(ctx,tx,account,true)
}

func rebuildPeriods(ctx context.Context,tx *sql.Tx,account int64,update bool)error{
 rows,err:=tx.QueryContext(ctx,`SELECT paid,days::bigint*86400 AS seconds,seats,months,id FROM rx_orders
     WHERE account=$1 AND paid IS NOT NULL AND reversed IS NULL
     UNION ALL SELECT earned,seconds,0,0,source FROM rx_credits WHERE account=$1 AND removed IS NULL
     ORDER BY paid,id`,account)
 if err!=nil{return err}
 defer rows.Close()
 until,seats:=time.Unix(0,0).UTC(),1
 // Preserve the complete purchased term even when settlement precedes trial expiry.
 var trialEnd time.Time
 var trialSeats int
 if e:=tx.QueryRowContext(ctx,"SELECT coalesce(stopped,ends),seats FROM rx_trial_grants WHERE account=$1",account).Scan(&trialEnd,&trialSeats);e==nil{
    until,seats=trialEnd.UTC(),trialSeats
 }else if e!=sql.ErrNoRows{return e}
 type period struct{ sale string; start,end time.Time }
 var periods []period
 for rows.Next(){
     var paid time.Time
     var seconds int64
     var months,allowance int
     var source string
     if err=rows.Scan(&paid,&seconds,&allowance,&months,&source);err!=nil{return err}
     if paid.After(until){until=paid.UTC()}
     start:=until
     if allowance!=0{seats=allowance}
     if months>0{until=addTerm(until,months)}else{until=until.Add(time.Duration(seconds)*time.Second)}
     if allowance!=0{periods=append(periods,period{source,start,until})}
 }
 if err=rows.Err();err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM rx_paid_periods WHERE account=$1",account);err!=nil{return err}
 for _,p:=range periods{
    if _,err=tx.ExecContext(ctx,"INSERT INTO rx_paid_periods(sale,account,starts,ends) VALUES($1,$2,$3,$4)",p.sale,account,p.start,p.end);err!=nil{return err}
 }
 if !update{return nil}
 _,err=tx.ExecContext(ctx,"UPDATE rx_accounts SET active_until=$1,seats=$2 WHERE id=$3",until,seats,account)
 return err
}

// Migration projects only paid, unreversed evidence. Never rewrite the
// legacy balance or infer a purchase from a plan price or a login.
func backfillPeriods(ctx context.Context,tx *sql.Tx)error{
 rows,err:=tx.QueryContext(ctx,`SELECT DISTINCT o.account FROM rx_orders o
    WHERE o.paid IS NOT NULL AND o.reversed IS NULL
    AND NOT EXISTS(SELECT FROM rx_paid_periods p WHERE p.sale=o.id) ORDER BY o.account`)
 if err!=nil{return err}
 defer rows.Close()
 var ids []int64
 for rows.Next(){
    var id int64
    if err=rows.Scan(&id);err!=nil{return err}
    ids=append(ids,id)
 }
 if err=rows.Err();err!=nil{return err}
 for _,id:=range ids{
    if _,err=tx.ExecContext(ctx,"SELECT id FROM rx_accounts WHERE id=$1 FOR UPDATE",id);err!=nil{return err}
    if err=rebuildPeriods(ctx,tx,id,false);err!=nil{return err}
 }
 return nil
}
