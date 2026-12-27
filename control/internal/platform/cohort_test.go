package platform

import (
    "errors"
    "crypto/ed25519"
    "database/sql"
    "encoding/json"
    "fmt"
    "net/netip"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/advisor"
    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestControllerCohort(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    root,key,err:=ed25519.GenerateKey(nil)
    must(t,err)
    now:=time.Now()
    day,slot:=ispBucket(now)
    rule:=catalog.Rule{Game:"isp-title",Region:"ci",Category:"gameplay",Transport:"adaptive",
        Application:catalog.Fingerprint([]byte("fixture-game")),Pair:"isp-pair",Target:netip.MustParseAddrPort("192.0.2.3:49000")}
    policy:=catalog.Catalog{Version:1,Expires:now.Unix()+3600,Rules:[]catalog.Rule{rule}}
    raw,err:=json.Marshal(policy)
    must(t,err)
    raw=append(raw,ed25519.Sign(key,append([]byte(catalog.Domain),raw...))...)
    must(t,s.initializeCatalog(ctx,root,policy,raw))
    s.issuer=&issuer{root:root,revision:1}
    rollback:=errors.New("discard cohort")
    err=s.transaction(ctx,func(tx *sql.Tx)error{
        e:=advisor.Evidence{Participants:10,Days:3,Recent:7,PrimaryVotes:10}
        check:=func(want bool){
            t.Helper()
            pin,err:=s.controllerCohort(ctx,tx,rule.Pair,e,now)
            if (err==nil && len(pin)==32)!=want {t.Fatal("cohort decision",want,err)}
        }
        check(false)
        for i:=0;i<10;i++ {
            _,err:=tx.ExecContext(ctx,`WITH player AS (
                INSERT INTO rx_accounts(handle,salt,digest,recovery,role) VALUES($1,$2,$3,$4,'player') RETURNING id),
                consent AS (INSERT INTO rx_isp_consent(account) SELECT id FROM player RETURNING participant)
                INSERT INTO rx_isp_votes(participant,day_no,slot,access,provider,scope,vote)
                SELECT participant,$5,$6,'fixed',1,$7,1 FROM consent`,
                fmt.Sprintf("cohort-%d",i),digest(token()),digest(token()),digest(token()),day-int64(i%3),slot,ruleScope(raw,rule))
            must(t,err)
        }
        check(true)
        e.PrimaryVotes=9
        check(false)
        e.PrimaryVotes=10
        _,err:=tx.ExecContext(ctx,"DELETE FROM rx_isp_consent WHERE account=(SELECT id FROM rx_accounts WHERE handle='cohort-1')")
        must(t,err)
        check(false)
        return rollback
    })
    if err!=rollback {t.Fatal(err)}
}
