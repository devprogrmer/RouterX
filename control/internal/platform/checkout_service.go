package platform

import (
    "context"
    "database/sql"
    "time"
)

// Provider limits are transport capabilities, never caller-supplied values.
// No live limits are inferred for the synthetic B03 fixtures.
type checkoutLimits struct { minMinutes, maxMinutes int }

func (s *Store) checkoutLimits(provider string) checkoutLimits {
    if t,ok:=s.gatewayConfig.transports[provider].(interface{ limits() checkoutLimits });ok{
        return t.limits()
    }
    return checkoutLimits{5,60}
}

func (l checkoutLimits) accepts(n int)bool{
    return n>=5 && n<=60 && n>=l.minMinutes && n<=l.maxMinutes
}

func (s *Store) changeCheckoutPolicy(ctx context.Context, tx *sql.Tx,p request) error {
    if _,ok:=processors[p.Provider];!ok && p.Provider!="global"{return denied}
    if p.Provider=="global" && (p.ReservationMinutes==0 || p.ContinuationMinutes==0){return denied}
    if _,err:=tx.ExecContext(ctx,`INSERT INTO rx_checkout_policy(scope,reservation_minutes,continuation_minutes)
        VALUES($1,NULLIF($2::int,0),NULLIF($3::int,0)) ON CONFLICT(scope) DO UPDATE
        SET reservation_minutes=excluded.reservation_minutes,continuation_minutes=excluded.continuation_minutes`,
        p.Provider,p.ReservationMinutes,p.ContinuationMinutes);err!=nil{return denied}
    if p.Provider=="global" && p.RetrySeconds!=0{
        if _,err:=tx.ExecContext(ctx,`UPDATE rx_checkout_policy SET retry_limit=$1,retry_seconds=$2,suggest_alternative=$3
            WHERE scope='global'`,p.RetryLimit,p.RetrySeconds,p.SuggestAlternative);err!=nil{return denied}
    }
    if p.Provider!="global" && p.FailureThreshold!=0{
        result,err:=tx.ExecContext(ctx,`UPDATE rx_gateways SET failure_threshold=$2,cooldown_seconds=$3,
            min_toman=$4,max_toman=nullif($5::bigint,0),fee_bps=$6,surface=$7,distribution=$8 WHERE provider=$1`,
            p.Provider,p.FailureThreshold,p.CooldownSeconds,p.MinToman,p.MaxToman,p.FeeBps,p.Platform,p.Channel)
        if err!=nil{return denied}
        if n,e:=result.RowsAffected();e!=nil || n!=1{return denied}
    }
    for name:=range processors{
        var r,c int
        if tx.QueryRowContext(ctx,`SELECT coalesce(o.reservation_minutes,g.reservation_minutes),
            coalesce(o.continuation_minutes,g.continuation_minutes)
            FROM rx_checkout_policy g LEFT JOIN rx_checkout_policy o ON o.scope=$1
            WHERE g.scope='global'`,name).Scan(&r,&c)!=nil{return denied}
        limits:=s.checkoutLimits(name)
        if !limits.accepts(r)||!limits.accepts(c){return denied}
    }
    return nil
}

// Preserve the existing native response. Commit the unique reservation
// before an outbound exchange. A lost reply is recovered by status only.
func (s *Store) startCheckout(ctx context.Context,raw string,p request)(string,error){
    var provider,attempt string
    err:=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        if a.Role!="player"{return denied}
        var e error
        provider,e=reserveCheckoutFor(ctx,tx,a,p.Order,p.Provider,p.Platform)
        if e!=nil || s.gateways[provider]==nil{return denied}
        var minutes int
        if tx.QueryRowContext(ctx,"SELECT attempt::text,continuation_minutes FROM rx_checkout WHERE sale=$1",p.Order).Scan(&attempt,&minutes)!=nil ||
            !s.checkoutLimits(provider).accepts(minutes){return denied}
        return nil
    })
    if err!=nil{return "",denied}
    // No merchant URL is configured. Only the hosted synthetic boundary exists.
    if s.dispatchCheckout(ctx,p.Order,"https://checkout.invalid/return/"+attempt,attempt)!=nil {
        // Do not turn ambiguity into permission to retry. The reservation is durable.
        return provider,nil
    }
    return provider,nil
}

