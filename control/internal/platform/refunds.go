package platform

import (
    "context"
    "database/sql"
    "time"
)

// Select the original receipt and policy in one statement. The request ID
// identifies this snapshot, never a mutable order supplied by the browser.
func submitRefund(ctx context.Context,tx *sql.Tx,a account,p request)(string,error){
    switch p.RefundReason{case "duplicate","service","purchase_error","customer_request":default:return "",denied}
    var id string
    e:=tx.QueryRowContext(ctx,`WITH policy AS (
        SELECT * FROM rx_refund_policy ORDER BY revision DESC LIMIT 1
    ), source AS (
        SELECT c.sale,o.account,c.provider,c.reference,o.toman,r.revision,
            r.high_toman=0 OR r.daily_toman=0 OR r.monthly_toman=0 OR o.toman>=r.high_toman AS sensitive,
            r.sensitive_minutes,r.normal_minutes,statement_timestamp() AS created
        FROM rx_checkout c JOIN rx_orders o ON o.id=c.sale CROSS JOIN policy r
        WHERE c.sale=$1 AND o.account<>$2 AND o.paid IS NOT NULL AND o.reversed IS NULL
        AND (NOT $4::boolean OR (r.single_owner AND o.toman<r.high_toman AND o.toman<=r.transaction_toman
             AND r.daily_toman>0 AND r.monthly_toman>0 AND r.daily_count>0 AND r.monthly_count>0))
        AND c.provider IN ('zarinpal','nextpay') AND c.reversal_dispatched IS NULL
        AND o.receipt=c.provider||'_'||c.reference AND o.toman=$3
        FOR UPDATE OF o,c
    ) INSERT INTO rx_refunds(sale,buyer,provider,reference,toman,policy,sensitive,requester,requested,expires,state,refund_reason)
        SELECT sale,account,provider,reference,toman,revision,sensitive,$2,created,
        created+make_interval(mins=>CASE WHEN sensitive THEN sensitive_minutes ELSE normal_minutes END),'review',$5
        FROM source RETURNING request_id::text`,p.Order,a.ID,p.Toman,a.Role=="admin",p.RefundReason).Scan(&id)
    if e!=nil{return "",denied}
    return id,notice(ctx,tx,a.ID,"refund.submitted."+id,"Refund submitted for independent review.","درخواست بازپرداخت برای بررسی مستقل ثبت شد.")
}

// A separate, bounded sweep never touches a dispatched provider operation.
func (s *Store) ExpireRefunds(ctx context.Context)error{
    return s.transaction(ctx,func(tx *sql.Tx)error{
        // A lost authority or expired permission requires a new review.

        if _,e:=tx.ExecContext(ctx,`SELECT rx_critical_alert('refund.unknown',request_id::text,
            'A refund needs reconciliation. Do not resend.','نتیجه بازپرداخت نامشخص است. دوباره ارسال نکنید.')
            FROM rx_refunds r WHERE state='uncertain' AND dispatched<statement_timestamp()-interval '10 seconds'
            AND NOT EXISTS(SELECT FROM rx_notices WHERE event='critical.refund.unknown.'||r.request_id::text)
            ORDER BY dispatched LIMIT 100`);e!=nil{return e}
        _,e:=tx.ExecContext(ctx,`WITH invalid AS (
            SELECT r.request_id FROM rx_refunds r WHERE r.state IN ('finance','approved')
            AND r.expires>statement_timestamp() AND (
                (NOT r.solo AND NOT EXISTS(SELECT FROM rx_live_refund_finance f WHERE f.grant_id=r.finance_grant AND f.account=r.finance))
                OR (r.state='approved' AND (r.approved+interval '15 minutes'<=statement_timestamp()
                    OR NOT EXISTS(SELECT FROM rx_sessions s JOIN rx_accounts a ON a.id=s.account
                        JOIN rx_privileged_keys k ON k.account=a.id AND k.credential_id=s.verified_key
                        WHERE s.public_id=r.owner_session AND a.id=r.owner_id AND a.role='admin'
                        AND NOT a.blocked AND k.revoked IS NULL AND s.expires>clock_timestamp()
                        AND s.verified_at IS NOT NULL AND s.privileged_challenge IS NULL))))
            LIMIT 200 FOR UPDATE SKIP LOCKED
        ), reset AS (
            UPDATE rx_refunds r SET state='review',solo=false,finance=NULL,finance_grant=NULL,owner_id=NULL,
                owner_session=NULL,approved=NULL,day_release=NULL,month_release=NULL
            FROM invalid i WHERE r.request_id=i.request_id RETURNING r.request_id,r.requester
        ) INSERT INTO rx_notices(account,event,en,fa)
          SELECT requester,'refund.reset.'||request_id::text||'.'||txid_current()::text,
          'Refund authorization lapsed. Fresh review is required.','مجوز بازپرداخت باطل شد. بررسی دوباره لازم است.' FROM reset`)
        if e!=nil{return e}
        _,e=tx.ExecContext(ctx,`WITH due AS (
            SELECT request_id FROM rx_refunds WHERE closed IS NULL AND dispatched IS NULL
            AND expires<=statement_timestamp() ORDER BY expires LIMIT 200 FOR UPDATE SKIP LOCKED
        ), ended AS (
            UPDATE rx_refunds r SET state='expired',closed=statement_timestamp()
            FROM due WHERE r.request_id=due.request_id RETURNING r.request_id,r.requester,r.finance,r.owner_id
        ) INSERT INTO rx_notices(account,event,en,fa)
            SELECT DISTINCT recipient,'refund.expired.'||request_id::text,
            'The refund request expired without dispatch.','درخواست بازپرداخت پیش از ارسال منقضی شد.'
            FROM ended CROSS JOIN LATERAL unnest(ARRAY[requester,finance,owner_id]) AS recipients(recipient)
            WHERE recipient IS NOT NULL ON CONFLICT(account,event) DO NOTHING`)
        return e
    })
}

