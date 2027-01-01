package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "net/http"
    "strings"
    "time"

    wa "github.com/go-webauthn/webauthn/webauthn"
)

type recoveryOutcome struct{
    Opened,Closed time.Time
    Objected bool
}

func rosterIDs(raw string)bool{
    parts:=strings.Split(raw,",")
    if len(parts)!=3{return false}
    unique:=map[string]bool{}
    for _,id:=range parts{
        if !checkoutAttempt.MatchString(id)||unique[id]{return false}
        unique[id]=true
    }
    return true
}

// Serialize roster transitions, recovery creation and objections in the same
// order. This authority belongs to the sole bootstrapped owner.
func lockRecovery(ctx context.Context,tx *sql.Tx)(int64,error){
    var owner int64
    e:=tx.QueryRowContext(ctx,"SELECT account FROM rx_initial_owner FOR UPDATE").Scan(&owner)
    return owner,e
}

func rosterMembers(ctx context.Context,tx *sql.Tx,id string)([]int64,error){
    rows,e:=tx.QueryContext(ctx,`SELECT c.account FROM rx_trustee_rosters r JOIN rx_identity_cases c
        ON c.case_id IN(r.first_case,r.second_case,r.third_case)
        JOIN rx_accounts a ON a.id=c.account WHERE r.id=$1 AND c.revoked IS NULL AND c.account<>r.owner_id
        AND a.role='player' AND NOT a.blocked AND a.privileged_enrolled_at IS NULL
        AND NOT EXISTS(SELECT FROM rx_identity_officers o WHERE o.case_id=c.case_id AND o.status<>'revoked')
        ORDER BY c.account FOR SHARE OF c`,id)
    if e!=nil{return nil,e}
    defer rows.Close()
    var members []int64
    for rows.Next(){
        var m int64
        if e=rows.Scan(&m);e!=nil{return nil,e}
        members=append(members,m)
    }
    if e=rows.Err();e!=nil{return nil,e}
    if len(members)!=3{return nil,denied}
    return members,nil
}

func proposeRoster(ctx context.Context,tx *sql.Tx,a account,target string)(any,error){
    owner,e:=lockRecovery(ctx,tx)
    if e!=nil || a.ID!=owner || a.Role!="admin" || !rosterIDs(target){return nil,denied}
    parts:=strings.Split(target,",")
    var id string
    e=tx.QueryRowContext(ctx,`INSERT INTO rx_trustee_rosters(owner_id,first_case,second_case,third_case)
        SELECT $1,$2,$3,$4 WHERE NOT EXISTS(SELECT FROM rx_owner_recoveries WHERE owner_id=$1
        AND completed IS NULL AND objected IS NULL) ON CONFLICT DO NOTHING RETURNING id::text`,owner,parts[0],parts[1],parts[2]).Scan(&id)
    if e!=nil{return nil,denied}
    if _,e=rosterMembers(ctx,tx,id);e!=nil{return nil,e}
    _,e=tx.ExecContext(ctx,`INSERT INTO rx_notices(account,event,en,fa)
        SELECT DISTINCT account,$2,'A trustee change is pending for seven days.','تغییر امین‌ها پس از هفت روز اعمال می‌شود.'
        FROM (SELECT $1::bigint AS account UNION SELECT c.account FROM rx_trustee_rosters r
        JOIN rx_identity_cases c ON c.case_id IN(r.first_case,r.second_case,r.third_case)
        WHERE r.owner_id=$1 AND r.retired IS NULL) people ON CONFLICT DO NOTHING`,owner,"roster-"+id)
    if e!=nil{return nil,e}
    return map[string]string{"ID":id},audit(ctx,tx,owner,owner,"trustees_proposed")
}

