package platform

import (
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "errors"
 "fmt"
 "io"
 "net/http"
 "strconv"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/catalog"
)

// The authenticated peer can present an offline-signed offer, never a
// renderer-supplied destination or account ID. No cookies or browser calls.
func(s *Store)windowsBooking(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 v:=s.issuer
 if v==nil || r.Method!="POST" || r.TLS==nil || len(r.TLS.VerifiedChains)==0 || len(r.TLS.PeerCertificates)==0 ||
  r.URL.RawQuery!="" || r.URL.ForceQuery || len(r.TransferEncoding)!=0 ||
  len(r.Header.Values("Origin"))!=0 || len(r.Header.Values("Cookie"))!=0 ||
  len(r.Header.Values("X-RouterX"))!=1 || r.Header.Get("X-RouterX")!="1" ||
  r.Header.Get("Content-Type")!="application/octet-stream" || r.ContentLength<=69 || r.ContentLength>1093 {
  w.WriteHeader(403);return
 }
 leaf:=r.TLS.PeerCertificates[0]
 peer:=sha256.Sum256(leaf.Raw)
 raw,err:=io.ReadAll(io.LimitReader(r.Body,1094))
 if err!=nil || int64(len(raw))!=r.ContentLength || string(raw[:4])!="RXW1"{w.WriteHeader(403);return}
 op:=raw[4]
 ref,previous:=[32]byte(raw[5:37]),[32]byte(raw[37:69])
 preview:=op=='P'
 start:=op=='B' || preview
 if (!start && op!='R' && op!='D') || start!=(ref==[32]byte{}) || start!=(previous==[32]byte{}){w.WriteHeader(403);return}
 b,err:=catalog.VerifyWindowsBooking(raw[69:],v.root,time.Now())
 q,ok:=v.delivery[b.Relay]
 _,relay:=v.delivery[peer]
 if err!=nil || !ok || relay || peer==s.observation.fingerprint || peer!=b.Peer || q.Peer!=peer ||
  (preview && b.Region=="") || (b.Region!="" && b.Region!=q.Region) ||
  q.Application!=b.Application || q.Transport!=b.Transport || q.Category!="gameplay" || b.Revision<v.revision{
  w.WriteHeader(403);return
 }
 offer:=sha256.Sum256(raw[69:])
 ctx,cancel:=context.WithTimeout(r.Context(),3*time.Second)
 defer cancel()
 var reply []byte
 err=s.transaction(ctx,func(tx *sql.Tx)error{
  // Account-first lock order matches reserve, device withdrawal and refunds.
  var a account
  err:=tx.QueryRowContext(ctx,`SELECT a.id,a.active_until,a.seats FROM rx_accounts a
    JOIN rx_devices d ON d.account=a.id WHERE d.fingerprint=$1 AND NOT d.revoked
    AND a.role='player' AND NOT a.blocked AND a.active_until>clock_timestamp() FOR UPDATE OF a,d`,peer[:]).
    Scan(&a.ID,&a.Until,&a.Seats)
  if err!=nil{return err}
  var policy []byte
  if v.authorize(ctx,tx)!=nil{return denied}
  var catalogEnd time.Time
  err=tx.QueryRowContext(ctx,`SELECT policy,expires FROM rx_catalog WHERE authority=$1 AND revision=$2
     AND expires>clock_timestamp() FOR SHARE`,[]byte(v.root),int64(b.Revision)).Scan(&policy,&catalogEnd)
  if err!=nil{return err}
  // Probe only a signed assignment. No reservation, grant delivery or lease ID.
  // Booking must check all of these conditions again under the account lock.
  if preview {
   now:=time.Now()
   end:=min(now.Unix()+90,a.Until.Unix(),leaf.NotAfter.Unix(),catalogEnd.Unix(),b.Until)
   if end<=now.Unix() || a.Seats<1{return denied}
   proof,e:=catalog.IssueUntil(policy,v.root,v.signer,b.Revision,q,now,time.Unix(end,0))
   if e!=nil || !bytes.Equal(proof[32:len(proof)-64],[]byte(fmt.Sprintf("routerx/game/1 %s %s %d",b.Transport,b.Target,end))){return denied}
   return nil
  }
  var seat Lease
  var old []byte
  if start{
   seat,err=reserve(ctx,tx,a,peer)
   if err!=nil{return err}
   ref=sha256.Sum256([]byte(seat.ID))
   if _,err=tx.ExecContext(ctx,"INSERT INTO rx_windows_bookings(lease,offer) VALUES($1,$2)",seat.ID,offer[:]);err!=nil{return err}
  }else{
   err=tx.QueryRowContext(ctx,`SELECT l.id,l.expires,g.proof FROM rx_leases l
    JOIN rx_windows_bookings b ON b.lease=l.id JOIN rx_grant_delivery g ON g.lease=l.id
    WHERE l.account=$1 AND l.device=$2 AND l.expires>clock_timestamp()
    AND sha256(convert_to(l.id,'UTF8'))=$3 AND b.offer=$4 AND g.relay=$5 AND g.binding=$6
    AND g.authority=$7 AND g.revision=$8 FOR UPDATE OF l,g`,
    a.ID,peer[:],ref[:],offer[:],b.Relay[:],selectorDigest(q),[]byte(v.root),int64(b.Revision)).
    Scan(&seat.ID,&seat.Until,&old)
   if err!=nil{return err}
   if sha256.Sum256(old)!=previous{return denied}
   if op=='D'{
    if _,err=tx.ExecContext(ctx,"UPDATE rx_leases SET expires=clock_timestamp() WHERE id=$1",seat.ID);err!=nil{return err}
    return audit(ctx,tx,a.ID,a.ID,"windows_seat_released")
   }
  }
  if !start {
   if _,err=allowPlay(ctx,tx,a.ID,peer[:]);err!=nil{return err}
  }
  now:=time.Now()
  end:=min(now.Unix()+90,a.Until.Unix(),leaf.NotAfter.Unix(),catalogEnd.Unix(),b.Until)
  if end<=now.Unix() || (!start && end<seat.Until.Unix()){return denied}
  proof,err:=catalog.IssueUntil(policy,v.root,v.signer,b.Revision,q,now,time.Unix(end,0))
  if err!=nil || !bytes.Equal(proof[32:len(proof)-64],[]byte(fmt.Sprintf("routerx/game/1 %s %s %d",b.Transport,b.Target,end))){return denied}
  reply=append(append([]byte("RXW1"),ref[:]...),proof...)
  // The final subscription interval may be shorter than a full grant.
  // Acknowledge only the exact live assignment, without extending or billing it.
  if !start && end==seat.Until.Unix(){
   if !bytes.Equal(old,proof){return denied}
   return nil
  }
  kind:="windows_seat_booked"
  if start{
   if err=queueGrant(ctx,tx,v,q,seat.ID,int64(b.Revision),proof);err!=nil{return err}
  }else{
   kind="windows_seat_renewed"
   res,e:=tx.ExecContext(ctx,`UPDATE rx_grant_delivery SET proof=$1 WHERE lease=$2
    AND authority=$3 AND revision=$4 AND binding=$5 AND proof=$6`,proof,seat.ID,[]byte(v.root),int64(b.Revision),selectorDigest(q),old)
   if e!=nil{return e}
   if n,e:=res.RowsAffected();e!=nil || n<1{return denied}
  }
  res,err:=tx.ExecContext(ctx,`UPDATE rx_leases SET expires=$2 WHERE id=$1
    AND least(expires,$2::timestamptz)>clock_timestamp()`,seat.ID,time.Unix(end,0))
  if err!=nil{return err}
  if n,e:=res.RowsAffected();e!=nil || n!=1{return denied}
  return audit(ctx,tx,a.ID,a.ID,kind)
 })
 if errors.Is(err,denied)||errors.Is(err,sql.ErrNoRows){w.WriteHeader(403);return}
 if err!=nil{w.WriteHeader(503);return}
 if preview || op=='D'{w.WriteHeader(204);return}
 w.Header().Set("Content-Type","application/octet-stream")
 w.Header().Set("Content-Length",strconv.Itoa(len(reply)))
 w.Write(reply)
}
