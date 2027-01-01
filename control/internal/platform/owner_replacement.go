package platform

import (
    "bytes"
    "context"
    "crypto/subtle"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "net/http"
    "time"

    wa "github.com/go-webauthn/webauthn/webauthn"
)

const replacementCookie="__Host-rx-replacement"

type stagedReplacement struct {
    State ceremonyState
    Salt,Hash []byte
}

func replacementCookieFor(raw string,age int)*http.Cookie {
    return &http.Cookie{Name:replacementCookie,Value:raw,Secure:true,HttpOnly:true,SameSite:http.SameSiteStrictMode,Path:"/",MaxAge:age}
}

func(s *Store) replaceOwner(w http.ResponseWriter,r *http.Request){
    var in enrollmentInput
    if !s.privileged.input(w,r,&in) || in.Name!="" || in.Permit!="" { w.WriteHeader(403);return }
    if in.Action=="pair" && in.Password=="" && !in.Separated && len(in.Response)==0 {
        secret:=token()
        http.SetCookie(w,replacementCookieFor(secret,1800))
        json.NewEncoder(w).Encode(map[string]string{"Pairing":hex.EncodeToString(digest(secret))})
        return
    }
    prior,e:=r.Cookie(replacementCookie)
    if e!=nil || len(prior.Value)!=64 {w.WriteHeader(403);return}
    ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second)
    defer cancel()
    view,next,e:=s.replaceStep(ctx,r,prior.Value,in)
    if e!=nil{w.WriteHeader(403);return}
    if view.Stage=="complete" {
        http.SetCookie(w,replacementCookieFor("",-1))
        http.SetCookie(w,&http.Cookie{Name:cookie,Path:"/",Secure:true,HttpOnly:true,SameSite:http.SameSiteStrictMode,MaxAge:-1})
    }else if next!=""{ http.SetCookie(w,replacementCookieFor(next,900)) }
    json.NewEncoder(w).Encode(view)
}

// The public pairing value authorizes nothing. Its preimage is exchanged once
// for an unrelated ceremony cookie, and no step extends the issuance deadline.
func(s *Store) replaceStep(ctx context.Context,r *http.Request,raw string,in enrollmentInput)(ceremonyView,string,error){
    var view ceremonyView
    var next string
    claim:=in.Action=="claim"
    if claim && (in.Separated || len(in.Response)!=0) || !claim && in.Password!="" {return view,"",denied}
    err:=s.transaction(ctx,func(tx *sql.Tx)error{
        c,e:=eligibleReplacement(ctx,tx)
        if e!=nil{return denied}
        var name,pair string
        var payload []byte
        e=tx.QueryRowContext(ctx,`SELECT a.handle,g.pairing,g.ceremony FROM rx_replacement_grants g
            JOIN rx_replacement_reviews v USING(pairing)
            JOIN rx_accounts a ON a.id=v.owner_id
            JOIN rx_identity_officers o ON o.case_id=v.officer_case AND o.generation=v.generation
            JOIN rx_identity_cases i ON i.case_id=o.case_id JOIN rx_accounts reviewer ON reviewer.id=i.account
            WHERE v.request_id=$1 AND v.owner_id=$2 AND v.window_start=$3
            AND g.expires>clock_timestamp() AND v.issued+interval '15 minutes'>clock_timestamp() AND g.closed IS NULL
            AND o.status='active' AND i.revoked IS NULL AND NOT reviewer.blocked AND reviewer.role='player'
            AND reviewer.privileged_enrolled_at IS NULL
            AND NOT EXISTS(SELECT FROM rx_recovery_recipients WHERE request_id=v.request_id AND recipient=i.account)
            AND (($4 AND g.pairing=$5 AND g.claimed IS NULL) OR
                 (NOT $4 AND g.session_digest=$6 AND g.claimed IS NOT NULL))
            FOR UPDATE OF g FOR SHARE OF i,o,reviewer`,c.Request,c.Owner,c.Window,claim,hex.EncodeToString(digest(raw)),digest(raw)).
            Scan(&name,&pair,&payload)
        if e==sql.ErrNoRows{return audit(ctx,tx,c.Owner,c.Owner,"replacement_denied")}
        if e!=nil{return e}
        var staged stagedReplacement
        st:=&staged.State
        if claim {
            var oldSalt,oldHash []byte
            if e=tx.QueryRowContext(ctx,"SELECT salt,digest FROM rx_accounts WHERE id=$1",c.Owner).Scan(&oldSalt,&oldHash);e!=nil{return e}
            old,e:=s.hash(in.Password,oldSalt)
            if e!=nil || subtle.ConstantTimeCompare(old,oldHash)==1{return audit(ctx,tx,c.Owner,c.Owner,"replacement_password_denied")}
            staged.Salt=digest(token())
            staged.Hash,e=s.hash(in.Password,staged.Salt)
            if e!=nil{return e}
            st.User=privilegedUser{Name:name,Handle:digest(token())}
            st.Stage="register-primary"
            next=token()
        }else{
            if json.Unmarshal(payload,&staged)!=nil || st.Stage!=in.Action{return audit(ctx,tx,c.Owner,c.Owner,"replacement_step_denied")}
            if !s.privileged.acceptStep(st,in,r){
                if e=closeReplacement(ctx,tx,pair);e!=nil{return e}
                return replacementOutcome(ctx,tx,c,false)
            }
        }
        if st.Stage=="complete"{
            if e=activateReplacement(ctx,tx,c,pair,staged);e!=nil{return e}
        }else{
            view.Options,e=s.privileged.options(st)
            if e!=nil{return e}
            payload,e=json.Marshal(staged)
            if e!=nil{return e}
            session:=raw
            if claim{session=next}
            e=tx.QueryRowContext(ctx,`UPDATE rx_replacement_grants g SET session_digest=$1,
                ceremony=$2,claimed=coalesce(claimed,clock_timestamp()) FROM rx_replacement_reviews v
                WHERE g.pairing=$3 AND v.pairing=g.pairing AND g.expires>clock_timestamp() AND v.issued+interval '15 minutes'>clock_timestamp()
                RETURNING g.pairing`,digest(session),payload,pair).Scan(&pair)
            if e!=nil{return e}
        }
        view.Stage=st.Stage
        return audit(ctx,tx,c.Owner,c.Owner,"replacement_"+in.Action)
    })
    if err!=nil || view.Stage==""{return ceremonyView{},"",denied}
    return view,next,nil
}