// Only an authenticated provider can recover a missing initiation response.
// Lookup is read-only. It must never dispatch, settle or extend the attempt.
type checkoutIdentity struct {
    Provider, Order, Attempt string
    Toman int64
}

type initiationReader interface {
    lookup(context.Context, []byte, checkoutIdentity) (checkoutIdentity, string, error)
}

func (s *Store) checkoutProgress(ctx context.Context, raw string, p request) (checkoutView, error) {
    var view checkoutView
    var target checkoutIdentity
    read := func(tx *sql.Tx, a account) error {
        value, err := s.operate(ctx, tx, a, "checkout-status", p, raw)
        if err != nil { return err }
        view = value.(checkoutView)
        return nil
    }
    err := s.authorized(ctx, raw, false, func(tx *sql.Tx, a account) error {
        if err := read(tx, a); err != nil { return err }
        if view.State != "pending_verification" { return nil }
        // Reserve one poll across concurrent sessions. Never hold a database
        // transaction during provider I/O or trust a caller-supplied reference.
        err := tx.QueryRowContext(ctx, `UPDATE rx_checkout c
            SET lookup_after=clock_timestamp()+interval '30 seconds'
            FROM rx_orders o WHERE c.sale=$1 AND o.id=c.sale AND o.account=$2
            AND c.dispatched<=clock_timestamp()-interval '10 seconds'
            AND c.reference IS NULL AND o.paid IS NULL AND o.reversed IS NULL
            AND (c.lookup_after IS NULL OR c.lookup_after<=clock_timestamp())
            RETURNING c.provider,c.sale,c.attempt::text,o.toman`, p.Order, a.ID).
            Scan(&target.Provider, &target.Order, &target.Attempt, &target.Toman)
        if err == sql.ErrNoRows { return nil }
        return err
    })
    if err != nil { return checkoutView{}, denied }
    if target.Order == "" { return view, nil }
    ref:=s.lookupCheckout(ctx,target)
    if ref==""{return view,nil}
    err = s.authorized(ctx, raw, false, func(tx *sql.Tx, a account) error {
        if a.Role != "player" { return denied }
        _, err := tx.ExecContext(ctx, `UPDATE rx_checkout c SET reference=$1
            FROM rx_orders o WHERE c.sale=$2 AND c.provider=$3 AND c.attempt::text=$4
            AND o.id=c.sale AND o.account=$5 AND o.toman=$6 AND c.reference IS NULL
            AND c.dispatched IS NOT NULL AND o.paid IS NULL AND o.reversed IS NULL`,
            ref, target.Order, target.Provider, target.Attempt, a.ID, target.Toman)
        if err != nil { return denied }
        return read(tx, a)
    })
    if err != nil { return checkoutView{}, denied }
    return view, nil
}

type checkoutView struct {
    State string
    ServerTime time.Time
    Expires *time.Time
    Continuation string
}

func checkoutStatus(ctx context.Context,tx *sql.Tx,a account,sale string)(checkoutView,error){
    var v checkoutView
    if a.Role!="player"{return v,denied}
    var id string
    err:=tx.QueryRowContext(ctx,`SELECT c.attempt::text,clock_timestamp(),
        CASE WHEN c.dispatched IS NULL THEN c.reserved_until ELSE c.continue_until END,
        CASE WHEN o.reversed IS NOT NULL THEN 'reversed' WHEN o.paid IS NOT NULL THEN 'successful' WHEN c.provider_outcome IS NOT NULL THEN c.provider_outcome
            WHEN c.dispatched IS NOT NULL AND c.reference IS NULL THEN 'pending_verification'
            WHEN c.dispatched IS NULL THEN 'reserved' ELSE 'continue' END
        FROM rx_checkout c JOIN rx_orders o ON o.id=c.sale WHERE c.sale=$1 AND o.account=$2`,
        sale,a.ID).Scan(&id,&v.ServerTime,&v.Expires,&v.State)
    if err!=nil{return checkoutView{},denied}
    v.ServerTime=v.ServerTime.UTC()
    if v.State=="reserved" || v.State=="continue" {
        if v.Expires==nil || !v.Expires.After(v.ServerTime){v.State="expired"}
    }
    if v.State=="continue"{v.Continuation=id}
    return v,nil
}

