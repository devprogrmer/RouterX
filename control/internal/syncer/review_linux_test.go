package syncer

import (
    "testing"
    "github.com/devprogrmer/RouterX/control/internal/pairview"
    "github.com/devprogrmer/RouterX/control/internal/transport"
)

func TestDirectionalOperatorReport(t *testing.T) {
    plan,now:=frozenFixture(t)
    job:=pairview.Job{From:"entry",To:"exit",Generation:"7",Profile:transport.Wire,Family:4,ID:"0123456789abcdef0123456789abcdef"}
    good:=syntheticTrial(plan.policy,now,transport.Wire,30000)
    for _,tc:=range []struct{
        state,forward,reverse string
        modify func(*pairTrial)
    }{
        {"passed","passed","passed",func(*pairTrial){}},
        {"denied","skipped","skipped",func(r *pairTrial){r.leaves[0][0]++}},
        {"auth_failed","skipped","skipped",func(r *pairTrial){r.result.Handshake=false}},
        {"timeout","passed","timeout",func(r *pairTrial){r.result.Timeout=true;r.result.Delivered[1]=0}},
        {"partial","partial","passed",func(r *pairTrial){r.result.Delivered[0]--;r.result.Payload="partial"}},
        {"degraded","passed","passed",func(r *pairTrial){r.window.busy=r.window.capacity}},
        {"inconclusive","passed","passed",func(r *pairTrial){r.window=pairWindow{}}},
        {"expired","skipped","skipped",func(r *pairTrial){r.request.Until=now}},
        {"cancelled","skipped","skipped",func(r *pairTrial){r.result.Payload="canceled"}},
    }{
        row:=good
        tc.modify(&row)
        r:=plan.report(plan.policy,now,job,row)
        if !r.Valid() || r.State!=tc.state || r.Forward!=tc.forward || r.Reverse!=tc.reverse{
            t.Fatalf("want %s, got %s %s %s",tc.state,r.State,r.Forward,r.Reverse)
        }
    }
}
