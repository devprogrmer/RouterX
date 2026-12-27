package platform

import (
    "bytes"
    "context"
    "crypto/ed25519"
    "database/sql"
    "encoding/json"
    "io"
    "mime"
    "net/http"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
    "github.com/devprogrmer/RouterX/control/internal/advisor"
)

// Coarse IR provider numbers are scoped to an access class. No free-form
// carrier names, IP lookup, location, packet contents or raw trace uploads.
type ispRequest struct {
    Access string
    Provider int
    Lease string
    Report *ispReport
}

type ispReport struct {
    End int64
    Primary, Reserve ispQuality
}

type ispQuality struct {
    Count, MedianMS, P95MS int
    JitterMS, LossPermille *int
}

func (q ispQuality) cost() (int,bool) {
    if q.Count<20 || q.Count>100 || q.MedianMS<1 || q.P95MS<q.MedianMS || q.P95MS>2000 ||
        q.JitterMS==nil || *q.JitterMS<0 || *q.JitterMS>2000 ||
        q.LossPermille==nil || *q.LossPermille<0 || *q.LossPermille>=300 {return 0,false}
    return (q.MedianMS+q.P95MS)/2 + *q.JitterMS + 2*(*q.LossPermille),true
}

func (r ispReport) direction() (int,error) {
    a,ok:=r.Primary.cost()
    b,valid:=r.Reserve.cost()
    if !ok || !valid || r.Primary.Count!=r.Reserve.Count{return 0,denied}
    margin:=max(5,(max(a,b)+9)/10)
    if a+margin<b{return 1,nil}
    if b+margin<a{return -1,nil}
    return 0,nil
}

// Fixed UTC+03:30 reporting convention. Never accept a client-selected bucket.
func ispBucket(now time.Time)(int64,int64){
    slot:=(now.Unix()+12600)/10800
    return slot/8,slot%8
}

// Resolve a single active delivery from the authenticated device and owner.
// Revisions and different game targets cannot contribute to the same history.
func (s *Store) ispScope(ctx context.Context,tx *sql.Tx,a account,peer [32]byte,lease string,now time.Time)([]byte,error) {
    v:=s.issuer
    if v==nil || len(lease)!=64 || !a.Until.After(now){return nil,denied}
    var relay,binding,proof,policy []byte
    var revision int64
    err:=tx.QueryRowContext(ctx,`SELECT d.relay,d.binding,d.proof,c.policy,c.revision FROM rx_grant_delivery d
        JOIN rx_leases l ON l.id=d.lease
        JOIN rx_devices g ON g.fingerprint=l.device AND g.account=l.account
        JOIN rx_catalog c ON c.authority=d.authority AND c.revision=d.revision
        WHERE l.id=$1 AND l.account=$2 AND l.device=$3 AND c.authority=$4 AND NOT g.revoked
        AND least(l.expires,c.expires)>clock_timestamp()
        AND NOT EXISTS(SELECT FROM rx_grant_delivery x WHERE x.lease=l.id AND x.binding<>d.binding)
        ORDER BY d.relay LIMIT 1 FOR SHARE OF l,g,c,d`,lease,a.ID,peer[:],[]byte(v.root)).
        Scan(&relay,&binding,&proof,&policy,&revision)
    if err!=nil || len(relay)!=32{return nil,denied}
    q,ok:=v.delivery[[32]byte(relay)]
    if !ok || q.Peer!=peer || q.Transport!="adaptive" || q.Category!="gameplay" ||
        !bytes.Equal(binding,selectorDigest(q)) ||
        !catalog.VerifyDelivery(proof,v.signer.Public().(ed25519.PublicKey),peer,q.Transport,now){return nil,denied}
    c,err:=catalog.Inspect(policy,v.root)
    if err!=nil || revision<1 || c.Version!=uint64(revision) || c.Version<v.revision || c.Expires<=now.Unix(){return nil,denied}
    for _,rule:=range c.Rules {
        if rule.Pair!="" && rule.Game==q.Game && rule.Region==q.Region && rule.Application==q.Application &&
            rule.Category==q.Category && rule.Transport==q.Transport {
            // Policy digest binds the authority, revision and complete target list.
            scope:=ruleScope(policy,rule)
            if scope==nil{return nil,denied}
            return scope,nil
        }
    }
    return nil,denied
}

type ispAdvice struct {
    Route string
    Confidence string
    Participants string
    Slot int64
}

func recommendISP(ctx context.Context,tx *sql.Tx,participant string,scope []byte,p ispRequest,day,slot int64)(ispAdvice,error){
    // At most one vote per other consenting participant. An inconclusive vote
    // stays in the denominator. Suppress small cells and exact membership.
    var n,days,recent,positive,negative int
    err:=tx.QueryRowContext(ctx,`WITH latest AS (
        SELECT DISTINCT ON (participant) day_no,vote,participant FROM rx_isp_votes
        WHERE scope=$1 AND access=$2 AND provider=$3 AND slot=$4 AND participant<>$5
        AND day_no BETWEEN $6::bigint-13 AND $6
        ORDER BY participant,day_no DESC)
        SELECT count(*),count(DISTINCT day_no),count(*) FILTER(WHERE day_no>=$6::bigint-1),
        count(*) FILTER(WHERE vote=1),count(*) FILTER(WHERE vote=-1) FROM latest`,
        scope,p.Access,p.Provider,slot,participant,day).Scan(&n,&days,&recent,&positive,&negative)
    if err!=nil{return ispAdvice{},err}
    out:=ispAdvice{"local","insufficient","",slot}
    if n<10 || days<3 || recent<3 || max(positive,negative)*4<n*3{return out,nil}
    out.Route="primary"
    if negative>positive {out.Route="reserve"}
    out.Participants="10+"
    out.Confidence="consensus"
    return out,nil
}

