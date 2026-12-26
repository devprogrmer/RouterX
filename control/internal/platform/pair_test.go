package platform

import (
    "crypto/ed25519"
    "database/sql"
    "encoding/json"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/fabric"
    "github.com/devprogrmer/RouterX/control/internal/pairview"
)

func TestPairReviewIsolation(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    key,signer,err:=ed25519.GenerateKey(nil)
    must(t,err)
    now:=time.Now().Unix()
    plan:=fabric.Snapshot{Generation:7,NotBefore:now-10,Expires:now+120,Nodes:[]fabric.Node{
        {ID:"entry",Region:"a",Role:"ingress",PublicKey:[32]byte{1},MaxLinks:2,State:"active"},
        {ID:"exit",Region:"b",Role:"egress",PublicKey:[32]byte{2},MaxLinks:3,State:"active"},
    },Edges:[]fabric.Edge{{From:"entry",To:"exit"}}}
    data,err:=json.Marshal(plan)
    must(t,err)
    s.observation=observation{key:key,plan:append(data,ed25519.Sign(signer,append([]byte(fabric.Domain),data...))...)}
    login:=func(admin bool)string{
        user,pass:="pair"+token()[:12],token()
        _,err:=s.register(ctx,user,pass,"",false)
        must(t,err)
        if admin {
            _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle=$1",user)
            must(t,err)
            deferRole:=user
            t.Cleanup(func(){
                _,e:=s.db.Exec("UPDATE rx_accounts SET role='player' WHERE handle=$1",deferRole)
                must(t,e)
            })
        }
        must(t,err)
        session,err:=s.login(ctx,user,pass)
        must(t,err)
        return session
    }
    alice,bob,player:=login(true),login(true),login(false)
    call:=func(raw,op string,j pairview.Job)(pairview.Report,error){
        var r pairview.Report
        err:=s.authorized(ctx,raw,true,func(tx *sql.Tx,a account)error{
            var e error
            r,e=s.pairReview(ctx,tx,a,"admin-pair-"+op,j)
            return e
        })
        return r,err
    }
    j:=pairview.Job{From:"entry",To:"exit",Generation:"7"}
    if _,err:=call(player,"prepare",j);err==nil{t.Fatal("player allowed")}
    for _,op:=range []string{"check","cancel"}{
        ready,err:=call(alice,"prepare",j)
        must(t,err)
        if _,err=call(bob,op,ready.Job);err==nil{t.Fatal("cross operator")}
        if _,err=call(alice,"create",ready.Job);err==nil{t.Fatal("creation allowed")}
        result,err:=call(alice,op,ready.Job)
        must(t,err)
        if !result.Valid() || op=="check" && result.State!="inconclusive" || op=="cancel" && result.State!="cancelled"{t.Fatal("incorrect result")}
        if _,err=call(alice,op,ready.Job);err==nil{t.Fatal("replay")}
    }
}
