package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "net/http"
    "time"

    wa "github.com/go-webauthn/webauthn/webauthn"
)

// Use the same account-first locking order as authorized and key revocation.
func privilegedIdentity(ctx context.Context,tx *sql.Tx,raw string)(int64,privilegedUser,error){
    var u privilegedUser
    var id int64
    if tx.QueryRowContext(ctx,`SELECT id,handle,privileged_handle FROM rx_accounts WHERE NOT blocked
        AND id=(SELECT account FROM rx_sessions WHERE digest=$1 AND expires>clock_timestamp())
        FOR UPDATE`,digest(raw)).Scan(&id,&u.Name,&u.Handle)!=nil{return 0,u,denied}
    if len(u.Handle)==0{return id,u,nil}
    rows,err:=tx.QueryContext(ctx,`SELECT credential FROM rx_privileged_keys
        WHERE account=$1 AND revoked IS NULL ORDER BY credential_id FOR UPDATE`,id)
    if err!=nil{return 0,u,err}
    defer rows.Close()
    for rows.Next(){
        var data []byte
        var key wa.Credential
        if rows.Scan(&data)!=nil || json.Unmarshal(data,&key)!=nil{return 0,u,denied}
        u.Keys=append(u.Keys,key)
    }
    return id,u,rows.Err()
}

func(s *Store) beginPrivilegedLogin(ctx context.Context,raw string)(any,error){
    var result any=struct{}{}
    err:=s.transaction(ctx,func(tx *sql.Tx)error{
        id,u,err:=privilegedIdentity(ctx,tx,raw)
        if err!=nil{return err}
        if len(u.Handle)==0{return nil}
        if s.privileged==nil || len(u.Keys)==0{return denied}
        options,session,err:=s.privileged.rp.BeginLogin(u)
        if err!=nil{return err}
        data,err:=json.Marshal(session)
        if err!=nil{return err}
        if tx.QueryRowContext(ctx,`UPDATE rx_sessions SET privileged_challenge=$1,expires=least(expires,$2)
            WHERE digest=$3 AND account=$4 AND verified_at IS NULL AND privileged_challenge IS NULL
            AND expires>clock_timestamp() RETURNING account`,data,session.Expires,digest(raw),id).Scan(&id)!=nil{return denied}
        result=options
        return audit(ctx,tx,id,id,"privileged_challenge")
    })
    return result,err
}

func(s *Store) finishPrivilegedLogin(w http.ResponseWriter,r *http.Request){
    var in struct{Response json.RawMessage}
    c,err:=r.Cookie(cookie)
    if err!=nil || len(c.Value)!=64 || !s.privileged.input(w,r,&in){w.WriteHeader(403);return}
    ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second)
    defer cancel()
    next:=token()
    accepted:=false
    err=s.transaction(ctx,func(tx *sql.Tx)error{
        id,u,err:=privilegedIdentity(ctx,tx,c.Value)
        if err!=nil || len(u.Handle)!=32{return denied}
        var data []byte
        if tx.QueryRowContext(ctx,`DELETE FROM rx_sessions WHERE account=$1 AND digest=$2
            AND privileged_challenge IS NOT NULL AND verified_at IS NULL RETURNING privileged_challenge`,
            id,digest(c.Value)).Scan(&data)!=nil{return denied}
        var session wa.SessionData

        if json.Unmarshal(data,&session)!=nil{return denied}
        proof:=requestForProof(r,in.Response)
        key,err:=u.finish(s.privileged.rp,session,proof,false,false)
        if err!=nil{return audit(ctx,tx,id,id,"privileged_denied")}
        encoded,err:=json.Marshal(key)
        if err!=nil{return err}
        var backup bool
        if tx.QueryRowContext(ctx,`UPDATE rx_privileged_keys SET credential=$1,tested=clock_timestamp()
            WHERE account=$2 AND credential_id=$3 AND revoked IS NULL RETURNING backup`,encoded,id,key.ID).Scan(&backup)!=nil{return denied}
        if !validPrivilegedKey(key,backup){return audit(ctx,tx,id,id,"privileged_denied")}
        if _,err=tx.ExecContext(ctx,`INSERT INTO rx_sessions(digest,account,expires,verified_at,verified_key)
            VALUES($1,$2,clock_timestamp()+interval '8 hours',clock_timestamp(),$3)`,digest(next),id,key.ID);err!=nil{return err}
        accepted=true
        return audit(ctx,tx,id,id,"privileged_verified")
    })
    if err!=nil || !accepted{w.WriteHeader(403);return}
    http.SetCookie(w,&http.Cookie{Name:cookie,Value:next,Path:"/",MaxAge:28800,Secure:true,HttpOnly:true,SameSite:http.SameSiteStrictMode})
    json.NewEncoder(w).Encode(struct{}{})
}
