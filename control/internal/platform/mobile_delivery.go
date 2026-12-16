package platform

import (
    "bytes"
    "context"
    "crypto/sha256"
    "database/sql"
    "encoding/binary"
    "encoding/hex"
    "errors"
    "net/http"
    "strconv"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

// A managed phone has one visible game at a time. Preserve the order signed
// at admission. A second request cannot overwrite a live reservation.
func queueMobile(ctx context.Context,tx *sql.Tx,v *issuer,requests []catalog.Request,lease string,profile []byte)error{
    var relays [2][]byte
    for i,req:=range requests{
        id,e:=deliveryID(v.mobile.routes[req].Relay)
        if e!=nil{return denied}
        relays[i]=id[:]
    }
    res,err:=tx.ExecContext(ctx,`INSERT INTO rx_mobile_profiles(device,lease,first_relay,second_relay,profile)
        VALUES($1,$2,$3,$4,$5)
        ON CONFLICT(device) DO UPDATE SET lease=excluded.lease,first_relay=excluded.first_relay,
        second_relay=excluded.second_relay,profile=excluded.profile
        WHERE NOT EXISTS (SELECT FROM rx_leases WHERE id=rx_mobile_profiles.lease AND expires>clock_timestamp())`,
        requests[0].Peer[:],lease,relays[0],relays[1],profile)
    if err!=nil{return err}
    if n,e:=res.RowsAffected();e!=nil || n!=1{return denied}
    return nil
}

func (s *Store) deliverMobile(w http.ResponseWriter,r *http.Request){
    w.Header().Set("Cache-Control","no-store")
    w.Header().Set("X-Content-Type-Options","nosniff")
    v:=s.issuer
    if v==nil || v.mobile==nil || r.Method!="GET" || r.URL.RawQuery!="" || r.ContentLength!=0 ||
        r.TLS==nil || len(r.TLS.VerifiedChains)==0 || len(r.TLS.PeerCertificates)==0{
        w.WriteHeader(http.StatusForbidden);return
    }
    device:=sha256.Sum256(r.TLS.PeerCertificates[0].Raw)
    if _,role:=v.delivery[device];role || device==s.observation.fingerprint{
        w.WriteHeader(http.StatusForbidden);return
    }
    ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second)
    defer cancel()
    var signed,reference []byte
    var relays,bindings,proofs [2][]byte
    // One database snapshot prevents mixing halves of different sessions.
    err:=s.db.QueryRowContext(ctx,`SELECT sha256(convert_to(l.id,'UTF8')),p.profile,p.first_relay,x.binding,x.proof,
        p.second_relay,y.binding,y.proof FROM rx_mobile_profiles p
        JOIN rx_leases l ON l.id=p.lease AND l.device=p.device
        JOIN rx_devices d ON d.fingerprint=l.device AND d.account=l.account
        JOIN rx_accounts a ON a.id=l.account
        JOIN rx_grant_delivery x ON x.relay=p.first_relay AND x.lease=l.id
        JOIN rx_catalog c ON c.authority=x.authority AND c.revision=x.revision
        LEFT JOIN rx_grant_delivery y ON y.relay=p.second_relay AND y.lease=l.id
            AND y.authority=c.authority AND y.revision=c.revision
        WHERE p.device=$1 AND c.authority=$2 AND NOT d.revoked AND NOT a.blocked
        AND (p.second_relay IS NULL OR y.relay IS NOT NULL)
        AND least(c.expires,l.expires,a.active_until)>clock_timestamp()`,device[:],[]byte(v.root)).
        Scan(&reference,&signed,&relays[0],&bindings[0],&proofs[0],&relays[1],&bindings[1],&proofs[1])
    if err!=nil{
        if errors.Is(err,sql.ErrNoRows){w.WriteHeader(http.StatusNoContent)}else{w.WriteHeader(http.StatusServiceUnavailable)}
        return
    }
    var requests []catalog.Request
    for i,id:=range relays{
        if i==1 && id==nil{break}
        q,ok:=v.delivery[[32]byte(id)]
        if !ok || q.Peer!=device || !bytes.Equal(selectorDigest(q),bindings[i]) {
            w.WriteHeader(http.StatusForbidden);return
        }
        selected,e:=deliveryID(v.mobile.routes[q].Relay)
        if e!=nil || selected!=[32]byte(id){w.WriteHeader(http.StatusForbidden);return}
        requests=append(requests,q)
    }
    current,e:=v.mobileProfile(requests,proofs[:len(requests)],time.Now())
    if e!=nil || !bytes.Equal(current,signed){w.WriteHeader(http.StatusForbidden);return}
    // The existing profile and grants carry their own independent signatures.
    // Lengths are unsigned network-order integers. No private key or lease ID.
    out:=[]byte("RXM1")
    for _,b:=range [][]byte{signed,proofs[0],proofs[1]}{
        out=binary.BigEndian.AppendUint16(out,uint16(len(b)))
    }
    out=append(out,signed...)
    out=append(out,proofs[0]...)
    out=append(out,proofs[1]...)
    w.Header().Set("ETag",`"`+hex.EncodeToString(reference)+`"`)
    w.Header().Set("Content-Type","application/octet-stream")
    w.Header().Set("Content-Length",strconv.Itoa(len(out)))
    w.Write(out)
}

