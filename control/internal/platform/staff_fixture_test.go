package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "net/http/httptest"
    "testing"
)

// Scope-specific downstream authorization fixtures start with two tested keys.
// OwnerCeremony, IdentityCase and OwnerBrowser cover actual enrollment separately.
func fixtureCredentials(t *testing.T)(privilegedUser,[]*keyFixture){
    t.Helper()
    rp,e:=privilegedRP(fixtureOrigin)
    must(t,e)
    user:=privilegedUser{Handle:digest(token()),Name:"fixture-staff"}
    keys:=[]*keyFixture{newKeyFixture(t),newKeyFixture(t)}
    r:=httptest.NewRequest("POST",fixtureOrigin,nil)
    for i,k:=range keys{
        _,session,e:=user.registerOptions(rp)
        must(t,e)
        key,e:=user.finish(rp,*session,requestForProof(r,k.answer(t,session.Challenge,true,5)),true,i==1)
        must(t,e)
        user.Keys=append(user.Keys,*key)
        _,session,e=rp.BeginLogin(user)
        must(t,e)
        key,e=user.finish(rp,*session,requestForProof(r,k.answer(t,session.Challenge,false,5)),false,i==1)
        must(t,e)
        user.Keys[i]=*key
    }
    return user,keys
}

func storeFixtureCredentials(ctx context.Context,tx *sql.Tx,id int64,scope string,u privilegedUser)error{
    for i,key:=range u.Keys{
        data,e:=json.Marshal(key)
        if e!=nil{return e}
        if _,e=tx.ExecContext(ctx,"INSERT INTO rx_privileged_keys(credential_id,account,credential,backup,tested) VALUES($1,$2,$3,$4,clock_timestamp())",key.ID,id,data,i==1);e!=nil{return e}
    }
    _,e:=tx.ExecContext(ctx,"UPDATE rx_accounts SET privileged_handle=$1,privileged_enrolled_at=clock_timestamp(),enrolled_scope=nullif($2,'') WHERE id=$3",u.Handle,scope,id)
    return e
}

func fixtureSession(ctx context.Context,tx *sql.Tx,raw,scope string,u privilegedUser)error{
    var id int64
    e:=tx.QueryRowContext(ctx,"SELECT account FROM rx_sessions WHERE digest=$1",digest(raw)).Scan(&id)
    if e!=nil{return e}
    var existing bool
    if e=tx.QueryRowContext(ctx,"SELECT privileged_enrolled_at IS NOT NULL FROM rx_accounts WHERE id=$1 FOR UPDATE",id).Scan(&existing);e!=nil{return e}
    if !existing{
        if e=storeFixtureCredentials(ctx,tx,id,scope,u);e!=nil{return e}
    }
    _,e=tx.ExecContext(ctx,"UPDATE rx_sessions SET verified_at=clock_timestamp(),verified_key=$1 WHERE digest=$2",u.Keys[0].ID,digest(raw))
    return e
}

func qualifyFixtureSession(t *testing.T,s *Store,raw,scope string){
    t.Helper()
    u,_:=fixtureCredentials(t)
    must(t,s.transaction(t.Context(),func(tx *sql.Tx)error{return fixtureSession(t.Context(),tx,raw,scope,u)}))
}
