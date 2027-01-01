package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "net/http"

    wa "github.com/go-webauthn/webauthn/webauthn"
)

// The signed-in user must demonstrate possession before a case becomes visible
// for an independent in-person decision. No application role changes here.
func(s *Store) personalCase(ctx context.Context,tx *sql.Tx,a account,raw string,cmd securityCommand,r *http.Request)(any,error){
    reject:=func()(any,error){return nil,audit(ctx,tx,a.ID,a.ID,"identity_key_denied")}
    if a.Role!="player" || cmd.Target!="" || cmd.Separated{return reject()}
    var existing string
    err:=tx.QueryRowContext(ctx,"SELECT case_id::text FROM rx_identity_cases WHERE account=$1 AND revoked IS NULL FOR UPDATE",a.ID).Scan(&existing)
    if err!=nil && err!=sql.ErrNoRows{return nil,err}
    if cmd.Action=="identity-status" && len(cmd.Response)==0{
        return map[string]string{"Case":existing},nil
    }
    if existing!=""{return reject()}
    var state ceremonyState
    if cmd.Action=="identity-start" && len(cmd.Response)==0{
        state.User=privilegedUser{Handle:digest(token()),Name:a.Name}
        state.Stage="register-primary"
    }else{
        var data []byte
        if (cmd.Action!="identity-register" && cmd.Action!="identity-test") || len(cmd.Response)==0{return reject()}
        err=tx.QueryRowContext(ctx,"DELETE FROM rx_security_requests WHERE session_digest=$1 AND action=$2 AND target='' AND expires>clock_timestamp() RETURNING ceremony",digest(raw),cmd.Action).Scan(&data)
        if err==sql.ErrNoRows{return reject()}
        if err!=nil{return nil,err}
        if json.Unmarshal(data,&state)!=nil || state.User.Name!=a.Name{return reject()}
        registering:=cmd.Action=="identity-register"
        if registering && state.Stage!="register-primary" || !registering && state.Stage!="test-primary"{return reject()}
        key,e:=state.User.finish(s.privileged.rp,state.Session,requestForProof(r,cmd.Response),registering,false)
        if e!=nil{return reject()}
        if !registering{
            payload,e:=json.Marshal(key)
            if e!=nil{return nil,e}
            var id string
            e=tx.QueryRowContext(ctx,"INSERT INTO rx_identity_cases(account,user_handle,key_id,key_fingerprint,credential) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING RETURNING case_id::text",
                a.ID,state.User.Handle,key.ID,digest(string(key.PublicKey)),payload).Scan(&id)
            if e==sql.ErrNoRows{return reject()}
            if e!=nil{return nil,e}
            return map[string]string{"Case":id},audit(ctx,tx,a.ID,a.ID,"identity_key_proven")
        }
        state.User.Keys=[]wa.Credential{*key}
        state.Stage="test-primary"
    }
    options,e:=s.privileged.options(&state)
    if e!=nil{return nil,e}
    data,e:=json.Marshal(state)
    if e!=nil{return nil,e}
    next:="identity-register"
    if state.Stage=="test-primary"{next="identity-test"}
    _,e=tx.ExecContext(ctx,"INSERT INTO rx_security_requests(session_digest,action,target,ceremony,expires) VALUES($1,$2,'',$3,$4) ON CONFLICT(session_digest) DO UPDATE SET action=excluded.action,target='',ceremony=excluded.ceremony,expires=excluded.expires",
        digest(raw),next,data,state.Session.Expires)
    if e!=nil{return nil,e}
    return ceremonyView{Stage:next,Options:options},audit(ctx,tx,a.ID,a.ID,cmd.Action)
}
