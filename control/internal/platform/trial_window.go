package platform

import (
    "context"
    "database/sql"
)

// A worker may forward only up to its absolute ceiling. Restarting the
// relay creates a new incarnation. Never release a hold on timeout alone:
// the old process could still have transferred the outstanding bytes.
func trialWindow(ctx context.Context, tx *sql.Tx, account int64, worker []byte, consumed, requested int64, final bool) (int64,error) {
    if len(worker)!=32 || consumed<0 || requested<consumed || requested>9000000000000000 {return 0,denied}
    var limit,used,held int64
    var live bool
    err:=tx.QueryRowContext(ctx,`SELECT quota_bytes,used_bytes,held_bytes,
        starts<=statement_timestamp() AND coalesce(stopped,ends)>statement_timestamp()
        FROM rx_trial_grants WHERE account=$1 FOR UPDATE`,account).Scan(&limit,&used,&held,&live)
    if err!=nil{return 0,err}
    var previous,ceiling int64
    var closed bool
    err=tx.QueryRowContext(ctx,`SELECT consumed,ceiling,closed FROM rx_trial_windows
        WHERE account=$1 AND worker=$2`,account,worker).Scan(&previous,&ceiling,&closed)
    if err==sql.ErrNoRows {
        if !live || final || consumed!=0 || requested==0{return 0,denied}
    }else if err!=nil{return 0,err}
    if closed {
        if final && consumed==previous{return previous,nil}
        return 0,denied
    }
    if consumed>ceiling || consumed<previous || (!live && !final){return 0,denied}
    next:=ceiling
    if final {
        next=consumed
    }else if requested>ceiling{
        available:=requested-ceiling
        if limit>0{available=min(available,limit-used-held)}
        if available<0{return 0,denied}
        next+=available
    }
    if next==0{return 0,nil}
    delta:=consumed-previous
    _,err=tx.ExecContext(ctx,`UPDATE rx_trial_grants SET used_bytes=used_bytes+$2,
        held_bytes=held_bytes+$3 WHERE account=$1`,account,delta,next-ceiling-delta)
    if err!=nil{return 0,err}
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_trial_windows(account,worker,consumed,ceiling,closed)
        VALUES($1,$2,$3,$4,$5) ON CONFLICT(account,worker) DO UPDATE SET
        consumed=excluded.consumed,ceiling=excluded.ceiling,closed=excluded.closed`,account,worker,consumed,next,final)
    return next,err
}
