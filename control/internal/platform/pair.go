package platform

import (
    "context"
    "crypto/sha256"
    "database/sql"
    "encoding/json"
    "strings"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/pairview"
)

// Only signed directed edges are eligible. A recent node report cannot
// establish per-direction delivery or authorize a forwarding assignment.
func eligiblePair(nodes []publicNode,j pairview.Job) bool {
    var from,to bool
    for _,n:=range nodes {
        if n.Generation!=j.Generation || n.State!="active"{continue}
        if n.Node==j.To {to=true}
        if n.Node==j.From {
            for _,id:=range strings.Split(n.Outbound,", "){if id==j.To{from=true}}
        }
    }
    return from && to
}

func (s *Store) pairReview(ctx context.Context,tx *sql.Tx,a account,op string,j pairview.Job)(pairview.Report,error){
    var r pairview.Report
    if a.Role!="admin" || !j.Valid(){return r,denied}
    now:=time.Now()
    blob:=s.currentPlan()
    nodes:=s.desired(blob,now)
    if !eligiblePair(nodes,j){return r,denied}
    pin:=sha256.Sum256(blob[:len(blob)-64])
    r.Forward,r.Reverse="skipped","skipped"
    switch op {
    case "admin-pair-prepare","admin-pair-retest":
        if j.ID!=""{return r,denied}
        j.ID=token()[:32]
        r.State="ready"
        r.Expires=min(now.Unix()+60,nodes[0].Expires.Unix())
        if _,err:=tx.ExecContext(ctx,"DELETE FROM rx_pair_reviews WHERE actor=$1 AND expires<=clock_timestamp()",a.ID);err!=nil{return r,err}
        result,err:=tx.ExecContext(ctx,`INSERT INTO rx_pair_reviews(id,actor,src,dst,pin,expires,profile,family)
            SELECT $1,$2,$3,$4,$5,to_timestamp($6),$7,$8
            WHERE (SELECT count(*) FROM rx_pair_reviews WHERE actor=$2)<8`,j.ID,a.ID,j.From,j.To,pin[:],r.Expires,j.Profile,j.Family)
        if err!=nil{return r,err}
        if n,err:=result.RowsAffected();err!=nil || n!=1{return r,denied}
    case "admin-pair-check","admin-pair-cancel":
        if j.ID==""{return r,denied}
        var result,forward,reverse sql.NullString
        var running bool
        var evidence []byte
        if err:=tx.QueryRowContext(ctx,`SELECT trial IS NOT NULL AND outcome IS NULL, extract(epoch FROM expires)::bigint
            FROM rx_pair_reviews WHERE actor=$1 AND id=$2 AND src=$3 AND dst=$4 AND pin=$5 AND profile=$6 AND family=$7 AND expires>clock_timestamp()
            FOR UPDATE`,a.ID,j.ID,j.From,j.To,pin[:],j.Profile,j.Family).Scan(&running,&r.Expires);err!=nil{return r,denied}
        if running && op=="admin-pair-check" {
            r.Job,r.State=j,"running"
            return r,nil
        }
        if err:=tx.QueryRowContext(ctx,`DELETE FROM rx_pair_reviews
            WHERE actor=$1 AND id=$2 AND src=$3 AND dst=$4 AND pin=$5 AND profile=$6 AND family=$7 AND expires>clock_timestamp()
            RETURNING extract(epoch FROM expires)::bigint,outcome,forward_state,reverse_state,evidence`,a.ID,j.ID,j.From,j.To,pin[:],j.Profile,j.Family).Scan(&r.Expires,&result,&forward,&reverse,&evidence);err!=nil{return r,denied}
        r.State="cancelled"
        if op=="admin-pair-check" && result.Valid {
            var current bool
            if err:=tx.QueryRowContext(ctx,`SELECT snapshot=$1 AND NOT paused FROM rx_fabric_heads
                WHERE authority=$2 FOR SHARE`,blob,s.observation.key).Scan(&current);err!=nil || !current{return r,denied}
            r.Job,r.State,r.Forward,r.Reverse=j,result.String,forward.String,reverse.String
            if len(evidence)>0 && json.Unmarshal(evidence,&r.Evidence)!=nil{return r,denied}
            if !r.Valid() || r.State=="ready"{return r,denied}
        }else if op=="admin-pair-check" {
            reports,err:=s.linkViews(ctx,tx,blob,nodes,now)
            if err!=nil{return r,err}
            // No controller trial was published for this request.
            // Report missing prerequisites, never synthesize trial results.
            r.State="unsupported"
            for _,v:=range reports {
                if v.Node!=j.From && v.Node!=j.To{continue}
                switch v.Link {
                case "stale": r.State="expired"
                case "missing": if r.State!="expired"{r.State="inconclusive"}
                }
            }
        }
    default:return r,denied
    }
    r.Job=j
    return r,audit(ctx,tx,a.ID,a.ID,"pair_"+r.State)
}
