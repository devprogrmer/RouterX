package platform

import (
    "bytes"
    "context"
    "database/sql"
    "encoding/json"
    "io"
    "mime"
    "net/http"
    "strings"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/advisor"
    wa "github.com/go-webauthn/webauthn/webauthn"
)

type privilegedService struct{
    rp *wa.WebAuthn
    origin string
    attempts limit
    catalogPublish,catalogReview,catalogPublishProof,catalogReviewProof limit
    accessAttempts,releaseAttempts,authorAttempts,financeAttempts,serviceAttempts,actorAttempts limit
}

func(s *Store) ConfigurePrivileged(origin string)error{
    rp,err:=privilegedRP(origin)
    if err!=nil{return denied}
    s.privileged=&privilegedService{rp:rp,origin:origin}
    return nil
}

type ceremonyState struct{
    Stage string
    User privilegedUser
    Session wa.SessionData
}
type enrollmentInput struct{
    Action,Name,Password,Permit string
    Separated bool
    Response json.RawMessage `json:",omitempty"`
}
type ceremonyView struct{
    Stage string
    Options any
}

func(p *privilegedService) input(w http.ResponseWriter,r *http.Request,out any)bool{
    w.Header().Set("Cache-Control","no-store")
    w.Header().Set("Content-Type","application/json")
    typ,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"))
    if p==nil || r.TLS==nil || r.URL.RawQuery!="" || r.Header.Get("Origin")!=p.origin ||
        "https://"+r.Host!=p.origin || r.Header.Get("X-RouterX")!="1" || err!=nil ||
        typ!="application/json" || !p.attempts.allow(r.RemoteAddr){return false}
    body,err:=io.ReadAll(http.MaxBytesReader(w,r.Body,65536))
    if err!=nil || !advisor.UniqueJSON(body){return false}
    dec:=json.NewDecoder(bytes.NewReader(body))
    dec.DisallowUnknownFields()
    return dec.Decode(out)==nil
}

const enrollmentCookie="__Host-rx-first-owner"

func(s *Store) enrollOwner(w http.ResponseWriter,r *http.Request){
    var in enrollmentInput
    if !s.privileged.input(w,r,&in){w.WriteHeader(403);return}
    ctx,cancel:=context.WithTimeout(r.Context(),6*time.Second)
    defer cancel()
    var grant string
    if in.Action=="claim"{
        process,secret,ok:=strings.Cut(in.Permit,".")
        if !ok || len(in.Response)>0 || in.Separated{w.WriteHeader(403);return}
        var err error
        grant,err=s.claimOwnerPermit(ctx,in.Name,in.Password,OwnerPermit{process,secret})
        if err!=nil{w.WriteHeader(403);return}
    }else{
        c,err:=r.Cookie(enrollmentCookie)
        if err!=nil || len(c.Value)!=64 || in.Name!="" || in.Password!="" || in.Permit!=""{w.WriteHeader(403);return}
        grant=c.Value
    }
    view,err:=s.advanceOwner(ctx,grant,in,r)
    if err!=nil{w.WriteHeader(403);return}
    if in.Action=="claim" || view.Stage=="complete"{
        age:=600
        if view.Stage=="complete"{age=-1;grant=""}
        http.SetCookie(w,&http.Cookie{Name:enrollmentCookie,Value:grant,Secure:true,HttpOnly:true,SameSite:http.SameSiteStrictMode,Path:"/",MaxAge:age})
    }
    json.NewEncoder(w).Encode(view)
}