func (s *Store) lookupCheckout(ctx context.Context,target checkoutIdentity)string{
    g := s.gatewayConfig
    transport := g.transports[target.Provider]
    reader, ok := transport.(initiationReader)
    if !ok || g.resolver == nil { return "" }
    probe, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    var ref string
    until, err := g.resolver.WithCredential(probe, credentialRef(target.Provider), func(key []byte) error {
        if transport.ready(probe, key) != nil { return denied }
        match, value, err := reader.lookup(probe, key, target)
        if err != nil || match != target || value == "null" || !receiptID.MatchString(value) { return denied }
        ref = value
        return nil
    })
    if err != nil || probe.Err() != nil || !until.After(time.Now()) || ref == "" { return "" }
    return ref
}

// Claim a bounded, read-only verification probe. A failed verification is not
// evidence of cancellation and never authorizes another payment initiation.
func (s *Store) ReconcilePendingCheckout(ctx context.Context)error{
    var id checkoutIdentity
    var ref string
    err:=s.db.QueryRowContext(ctx,`WITH candidate AS (
        SELECT c.sale,o.toman FROM rx_checkout c JOIN rx_orders o ON o.id=c.sale
        JOIN rx_gateways g ON g.provider=c.provider
        WHERE c.dispatched<=clock_timestamp()-interval '1 minute'
        AND o.paid IS NULL AND o.reversed IS NULL AND g.healthy_until>clock_timestamp()
        AND (c.lookup_after IS NULL OR c.lookup_after<=clock_timestamp())
        ORDER BY c.lookup_after NULLS FIRST,c.dispatched,c.sale LIMIT 1 FOR UPDATE OF c SKIP LOCKED
    ) UPDATE rx_checkout c SET lookup_after=clock_timestamp()+interval '5 minutes'
        FROM candidate x WHERE c.sale=x.sale
        RETURNING c.provider,c.sale,c.attempt::text,x.toman,coalesce(c.reference,'')`).
        Scan(&id.Provider,&id.Order,&id.Attempt,&id.Toman,&ref)
    if err==sql.ErrNoRows{return nil}
    if err!=nil{return err}
    if ref==""{
        ref=s.lookupCheckout(ctx,id)
        if ref==""{return nil}
        result,e:=s.db.ExecContext(ctx,`UPDATE rx_checkout c SET reference=$1 FROM rx_orders o
            WHERE c.sale=$2 AND c.provider=$3 AND c.attempt=$4 AND c.reference IS NULL
            AND o.id=c.sale AND o.toman=$5 AND o.paid IS NULL AND o.reversed IS NULL`,
            ref,id.Order,id.Provider,id.Attempt,id.Toman)
        if e!=nil{return e}
        if n,e:=result.RowsAffected();e!=nil || n!=1{return e}
    }
    g:=s.gatewayConfig
    transport:=g.transports[id.Provider]
    if reader,ok:=transport.(dispositionReader);ok && g.resolver!=nil{
        var state string
        until,e:=g.resolver.WithCredential(ctx,credentialRef(id.Provider),func(key []byte)error{
            if transport.ready(ctx,key)!=nil{return denied}
            match,receipt,value,e:=reader.disposition(ctx,key,id,ref)
            if e!=nil || match!=id || receipt!=ref{return denied}
            state=value
            return nil
        })
        if e==nil && until.After(time.Now()) && (state=="cancelled" || state=="failed"){
            _,e=s.db.ExecContext(ctx,`UPDATE rx_checkout c SET provider_outcome=$1
                FROM rx_orders o WHERE c.sale=$2 AND c.provider=$3 AND c.attempt=$4 AND c.reference=$5
                AND o.id=c.sale AND o.toman=$6 AND o.paid IS NULL AND o.reversed IS NULL`,
                state,id.Order,id.Provider,id.Attempt,ref,id.Toman)
            return e
        }
    }
    // PayPing needs the provider return's additional paymentRefId.
    if id.Provider=="payping"{return nil}
    return s.reconcileCheckout(ctx,id.Provider,id.Order,ref,"",false)
}

// Authenticated observations only. A negative outcome never reopens dispatch,
// and cannot prevent a verified late settlement from taking precedence.
type dispositionReader interface{
    disposition(context.Context,[]byte,checkoutIdentity,string)(checkoutIdentity,string,string,error)
}
