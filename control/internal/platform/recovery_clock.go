package platform

import (
    "context"
    "database/sql"
    "sort"
    "time"
)

const objectionDuration=48*time.Hour
const voteDuration=7*24*time.Hour

type recoveryRecipient struct{
    ID int64
    Delivered,Approved,Withdrawn sql.NullTime
}
type recoveryClock struct{
    Started,Until sql.NullTime
}

// Time is sampled from PostgreSQL after locking the request. A new approval
// cannot bridge a lapse in the previous quorum, even between worker ticks.
func (c recoveryClock) advance(now time.Time,owner int64,people []recoveryRecipient)(recoveryClock,bool){
    if len(people)!=4{return recoveryClock{},false}
    seen:=map[int64]bool{}
    var deadlines []time.Time
    for _,p:=range people{
        if p.ID<=0 || seen[p.ID] || !p.Delivered.Valid || p.Delivered.Time.After(now){return recoveryClock{},false}
        seen[p.ID]=true
        if p.ID==owner || !p.Approved.Valid || p.Withdrawn.Valid || p.Approved.Time.After(now){continue}
        until:=p.Approved.Time.Add(voteDuration)
        if until.After(now){deadlines=append(deadlines,until)}
    }
    if !seen[owner] || len(deadlines)<2{return recoveryClock{},false}
    sort.Slice(deadlines,func(i,j int)bool{return deadlines[i].After(deadlines[j])})
    if !c.Started.Valid || !c.Until.Valid || !c.Until.Time.After(now) || c.Started.Time.After(now){
        if !deadlines[1].After(now.Add(objectionDuration)){return recoveryClock{},false}
        c.Started=sql.NullTime{Time:now,Valid:true}
    }
    c.Until=sql.NullTime{Time:deadlines[1],Valid:true}
    return c,!now.Before(c.Started.Time.Add(objectionDuration))
}

func refreshRecovery(ctx context.Context,tx *sql.Tx,id string)(bool,error){
    var owner int64
    var c recoveryClock
    e:=tx.QueryRowContext(ctx,`SELECT q.owner_id,q.window_start,q.quorum_until FROM rx_owner_recoveries q
        JOIN rx_trustee_rosters r ON r.id=q.roster AND r.owner_id=q.owner_id
        WHERE q.id=$1 AND q.objected IS NULL AND q.completed IS NULL AND r.active_at IS NOT NULL AND r.retired IS NULL
        FOR UPDATE OF q,r`,id).Scan(&owner,&c.Started,&c.Until)
    if e!=nil{return false,e}
    var now time.Time
    if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return false,e}
    rows,e:=tx.QueryContext(ctx,`SELECT p.recipient,CASE WHEN p.receipt_id IS NOT NULL AND octet_length(p.receipt_key)=32
        AND octet_length(p.receipt_signature)=64 THEN p.delivered END,p.approved,p.withdrawn FROM rx_recovery_recipients p
        JOIN rx_owner_recoveries q ON q.id=p.request_id JOIN rx_trustee_rosters r ON r.id=q.roster
        JOIN rx_accounts a ON a.id=p.recipient
        WHERE p.request_id=$1 AND NOT a.blocked AND (p.recipient=q.owner_id OR (a.role='player'
        AND a.privileged_enrolled_at IS NULL AND EXISTS(SELECT FROM rx_identity_cases c
        WHERE c.case_id IN(r.first_case,r.second_case,r.third_case) AND c.account=a.id AND c.revoked IS NULL
            AND NOT EXISTS(SELECT FROM rx_identity_officers o WHERE o.case_id=c.case_id AND o.status<>'revoked'))))`,id)
    if e!=nil{return false,e}
    defer rows.Close()
    var people []recoveryRecipient
    for rows.Next(){
        var p recoveryRecipient
        if e=rows.Scan(&p.ID,&p.Delivered,&p.Approved,&p.Withdrawn);e!=nil{return false,e}
        people=append(people,p)
    }
    if e=rows.Err();e!=nil{return false,e}
    next,ready:=c.advance(now,owner,people)
    if _,e=tx.ExecContext(ctx,"UPDATE rx_owner_recoveries SET window_start=$1,quorum_until=$2 WHERE id=$3",next.Started,next.Until,id);e!=nil{return false,e}
    if c.Started.Valid!=next.Started.Valid || !c.Started.Time.Equal(next.Started.Time){
        event:="recovery_quorum_lost"
        if next.Started.Valid{event="recovery_objection_open"}
        if e=audit(ctx,tx,owner,owner,event);e!=nil{return false,e}
    }
    return ready,nil
}
