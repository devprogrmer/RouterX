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

type securityCommand struct{
    Action, Target string
    Separated bool
    Response json.RawMessage
}

type securityItem struct{
    ID string
    Backup, Current bool
    At time.Time
}

func securityInventory(ctx context.Context,tx *sql.Tx,id int64,raw string)(any,error){
    rows,err:=tx.QueryContext(ctx,`SELECT k.public_id::text,k.backup,k.tested,k.credential_id=s.verified_key,true
        FROM rx_privileged_keys k JOIN rx_sessions s ON s.account=k.account
        WHERE k.account=$1 AND s.digest=$2 AND k.revoked IS NULL
        UNION ALL SELECT public_id::text,false,expires,digest=$2,false FROM rx_sessions
        WHERE account=$1 AND expires>clock_timestamp() AND verified_at IS NOT NULL ORDER BY 5 DESC,3 DESC`,id,digest(raw))
    if err!=nil{return nil,err}
    defer rows.Close()
    keys,sessions:=[]securityItem{},[]securityItem{}
    for rows.Next(){
        var item securityItem
        var key bool
        if err=rows.Scan(&item.ID,&item.Backup,&item.At,&item.Current,&key);err!=nil{return nil,err}
        if key{keys=append(keys,item)}else{sessions=append(sessions,item)}
    }
    return map[string]any{"Keys":keys,"Sessions":sessions},rows.Err()
}