// Finance approval is bound to the specific grant, not just an account
// which could later receive another grant with the same name.
func financeRefund(ctx context.Context,tx *sql.Tx,a account,p request,raw string)error{
    var requester int64
    e:=tx.QueryRowContext(ctx,`UPDATE rx_refunds r SET finance=$1,finance_grant=g.grant_id,state='finance'
        FROM rx_staff g,rx_orders o,rx_checkout c
        WHERE r.request_id=$2 AND r.sale=$3 AND r.toman=$4 AND r.provider=$5
        AND g.session_digest=$6 AND g.scope='billing' AND g.until_at>clock_timestamp()
        AND r.buyer<>$1 AND r.state='review' AND r.expires>clock_timestamp()
        AND o.id=r.sale AND o.account=r.buyer AND o.toman=r.toman AND o.paid IS NOT NULL AND o.reversed IS NULL
        AND c.sale=r.sale AND c.provider=r.provider AND c.reference=r.reference AND c.reversal_dispatched IS NULL
        AND o.receipt=r.provider||'_'||r.reference RETURNING r.requester`,
        a.ID,p.RequestKey,p.Order,p.Toman,p.Provider,digest(raw)).Scan(&requester)
    if e!=nil{return denied}
    return notice(ctx,tx,requester,"refund.finance."+p.RequestKey,"Finance reviewed the refund. Owner approval is required.","بررسی مالی انجام شد. تأیید مالک لازم است.")
}

type refundCapacity struct {
    DayUsed,MonthUsed,DayCount,MonthCount int64
    DayLimit,MonthLimit,DayMax,MonthMax,PerSale int64
    DayEnd,MonthEnd time.Time
    DayRelease,MonthRelease *time.Time
}

// Serialize reservations across all policies. A confirmed refund counts until
// both its original and the currently evaluated period have ended. Unresolved
// operations count regardless of date. All queries use the database clock.
func capacity(ctx context.Context,tx *sql.Tx,policy int64,lock bool)(refundCapacity,error){
    var c refundCapacity
    var clock financialClock
    var at time.Time
    if lock{
        var guard int
        if e:=tx.QueryRowContext(ctx,"SELECT revision FROM rx_refund_policy WHERE revision=0 FOR UPDATE").Scan(&guard);e!=nil{return c,e}
    }
    if e:=tx.QueryRowContext(ctx,`SELECT calendar_name,zone_name,start_minute,transaction_toman,daily_toman,
        monthly_toman,daily_count,monthly_count,clock_timestamp() FROM rx_refund_policy WHERE revision=$1`,policy).
        Scan(&clock.Calendar,&clock.Zone,&clock.StartMinute,&c.PerSale,&c.DayLimit,&c.MonthLimit,&c.DayMax,&c.MonthMax,&at);e!=nil{return c,e}
    w,e:=clock.window(at)
    if e!=nil{return c,e}
    c.DayEnd,c.MonthEnd=w.NextDay,w.NextMonth
    e=tx.QueryRowContext(ctx,`WITH counted AS (
        SELECT toman,state,closed,day_release,month_release,state<>'confirmed' OR day_release>$1 OR closed>=$2 AS today,
        state<>'confirmed' OR month_release>$1 OR closed>=$3 AS this_month
        FROM rx_refunds WHERE state IN ('approved','uncertain','confirmed')
    ) SELECT coalesce(sum(toman) FILTER(WHERE today),0),coalesce(sum(toman) FILTER(WHERE this_month),0),
        count(*) FILTER(WHERE today),count(*) FILTER(WHERE this_month),
        min(greatest(day_release,CASE WHEN closed>=$2 THEN $4::timestamptz END)) FILTER(WHERE today AND state='confirmed'),
        min(greatest(month_release,CASE WHEN closed>=$3 THEN $5::timestamptz END)) FILTER(WHERE this_month AND state='confirmed')
        FROM counted`,at,w.Day,w.Month,w.NextDay,w.NextMonth).
        Scan(&c.DayUsed,&c.MonthUsed,&c.DayCount,&c.MonthCount,&c.DayRelease,&c.MonthRelease)
    return c,e
}

