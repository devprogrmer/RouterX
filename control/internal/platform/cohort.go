package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/advisor"
    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func ruleScope(policy []byte,rule catalog.Rule) []byte {
    scoped,err:=json.Marshal(struct{Policy []byte; Rule catalog.Rule}{digest(string(policy)),rule})
    if err!=nil {return nil}
    return digest(string(scoped))
}

// Match one unambiguous current cell. Never merge access types, providers,
// catalog revisions or destinations. Return only an internal policy binding.
// An unbound operator review gets no pin and cannot enter a game grant.
func (s *Store) controllerCohort(ctx context.Context,tx *sql.Tx,pair string,e advisor.Evidence,now time.Time)([]byte,error) {
    v:=s.issuer
    if v==nil {return nil,nil}
    var raw []byte
    var revision int64
    err:=tx.QueryRowContext(ctx,`SELECT policy,revision FROM rx_catalog WHERE authority=$1
        AND expires>clock_timestamp() FOR SHARE`,[]byte(v.root)).Scan(&raw,&revision)
    if err==sql.ErrNoRows {return nil,nil}
    if err!=nil {return nil,err}
    c,err:=catalog.Inspect(raw,v.root)
    if err!=nil || c.Version!=uint64(revision) || c.Version<v.revision || c.Expires<=now.Unix() {return nil,denied}
    var scope []byte
    for _,rule:=range c.Rules {
        if rule.Pair!=pair {continue}
        if scope!=nil || rule.Category!="gameplay" || rule.Transport!="adaptive" {return nil,denied}
        scope=ruleScope(raw,rule)
        if scope==nil {return nil,denied}
    }
    if scope==nil {return nil,nil}
    day,slot:=ispBucket(now)
    var cells,matches int
    err=tx.QueryRowContext(ctx,`WITH latest AS (
        SELECT DISTINCT ON (access,provider,participant) access,provider,participant,day_no,vote
        FROM rx_isp_votes WHERE scope=$1 AND slot=$2 AND day_no BETWEEN $3::bigint-13 AND $3
        ORDER BY access,provider,participant,day_no DESC), cohorts AS (
        SELECT count(*) n,count(DISTINCT day_no) days,count(*) FILTER(WHERE day_no>=$3::bigint-1) recent,
        count(*) FILTER(WHERE vote=1) p,count(*) FILTER(WHERE vote=-1) r
        FROM latest GROUP BY access,provider HAVING count(*)>=10 AND count(DISTINCT day_no)>=3
        AND count(*) FILTER(WHERE day_no>=$3::bigint-1)>=3)
        SELECT count(*),count(*) FILTER(WHERE n=$4 AND days=$5 AND recent=$6 AND p=$7 AND r=$8) FROM cohorts`,
        scope,slot,day,e.Participants,e.Days,e.Recent,e.PrimaryVotes,e.ReserveVotes).Scan(&cells,&matches)
    if err!=nil || cells!=1 || matches!=1 {return nil,denied}
    return digest(string(raw)),nil
}
