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
    // Exercise partial outage, scheduled admission and stale load masking
    // inside one transaction. No fixture rows escape to the next test.
    tx,err:=s.db.BeginTx(ctx,nil)
    must(t,err)
    defer tx.Rollback()
    blob:=s.currentPlan()
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_fabric_heads(authority,generation,parent,intent,snapshot,scheduled,paused)
        VALUES($1,7,$2,$2,$3,true,true)`,[]byte(key),make([]byte,32),blob)
    must(t,err)
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_link_reports(node,digest,observed,link,load_pct)
        VALUES('entry',$1,$2,'absent',94) ON CONFLICT(node) DO UPDATE SET
        digest=$1, observed=$2,link='absent',load_pct=94`,digest(string(data)),now)
    must(t,err)
    for _,state:=range []string{"paused","scheduled","manual"}{
        summary,err:=s.operationSummary(ctx,tx,blob,time.Unix(now,0))
        must(t,err)
        var rows []struct{Recovery string}
        must(t,json.Unmarshal(summary,&rows))
        if len(rows)!=1 || rows[0].Recovery!=state{t.Fatal("recovery state",state)}
        _,err=tx.ExecContext(ctx,"UPDATE rx_fabric_heads SET paused=false,scheduled=$2 WHERE authority=$1",[]byte(key),state=="paused")
        must(t,err)
    }
    nodes:=s.desired(blob,time.Unix(now,0))
    for _,age:=range []int64{0,15}{
        links,err:=s.linkViews(ctx,tx,blob,nodes,time.Unix(now+age,0))
        must(t,err)
        if len(links)!=2 || links[1].Link!="missing"{t.Fatal("partial outage")}
        if age==0 && (links[0].Link!="absent" || links[0].Load==nil || *links[0].Load!=94){t.Fatal("missing fault")}
        if age==15 && (links[0].Link!="stale" || links[0].Load!=nil){t.Fatal("expired capacity")}
    }
    must(t,tx.Rollback())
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
        if err==nil && admin{qualifyFixtureSession(t,s,session,"")}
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
    j:=pairview.Job{From:"entry",To:"exit",Generation:"7",Profile:"wireguard/1",Family:4}
    if _,err:=call(player,"prepare",j);err==nil{t.Fatal("player allowed")}
    // A hosted controller fixture publishes an asymmetric result. Verify the
    // operator boundary independently of the transport's enrolled trial test.
    review,err:=call(alice,"retest",j)
    must(t,err)
    _,err=s.db.ExecContext(ctx,"UPDATE rx_pair_reviews SET trial='hosted' WHERE id=$1",review.Job.ID)
    must(t,err)
    progress,err:=call(alice,"check",review.Job)
    must(t,err)
    if progress.State!="running"{t.Fatal("lost running review")}
    _,err=s.db.ExecContext(ctx,`UPDATE rx_pair_reviews SET outcome='partial',forward_state='passed',
        reverse_state='partial' WHERE id=$1`,review.Job.ID)
    must(t,err)
    if _,err=call(alice,"check",review.Job);err==nil{t.Fatal("missing controller head")}
    _,err=s.db.ExecContext(ctx,`INSERT INTO rx_fabric_heads(authority,generation,parent,intent,snapshot)
        VALUES($1,7,$2,$2,$3)`,[]byte(key),make([]byte,32),blob)
    must(t,err)
    defer s.db.Exec("DELETE FROM rx_fabric_heads WHERE authority=$1",[]byte(key))
    if _,err=call(bob,"check",review.Job);err==nil{t.Fatal("cross operator result")}
    completed,err:=call(alice,"check",review.Job)
    must(t,err)
    if completed.State!="partial" || completed.Forward!="passed" || completed.Reverse!="partial"{t.Fatal("directions")}
    expired,err:=call(alice,"prepare",j)
    must(t,err)
    _,err=s.db.ExecContext(ctx,"UPDATE rx_pair_reviews SET expires=clock_timestamp() WHERE id=$1",expired.Job.ID)
    must(t,err)
    if _,err=call(alice,"check",expired.Job);err==nil{t.Fatal("expired review")}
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