func (s *Store) ispAction(ctx context.Context,tx *sql.Tx,a account,op string,peer [32]byte,p ispRequest)(any,error){
    switch op {
    case "enable":
        _,err:=tx.ExecContext(ctx,"INSERT INTO rx_isp_consent(account) VALUES($1) ON CONFLICT DO NOTHING",a.ID)
        return true,err
    case "disable","erase":
        _,err:=tx.ExecContext(ctx,"DELETE FROM rx_isp_consent WHERE account=$1",a.ID)
        return true,err
    case "sample","advice":
    default:return nil,denied
    }
    if (p.Access!="fixed" && p.Access!="regional" && p.Access!="mobile") || p.Provider<1 || p.Provider>64 ||
        (op=="sample")!=(p.Report!=nil){return nil,denied}
    var participant string
    var enabled,now time.Time
    err:=tx.QueryRowContext(ctx,"SELECT participant::text,enabled_at,clock_timestamp() FROM rx_isp_consent WHERE account=$1",a.ID).
        Scan(&participant,&enabled,&now)
    if err!=nil{return nil,denied}
    scope,err:=s.ispScope(ctx,tx,a,peer,p.Lease,now)
    if err!=nil{return nil,err}
    day,slot:=ispBucket(now)
    if op=="advice" {return recommendISP(ctx,tx,participant,scope,p,day,slot)}
    r:=p.Report
    if r.End<=enabled.Unix() || r.End>now.Unix() || r.End<now.Unix()-60 {return nil,denied}
    if d,h:=ispBucket(time.Unix(r.End,0));d!=day || h!=slot{return nil,denied}
    vote,err:=r.direction()
    if err!=nil{return nil,err}
    // One slot per account globally, across devices and provider changes.
    _,err=tx.ExecContext(ctx,`INSERT INTO rx_isp_votes(participant,day_no,slot,access,provider,scope,vote)
        VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT DO NOTHING`,participant,day,slot,p.Access,p.Provider,scope,vote)
    return true,err
}

func (s *Store) ispHandler() http.HandlerFunc {
    var requests limit
    return func(w http.ResponseWriter,r *http.Request){
        w.Header().Set("Cache-Control","no-store")
        w.Header().Set("Content-Type","application/json")
        op:=r.PathValue("operation")
        typ,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"))
        session,e:=r.Cookie(cookie)
        if e!=nil || r.TLS==nil || r.URL.RawQuery!="" || err!=nil || typ!="application/json" || r.Header.Get("X-RouterX")!="1" ||
            (r.Header.Get("Origin")!="" && r.Header.Get("Origin")!="https://"+r.Host) {
            w.WriteHeader(403);return
        }
        budget,capacity:=&s.telemetry.votes,int32(3)
        if op=="disable" || op=="erase"{budget,capacity=&s.telemetry.erase,2}
        if !budget.admit(w,capacity){return}
        defer budget.leave()
        if op!="disable" && op!="erase" && !requests.allow(r.RemoteAddr) {
            w.Header().Set("Retry-After","60");w.WriteHeader(429);return
        }
        var peer [32]byte
        var p ispRequest
        raw,readErr:=io.ReadAll(http.MaxBytesReader(w,r.Body,1024))
        if readErr!=nil || !advisor.UniqueJSON(raw) || !bytes.HasPrefix(bytes.TrimSpace(raw),[]byte("{")){w.WriteHeader(400);return}
        input:=json.NewDecoder(bytes.NewReader(raw))
        input.DisallowUnknownFields()
        if op=="sample" || op=="advice" {
            if len(r.TLS.VerifiedChains)==0 || len(r.TLS.PeerCertificates)==0 {w.WriteHeader(403);return}
            peer=catalog.Fingerprint(r.TLS.PeerCertificates[0].Raw)
            err=input.Decode(&p)
        }else if op=="enable" {
            var inputConsent struct{Consent bool}
            err=input.Decode(&inputConsent)
            if !inputConsent.Consent {w.WriteHeader(400);return}
        }else{
            err=input.Decode(&struct{}{})
        }
        if err!=nil || input.Decode(new(any))!=io.EOF {w.WriteHeader(400);return}
        ctx,cancel:=context.WithTimeout(r.Context(),3*time.Second)
        defer cancel()
        var result any
        err=s.authorized(ctx,session.Value,false,func(tx *sql.Tx,a account)error{
            var failure error
            result,failure=s.ispAction(ctx,tx,a,op,peer,p)
            return failure
        })
        if err!=nil {w.WriteHeader(403);return}
        json.NewEncoder(w).Encode(result)
    }
}

// Expired days are excluded even when the maintenance worker is offline.
func (s *Store) PurgeISPVotes(ctx context.Context,now time.Time)error{
    day,_:=ispBucket(now)
    _,err:=s.db.ExecContext(ctx,`DELETE FROM rx_isp_votes WHERE ctid IN
        (SELECT ctid FROM rx_isp_votes WHERE day_no<$1 ORDER BY day_no LIMIT 4096 FOR UPDATE SKIP LOCKED)`,day-13)
    return err
}
