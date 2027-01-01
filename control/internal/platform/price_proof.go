package platform

import (
    "context"
    "database/sql"
    "encoding/base64"
    "encoding/hex"
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/devprogrmer/RouterX/control/internal/advisor"
    wa "github.com/go-webauthn/webauthn/webauthn"
)

func protectedMutation(op string)bool{
    switch op{
    case "admin-campaign","admin-grant","admin-block","admin-revoke","admin-subscription","admin-release",
        "admin-gateway","admin-gateway-reload","admin-checkout-policy","admin-trial-policy","admin-trial-review","admin-notice-policy","admin-notice-test","admin-refund-policy","admin-refund-own","admin-refund-single","admin-refund-dispatch","admin-refund-approve","admin-refund-submit","admin-refund-initiate","admin-refund-finance","admin-stop-renewal",
        "admin-approve-relief","admin-relief","admin-end-play","admin-phone","admin-phone-policy":
        return true
    }
    return priceMutation(op)
}

// Preserve the original pricing and enrollment IP budget. The newly protected
// operation families each have a bounded IP budget and a second actor budget.
func (s *Store) operationProof(ctx context.Context,r *http.Request,raw,op string,body []byte)(any,error){
    if priceMutation(op){return s.priceProof(ctx,r,raw,op,body)}
    p:=s.privileged
    if p==nil || !protectedMutation(op) || r.URL.RawQuery!="" || r.Header.Get("Origin")!=p.origin ||
        "https://"+r.Host!=p.origin || len(r.Header.Values("X-RouterX-Proof"))!=1{return nil,denied}
    proof:=r.Header.Get("X-RouterX-Proof")
    if proof=="" || len(proof)>8192{return nil,denied}
    budget:=&p.accessAttempts
    switch op{
    case "admin-release":
        // Apply the separate author and publisher IP budgets after resolving
        // the verified role, without trusting any client-supplied role.
        return s.boundProof(ctx,r,raw,op,body,proof)
    case "admin-subscription","admin-gateway","admin-gateway-reload","admin-checkout-policy","admin-trial-policy","admin-trial-review","admin-notice-policy","admin-notice-test","admin-refund-policy","admin-refund-own","admin-refund-single","admin-refund-dispatch","admin-refund-approve","admin-refund-submit","admin-refund-initiate","admin-refund-finance",
        "admin-campaign","admin-approve-relief","admin-relief":budget=&p.financeAttempts
    case "admin-stop-renewal","admin-phone","admin-phone-policy","admin-end-play":budget=&p.serviceAttempts
    }
    if !budget.allow(r.RemoteAddr){return nil,denied}
    return s.boundProof(ctx,r,raw,op,body,proof)
}

func priceMutation(op string) bool {
    switch op {
    case "admin-plan","admin-discount","admin-expire-discount":
        return true
    }
    return false
}

// Bind the exact bytes already parsed by the HTTP handler. The first POST
// returns only a challenge. Commit consumption before executing the operation,
// so a rejected business transaction cannot restore a used assertion.
// The action itself rechecks the live session, desk scope and policy version.
func (s *Store) priceProof(ctx context.Context,r *http.Request,raw,op string,body []byte)(any,error) {
    p:=s.privileged
    proof:=r.Header.Get("X-RouterX-Proof")
    if p==nil || r.URL.RawQuery!="" || r.Header.Get("Origin")!=p.origin || "https://"+r.Host!=p.origin ||
        len(r.Header.Values("X-RouterX-Proof"))!=1 || proof=="" || len(proof)>8192 || !p.attempts.allow(r.RemoteAddr) {
        return nil,denied
    }
    return s.boundProof(ctx,r,raw,op,body,proof)
}

func (s *Store) boundProof(ctx context.Context,r *http.Request,raw,op string,body []byte,proof string)(any,error){
    p:=s.privileged
    target:=hex.EncodeToString(digest(string(body)))
    var options any
    accepted:=false
    err:=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        role,err:=deskScope(ctx,tx,a,raw)
        if err!=nil || role=="" {return denied}
        required:=permissions[op]
        if op=="admin-release"{required="publisher"}
        if op=="admin-catalog-approve" || op=="admin-catalog-withdraw" {
            if role!="catalog-review"{return denied}
        }else if role!="owner" && role!=required {return denied}
        if op=="admin-release"{
            budget:=&p.releaseAttempts
            if role=="owner"{budget=&p.authorAttempts}
            if !budget.allow(r.RemoteAddr){return denied}
        }
        if proof=="begin" && !p.actorAttempts.allow(strconv.FormatInt(a.ID,10)+":1"){return denied}
        id,u,err:=privilegedIdentity(ctx,tx,raw)
        if err!=nil || id!=a.ID || len(u.Keys)==0 { return denied }
        if proof=="begin" {
            opts,session,e:=p.rp.BeginLogin(u)
            if e!=nil { return e }
            statement,e:=json.Marshal([]string{"routerx-operation-v1",session.Challenge,op,target})
            if e!=nil { return e }
            opts.Response.Challenge=statement
            session.Challenge=base64.RawURLEncoding.EncodeToString(statement)
            data,e:=json.Marshal(session)
            if e!=nil { return e }
            _,e=tx.ExecContext(ctx,`INSERT INTO rx_security_requests(session_digest,action,target,ceremony,expires)
                VALUES($1,$2,$3,$4,$5) ON CONFLICT(session_digest) DO UPDATE SET action=excluded.action,
                target=excluded.target,ceremony=excluded.ceremony,expires=excluded.expires`,
                digest(raw),"operation/"+op,target,data,session.Expires)
            if e!=nil { return e }
            options=opts
            return audit(ctx,tx,id,id,"operation_challenge")
        }
        var data []byte
        var session wa.SessionData
        var matches bool
        err=tx.QueryRowContext(ctx,`DELETE FROM rx_security_requests WHERE session_digest=$1
            AND action LIKE 'operation/%'
            RETURNING ceremony,action=$2 AND target=$3 AND expires>clock_timestamp()`,
            digest(raw),"operation/"+op,target).Scan(&data,&matches)
        if err!=nil && err!=sql.ErrNoRows { return err }
        assertion,e:=base64.StdEncoding.Strict().DecodeString(proof)
        reject:=func()error{return audit(ctx,tx,id,id,"operation_proof_denied")}
        if !matches || e!=nil || !advisor.UniqueJSON(assertion) || json.Unmarshal(data,&session)!=nil { return reject() }
        key,e:=u.finish(p.rp,session,requestForProof(r,assertion),false,false)
        if e!=nil { return reject() }
        credential,e:=json.Marshal(key)
        if e!=nil { return e }
        if e=tx.QueryRowContext(ctx,`UPDATE rx_privileged_keys SET credential=$1,tested=clock_timestamp()
            WHERE account=$2 AND credential_id=$3 AND revoked IS NULL RETURNING account`,credential,id,key.ID).Scan(&id);e!=nil{return e}
        accepted=true
        return audit(ctx,tx,id,id,"operation_proof_verified")
    })
    if err!=nil || options==nil && !accepted { return nil,denied }
    return options,nil
}