// Only this enrolled device may release this exact reservation. Hash the
// random lease identifier instead of the signed profile, since two admissions
// within one second can produce identical signed bytes.
func (s *Store) releaseMobile(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Cache-Control", "no-store")
    v := s.issuer
    if v == nil || v.mobile == nil || r.Method != http.MethodDelete ||
        r.TLS == nil || len(r.TLS.VerifiedChains)==0 || len(r.TLS.PeerCertificates)==0 ||
        r.URL.RawQuery!="" || r.ContentLength!=0 || len(r.TransferEncoding)!=0 ||
        r.Header.Get("X-RouterX")!="1" || r.Header.Get("Origin")!="" || r.Header.Get("Cookie")!="" {
        w.WriteHeader(http.StatusForbidden)
        return
    }
    device := sha256.Sum256(r.TLS.PeerCertificates[0].Raw)
    tags := r.Header.Values("If-Match")
    if _,relay := v.delivery[device]; relay || device==s.observation.fingerprint ||
        len(tags)!=1 || len(tags[0])!=66 || tags[0][0]!='"' || tags[0][65]!='"' {
        w.WriteHeader(http.StatusForbidden)
        return
    }
    ref,err := deliveryID(tags[0][1:65])
    if err!=nil { w.WriteHeader(http.StatusForbidden); return }
    ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second)
    defer cancel()
    err=s.transaction(ctx,func(tx *sql.Tx) error {
        // Match the account-first lock order of admission and revocation.
        var id int64
        err:=tx.QueryRowContext(ctx,`SELECT id FROM rx_accounts WHERE NOT blocked
           AND id=(SELECT account FROM rx_devices WHERE fingerprint=$1 AND NOT revoked)
           FOR UPDATE`,device[:]).Scan(&id)
        if err!=nil {return err}
        err=tx.QueryRowContext(ctx,`UPDATE rx_leases l SET expires=clock_timestamp()
            FROM rx_mobile_profiles p,rx_devices d
            WHERE l.device=$1 AND l.account=$2 AND l.expires>clock_timestamp()
            AND p.device=l.device AND p.lease=l.id
            AND d.fingerprint=l.device AND d.account=l.account AND NOT d.revoked
            AND sha256(convert_to(l.id,'UTF8'))=$3 RETURNING l.account`, device[:],id,ref[:]).Scan(&id)
        if err!=nil{return err}
        return audit(ctx,tx,id,id,"mobile_seat_released")
    })
    switch {
    case errors.Is(err,sql.ErrNoRows):
        w.WriteHeader(http.StatusPreconditionFailed)
    case err!=nil:
        w.WriteHeader(http.StatusServiceUnavailable)
    default:
        w.WriteHeader(http.StatusNoContent)
    }
}