func closeReplacement(ctx context.Context,tx *sql.Tx,pair string)error{
    return tx.QueryRowContext(ctx,`UPDATE rx_replacement_grants g SET closed=clock_timestamp(),session_digest=NULL,ceremony=NULL
        FROM rx_replacement_reviews v WHERE g.pairing=$1 AND g.closed IS NULL AND v.pairing=g.pairing
        AND g.expires>clock_timestamp() AND v.issued+interval '15 minutes'>clock_timestamp() RETURNING g.pairing`,pair).Scan(&pair)
}

func replacementOutcome(ctx context.Context,tx *sql.Tx,c replacementCase,success bool)error{
    event,en,fa:="replacement_failed","Owner credential replacement failed. No changes were activated.","جایگزینی اطلاعات ورود مالک ناموفق بود. هیچ تغییری فعال نشد."
    if success{event,en,fa="replacement_complete","Owner credentials changed. Sign in again.","اطلاعات ورود مالک تغییر کرد. دوباره وارد شوید."}
    result,e:=tx.ExecContext(ctx,`INSERT INTO rx_notices(account,event,en,fa)
        SELECT recipient,$2,$3,$4 FROM rx_recovery_recipients WHERE request_id=$1`,c.Request,event+"-"+token(),en,fa)
    if e!=nil{return e}
    if n,e:=result.RowsAffected();e!=nil || n!=4{return denied}
    return audit(ctx,tx,c.Owner,c.Owner,event)
}

func activateReplacement(ctx context.Context,tx *sql.Tx,c replacementCase,pair string,staged stagedReplacement)error{
    u:=staged.State.User
    if len(u.Keys)!=2 || !validPrivilegedKey(&u.Keys[0],false) || !validPrivilegedKey(&u.Keys[1],true) ||
        bytes.Equal(u.Keys[0].PublicKey,u.Keys[1].PublicKey) || len(staged.Hash)!=32 || len(staged.Salt)!=32 {return denied}
    rows,e:=tx.QueryContext(ctx,"SELECT credential FROM rx_privileged_keys WHERE account=$1 FOR UPDATE",c.Owner)
    if e!=nil{return e}
    defer rows.Close()
    for rows.Next(){
        var data []byte
        var old wa.Credential
        if rows.Scan(&data)!=nil || json.Unmarshal(data,&old)!=nil{return denied}
        for _,k:=range u.Keys{if bytes.Equal(k.PublicKey,old.PublicKey) || bytes.Equal(k.ID,old.ID){return denied}}
    }
    if e=rows.Err();e!=nil{return e}
    if _,e=tx.ExecContext(ctx,"UPDATE rx_privileged_keys SET revoked=clock_timestamp() WHERE account=$1 AND revoked IS NULL",c.Owner);e!=nil{return e}
    for i,key:=range u.Keys{
        data,e:=json.Marshal(key)
        if e!=nil{return e}
        if _,e=tx.ExecContext(ctx,`INSERT INTO rx_privileged_keys(credential_id,account,credential,backup,tested)
            VALUES($1,$2,$3,$4,clock_timestamp())`,key.ID,c.Owner,data,i==1);e!=nil{return e}
    }
    if e=invalidate(ctx,tx,c.Owner);e!=nil{return e}
    for _,query:=range []string{
        "DELETE FROM rx_owner_permits WHERE account=$1",
        "DELETE FROM rx_phone_setup WHERE device IN (SELECT fingerprint FROM rx_devices WHERE account=$1)",
        "UPDATE rx_devices SET revoked=true WHERE account=$1 AND NOT revoked",
        "DELETE FROM rx_personal_keys WHERE account=$1",
    }{if _,e=tx.ExecContext(ctx,query,c.Owner);e!=nil{return e}}
    if _,e=tx.ExecContext(ctx,`UPDATE rx_accounts SET salt=$1,digest=$2,recovery=$3,privileged_handle=$4,
        privileged_enrolled_at=clock_timestamp() WHERE id=$5`,staged.Salt,staged.Hash,digest(token()),u.Handle,c.Owner);e!=nil{return e}
    current,e:=eligibleReplacement(ctx,tx)
    if e!=nil || current!=c{return denied}
    if e=closeReplacement(ctx,tx,pair);e!=nil{return e}
    var completed string
    e=tx.QueryRowContext(ctx,`UPDATE rx_owner_recoveries SET completed=clock_timestamp() WHERE id=$1 AND owner_id=$2
        AND completed IS NULL AND objected IS NULL AND window_start=$3 AND quorum_until>clock_timestamp()
        AND window_start+interval '48 hours'<=clock_timestamp() RETURNING id::text`,c.Request,c.Owner,c.Window).Scan(&completed)
    if e!=nil{return e}
    return replacementOutcome(ctx,tx,c,true)
}