func currentRoster(ctx context.Context,tx *sql.Tx,owner int64)(string,error){
    var id string
    e:=tx.QueryRowContext(ctx,`SELECT id::text FROM rx_trustee_rosters WHERE owner_id=$1 AND retired IS NULL
        AND active_at IS NULL AND proposed+interval '168 hours'<=clock_timestamp()
        AND NOT EXISTS(SELECT FROM rx_owner_recoveries WHERE owner_id=$1 AND completed IS NULL AND objected IS NULL)
        FOR UPDATE`,owner).Scan(&id)
    if e==nil{
        if _,e=rosterMembers(ctx,tx,id);e!=nil{return "",e}
        if _,e=tx.ExecContext(ctx,"UPDATE rx_trustee_rosters SET retired=clock_timestamp() WHERE owner_id=$1 AND active_at IS NOT NULL AND retired IS NULL",owner);e!=nil{return "",e}
        if _,e=tx.ExecContext(ctx,"UPDATE rx_trustee_rosters SET active_at=clock_timestamp() WHERE id=$1",id);e!=nil{return "",e}
        if e=audit(ctx,tx,owner,owner,"trustees_activated");e!=nil{return "",e}
        return id,nil
    }
    if e!=sql.ErrNoRows{return "",e}
    e=tx.QueryRowContext(ctx,"SELECT id::text FROM rx_trustee_rosters WHERE owner_id=$1 AND active_at IS NOT NULL AND retired IS NULL",owner).Scan(&id)
    return id,e
}

func startRecovery(ctx context.Context,tx *sql.Tx,owner,actor int64,roster string)(any,error){
    members,e:=rosterMembers(ctx,tx,roster)
    if e!=nil{return nil,e}
    allowed:=false
    for _,m:=range members{if m==actor{allowed=true}}
    if !allowed || owner==actor{return nil,denied}
    var id string
    e=tx.QueryRowContext(ctx,`INSERT INTO rx_owner_recoveries(owner_id,roster,initiator)
        SELECT owner_id,id,$3 FROM rx_trustee_rosters WHERE id=$1 AND owner_id=$2 AND retired IS NULL AND active_at IS NOT NULL
        ON CONFLICT DO NOTHING RETURNING id::text`,roster,owner,actor).Scan(&id)
    if e==sql.ErrNoRows{return nil,audit(ctx,tx,actor,owner,"recovery_duplicate")}
    if e!=nil{return nil,e}
    for _,recipient:=range append(members,owner){
        if _,e=tx.ExecContext(ctx,"INSERT INTO rx_recovery_recipients(request_id,recipient) VALUES($1,$2)",id,recipient);e!=nil{return nil,e}
        if e=notice(ctx,tx,recipient,"owner-recovery-"+id,"Owner recovery requested. Review immediately and object if unexpected.","بازیابی مالک درخواست شد. فوراً بررسی کنید و در صورت مغایرت اعتراض کنید.");e!=nil{return nil,e}
    }
    return map[string]string{"ID":id},audit(ctx,tx,actor,owner,"recovery_requested")
}

