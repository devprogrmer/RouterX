package platform

import (
    "context"
    "crypto/ed25519"
    "crypto/sha256"
    "database/sql"
    "time"
)

// An adapter resolves the verified destination internally. Delivery is the
// stable idempotency key across all retries, including ambiguous timeouts.
// Never pass destination data, provider errors or credentials to the panel.
type recoveryNotice struct {
    Request, Delivery, English, Persian string
    Recipient int64
}

type recoveryAdapter interface {
    Submit(context.Context, recoveryNotice) error
}

// The database lease is committed before network I/O. A crash leaves the same
// delivery ID available after backoff. Submission never advances the clock.
func (v recoveryReceiver) dispatch(ctx context.Context, s *Store, adapter recoveryAdapter) (bool,error) {
    if adapter==nil || len(v.public)!=ed25519.PublicKeySize { return false,denied }
    fingerprint:=sha256.Sum256(v.public)
    var notice recoveryNotice
    var attempt int
    err:=s.transaction(ctx,func(tx *sql.Tx)error{
        owner,err:=lockRecovery(ctx,tx)
        if err!=nil{return err}
        var roster string
        err=tx.QueryRowContext(ctx,`SELECT q.id::text,q.roster::text,p.delivery_id::text,p.recipient,n.en,n.fa
            FROM rx_owner_recoveries q JOIN rx_recovery_recipients p ON q.id=p.request_id
            JOIN rx_notices n ON n.account=p.recipient AND n.event='owner-recovery-'||q.id::text
            WHERE q.owner_id=$1 AND q.completed IS NULL AND q.objected IS NULL
              AND p.delivered IS NULL AND p.dispatch_attempts<6 AND p.next_dispatch<=clock_timestamp()
              AND (p.dispatch_key IS NULL OR p.dispatch_key=$2)
            ORDER BY p.next_dispatch,p.delivery_id LIMIT 1 FOR UPDATE OF q,p`,owner,fingerprint[:]).
            Scan(&notice.Request,&roster,&notice.Delivery,&notice.Recipient,&notice.English,&notice.Persian)
        if err!=nil{return err}
        if _,err=rosterMembers(ctx,tx,roster);err!=nil{return err}
        err=tx.QueryRowContext(ctx,`UPDATE rx_recovery_recipients SET dispatch_key=$2,
            dispatch_attempts=dispatch_attempts+1,
            next_dispatch=clock_timestamp()+interval '1 minute'*(1<<dispatch_attempts)
            WHERE delivery_id=$1 RETURNING dispatch_attempts`,notice.Delivery,fingerprint[:]).Scan(&attempt)
        if err!=nil{return err}
        if attempt==6{
            if _,err=tx.ExecContext(ctx,"INSERT INTO rx_events(subject,kind) VALUES($1,'recovery_review_required')",notice.Recipient);err!=nil{return err}
        }
        _,err=tx.ExecContext(ctx,"INSERT INTO rx_events(subject,kind) VALUES($1,'recovery_dispatch')",notice.Recipient)
        return err
    })
    if err==sql.ErrNoRows{return false,nil}
    if err!=nil{return false,err}
    send,cancel:=context.WithTimeout(ctx,10*time.Second)
    defer cancel()
    state:="submitted"
    if adapter.Submit(send,notice)!=nil { state="unconfirmed" }
    err=s.transaction(ctx,func(tx *sql.Tx)error{
        result,err:=tx.ExecContext(ctx,`UPDATE rx_recovery_recipients SET dispatch_state=$3
            WHERE delivery_id=$1 AND dispatch_attempts=$2 AND delivered IS NULL`,notice.Delivery,attempt,state)
        if err!=nil{return err}
        n,err:=result.RowsAffected()
        if err!=nil || n==0{return err}

        _,err=tx.ExecContext(ctx,"INSERT INTO rx_events(subject,kind) VALUES($1,$2)",notice.Recipient,"recovery_"+state)
        return err
    })
    return true,err
}
