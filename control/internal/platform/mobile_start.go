package platform

import (
    "context"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "net/http"
    "sort"
    "strconv"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
    "github.com/devprogrmer/RouterX/control/internal/transport"
)

// The session owns one pending approval. Signing out cascades to it.
func mobilePermission(ctx context.Context, tx *sql.Tx, a account, id, session string, allow bool) error {
    device, err := deliveryID(id)
    if err != nil || a.Role != "player" { return denied }
    kind := "mobile_start_cancelled"
    var result sql.Result
    if allow {
        kind = "mobile_start_allowed"
        result, err = tx.ExecContext(ctx, `INSERT INTO rx_mobile_starts(device,session_digest,nonce,expires)
            SELECT d.fingerprint,s.digest,$4,least(clock_timestamp()+interval '5 minutes',s.expires,$5::timestamptz)
            FROM rx_devices d JOIN rx_sessions s ON s.account=d.account
            WHERE d.fingerprint=$1 AND d.account=$2 AND NOT d.revoked AND s.digest=$3
            AND least(s.expires,$5::timestamptz)>clock_timestamp()
            ON CONFLICT(device) DO UPDATE SET nonce=excluded.nonce,session_digest=excluded.session_digest,
                expires=excluded.expires WHERE rx_mobile_starts.expires<=clock_timestamp()`,
            device[:],a.ID,digest(session),digest(token()),a.Until)
    } else {
        result, err = tx.ExecContext(ctx, `DELETE FROM rx_mobile_starts m USING rx_devices d
            WHERE d.fingerprint=m.device AND m.device=$1 AND d.account=$2`,device[:],a.ID)
    }
    if err != nil { return err }
    if n,e:=result.RowsAffected();e!=nil || n!=1 { return denied }
    return audit(ctx,tx,a.ID,a.ID,kind)
}

type mobileChoice struct {
    Search string `json:",omitempty"`
    Game, Region, Package, Signer, ID string
    Voice bool
    Revision uint64
    Secondary string
    selector catalog.Request
}

// Only offer selectors in both the current signed catalog and the operator's
// assignments for this device. Never accept a network target from the phone.
func (v *issuer) choices(ctx context.Context, tx *sql.Tx, peer [32]byte, nonce []byte, automatic bool) ([]mobileChoice,error) {
    var revision uint64
    var raw []byte
    err:=tx.QueryRowContext(ctx,`SELECT revision,policy FROM rx_catalog
        WHERE authority=$1 AND expires>clock_timestamp() FOR SHARE`,[]byte(v.root)).Scan(&revision,&raw)
    if err!=nil || revision<v.revision { return nil,denied }
    policy,err:=catalog.Inspect(raw,v.root)
    if err!=nil || policy.Version!=revision || policy.Expires<=time.Now().Unix() { return nil,denied }
    active:=make(map[catalog.Request]bool)
    for _,r:=range policy.Rules {
        active[catalog.Request{Peer:peer,Application:r.Application,Game:r.Game,Region:r.Region,
            Transport:r.Transport,Category:r.Category}]=true
    }
    labels:=map[string]string{}
    if policy.Library!=nil {
        for _,t:=range policy.Library.Titles { labels[t.Game]=t.SearchText() }
    }
    var out []mobileChoice
    for q,route:=range v.mobile.routes {
        // This picker negotiates only quic-datagram/1. Explicit TCP
        // assignments arrive through mobile-profile, never a UDP selection.
        if q.Peer!=peer || q.Transport!="udp" || q.Category!="gameplay" || !active[q] { continue }
        identity,ok:=mobileIdentity(policy,q,route.Package)
        if !ok{continue}
        // A two-destination profile can carry one companion. Never silently
        // drop a configured companion or reinterpret one as voice on old phones.
        configured:=false
        for _,category:=range []string{"voice","authentication","matchmaking",""}{
            var extra mobileRoute
            if category!=""{
                other:=q
                other.Category=category
                var ok bool
                extra,ok=v.mobile.routes[other]
                if !ok{continue}
                configured=true
                if !active[other] || (!automatic && category!="voice") ||
                    extra.Package!=route.Package || extra.Name!=route.Name {continue}
            }else if configured{continue}
            fields:=[]any{"routerx/mobile-start/1",nonce,v.root,revision,q,route,extra}
            if automatic{fields=append(fields,"auto/1",category)}
            binding,err:=json.Marshal(fields)
            if err!=nil { return nil,err }
            out=append(out,mobileChoice{Search:labels[q.Game],Game:q.Game,Region:q.Region,Package:route.Package,
                Signer:identity,ID:hex.EncodeToString(digest(string(binding))),
                Revision:revision,Secondary:category,Voice:category=="voice",selector:q})
        }
    }
    sort.Slice(out,func(i,j int)bool{
        x,y:=out[i],out[j]
        if x.Game!=y.Game {return x.Game<y.Game}
        if x.Region!=y.Region {return x.Region<y.Region}
        if x.Package!=y.Package {return x.Package<y.Package}
        if x.Signer!=y.Signer{return x.Signer<y.Signer}
        return x.Secondary<y.Secondary
    })
    return out,nil
}