func (c refundCapacity) accepts(amount int64)bool{
    return amount>0 && amount<=c.PerSale && amount<=c.DayLimit-c.DayUsed && amount<=c.MonthLimit-c.MonthUsed &&
        c.DayCount<c.DayMax && c.MonthCount<c.MonthMax
}

func authorizeRefund(ctx context.Context,tx *sql.Tx,a account,p request,raw string)error{
    return authorizeRefundMode(ctx,tx,a,p,raw,false)
}

func authorizeRefundMode(ctx context.Context,tx *sql.Tx,a account,p request,raw string,solo bool)error{
    if a.Role!="admin"{return denied}
    var policy int64
    stage:="finance"
    if solo{stage="review"}
    if tx.QueryRowContext(ctx,"SELECT policy FROM rx_refunds WHERE request_id=$1 AND state=$2",p.RequestKey,stage).Scan(&policy)!=nil{return denied}
    c,e:=capacity(ctx,tx,policy,true)
    if e!=nil || !c.accepts(p.Toman){return denied}
    if solo{
        // Global aggregation includes other buyers, providers and policies.
        // Keep both rolling and civil day bounds against split requests.
        var allowed bool
        e=tx.QueryRowContext(ctx,`SELECT single_owner AND transaction_toman>0 AND high_toman>$2::bigint
          AND $3::bigint<high_toman-$2 AND high_toman-$2>(
            SELECT coalesce(sum(toman),0) FROM rx_refunds
            WHERE state IN ('approved','uncertain') OR (state='confirmed' AND closed>clock_timestamp()-interval '24 hours'))
          FROM rx_refund_policy WHERE revision=$1`,policy,p.Toman,c.DayUsed).Scan(&allowed)
        if e!=nil || !allowed{return denied}
    }
    var requester int64
    e=tx.QueryRowContext(ctx,`UPDATE rx_refunds r SET solo=$10,owner_id=$1,owner_session=s.public_id,approved=clock_timestamp(),
        state='approved',day_release=$7,month_release=$8
        FROM rx_sessions s,rx_orders o,rx_checkout c
        WHERE r.request_id=$2 AND r.sale=$3 AND r.toman=$4 AND r.provider=$5 AND s.digest=$6
        AND s.account=$1 AND s.expires>clock_timestamp() AND r.state=$11 AND r.expires>clock_timestamp()
        AND r.policy=$9 AND r.buyer<>$1
        AND o.id=r.sale AND o.account=r.buyer AND o.toman=r.toman AND o.paid IS NOT NULL AND o.reversed IS NULL
        AND c.sale=r.sale AND c.provider=r.provider AND c.reference=r.reference AND c.reversal_dispatched IS NULL
        AND o.receipt=r.provider||'_'||r.reference AND clock_timestamp()<least($7::timestamptz,$8::timestamptz)
        AND (($10::boolean AND NOT r.sensitive AND r.finance IS NULL)
          OR (NOT $10 AND r.finance<>$1 AND r.requester<>$1 AND EXISTS(
            SELECT FROM rx_live_refund_finance f WHERE f.grant_id=r.finance_grant AND f.account=r.finance)))
        RETURNING r.requester`,a.ID,p.RequestKey,p.Order,p.Toman,p.Provider,digest(raw),c.DayEnd,c.MonthEnd,policy,solo,stage).Scan(&requester)
    if e!=nil{return denied}
    if c.DayUsed+p.Toman>=c.DayLimit || c.MonthUsed+p.Toman>=c.MonthLimit || c.DayCount+1>=c.DayMax || c.MonthCount+1>=c.MonthMax{
        if _,e=tx.ExecContext(ctx,`SELECT rx_critical_alert('refund.limit',$1,'A refund limit was reached.','سقف بازپرداخت تکمیل شد.')`,p.RequestKey);e!=nil{return e}
    }
    return notice(ctx,tx,requester,"refund.approved."+p.RequestKey,"Owner approved. Dispatch permission lasts at most 15 minutes.","مالک تأیید کرد. مهلت ارسال حداکثر ۱۵ دقیقه است.")
}

