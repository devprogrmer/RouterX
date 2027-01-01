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

type invitationView struct{
    ID,Case,Scope,Status string
    Expires time.Time
}

func invitations(ctx context.Context,tx *sql.Tx,a account)(any,error){
    owner:=a.Role=="admin" && initialOwner(ctx,tx,a.ID)
    rows,err:=tx.QueryContext(ctx,`SELECT i.id::text,t.subject_case::text,i.scope,
        CASE WHEN i.revoked=i.expires THEN 'expired' WHEN i.revoked IS NOT NULL THEN 'revoked' WHEN i.activated IS NOT NULL THEN 'active'
        WHEN i.expires<=clock_timestamp() THEN 'expired' WHEN i.claimed IS NOT NULL THEN 'claimed' ELSE 'pending' END,
        i.expires FROM rx_staff_invitations i JOIN rx_identity_attestations t ON t.id=i.attestation
        WHERE i.recipient=$1 OR ($2 AND i.issuer=$1) ORDER BY i.issued DESC LIMIT 100`,a.ID,owner)
    if err!=nil{return nil,err}
    defer rows.Close()
    out:=[]invitationView{}
    for rows.Next(){
        var v invitationView
        if err=rows.Scan(&v.ID,&v.Case,&v.Scope,&v.Status,&v.Expires);err!=nil{return nil,err}
        out=append(out,v)
    }
    return out,rows.Err()
}

func manageInvitation(ctx context.Context,tx *sql.Tx,a account,cmd securityCommand)(any,error){
    reject:=func()(any,error){return nil,audit(ctx,tx,a.ID,a.ID,"invitation_denied")}
    if a.Role!="admin" || !initialOwner(ctx,tx,a.ID) || !checkoutAttempt.MatchString(cmd.Target){return reject()}
    var recipient int64
    if cmd.Action=="revoke-invite"{
        e:=tx.QueryRowContext(ctx,`UPDATE rx_staff_invitations SET revoked=clock_timestamp(),claim_session=NULL,ceremony=NULL
            WHERE id=$1 AND issuer=$2 AND activated IS NULL AND revoked IS NULL AND expires>clock_timestamp()
            RETURNING recipient`,cmd.Target,a.ID).Scan(&recipient)
        if e!=nil{return reject()}
        return struct{}{},audit(ctx,tx,a.ID,recipient,"invitation_revoked")
    }
    scope:=strings.TrimPrefix(cmd.Action,"invite-")
    if scope==cmd.Action || sections[scope]==""{return reject()}
    var outcome string
    e:=tx.QueryRowContext(ctx,`SELECT t.id::text,c.account FROM rx_identity_attestations t
        JOIN rx_identity_cases c ON c.case_id=t.subject_case AND c.key_fingerprint=t.subject_key
        JOIN rx_accounts r ON r.id=c.account
        JOIN rx_identity_officers o ON o.case_id=t.officer_case AND o.generation=t.generation
        JOIN rx_identity_cases v ON v.case_id=o.case_id JOIN rx_accounts officer ON officer.id=v.account
        WHERE c.case_id=$1 AND c.revoked IS NULL AND v.revoked IS NULL AND o.status='active'
        AND c.account<>$2 AND v.account<>$2 AND v.account<>c.account AND NOT officer.blocked
        AND NOT r.blocked AND r.role='player' AND r.privileged_enrolled_at IS NULL
        AND NOT EXISTS(SELECT FROM rx_identity_officers WHERE case_id=c.case_id AND status<>'revoked')
        ORDER BY t.verified_at DESC LIMIT 1 FOR UPDATE OF r,c,o,v`,cmd.Target,a.ID).Scan(&outcome,&recipient)
    if e!=nil{return reject()}
    if _,e=tx.ExecContext(ctx,`UPDATE rx_staff_invitations SET ceremony=NULL,claim_session=NULL,revoked=expires
        WHERE recipient=$1 AND revoked IS NULL AND activated IS NULL AND expires<=clock_timestamp()`,recipient);e!=nil{return nil,e}
    var id string
    e=tx.QueryRowContext(ctx,`INSERT INTO rx_staff_invitations(issuer,recipient,attestation,scope,issued,expires)
        VALUES($1,$2,$3,$4,statement_timestamp(),statement_timestamp()+interval '10 minutes')
        ON CONFLICT DO NOTHING RETURNING id::text`,a.ID,recipient,outcome,scope).Scan(&id)
    if e==sql.ErrNoRows{return reject()}
    if e!=nil{return nil,e}
    if e=notice(ctx,tx,recipient,"invitation-"+id,"Review your staff invitation in the staff identity portal.","دعوت همکاری را در بخش احراز هویت همکاران بررسی کنید.");e!=nil{return nil,e}
    return map[string]string{"ID":id},audit(ctx,tx,a.ID,recipient,"invitation_issued_"+scope)
}

