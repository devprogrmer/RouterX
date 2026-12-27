package platform

import (
	"context"
    "bytes"
	"database/sql"
	"errors"
    "encoding/json"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/advisor"
)

type Weight struct {
    policy []byte
	Revision   int64
	Pair       string
	Primary    int
	Source     string
	Confidence int
	At         time.Time
    Advice []advisor.Advice `json:",omitempty"`
    Forecast *Forecast `json:",omitempty"`
}

// A pair is a logical policy identifier. Neither an endpoint nor a grant
// can be inferred or created from it.
func weight(ctx context.Context, tx *sql.Tx, pair string, before int64) (Weight, error) {
	v := Weight{Pair: pair, Primary: 50, Source: "default"}
	err := tx.QueryRowContext(ctx, `SELECT revision,weight,source,confidence,at,controller_policy FROM rx_weights
 WHERE pair=$1 AND ($2::bigint=0 OR revision<$2) ORDER BY revision DESC LIMIT 1`, pair, before).Scan(&v.Revision, &v.Primary, &v.Source, &v.Confidence, &v.At,&v.policy)
	if errors.Is(err, sql.ErrNoRows) {
		return v, nil
	}
	return v, err
}

func (s *Store) adjust(ctx context.Context, tx *sql.Tx, a account, pair string, revision int64, w advisor.Window, undo bool) (Weight, error) {
	if a.Role != "admin" || !handle.MatchString(pair) {
		return Weight{}, denied
	}
	// Serialize advice across replicas, including calls to optional providers.
	var acquired bool
	if err := tx.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(7358423)").Scan(&acquired); err != nil || !acquired {
		return Weight{}, denied
	}
	prev, err := weight(ctx, tx, pair, 0)
	if err != nil || prev.Revision != revision {
		return Weight{}, denied
	}
	next := Weight{Pair: pair, Source: "rollback", Confidence: 100}
	if undo {
		if revision == 0 || prev.Source == "rollback" {
			return Weight{}, denied
		}
		older, err := weight(ctx, tx, pair, revision)
		if err != nil {
			return Weight{}, err
		}
		next.Primary = older.Primary
        next.policy=older.policy
	} else {
		var recent int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM rx_weights WHERE at>clock_timestamp()-interval '1 minute'").Scan(&recent); err != nil || recent >= 8 || time.Since(prev.At) < time.Minute {
			return Weight{}, denied
		}
		if !w.Trusted(time.Now()) { return Weight{},denied }
        next.policy,err=s.controllerCohort(ctx,tx,pair,w.Evidence,time.Now())
        if err!=nil {return Weight{},denied}
        if !bytes.Equal(prev.policy,next.policy) {prev.Primary=50}
        decision, err := advisor.Evaluate(ctx, s.model, w, time.Now())
		if err != nil || w.End < time.Now().Unix()-30 {
			return Weight{}, denied
		}
  decision,err=dampen(ctx,tx,pair,w,decision)
  if err!=nil{return Weight{},err}
  decision,next.Forecast,err=anticipate(ctx,tx,pair,w,decision)
  if err!=nil || w.End<time.Now().Unix()-30{return Weight{},denied}
		next.Advice,err=advisor.Guidance(w,decision,time.Now())
        if err!=nil {return Weight{},denied}
        next.Primary = max(20, min(80, prev.Primary+decision.Delta))
		next.Source = decision.Source
		next.Confidence = decision.Confidence
	}
	err = tx.QueryRowContext(ctx, "INSERT INTO rx_weights(actor,pair,weight,source,confidence,controller_policy) VALUES($1,$2,$3,$4,$5,$6) RETURNING revision,at", a.ID, pair, next.Primary, next.Source, next.Confidence,next.policy).Scan(&next.Revision, &next.At)
	if err != nil {
		return Weight{}, err
	}
 if !undo {
  reason,e:=advisor.Explain(w)
  if e!=nil{return Weight{},e}
  details,e:=json.Marshal(next.Advice)
  if e!=nil{return Weight{},e}
  _,e=tx.ExecContext(ctx,"INSERT INTO rx_weight_reviews(revision,prior,affected,reason,advice) VALUES ($1,$2,$3,$4,$5::jsonb)",next.Revision,prev.Primary,reason.Path,reason.Reason,string(details))
  if e!=nil{return Weight{},e}
 }
 if undo{
  _,err=tx.ExecContext(ctx,"DELETE FROM rx_route_history WHERE revision=$1",revision)
 }else{
  err=recordDirection(ctx,tx,pair,next.Revision,w,next.Primary-prev.Primary)
 }
 if err!=nil{return Weight{},err}
	return next, audit(ctx, tx, a.ID, a.ID, "weights_"+next.Source)
}
