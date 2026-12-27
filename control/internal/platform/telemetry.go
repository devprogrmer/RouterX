package platform

import (
 "context"
 "net/http"
 "sync/atomic"
 "time"
)

// Per store, shared across every handler. Never queue requests behind a
// monitoring operation or let an ingestion burst take the erasure slots.
type admissionBudget struct{
 active atomic.Int32
 rejected atomic.Uint64
}

type telemetryBudget struct{
 read,links,votes,erase admissionBudget
}

func(b *admissionBudget) enter(limit int32)bool{
 if b.active.Add(1)<=limit{return true}
 b.active.Add(-1)
 b.rejected.Add(1)
 return false
}
func(b *admissionBudget)leave(){b.active.Add(-1)}
func(b *admissionBudget)admit(w http.ResponseWriter,limit int32)bool{
 if b.enter(limit){return true}
 w.Header().Set("Retry-After","1")
 w.WriteHeader(http.StatusTooManyRequests)
 return false
}

// One most recent observation per authorized node. Do not retain obsolete
// generations indefinitely if retirement was interrupted.
func(s *Store)PurgeTelemetry(ctx context.Context,now time.Time)error{
 if err:=s.PurgeISPVotes(ctx,now);err!=nil{return err}
 _,err:=s.db.ExecContext(ctx,`DELETE FROM rx_link_reports WHERE ctid IN
 (SELECT ctid FROM rx_link_reports WHERE observed<$1 ORDER BY observed LIMIT 1024 FOR UPDATE SKIP LOCKED)`,now.Add(-24*time.Hour).Unix())
 return err
}
