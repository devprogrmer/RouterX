package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "encoding/base64"
    "encoding/hex"
    "time"
    "net/http"

    wa "github.com/go-webauthn/webauthn/webauthn"
)

func initialOwner(ctx context.Context,tx *sql.Tx,id int64)bool{
    var ok bool
    return tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT FROM rx_initial_owner WHERE account=$1)",id).Scan(&ok)==nil && ok
}

func changeOfficer(ctx context.Context,tx *sql.Tx,actor int64,cmd securityCommand)(any,error){
    var candidate int64
    if !initialOwner(ctx,tx,actor) || tx.QueryRowContext(ctx,
        "SELECT c.account FROM rx_identity_cases c JOIN rx_accounts a ON a.id=c.account WHERE c.case_id=$1 AND c.revoked IS NULL AND c.account<>$2 AND a.role='player' AND NOT a.blocked FOR UPDATE OF c,a",
        cmd.Target,actor).Scan(&candidate)!=nil{return nil,audit(ctx,tx,actor,actor,"officer_denied")}
    var result sql.Result
    var err error
    switch cmd.Action{
    case "appoint-officer":
        result,err=tx.ExecContext(ctx,"INSERT INTO rx_identity_officers(case_id,appointed_by,status) VALUES($1,$2,'active') ON CONFLICT DO NOTHING",cmd.Target,actor)
    case "suspend-officer","resume-officer","revoke-officer":
        status:=map[string]string{"suspend-officer":"suspended","resume-officer":"active","revoke-officer":"revoked"}[cmd.Action]
        result,err=tx.ExecContext(ctx,"UPDATE rx_identity_officers SET status=$1,generation=generation+1,changed=clock_timestamp() WHERE case_id=$2 AND status<>'revoked' AND status<>$1",status,cmd.Target)
    default:return nil,denied
    }
    if err!=nil{return nil,err}
    n,err:=result.RowsAffected()
    if err!=nil{return nil,err}
    if n!=1{return nil,audit(ctx,tx,actor,candidate,"officer_denied")}
    return struct{}{},audit(ctx,tx,actor,candidate,cmd.Action)
}

type officerChallenge struct{
    Session wa.SessionData
    Officer string
    Generation int64
    Subject string
    Replacement replacementCase
}

