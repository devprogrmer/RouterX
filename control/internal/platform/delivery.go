package platform

import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/catalog"
)

// A relay is pinned to one enrolled game device and one catalog selector.
// Independent relays can serve the same selector for redundant paths.
type deliveryRule struct {
	Relay, Device, Application, Game, Region, Category, Transport string
	Fabric *fabricRoute `json:",omitempty"`
}

type fabricRoute struct{ Authority, Ingress string }

func deliveryID(value string) ([32]byte,error) {
	b,e:=hex.DecodeString(value)
	if e!=nil || len(b)!=32 || hex.EncodeToString(b)!=value || [32]byte(b)==[32]byte{} {
		return [32]byte{},denied
	}
	return [32]byte(b),nil
}

func loadDelivery(dir string,routes map[[32]byte]fabricRoute)(map[[32]byte]catalog.Request,error) {
	data,e:=os.ReadFile(filepath.Join(dir,"delivery.json"))
	if errors.Is(e,os.ErrNotExist){return nil,nil}
	var rows []deliveryRule
	if e!=nil || len(data)>1<<20 || json.Unmarshal(data,&rows)!=nil || len(rows)==0 || len(rows)>1024{return nil,denied}
	raw,e:=json.Marshal(rows)
	if e!=nil || !bytes.Equal(raw,bytes.TrimSpace(data)){return nil,denied}
	index:=make(map[[32]byte]catalog.Request,len(rows))
	devices:=map[[32]byte]bool{}
	for _,r:=range rows {
		relay,e1:=deliveryID(r.Relay)
		device,e2:=deliveryID(r.Device)
		app,e3:=deliveryID(r.Application)
		_,duplicate:=index[relay]
		if e1!=nil || e2!=nil || e3!=nil || duplicate || r.Game=="" || r.Region=="" ||
			r.Category=="" || r.Transport=="" {return nil,denied}
		index[relay]=catalog.Request{Peer:device,Application:app,Game:r.Game,Region:r.Region,
			Category:r.Category,Transport:r.Transport}
		devices[device]=true
		if r.Fabric!=nil{
			if _,err:=deliveryID(r.Fabric.Authority);err!=nil || r.Fabric.Ingress=="" || len(r.Fabric.Ingress)>63{return nil,denied}
			routes[relay]=*r.Fabric
		}
	}
	for id:=range index{if devices[id]{return nil,denied}}
	return index,nil
}

func selectorDigest(q catalog.Request) []byte {
	data,_:=json.Marshal(q)
	hash:=sha256.Sum256(data)
	return hash[:]
}

func queueGrant(ctx context.Context,tx *sql.Tx,v *issuer,request catalog.Request,lease string,revision int64,proof []byte)error{
    // The signed title is fixed at booking. Never infer it from the relay's
    // current assignment when a delayed usage report arrives.
    if _, err := tx.ExecContext(ctx, `INSERT INTO rx_history_scope(lease,account,game)
        SELECT l.id,l.account,$2 FROM rx_leases l JOIN rx_history_consent c USING(account)
        WHERE l.id=$1 ON CONFLICT (lease) DO NOTHING`, lease, request.Game); err != nil {
        return err
    }
	if _,err:=tx.ExecContext(ctx,"UPDATE rx_leases SET issuer_root=$1 WHERE id=$2",[]byte(v.root),lease);err!=nil{return err}
	matched:=false
	for relay,match:=range v.delivery{
		if match!=request{continue}
		matched=true
		if route,ok:=v.fabricRoutes[relay];ok{
			if err:=reserveFabric(ctx,tx,route,lease);err!=nil{return err}
		}
		result,e:=tx.ExecContext(ctx,`INSERT INTO rx_grant_delivery(relay,binding,lease,authority,revision,proof)
		 VALUES($1,$2,$3,$4,$5,$6)
		 ON CONFLICT(relay) DO UPDATE SET binding=excluded.binding,lease=excluded.lease,
		 authority=excluded.authority,revision=excluded.revision,proof=excluded.proof
		 WHERE NOT EXISTS(SELECT 1 FROM rx_leases l WHERE l.id=rx_grant_delivery.lease AND l.expires>clock_timestamp())`,
		 relay[:],selectorDigest(match),lease,[]byte(v.root),revision,proof)
		if e!=nil{return e}
		if n,e:=result.RowsAffected();e!=nil || n!=1{return denied}
        if _,e=tx.ExecContext(ctx,"INSERT INTO rx_meter VALUES($1,$2,$3) ON CONFLICT DO NOTHING",relay[:],digest(lease),lease);e!=nil{return e}
	}
	if v.delivery!=nil && !matched{return denied}
	return nil
}

func(s *Store)deliverGrant(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Cache-Control","no-store")
	v:=s.issuer
	if v==nil || r.Method!=http.MethodGet || r.URL.RawQuery!="" || r.TLS==nil || len(r.TLS.VerifiedChains)==0 ||
		len(r.TLS.PeerCertificates)==0{w.WriteHeader(403);return}
	id:=sha256.Sum256(r.TLS.PeerCertificates[0].Raw)
	q,ok:=v.delivery[id]
	if !ok || id==s.observation.fingerprint{w.WriteHeader(403);return}
 parent:=observe.Remote(r.Context(),r.Header.Values("traceparent"))
 parent,finish:=observe.Start(parent,observe.Delivery)
 success:=false
 defer func(){finish(success)}()
 r=r.WithContext(parent)
	ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second)
	defer cancel()
	var proof,reference []byte
    var device []byte
    lookup:=s.db.QueryRowContext(ctx,`SELECT l.device FROM rx_grant_delivery d JOIN rx_leases l ON d.lease=l.id
        WHERE d.relay=$1 AND l.expires>clock_timestamp()`,id[:]).Scan(&device)
    if lookup!=nil || len(device)!=32 {w.WriteHeader(403);return}
    scoped,scopeErr:=v.forPhone(ctx,s.db,[32]byte(device))
    if scopeErr!=nil{w.WriteHeader(403);return}
    q,ok=scoped.delivery[id]
    if !ok || q.Peer!=[32]byte(device){w.WriteHeader(403);return}
	err:=s.db.QueryRowContext(ctx,`SELECT d.proof,sha256(convert_to(l.id,'UTF8')) FROM rx_grant_delivery d
	 JOIN rx_catalog c ON c.authority=d.authority AND c.revision=d.revision
	 JOIN rx_leases l ON l.id=d.lease
	 JOIN rx_devices g ON g.fingerprint=l.device AND g.account=l.account
	 JOIN rx_accounts a ON a.id=l.account
	 WHERE d.relay=$1 AND d.binding=$2 AND l.device=$3 AND c.authority=$4 AND NOT g.revoked AND NOT a.blocked
	 AND least(c.expires,l.expires,a.active_until)>clock_timestamp()`,id[:],selectorDigest(q),q.Peer[:],[]byte(v.root)).Scan(&proof,&reference)
	if err!=nil && !errors.Is(err,sql.ErrNoRows){w.WriteHeader(503);return}
	if err!=nil || !catalog.VerifyDelivery(proof,v.signer.Public().(ed25519.PublicKey),q.Peer,q.Transport,time.Now()){
		w.WriteHeader(403)
		return
	}
	w.Header().Set("ETag",`"`+hex.EncodeToString(reference)+`"`)
	w.Header().Set("Content-Type","application/octet-stream")
	w.Header().Set("X-Content-Type-Options","nosniff")
	_,writeErr:=w.Write(proof)
 success=writeErr==nil
}
