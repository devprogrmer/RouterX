package platform

import (
    "context"
    "database/sql"
    "strconv"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

// Every decision refers to the entire signed candidate, including its
// predecessor, expiry, rules, title revision and offline evidence hashes.
// Serialize changes against publication using the same authority lock.
func (s *Store) decideTitle(ctx context.Context,session string,raw []byte,game string,approve bool) error {
    v:=s.issuer
    if v==nil || game=="" { return denied }
    return s.authorized(ctx,session,false,func(tx *sql.Tx,a account) error {
        role,err:=deskScope(ctx,tx,a,session)
        if err!=nil || role!="catalog-review" {return denied}
        next,err:=catalog.Inspect(raw,v.root)
        if err!=nil || next.Library==nil || next.Expires<=time.Now().Unix(){return denied}
        var current []byte
        var revision int64
        if tx.QueryRowContext(ctx,"SELECT revision,policy FROM rx_catalog WHERE authority=$1 FOR UPDATE",[]byte(v.root)).Scan(&revision,&current)!=nil{return denied}
        old,err:=catalog.Inspect(current,v.root)
        if err!=nil || old.Version!=uint64(revision) || !catalog.Successor(old,current,next){return denied}
        candidate:=catalog.Fingerprint(raw)
        for _,t:=range next.Library.Titles {
            if t.Game!=game { continue }
            result,e:=tx.ExecContext(ctx,`INSERT INTO rx_title_decisions
                (authority,policy_digest,game,revision,actor,grant_id,grant_until,approved)
                SELECT $1,$2,$3,$4,$5,grant_id,until_at,$6 FROM rx_staff
                WHERE session_digest=$7 AND scope='catalog-review' AND until_at>clock_timestamp()
                AND $8::timestamptz>clock_timestamp()`,[]byte(v.root),candidate[:],game,int64(t.Revision),a.ID,approve,digest(session),time.Unix(next.Expires,0))
            if e!=nil {return e}
            if n,e:=result.RowsAffected();e!=nil || n!=1 {return denied}
            action:="admin-catalog-withdraw"
            if approve {action="admin-catalog-approve"}
            return logOperation(ctx,tx,a.ID,action,request{Reason:"signed-title"},game+"/"+strconv.FormatUint(next.Version,10))
        }
        return denied
    })
}

// Select the most recent decision BEFORE filtering grants. An expired
// reviewer or a withdrawal must never reactivate a superseded approval.
func titleApprovals(ctx context.Context,tx *sql.Tx,authority,raw []byte,publisher int64)(map[string]bool,error){
    candidate:=catalog.Fingerprint(raw)
    rows,err:=tx.QueryContext(ctx,`WITH latest AS (
        SELECT DISTINCT ON (game) game,actor,approved,grant_id,grant_until
        FROM rx_title_decisions WHERE authority=$1 AND policy_digest=$2 ORDER BY game,id DESC)
        SELECT d.game FROM latest d JOIN rx_staff g ON g.grant_id=d.grant_id
        JOIN rx_sessions s ON s.digest=g.session_digest AND s.account=d.actor
        JOIN rx_accounts a ON a.id=d.actor
        WHERE d.approved AND d.actor<>$3 AND NOT a.blocked AND a.role='player'
        AND g.scope='catalog-review' AND g.until_at=d.grant_until AND g.until_at>clock_timestamp()
        AND s.expires>clock_timestamp() FOR SHARE OF g,s,a`,authority,candidate[:],publisher)
    if err!=nil {return nil,err}
    defer rows.Close()
    approved:=map[string]bool{}
    for rows.Next(){
        var game string
        if err=rows.Scan(&game);err!=nil {return nil,err}
        approved[game]=true
    }
    return approved,rows.Err()
}