func(s *Store) securityManagement(w http.ResponseWriter,r *http.Request){
    var cmd securityCommand
    c,err:=r.Cookie(cookie)
    if err!=nil || !s.privileged.input(w,r,&cmd){w.WriteHeader(403);return}
    ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second)
    defer cancel()
    var output any
    err=s.authorized(ctx,c.Value,false,func(tx *sql.Tx,a account)error{
        switch cmd.Action{
        case "recovery-start","recovery-approve","recovery-withdraw","recovery-object","recovery-status":
            if cmd.Action!="recovery-object" || a.Role!="admin"{
                var recoveryErr error
                output,recoveryErr=s.trusteeAction(ctx,tx,a,c.Value,cmd,r)
                return recoveryErr
            }
        case "invitations":
            if cmd.Target!="" || len(cmd.Response)!=0{return denied}
            var listErr error
            output,listErr=invitations(ctx,tx,a)
            return listErr
        case "accept-invite","staff-register-primary","staff-test-primary","staff-approve-backup","staff-register-backup","staff-test-backup":
            var inviteErr error
            output,inviteErr=s.redeemInvitation(ctx,tx,a,c.Value,cmd,r)
            return inviteErr
        case "attest-in-person","attest-owner-replacement":
            var reviewErr error
            output,reviewErr=s.attestIdentity(ctx,tx,a,c.Value,cmd,r)
            return reviewErr
        case "identity-start","identity-register","identity-test","identity-status":
            var caseErr error
            output,caseErr=s.personalCase(ctx,tx,a,c.Value,cmd,r)
            return caseErr
        }
        id,u,err:=privilegedIdentity(ctx,tx,c.Value)
        if err!=nil || a.ID!=id || len(u.Handle)!=32{return denied}
        if cmd.Action=="list" && cmd.Target=="" && len(cmd.Response)==0{
            output,err=securityInventory(ctx,tx,id,c.Value)
            return err
        }
        if cmd.Action=="register-backup" || cmd.Action=="register-primary" ||
            cmd.Action=="prove-backup" || cmd.Action=="prove-primary"{
            if cmd.Target!="" || len(cmd.Response)==0{return denied}
            output,err=s.newKeyStep(ctx,tx,id,c.Value,u,cmd,r)
            return err
        }
        invite:=cmd.Action=="revoke-invite" || strings.HasPrefix(cmd.Action,"invite-")
        officer:=cmd.Action=="appoint-officer" || cmd.Action=="suspend-officer" || cmd.Action=="resume-officer" || cmd.Action=="revoke-officer"
        if cmd.Action=="trustees-propose" || cmd.Action=="recovery-object"{
            if a.Role!="admin" || !initialOwner(ctx,tx,id){return denied}
            if cmd.Action=="trustees-propose" && !rosterIDs(cmd.Target) || cmd.Action=="recovery-object" && !checkoutAttempt.MatchString(cmd.Target){return denied}
        }else if officer || invite{
            if a.Role!="admin" || !initialOwner(ctx,tx,id) || !checkoutAttempt.MatchString(cmd.Target){return audit(ctx,tx,id,id,"officer_denied")}
        }else if cmd.Action=="logout-all" || cmd.Action=="add-primary" || cmd.Action=="add-backup"{
            if cmd.Target!=""{return denied}
        }else if cmd.Action!="test-key" && cmd.Action!="revoke-key" && cmd.Action!="revoke-session" || !checkoutAttempt.MatchString(cmd.Target){return denied}
        if cmd.Action=="test-key"{
            var data []byte
            if tx.QueryRowContext(ctx,`SELECT credential FROM rx_privileged_keys WHERE account=$1 AND public_id=$2 AND revoked IS NULL`,id,cmd.Target).Scan(&data)!=nil{return denied}
            var selected wa.Credential
            if json.Unmarshal(data,&selected)!=nil{return denied}
            u.Keys=[]wa.Credential{selected}
        }
        if len(cmd.Response)==0{
            options,session,e:=s.privileged.rp.BeginLogin(u)
            if e!=nil{return e}
            data,e:=json.Marshal(session)
            if e!=nil{return e}
            _,err=tx.ExecContext(ctx,`INSERT INTO rx_security_requests(session_digest,action,target,ceremony,expires)
                VALUES($1,$2,$3,$4,$5) ON CONFLICT(session_digest) DO UPDATE SET action=excluded.action,
                target=excluded.target,ceremony=excluded.ceremony,expires=excluded.expires`,
                digest(c.Value),cmd.Action,cmd.Target,data,session.Expires)
            output=options
            return err
        }
        var challenge []byte
        var session wa.SessionData
        if tx.QueryRowContext(ctx,`DELETE FROM rx_security_requests WHERE session_digest=$1 AND action=$2
            AND target=$3 AND expires>clock_timestamp() RETURNING ceremony`,digest(c.Value),cmd.Action,cmd.Target).Scan(&challenge)!=nil ||
            json.Unmarshal(challenge,&session)!=nil{return audit(ctx,tx,id,id,"security_denied")}
        key,e:=u.finish(s.privileged.rp,session,requestForProof(r,cmd.Response),false,false)
        if e!=nil{return audit(ctx,tx,id,id,"security_denied")}
        data,e:=json.Marshal(key)
        if e!=nil{return e}
        if _,e=tx.ExecContext(ctx,`UPDATE rx_privileged_keys SET credential=$1,tested=clock_timestamp()
            WHERE account=$2 AND credential_id=$3 AND revoked IS NULL`,data,id,key.ID);e!=nil{return e}
        if officer{
            output,err=changeOfficer(ctx,tx,id,cmd)
            return err
        }
        if cmd.Action=="trustees-propose"{
            output,err=proposeRoster(ctx,tx,a,cmd.Target)
            return err
        }
        if cmd.Action=="recovery-object"{
            if _,err=lockRecovery(ctx,tx);err!=nil{return err}
            output,err=trusteeDecision(ctx,tx,id,id,cmd.Target,cmd.Action)
            return err
        }
        if invite{
            output,err=manageInvitation(ctx,tx,a,cmd)
            return err
        }
        if cmd.Action=="add-primary" || cmd.Action=="add-backup"{
            if cmd.Action=="add-backup" && (a.Role!="admin" || !cmd.Separated){return audit(ctx,tx,id,id,"security_denied")}
            output,err=s.prepareKeyStep(ctx,tx,id,c.Value,u,"register-"+cmd.Action[4:])
            return err
        }
        var result sql.Result
        switch cmd.Action{
        case "revoke-key":
            result,err=tx.ExecContext(ctx,`UPDATE rx_privileged_keys k SET revoked=clock_timestamp()
                WHERE k.account=$1 AND k.public_id=$2 AND k.revoked IS NULL AND EXISTS(
                SELECT FROM rx_privileged_keys b WHERE b.account=k.account AND b.backup=k.backup
                AND b.revoked IS NULL AND b.credential_id<>k.credential_id)`,id,cmd.Target)
            if err==nil{
                _,err=tx.ExecContext(ctx,`DELETE FROM rx_sessions WHERE account=$1 AND verified_key IN(
                    SELECT credential_id FROM rx_privileged_keys WHERE account=$1 AND revoked IS NOT NULL)`,id)
            }
        case "revoke-session":
            result,err=tx.ExecContext(ctx,"DELETE FROM rx_sessions WHERE account=$1 AND public_id=$2",id,cmd.Target)
        case "logout-all":
            err=invalidate(ctx,tx,id)
        }
        if err!=nil{return err}
        if result!=nil{
            n,e:=result.RowsAffected()
            if e!=nil{return e}
            if n!=1{return audit(ctx,tx,id,id,"security_denied")}
        }
        output=struct{}{}
        return audit(ctx,tx,id,id,cmd.Action)
    })
    if err!=nil || output==nil{w.WriteHeader(403);return}
    json.NewEncoder(w).Encode(output)
}
func(s *Store) prepareKeyStep(ctx context.Context,tx *sql.Tx,id int64,raw string,u privilegedUser,stage string)(any,error){
    st:=ceremonyState{Stage:stage,User:u}
    var options any
    var err error
    if stage=="prove-backup" || stage=="prove-primary"{
        opts,session,e:=s.privileged.rp.BeginLogin(u)
        if e!=nil{return nil,e}
        st.Session=*session
        options=opts
    }else{
        options,err=s.privileged.options(&st)
        if err!=nil{return nil,err}
        st.User.Keys=nil
    }
    data,err:=json.Marshal(st)
    if err!=nil{return nil,err}
    if _,err=tx.ExecContext(ctx,`INSERT INTO rx_security_requests(session_digest,action,target,ceremony,expires)
        VALUES($1,$2,'',$3,$4)`,digest(raw),stage,data,st.Session.Expires);err!=nil{return nil,err}
    return ceremonyView{Stage:stage,Options:options},audit(ctx,tx,id,id,"key_"+stage)
}

