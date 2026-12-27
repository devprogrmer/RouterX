package platform

import (
    "context"
    "database/sql"
    "encoding/hex"
    "errors"
    "testing"

    "github.com/devprogrmer/RouterX/control/internal/advisor"
)

type unavailableModel struct{}
func (unavailableModel) Recommend(context.Context,advisor.Window)([]byte,error) {
    panic("fabric consulted inference")
}

func TestControlledRecovery(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    s.model=unavailableModel{}
    f:=startFleet(t,s)
    f.healthy(t)
    var admin account
    admin.Role="admin"
    must(t,s.db.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
        VALUES('policy-admin',$1,$2,$3,'admin') RETURNING id`,digest(token()),digest(token()),digest(token())).Scan(&admin.ID))
    root:=hex.EncodeToString(f.root)
    target:=f.plan.Nodes[1]
    policy:=root+"/"+target.ID+"/"+hex.EncodeToString(target.PublicKey[:])
    p:=request{Name:target.ID,Pair:root,Revision:1}
    run:=func(a account,op string,shouldPass,abort bool){
        t.Helper()
        simulated:=errors.New("abort")
        err:=s.transaction(ctx,func(tx *sql.Tx)error{
            _,e:=s.execute(ctx,tx,a,op,p,"")
            if e==nil && abort {return simulated}
            return e
        })
        if abort && err!=simulated || !abort && ((err==nil)!=shouldPass) {t.Fatal(op,err)}
    }
    const isolate="admin-quarantine"
    const restore="admin-recover-node"
    f.report(t,target.ID,"mismatch",10,0,8)
    run(admin,isolate,false,false)
    s.controllerTarget=policy
    run(account{ID:admin.ID,Role:"player"},isolate,false,false)
    run(admin,"admin-exec",false,false)
    p.Name="exit-b"
    run(admin,isolate,false,false)
    p.Name=target.ID
    f.report(t,target.ID,"mismatch",10,20,8)
    run(admin,isolate,false,false)
    f.healthy(t)
    run(admin,isolate,false,false)
    f.report(t,target.ID,"mismatch",10,0,8)
    f.report(t,"exit-b","unassigned",98,0,8)
    run(admin,isolate,false,false)
    f.healthy(t)
    f.report(t,target.ID,"mismatch",10,0,8)
    run(admin,isolate,true,true)
    run(admin,isolate,true,false)
    run(admin,isolate,false,false)
    run(admin,restore,false,false)
    f.healthy(t)
    f.step(t,false)
    if len(f.plan.Edges)!=1 || f.plan.Edges[0].To!="exit-b" || f.plan.Nodes[1].State!="quarantine" {t.Fatal("fence not enforced")}
    f.healthy(t)
    run(admin,restore,false,false) // old generation
    p.Revision=2
    f.report(t,target.ID,"unassigned",10,0,1)
    run(admin,restore,false,false)
    f.healthy(t)
    run(admin,restore,true,false)
    run(admin,restore,false,false)
    f.step(t,false)
    if f.plan.Nodes[1].State!="active" || len(f.plan.Edges)!=1 {t.Fatal("failed recovery")}
    var count int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_events WHERE actor=$1 AND kind LIKE 'controller.%'",admin.ID).Scan(&count))
    if count!=2 {t.Fatal("non-atomic audit",count)}
}
