package platform

import (
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/binary"
 "io"
 "net/http"
 "time"
)

// RXU1 contains a reservation digest, a random worker incarnation and two
// absolute payload counters. It cannot grant access, extend a seat or charge.
func(s *Store) receiveUsage(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if s.issuer==nil || r.URL.RawQuery!="" || r.TLS==nil || len(r.TLS.VerifiedChains)==0 ||
  len(r.TLS.PeerCertificates)==0 || r.Header.Get("Content-Type")!="application/octet-stream" {w.WriteHeader(403);return}
 id:=sha256.Sum256(r.TLS.PeerCertificates[0].Raw)
 if _,ok:=s.issuer.delivery[id];!ok || id==s.observation.fingerprint{w.WriteHeader(403);return}
 b,err:=io.ReadAll(io.LimitReader(r.Body,69))
 if err!=nil || len(b)!=68 || string(b[:4])!="RXU1"{w.WriteHeader(403);return}
 up,down:=int64(binary.BigEndian.Uint64(b[52:])),int64(binary.BigEndian.Uint64(b[60:]))
 if up<0 || down<0 {w.WriteHeader(403);return}
 ref,worker:=b[4:36],b[36:52]
 ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second);defer cancel()
 err=s.transaction(ctx,func(tx *sql.Tx)error{
  // Lock the original lease even after release. Late reports must never
  // follow the mutable relay assignment to its next player.
  var lease string
  err:=tx.QueryRowContext(ctx,`SELECT l.id FROM rx_meter m JOIN rx_leases l ON l.id=m.lease
   WHERE m.relay=$1 AND m.reference=$2 FOR UPDATE OF l`,id[:],ref).Scan(&lease)
  if err==sql.ErrNoRows{return denied}
  if err!=nil{return err}
  var a,z int64
  err=tx.QueryRowContext(ctx,"SELECT received,sent FROM rx_meter_worker WHERE relay=$1 AND reference=$2 AND worker=$3",id[:],ref,worker).Scan(&a,&z)
  if err==sql.ErrNoRows{
   var count int
   if err=tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_meter_worker WHERE relay=$1 AND reference=$2",id[:],ref).Scan(&count);err!=nil{return err}
   if count>=256{return denied}
  }else if err!=nil{return err}
  if up<=a && down<=z{return nil}
  _,err=tx.ExecContext(ctx,`INSERT INTO rx_meter_worker VALUES($1,$2,$3,$4,$5)
   ON CONFLICT(relay,reference,worker) DO UPDATE SET received=excluded.received,sent=excluded.sent`,id[:],ref,worker,max(a,up),max(z,down))
  if err!=nil{return err}
  // Count only newly accepted payload. UTC receipt day is observable even
  // when the worker retries after midnight. No game timestamps are inferred.
  if _,err=tx.ExecContext(ctx,`INSERT INTO rx_history_daily(account,day,game,payload)
   SELECT account,(statement_timestamp() AT TIME ZONE 'UTC')::date,game,$1::numeric+$2::numeric
   FROM rx_history_scope WHERE lease=$3 FOR SHARE
   ON CONFLICT (account,day,game) DO UPDATE SET payload=rx_history_daily.payload+excluded.payload`,
   max(0,up-a),max(0,down-z),lease);err!=nil{return err}
  _,err=tx.ExecContext(ctx,"UPDATE rx_leases SET received=received+$1,sent=sent+$2 WHERE id=$3",max(0,up-a),max(0,down-z),lease)
  return err
 })
 if err==denied{w.WriteHeader(403)}else if err!=nil{w.WriteHeader(503)}else{w.WriteHeader(204)}
}
