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
        provider,e=reserveCheckout(ctx,tx,a,p.Order,p.Provider)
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
        CASE WHEN o.reversed IS NOT NULL THEN 'reversed' WHEN o.paid IS NOT NULL THEN 'successful'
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
