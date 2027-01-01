package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "time"
)

// Bind an in-person decision to the exact uninterrupted objection window.
// A restarted window, even on the same recovery, invalidates the decision.
type replacementCase struct {
    Request string
    Owner int64
    Window time.Time
}

func eligibleReplacement(ctx context.Context,tx *sql.Tx)(replacementCase,error){
    var c replacementCase
    var err error
    c.Owner,err=lockRecovery(ctx,tx)
    if err!=nil{return c,err}
    var roster string
    err=tx.QueryRowContext(ctx,`SELECT q.id::text,q.roster::text FROM rx_owner_recoveries q
        JOIN rx_accounts a ON a.id=q.owner_id WHERE q.owner_id=$1 AND q.objected IS NULL
        AND q.completed IS NULL AND NOT a.blocked AND a.role='admin'
        AND a.privileged_enrolled_at IS NOT NULL FOR UPDATE OF q,a`,c.Owner).Scan(&c.Request,&roster)
    if err!=nil{return c,err}
    if _,err=rosterMembers(ctx,tx,roster);err!=nil{return c,err}
    ready,err:=refreshRecovery(ctx,tx,c.Request)
    if err!=nil{return c,err}
    if !ready{return c,denied}
    err=tx.QueryRowContext(ctx,`SELECT window_start FROM rx_owner_recoveries
        WHERE id=$1 AND quorum_until>clock_timestamp() AND window_start+interval '48 hours'<=clock_timestamp()`,c.Request).Scan(&c.Window)
    c.Window=c.Window.UTC()
    return c,err
}

func issueReplacement(ctx context.Context,tx *sql.Tx,c replacementCase,review officerChallenge,signed []byte,actor int64)(any,error){
    current,err:=eligibleReplacement(ctx,tx)
    if err!=nil || current!=c {return nil,denied}
    // All issuers serialize on the initial owner. A second decision cannot
    // evict an active ceremony or extend its 15-minute deadline.
    if _,err=tx.ExecContext(ctx,`UPDATE rx_replacement_grants g SET closed=clock_timestamp(),session_digest=NULL,ceremony=NULL
        FROM rx_replacement_reviews r WHERE r.pairing=g.pairing AND r.owner_id=$1 AND g.closed IS NULL
        AND (g.expires<=clock_timestamp() OR r.issued+interval '15 minutes'<=clock_timestamp()
            OR r.request_id<>$2 OR r.window_start<>$3)`,c.Owner,c.Request,c.Window);err!=nil{return nil,err}
    var pairing string
    err=tx.QueryRowContext(ctx,`INSERT INTO rx_replacement_reviews
        (pairing,request_id,owner_id,officer_case,generation,window_start,challenge,assertion)
        SELECT $1,$2,$3,$4,$5,$6,$7,$8 WHERE NOT EXISTS(
            SELECT FROM rx_replacement_reviews r JOIN rx_replacement_grants g USING(pairing)
            WHERE r.request_id=$2 AND g.closed IS NULL AND g.expires>clock_timestamp() AND r.issued+interval '15 minutes'>clock_timestamp())
        AND NOT EXISTS(SELECT FROM rx_recovery_recipients WHERE request_id=$2 AND recipient=$9)
        ON CONFLICT DO NOTHING RETURNING pairing`,review.Subject,c.Request,c.Owner,review.Officer,review.Generation,
        c.Window,review.Session.Challenge,signed,actor).Scan(&pairing)
    if err==sql.ErrNoRows{return nil,audit(ctx,tx,actor,c.Owner,"replacement_issue_denied")}
    if err!=nil{return nil,err}
    if _,err=tx.ExecContext(ctx,"INSERT INTO rx_replacement_grants(pairing) VALUES($1)",pairing);err!=nil{return nil,err}
    return struct{}{},audit(ctx,tx,actor,c.Owner,"replacement_issued")
}

func replacementBinding(c replacementCase) []byte {
    data,_:=json.Marshal(c)
    return digest(string(data))
}