func (s *Store) mobileStart(w http.ResponseWriter,r *http.Request) {
    w.Header().Set("Cache-Control","no-store")
    v:=s.issuer
    post:=r.Method==http.MethodPost
    offers:=r.Header.Values("X-RouterX-Profile")
    selection:=r.Header.Values("X-RouterX-Selection")
    automatic:=len(selection)==1 && selection[0]=="auto/1" && len(offers)==1
    if len(selection)>0 && !automatic {w.WriteHeader(403);return}
    if len(offers)>1 || (len(offers)==1 && offers[0]!=transport.Profile("udp")){
        w.WriteHeader(403)
        return
    }
    tags:=r.Header.Values("If-Match")
    if v==nil || v.mobile==nil || r.TLS==nil || len(r.TLS.VerifiedChains)==0 ||
        len(r.TLS.PeerCertificates)==0 || len(r.Header.Values("Origin"))!=0 ||
        len(r.Header.Values("Cookie"))!=0 || len(r.Header.Values("X-RouterX"))!=1 ||
        r.Header.Get("X-RouterX")!="1" || r.URL.RawQuery!="" || r.URL.ForceQuery ||
        r.ContentLength!=0 || len(r.TransferEncoding)!=0 ||
        (!post && (r.Method!=http.MethodGet || len(tags)!=0)) ||
        (post && (len(tags)!=1 || len(tags[0])!=66)) {
        w.WriteHeader(403)
        return
    }
    leaf:=r.TLS.PeerCertificates[0]
    peer:=catalog.Fingerprint(leaf.Raw)
    if _,relay:=v.delivery[peer];relay || peer==s.observation.fingerprint {
        w.WriteHeader(403)
        return
    }
    ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second)
    defer cancel()
    var data []byte
    err:=s.transaction(ctx,func(tx *sql.Tx)error{
        var a account
        err:=tx.QueryRowContext(ctx,`SELECT id,handle,role,active_until,seats FROM rx_accounts
            WHERE id=(SELECT account FROM rx_devices WHERE fingerprint=$1 AND NOT revoked)
            AND role='player' AND NOT blocked AND active_until>clock_timestamp() FOR UPDATE`,peer[:]).
            Scan(&a.ID,&a.Name,&a.Role,&a.Until,&a.Seats)
        if err!=nil {return denied}
        var nonce []byte
        err=tx.QueryRowContext(ctx,`SELECT m.nonce FROM rx_mobile_starts m
            JOIN rx_sessions s ON s.digest=m.session_digest JOIN rx_devices d ON d.fingerprint=m.device
            WHERE m.device=$1 AND s.account=$2 AND d.account=$2 AND NOT d.revoked
            AND least(s.expires,m.expires)>clock_timestamp() FOR UPDATE OF m`,peer[:],a.ID).Scan(&nonce)
        if err!=nil {return denied}
        scoped,err:=v.forPhone(ctx,tx,peer)
        if err!=nil{return denied}
        choices,err:=scoped.choices(ctx,tx,peer,nonce,automatic)
        if err!=nil || len(choices)==0 {return denied}
        if !post {
            if len(choices)>1024 { return denied }
            data,err=json.Marshal(choices)
            if len(data)>1<<20 { return denied }
            return err
        }
        for _,c:=range choices {
            if tags[0]!=strconv.Quote(c.ID) {continue}
            p:=request{Android:true,deviceStart:true,Capabilities:offers}
            if len(offers)>0{p.MinimumTransportVersion=transport.Version}
            p.SecondCategory=c.Secondary
            if automatic {
                p.Revision=int64(c.Revision)
                c.selector.Transport="auto"
            }
            if err=s.issueGame(ctx,tx,a,leaf,p,c.selector,&Admission{});err!=nil {return err}
            err=tx.QueryRowContext(ctx,`DELETE FROM rx_mobile_starts WHERE device=$1 AND nonce=$2
                AND expires>clock_timestamp() RETURNING nonce`,peer[:],nonce).Scan(&nonce)
            if err!=nil {return err}
            if _,err=tx.ExecContext(ctx,"DELETE FROM rx_phone_setup WHERE device=$1",peer[:]);err!=nil{return err}
            return audit(ctx,tx,a.ID,a.ID,"mobile_start_used")
        }
        return denied
    })
    if err!=nil {w.WriteHeader(403);return}
    if len(offers)>0{w.Header().Set("X-RouterX-Profile",transport.Profile("udp"))}
    if post {w.WriteHeader(204);return}
    w.Header().Set("Content-Type","application/octet-stream")
    w.Header().Set("Content-Length",strconv.Itoa(len(data)))
    w.Write(data)
}