// Lock in account-first order. A failed proof consumes the entire enrollment
// so no caller can retry a challenge against a previously tested primary.
func(s *Store) advanceOwner(ctx context.Context,grant string,in enrollmentInput,r *http.Request)(ceremonyView,error){
    var view ceremonyView
    err:=s.transaction(ctx,func(tx *sql.Tx)error{
        var id int64
        var name string
        if tx.QueryRowContext(ctx,`SELECT id,handle FROM rx_accounts WHERE id=(
            SELECT account FROM rx_owner_permits WHERE enrollment=$1)
            AND privileged_enrolled_at IS NULL AND role='admin' AND id=(SELECT account FROM rx_initial_owner) AND NOT blocked FOR UPDATE`,digest(grant)).Scan(&id,&name)!=nil{return denied}
        var data []byte
        if tx.QueryRowContext(ctx,`SELECT ceremony FROM rx_owner_permits WHERE account=$1 AND enrollment=$2
            AND expires>clock_timestamp() FOR UPDATE`,id,digest(grant)).Scan(&data)!=nil{return denied}
        var state ceremonyState
        if len(data)==0{
            if in.Action!="claim"{return denied}
            state.User=privilegedUser{Handle:digest(token()),Name:name}
            state.Stage="register-primary"
        }else{
            if json.Unmarshal(data,&state)!=nil || state.Stage!=in.Action{return denied}
            if !s.privileged.acceptStep(&state,in,r){
                if _,err:=tx.ExecContext(ctx,"DELETE FROM rx_owner_permits WHERE account=$1",id);err!=nil{return err}
                return audit(ctx,tx,id,id,"owner_proof_denied")
            }
        }
        view.Stage=state.Stage
        if state.Stage=="complete"{
            if len(state.User.Keys)!=2{return denied}
            for i,key:=range state.User.Keys{
                payload,err:=json.Marshal(key)
                if err!=nil{return err}
                if _,err=tx.ExecContext(ctx,`INSERT INTO rx_privileged_keys(credential_id,account,credential,backup,tested)
                    VALUES($1,$2,$3,$4,clock_timestamp())`,key.ID,id,payload,i==1);err!=nil{return err}
            }
            if tx.QueryRowContext(ctx,`DELETE FROM rx_owner_permits WHERE account=$1 AND expires>clock_timestamp()
                RETURNING account`,id).Scan(&id)!=nil{return denied}
            if _,err:=tx.ExecContext(ctx,`UPDATE rx_accounts SET privileged_enrolled_at=clock_timestamp(),
                privileged_handle=$1 WHERE id=$2`,state.User.Handle,id);err!=nil{return err}
            if err:=invalidate(ctx,tx,id);err!=nil{return err}
        }else{
            options,err:=s.privileged.options(&state)
            if err!=nil{return err}
            view.Options=options
            payload,err:=json.Marshal(state)
            if err!=nil{return err}
            if _,err=tx.ExecContext(ctx,"UPDATE rx_owner_permits SET ceremony=$1 WHERE account=$2",payload,id);err!=nil{return err}
        }
        return audit(ctx,tx,id,id,"owner_"+in.Action)
    })
    if err!=nil || view.Stage==""{return ceremonyView{},denied}
    return view,nil
}

func(p *privilegedService) options(st *ceremonyState)(any,error){
    u:=st.User
    var options any
    var session *wa.SessionData
    var err error
    switch st.Stage{
    case "approve-backup":
        st.Session=wa.SessionData{}
        return nil,nil
    case "register-primary","register-backup":
        options,session,err=u.registerOptions(p.rp)
    case "test-primary","test-backup":
        u.Keys=u.Keys[len(u.Keys)-1:]
        options,session,err=p.rp.BeginLogin(u)
    default:return nil,denied
    }
    if err!=nil{return nil,err}
    st.Session=*session
    return options,nil
}

func(p *privilegedService) acceptStep(st *ceremonyState,in enrollmentInput,r *http.Request)bool{
    if st.Stage=="approve-backup"{
        if !in.Separated || len(in.Response)!=0{return false}
        st.Stage="register-backup"
        return true
    }
    if in.Separated || len(in.Response)==0{return false}
    register:=strings.HasPrefix(st.Stage,"register-")
    backup:=strings.HasSuffix(st.Stage,"-backup")
    u:=st.User
    if !register{u.Keys=u.Keys[len(u.Keys)-1:]}
    proof:=requestForProof(r,in.Response)
    key,err:=u.finish(p.rp,st.Session,proof,register,backup)
    if err!=nil{return false}
    if register{
        st.User.Keys=append(st.User.Keys,*key)
        if backup{st.Stage="test-backup"}else{st.Stage="test-primary"}
    }else{
        st.User.Keys[len(st.User.Keys)-1]=*key
        if backup{st.Stage="complete"}else{st.Stage="approve-backup"}
    }
    return true
}
func requestForProof(r *http.Request,data []byte)*http.Request{
    proof:=r.Clone(r.Context())
    proof.Body=io.NopCloser(bytes.NewReader(data))
    proof.ContentLength=int64(len(data))
    return proof
}
