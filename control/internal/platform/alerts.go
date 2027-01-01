package platform

import (
    "context"
    "database/sql"
    "time"
)

// A channel receives an opaque key, a recipient account and neutral text.
// No payment command or raw financial object crosses this boundary.
type alertTransport interface {
    deliver(ctx context.Context,key string,recipient int64,en,fa string)(string,error)
}

func (s *Store) DeliverAlerts(ctx context.Context)error{
    // A crash after handoff is not evidence of non-delivery.
    if _,err:=s.db.ExecContext(ctx,`UPDATE rx_notice_delivery SET status='unknown',updated=clock_timestamp()
        WHERE status='sending' AND updated<clock_timestamp()-interval '5 minutes'`);err!=nil{return err}
    for range 20{
        var id,channel,fallback,en,fa string
        var recipient int64
        err:=s.db.QueryRowContext(ctx,`WITH next AS (
            SELECT d.id,n.account,p.en,p.fa,p.fallback FROM rx_notice_delivery d
            JOIN rx_notice_routes p ON p.revision=d.route JOIN rx_notices n ON n.id=d.notice
            WHERE d.status='queued' ORDER BY d.updated LIMIT 1 FOR UPDATE OF d SKIP LOCKED
        ) UPDATE rx_notice_delivery d SET status='sending',updated=clock_timestamp()
            FROM next WHERE d.id=next.id RETURNING d.id::text,d.channel,next.fallback,next.account,next.en,next.fa`).
            Scan(&id,&channel,&fallback,&recipient,&en,&fa)
        if err==sql.ErrNoRows{return nil}
        if err!=nil{return err}
        var allowed bool
        if err=s.db.QueryRowContext(ctx,`SELECT EXISTS(SELECT FROM rx_accounts WHERE id=$1 AND NOT blocked AND role='admin')
            OR EXISTS(SELECT FROM rx_live_refund_finance WHERE account=$1)`,recipient).Scan(&allowed);err!=nil{return err}
        outcome:="failed"
        if transport:=s.alertChannels[channel];transport!=nil && allowed{
            send,cancel:=context.WithTimeout(ctx,2*time.Second)
            status,e:=transport.deliver(send,id,recipient,en,fa)
            cancel()
            outcome="unknown"
            if e==nil && (status=="submitted" || status=="delivered" || status=="failed"){outcome=status}
        }
        if err=s.transaction(ctx,func(tx *sql.Tx)error{
            var critical bool
            if e:=tx.QueryRowContext(ctx,`UPDATE rx_notice_delivery SET status=$2,updated=clock_timestamp()
                WHERE id=$1 AND status='sending' RETURNING critical`,id,outcome).Scan(&critical);e!=nil{return e}
            if outcome!="failed" && outcome!="unknown"{return nil}
            if critical{
                // Record failure internally only. Never recurse into the broken channel.
                if _,e:=tx.ExecContext(ctx,`INSERT INTO rx_notices(account,event,en,fa)
                    SELECT id,'delivery.failure.'||$1::text,'Critical notification delivery needs review.',
                    'تحویل اعلان حیاتی نیاز به بررسی دارد.' FROM rx_accounts WHERE role='admin' AND NOT blocked
                    ON CONFLICT(account,event) DO NOTHING`,id);e!=nil{return e}
            }
            if outcome=="failed" && channel!=fallback && allowed{
                _,e:=tx.ExecContext(ctx,`UPDATE rx_notice_delivery SET channel=$2,
                    status=CASE WHEN $2='inbox' THEN 'inbox' ELSE 'queued' END,updated=clock_timestamp() WHERE id=$1`,id,fallback)
                return e
            }
            return nil
        });err!=nil{return err}
    }
    return nil
}