func(s *Store) newKeyStep(ctx context.Context,tx *sql.Tx,id int64,raw string,u privilegedUser,cmd securityCommand,r *http.Request)(any,error){
    var data []byte
    var st ceremonyState
    if tx.QueryRowContext(ctx,`DELETE FROM rx_security_requests WHERE session_digest=$1 AND action=$2
        AND target='' AND expires>clock_timestamp() RETURNING ceremony`,digest(raw),cmd.Action).Scan(&data)!=nil ||
        json.Unmarshal(data,&st)!=nil || st.Stage!=cmd.Action{return nil,audit(ctx,tx,id,id,"security_denied")}
    register:=cmd.Action=="register-backup" || cmd.Action=="register-primary"
    backup:=cmd.Action=="register-backup" || cmd.Action=="prove-backup"
    if register{st.User=u}
    key,err:=st.User.finish(s.privileged.rp,st.Session,requestForProof(r,cmd.Response),register,backup)
    if err!=nil{return nil,audit(ctx,tx,id,id,"security_denied")}
    if register{
        u.Keys=[]wa.Credential{*key}
        return s.prepareKeyStep(ctx,tx,id,raw,u,"prove-"+cmd.Action[len("register-"):])
    }
    payload,err:=json.Marshal(key)
    if err!=nil{return nil,err}
    if _,err=tx.ExecContext(ctx,`INSERT INTO rx_privileged_keys(credential_id,account,credential,backup,tested)
        VALUES($1,$2,$3,$4,clock_timestamp())`,key.ID,id,payload,backup);err!=nil{return nil,err}
    return struct{}{},audit(ctx,tx,id,id,"key_added")
}