func trusteeDecision(ctx context.Context,tx *sql.Tx,owner,actor int64,id,action string)(any,error){
    var roster string
    e:=tx.QueryRowContext(ctx,`SELECT q.roster::text FROM rx_owner_recoveries q JOIN rx_recovery_recipients p
        ON p.request_id=q.id WHERE q.id=$1 AND q.owner_id=$2 AND p.recipient=$3 AND q.objected IS NULL
        AND q.completed IS NULL FOR UPDATE OF q`,id,owner,actor).Scan(&roster)
    if e!=nil{return nil,audit(ctx,tx,actor,owner,"recovery_decision_denied")}
    if action=="recovery-object"{
        _,e=tx.ExecContext(ctx,"UPDATE rx_owner_recoveries SET objected=clock_timestamp() WHERE id=$1",id)
        if e!=nil{return nil,e}
        if _,e=tx.ExecContext(ctx,`UPDATE rx_replacement_grants g SET closed=clock_timestamp(),session_digest=NULL,ceremony=NULL
            FROM rx_replacement_reviews r WHERE r.pairing=g.pairing AND r.request_id=$1 AND g.closed IS NULL`,id);e!=nil{return nil,e}
        return struct{}{},audit(ctx,tx,actor,owner,"recovery_objected")
    }
    if actor==owner{return nil,denied}
    if _,e=rosterMembers(ctx,tx,roster);e!=nil{return nil,e}
    var result sql.Result
    switch action{
    case "recovery-approve":
        result,e=tx.ExecContext(ctx,`UPDATE rx_recovery_recipients SET approved=clock_timestamp(),withdrawn=NULL
            WHERE request_id=$1 AND recipient=$2 AND (approved IS NULL OR approved+interval '168 hours'<=clock_timestamp())`,id,actor)
    case "recovery-withdraw":
        result,e=tx.ExecContext(ctx,`UPDATE rx_recovery_recipients SET withdrawn=clock_timestamp()
            WHERE request_id=$1 AND recipient=$2 AND approved IS NOT NULL AND withdrawn IS NULL`,id,actor)
    default:return nil,denied
    }
    if e!=nil{return nil,e}
    if n,e:=result.RowsAffected();e!=nil || n!=1{return nil,audit(ctx,tx,actor,owner,"recovery_vote_denied")}
    if _,e=refreshRecovery(ctx,tx,id);e!=nil{return nil,e}
    return struct{}{},audit(ctx,tx,actor,owner,action)
}