// Called only in the owner transaction. The one-use dispatch claim, operation
// journal and uncertainty marker commit together before the provider call.
func (s *Store) claimRefund(ctx context.Context,tx *sql.Tx,a account,p request,raw string)(checkout,error){
    var c checkout
    if a.Role!="admin" || s.gateways[p.Provider]==nil{return c,denied}
    var grant int64
    var solo bool
    e:=tx.QueryRowContext(ctx,"SELECT solo FROM rx_refunds WHERE request_id=$1 AND state='approved' FOR UPDATE",p.RequestKey).Scan(&solo)
    if e==nil && !solo{
        e=tx.QueryRowContext(ctx,`SELECT f.grant_id FROM rx_live_refund_finance f JOIN rx_refunds r
            ON r.finance_grant=f.grant_id AND r.finance=f.account WHERE r.request_id=$1 FOR SHARE OF f`,p.RequestKey).Scan(&grant)
    }
    if e!=nil{return c,denied}
    e=tx.QueryRowContext(ctx,`SELECT r.sale,r.provider,r.reference,r.toman
        FROM rx_refunds r JOIN rx_checkout c ON c.sale=r.sale JOIN rx_orders o ON o.id=r.sale
        JOIN rx_gateways g ON g.provider=r.provider JOIN rx_sessions s ON s.public_id=r.owner_session
        JOIN rx_privileged_keys k ON k.account=s.account AND k.credential_id=s.verified_key
        WHERE r.request_id=$1 AND r.sale=$2 AND r.provider=$3 AND r.toman=$4 AND r.owner_id=$5
        AND s.digest=$6 AND s.account=$5 AND s.verified_at IS NOT NULL AND s.privileged_challenge IS NULL
        AND s.expires>clock_timestamp() AND k.revoked IS NULL AND ((r.solo AND $7::bigint=0) OR r.finance_grant=$7) AND r.state='approved'
        AND c.provider=r.provider AND c.reference=r.reference AND c.reversal_dispatched IS NULL
        AND o.account=r.buyer AND o.toman=r.toman AND o.paid IS NOT NULL AND o.reversed IS NULL
        AND o.receipt=r.provider||'_'||r.reference AND g.enabled AND g.healthy_until>clock_timestamp()
        FOR UPDATE OF r,c,o FOR SHARE OF g,s,k`,p.RequestKey,p.Order,p.Provider,p.Toman,a.ID,digest(raw),grant).
        Scan(&c.Order,&c.Provider,&c.Reference,&c.Toman)
    if e!=nil{return c,denied}
    var claimed string
    e=tx.QueryRowContext(ctx,`WITH claimed AS (
        UPDATE rx_refunds SET dispatched=clock_timestamp(),state='uncertain'
        WHERE request_id=$1 AND state='approved' AND expires>clock_timestamp()
        AND approved+interval '15 minutes'>clock_timestamp()
        AND (solo OR EXISTS(SELECT FROM rx_live_refund_finance WHERE grant_id=$2))
        AND EXISTS(SELECT FROM rx_sessions WHERE digest=$3 AND expires>clock_timestamp())
        RETURNING sale,dispatched
    ) UPDATE rx_checkout c SET reversal_dispatched=r.dispatched FROM claimed r
        WHERE c.sale=r.sale AND c.reversal_dispatched IS NULL RETURNING c.sale`,p.RequestKey,grant,digest(raw)).Scan(&claimed)
    if e!=nil{return c,denied}
    return c,nil
}

func (s *Store) sendClaimedRefund(ctx context.Context,c checkout)string{
    adapter,ok:=processors[c.Provider]
    if !ok{return "uncertain"}
    path,p:=adapter.verify(c,"",true)
    if path=="" || p==nil{return "uncertain"}
    m,e:=callProvider(ctx,s.gateways[c.Provider],path,p,200)
    if e!=nil || !adapter.settled(c,m,true){return "uncertain"}
    if s.applyPayment(ctx,Settlement{c.Order,c.Provider+"_"+c.Reference,c.Toman},true)!=nil{return "uncertain"}
    return "confirmed"
}