func(s *Store) attestIdentity(ctx context.Context,tx *sql.Tx,a account,raw string,cmd securityCommand,r *http.Request)(any,error){
    reject:=func()(any,error){return nil,audit(ctx,tx,a.ID,a.ID,"identity_review_denied")}
    replacing:=cmd.Action=="attest-owner-replacement"
    if a.Role!="player" || initialOwner(ctx,tx,a.ID) || cmd.Separated{return reject()}
    if replacing{
        d,e:=hex.DecodeString(cmd.Target)
        if e!=nil || len(d)!=32 || hex.EncodeToString(d)!=cmd.Target{return reject()}
    }else if !checkoutAttempt.MatchString(cmd.Target){return reject()}
    var u privilegedUser
    var cred wa.Credential
    var data,fingerprint []byte
    var current officerChallenge
    var subject int64
    u.Name=a.Name
    err:=tx.QueryRowContext(ctx,"SELECT c.case_id::text,c.user_handle,c.credential,o.generation FROM rx_identity_cases c JOIN rx_identity_officers o USING(case_id) WHERE c.account=$1 AND c.revoked IS NULL AND o.status='active' FOR UPDATE OF c,o",a.ID).Scan(&current.Officer,&u.Handle,&data,&current.Generation)
    if err!=nil || json.Unmarshal(data,&cred)!=nil{return reject()}
    u.Keys=[]wa.Credential{cred}
    current.Subject=cmd.Target
    domain:="routerx-in-person-v1"
    if replacing{
        current.Replacement,err=eligibleReplacement(ctx,tx)
        if err!=nil{return reject()}
        domain="routerx-owner-replacement-v1"
        subject=current.Replacement.Owner
        fingerprint=replacementBinding(current.Replacement)
    }else{
        err=tx.QueryRowContext(ctx,"SELECT c.account,c.key_fingerprint FROM rx_identity_cases c JOIN rx_accounts a ON a.id=c.account WHERE c.case_id=$1 AND c.account<>$2 AND c.revoked IS NULL AND NOT a.blocked AND a.role='player' AND NOT EXISTS(SELECT FROM rx_initial_owner WHERE account=c.account) FOR SHARE OF c",cmd.Target,a.ID).Scan(&subject,&fingerprint)
        if err!=nil{return reject()}
    }
    if len(cmd.Response)==0{
        options,session,e:=s.privileged.rp.BeginLogin(u)
        if e!=nil{return nil,e}
        // Retain the full RP nonce and sign the exact case context as part
        // of WebAuthn clientDataJSON. No names or document details are needed.
        var now time.Time
        if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return nil,e}
        statement,e:=json.Marshal([]any{domain,session.Challenge,current.Officer,current.Generation,current.Subject,fingerprint,now.UTC()})
        if e!=nil{return nil,e}
        options.Response.Challenge=statement
        session.Challenge=base64.RawURLEncoding.EncodeToString(statement)
        current.Session=*session
        payload,e:=json.Marshal(current)
        if e!=nil{return nil,e}
        _,e=tx.ExecContext(ctx,"INSERT INTO rx_security_requests(session_digest,action,target,ceremony,expires) VALUES($1,$2,$3,$4,$5) ON CONFLICT(session_digest) DO UPDATE SET action=excluded.action,target=excluded.target,ceremony=excluded.ceremony,expires=excluded.expires",digest(raw),cmd.Action,cmd.Target,payload,session.Expires)
        if e!=nil{return nil,e}
        return options,audit(ctx,tx,a.ID,subject,"identity_review_started")
    }
    var prior officerChallenge
    err=tx.QueryRowContext(ctx,"DELETE FROM rx_security_requests WHERE session_digest=$1 AND action=$2 AND target=$3 AND expires>clock_timestamp() RETURNING ceremony",digest(raw),cmd.Action,cmd.Target).Scan(&data)
    if err!=nil || json.Unmarshal(data,&prior)!=nil || prior.Replacement!=current.Replacement || prior.Subject!=current.Subject || prior.Officer!=current.Officer || prior.Generation!=current.Generation{return reject()}
    key,e:=u.finish(s.privileged.rp,prior.Session,requestForProof(r,cmd.Response),false,false)
    if e!=nil{return reject()}
    payload,e:=json.Marshal(key)
    if e!=nil{return nil,e}
    if _,e=tx.ExecContext(ctx,"UPDATE rx_identity_cases SET credential=$1 WHERE case_id=$2",payload,current.Officer);e!=nil{return nil,e}
    var record struct{Response struct{ClientDataJSON,AuthenticatorData,Signature string}}
    if json.Unmarshal(cmd.Response,&record)!=nil || record.Response.Signature=="" || record.Response.ClientDataJSON=="" || record.Response.AuthenticatorData==""{return reject()}
    signed,e:=json.Marshal(record.Response)
    if e!=nil{return nil,e}
    if replacing{return issueReplacement(ctx,tx,current.Replacement,prior,signed,a.ID)}
    result,e:=tx.ExecContext(ctx,"INSERT INTO rx_identity_attestations(subject_case,officer_case,generation,subject_key,challenge,assertion) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING",cmd.Target,current.Officer,current.Generation,fingerprint,prior.Session.Challenge,signed)
    if e!=nil{return nil,e}
    n,e:=result.RowsAffected()
    if e!=nil{return nil,e}
    if n!=1{return reject()}
    return struct{}{},audit(ctx,tx,a.ID,subject,"identity_verified_in_person")
}