func(s *Store) trusteeAction(ctx context.Context,tx *sql.Tx,a account,raw string,cmd securityCommand,r *http.Request)(any,error){
    owner,e:=lockRecovery(ctx,tx)
    if e!=nil{return nil,e}
    roster,e:=currentRoster(ctx,tx,owner)
    status:=cmd.Action=="recovery-status" && cmd.Target=="" && len(cmd.Response)==0
    if e!=nil && !(e==sql.ErrNoRows && status && a.ID==owner && a.Role=="admin"){return nil,e}
    var c privilegedUser
    var key wa.Credential
    var encoded []byte
    var cid string
    c.Name=a.Name
    if a.ID!=owner{
        if a.Role!="player"{return nil,denied}
        e=tx.QueryRowContext(ctx,`SELECT c.case_id::text,c.user_handle,c.credential FROM rx_trustee_rosters r
            JOIN rx_identity_cases c ON c.case_id IN(r.first_case,r.second_case,r.third_case)
            JOIN rx_accounts a ON a.id=c.account WHERE r.id=$1 AND c.account=$2 AND c.revoked IS NULL
            AND a.privileged_enrolled_at IS NULL AND NOT EXISTS(SELECT FROM rx_identity_officers o
                WHERE o.case_id=c.case_id AND o.status<>'revoked') FOR UPDATE OF c`,roster,a.ID).Scan(&cid,&c.Handle,&encoded)
        if e!=nil || json.Unmarshal(encoded,&key)!=nil{return nil,denied}
        c.Keys=[]wa.Credential{key}
    }
    if status{
        result:=map[string]any{"Roster":roster}
        if a.ID==owner{
            if a.Role!="admin"{return nil,denied}
            var pending sql.NullTime
            if err:=tx.QueryRowContext(ctx,`SELECT min(proposed+interval '168 hours') FROM rx_trustee_rosters
                WHERE owner_id=$1 AND active_at IS NULL AND retired IS NULL`,owner).Scan(&pending);err!=nil{return nil,err}
            if pending.Valid{result["PendingAfter"]=pending.Time.UTC()}
            // Do not expose case IDs, approvers, destinations or receipt material.
            rows,err:=tx.QueryContext(ctx,`SELECT opened,COALESCE(objected,completed),objected IS NOT NULL
                FROM rx_owner_recoveries WHERE owner_id=$1 AND (objected IS NOT NULL OR completed IS NOT NULL)
                ORDER BY opened DESC,id DESC LIMIT 20`,owner)
            if err!=nil{return nil,err}
            defer rows.Close()
            history:=[]recoveryOutcome{}
            for rows.Next(){
                var item recoveryOutcome
                if err=rows.Scan(&item.Opened,&item.Closed,&item.Objected);err!=nil{return nil,err}
                history=append(history,item)
            }
            if err=rows.Err();err!=nil{return nil,err}
            result["History"]=history
        }
        if roster==""{return result,nil}
        var id string
        var start sql.NullTime
        var deliveries,votes int
        e=tx.QueryRowContext(ctx,"SELECT id::text FROM rx_owner_recoveries WHERE roster=$1 AND completed IS NULL AND objected IS NULL",roster).Scan(&id)
        if e==sql.ErrNoRows{return result,nil}
        if e!=nil{return nil,e}
        ready,e:=refreshRecovery(ctx,tx,id)
        if e!=nil{return nil,e}
        e=tx.QueryRowContext(ctx,`SELECT q.window_start,count(p.delivered) FILTER(WHERE p.receipt_id IS NOT NULL
            AND octet_length(p.receipt_key)=32 AND octet_length(p.receipt_signature)=64),count(p.approved) FILTER(WHERE p.withdrawn IS NULL
            AND p.approved+interval '168 hours'>clock_timestamp()) FROM rx_owner_recoveries q JOIN rx_recovery_recipients p
            ON p.request_id=q.id WHERE q.id=$1 GROUP BY q.window_start`,id).Scan(&start,&deliveries,&votes)
        if e!=nil{return nil,e}
        result["ID"],result["Delivered"],result["Votes"]=id,deliveries,votes
        result["Window"],result["Ready"]=start,ready
        if a.ID==owner{
            slots,err:=recoveryDeliveryStatus(ctx,tx,id)
            if err!=nil{return nil,err}
            result["DeliverySlots"]=slots
        }
        return result,nil
    }
    if a.ID==owner || !checkoutAttempt.MatchString(cmd.Target){return nil,denied}
    if cmd.Action=="recovery-start" && cmd.Target!=roster{return nil,denied}
    if len(cmd.Response)==0{
        options,session,err:=s.privileged.rp.BeginLogin(c)
        if err!=nil{return nil,err}
        data,err:=json.Marshal(session)
        if err!=nil{return nil,err}
        _,err=tx.ExecContext(ctx,`INSERT INTO rx_security_requests(session_digest,action,target,ceremony,expires)
            VALUES($1,$2,$3,$4,$5) ON CONFLICT(session_digest) DO UPDATE SET action=excluded.action,
            target=excluded.target,ceremony=excluded.ceremony,expires=excluded.expires`,digest(raw),cmd.Action,cmd.Target,data,session.Expires)
        if err!=nil{return nil,err}
        return options,audit(ctx,tx,a.ID,owner,"recovery_challenge")
    }
    var session wa.SessionData
    e=tx.QueryRowContext(ctx,`DELETE FROM rx_security_requests WHERE session_digest=$1 AND action=$2 AND target=$3
        AND expires>clock_timestamp() RETURNING ceremony`,digest(raw),cmd.Action,cmd.Target).Scan(&encoded)
    if e!=nil || json.Unmarshal(encoded,&session)!=nil{return nil,audit(ctx,tx,a.ID,owner,"recovery_proof_denied")}
    verified,e:=c.finish(s.privileged.rp,session,requestForProof(r,cmd.Response),false,false)
    if e!=nil{return nil,audit(ctx,tx,a.ID,owner,"recovery_proof_denied")}
    encoded,e=json.Marshal(verified)
    if e!=nil{return nil,e}
    if _,e=tx.ExecContext(ctx,"UPDATE rx_identity_cases SET credential=$1 WHERE case_id=$2",encoded,cid);e!=nil{return nil,e}
    if cmd.Action=="recovery-start"{return startRecovery(ctx,tx,owner,a.ID,roster)}
    return trusteeDecision(ctx,tx,owner,a.ID,cmd.Target,cmd.Action)
}