// Account locking in authorized serializes competing sessions. Recheck the
// officer generation, role and personal credential on every ceremony step.
func(s *Store) redeemInvitation(ctx context.Context,tx *sql.Tx,a account,raw string,cmd securityCommand,r *http.Request)(any,error){
    reject:=func()(any,error){return nil,audit(ctx,tx,a.ID,a.ID,"invitation_proof_denied")}
    if a.Role!="player" || !checkoutAttempt.MatchString(cmd.Target){return reject()}
    var issuer int64
    var scope,caseID string
    var credential,stateData []byte
    var person privilegedUser
    person.Name=a.Name
    var claimed bool
    e:=tx.QueryRowContext(ctx,`SELECT i.issuer,i.scope,c.case_id::text,c.user_handle,c.credential,i.ceremony,i.claimed IS NOT NULL
        FROM rx_staff_invitations i JOIN rx_identity_attestations t ON t.id=i.attestation
        JOIN rx_identity_cases c ON c.case_id=t.subject_case AND c.key_fingerprint=t.subject_key
        JOIN rx_identity_officers o ON o.case_id=t.officer_case AND o.generation=t.generation
        JOIN rx_identity_cases v ON v.case_id=o.case_id JOIN rx_accounts officer ON officer.id=v.account
        JOIN rx_initial_owner root ON root.account=i.issuer JOIN rx_accounts owner ON owner.id=root.account
        JOIN rx_accounts candidate ON candidate.id=i.recipient
        WHERE i.id=$1 AND i.recipient=$2 AND c.account=$2 AND i.expires>clock_timestamp()
        AND i.activated IS NULL AND i.revoked IS NULL AND (i.claimed IS NULL OR i.claim_session=$3)
        AND c.revoked IS NULL AND v.revoked IS NULL AND o.status='active' AND NOT officer.blocked
        AND NOT owner.blocked AND owner.role='admin' AND candidate.privileged_enrolled_at IS NULL
        AND NOT EXISTS(SELECT FROM rx_identity_officers WHERE case_id=c.case_id AND status<>'revoked')
        FOR UPDATE OF i,c,o,v`,cmd.Target,a.ID,digest(raw)).Scan(&issuer,&scope,&caseID,&person.Handle,&credential,&stateData,&claimed)
    if e!=nil || sections[scope]==""{return reject()}
    var personal wa.Credential
    if json.Unmarshal(credential,&personal)!=nil{return reject()}
    person.Keys=[]wa.Credential{personal}
    var st ceremonyState
    if !claimed{
        if cmd.Action!="accept-invite"{return reject()}
        if len(cmd.Response)==0{
            opts,session,err:=s.privileged.rp.BeginLogin(person)
            if err!=nil{return nil,err}
            payload,err:=json.Marshal(session)
            if err!=nil{return nil,err}
            _,err=tx.ExecContext(ctx,`INSERT INTO rx_security_requests(session_digest,action,target,ceremony,expires)
                VALUES($1,$2,$3,$4,$5) ON CONFLICT(session_digest) DO UPDATE SET action=excluded.action,
                target=excluded.target,ceremony=excluded.ceremony,expires=excluded.expires`,digest(raw),cmd.Action,cmd.Target,payload,session.Expires)
            if err!=nil{return nil,err}
            return opts,audit(ctx,tx,a.ID,a.ID,"invitation_proof_started")
        }
        var session wa.SessionData
        var payload []byte
        e=tx.QueryRowContext(ctx,`DELETE FROM rx_security_requests WHERE session_digest=$1 AND action=$2 AND target=$3
            AND expires>clock_timestamp() RETURNING ceremony`,digest(raw),cmd.Action,cmd.Target).Scan(&payload)
        if e!=nil || json.Unmarshal(payload,&session)!=nil{return reject()}
        key,err:=person.finish(s.privileged.rp,session,requestForProof(r,cmd.Response),false,false)
        if err!=nil{return reject()}
        payload,err=json.Marshal(key)
        if err!=nil{return nil,err}
        if _,err=tx.ExecContext(ctx,"UPDATE rx_identity_cases SET credential=$1 WHERE case_id=$2",payload,caseID);err!=nil{return nil,err}
        st.User=privilegedUser{Handle:digest(token()),Name:a.Name}
        st.Stage="register-primary"
    }else{
        if json.Unmarshal(stateData,&st)!=nil || cmd.Action!="staff-"+st.Stage{return reject()}
        in:=enrollmentInput{Action:st.Stage,Separated:cmd.Separated,Response:cmd.Response}
        if !s.privileged.acceptStep(&st,in,r){
            if _,e=tx.ExecContext(ctx,"UPDATE rx_staff_invitations SET revoked=clock_timestamp(),ceremony=NULL,claim_session=NULL WHERE id=$1",cmd.Target);e!=nil{return nil,e}
            return reject()
        }
    }
    if st.Stage=="complete"{
        if len(st.User.Keys)!=2{return reject()}
        for i,k:=range st.User.Keys{
            data,err:=json.Marshal(k)
            if err!=nil{return nil,err}
            if _,err=tx.ExecContext(ctx,"INSERT INTO rx_privileged_keys(credential_id,account,credential,backup,tested) VALUES($1,$2,$3,$4,clock_timestamp())",k.ID,a.ID,data,i==1);err!=nil{return nil,err}
        }
        if _,e=tx.ExecContext(ctx,"UPDATE rx_accounts SET privileged_handle=$1,privileged_enrolled_at=clock_timestamp(),enrolled_scope=$3 WHERE id=$2",st.User.Handle,a.ID,scope);e!=nil{return nil,e}
        if e=tx.QueryRowContext(ctx,"UPDATE rx_staff_invitations SET activated=clock_timestamp(),claim_session=NULL,ceremony=NULL WHERE id=$1 AND expires>clock_timestamp() RETURNING issuer",cmd.Target).Scan(&issuer);e!=nil{return nil,e}
        if e=invalidate(ctx,tx,a.ID);e!=nil{return nil,e}
        for _,id:=range []int64{issuer,a.ID}{
            if e=notice(ctx,tx,id,"enrolled-"+cmd.Target,"Staff key enrollment completed.","ثبت کلیدهای دسترسی همکار تکمیل شد.");e!=nil{return nil,e}
        }
        return ceremonyView{Stage:"complete"},audit(ctx,tx,a.ID,a.ID,"invitation_activated_"+scope)
    }
    options,e:=s.privileged.options(&st)
    if e!=nil{return nil,e}
    payload,e:=json.Marshal(st)
    if e!=nil{return nil,e}
    e=tx.QueryRowContext(ctx,`UPDATE rx_staff_invitations SET claimed=COALESCE(claimed,clock_timestamp()),
        claim_session=$1,ceremony=$2 WHERE id=$3 AND expires>clock_timestamp() RETURNING issuer`,digest(raw),payload,cmd.Target).Scan(&issuer)
    if e!=nil{return nil,e}
    return ceremonyView{Stage:"staff-"+st.Stage,Options:options},audit(ctx,tx,a.ID,a.ID,"invitation_"+cmd.Action)
}
