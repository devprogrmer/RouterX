package platform

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/join"
)

var ErrDraining = errors.New("fabric admission paused until existing leases finish")

type sample struct {
	link string
	load uint8
	stable int64
}

// Reports have already passed mTLS and generation validation at ingestion.
// Only the exact predecessor is meaningful for the next scheduling decision.
func currentSamples(ctx context.Context,tx *sql.Tx,raw []byte,now time.Time)(map[string]sample,error){
	if len(raw)<=ed25519.SignatureSize{return nil,denied}
	digest:=sha256.Sum256(raw[:len(raw)-ed25519.SignatureSize])
	rows,err:=tx.QueryContext(ctx,`SELECT node,link,load_pct,observed-stable_since
		FROM rx_link_reports WHERE digest=$1 AND observed>$2::bigint-15 AND observed<=$2::bigint+1
		AND load_pct IS NOT NULL AND stable_since BETWEEN 1 AND observed LIMIT 1025`,digest[:],now.Unix())
	if err!=nil{return nil,err}
	defer rows.Close()
	out:=make(map[string]sample)
	for rows.Next(){
		var id string
		var v sample
		if err:=rows.Scan(&id,&v.link,&v.load,&v.stable);err!=nil{return nil,err}
		if len(out)>=1024{return nil,denied}
		out[id]=v
	}
	return out,rows.Err()
}

// An operator drain or quarantine always wins. New identities can establish
// their first link, but cannot take sessions until both ends report recent.
func scheduleMembers(req *fabric.PairRequest,prior fabric.Snapshot,samples map[string]sample)map[string]uint8{
	previous:=make(map[string]fabric.Node)
	for _,n:=range prior.Nodes{previous[n.ID]=n}
	load:=make(map[string]uint8)
	for i:=range req.Members{
		n:=&req.Members[i].Node
		if n.State!="active"{continue}
		load[n.ID]=75
		old,known:=previous[n.ID]
		if !known || old.PublicKey!=n.PublicKey{continue}
		v,ok:=samples[n.ID]
		if !ok || (v.link!="recent" && v.link!="unassigned"){
			n.State="quarantine"
			continue
		}
		if old.State!="active" && (v.link!="unassigned" || v.stable<5 || v.load>=75){
			n.State=old.State
			continue
		}
		if v.load>=90{n.State="drain";continue}
		load[n.ID]=v.load
	}
	return load
}

// Hold the shared head lock through seat, delivery and reservation commit.
// A waiting writer observes all such leases before changing any route.
func reserveFabric(ctx context.Context,tx *sql.Tx,route fabricRoute,lease string)error{
	root,err:=deliveryID(route.Authority)
	if err!=nil{return denied}
	var raw []byte
	var until time.Time
	err=tx.QueryRowContext(ctx,`SELECT h.snapshot,l.expires FROM rx_fabric_heads h
		JOIN rx_leases l ON l.id=$2 WHERE h.authority=$1 AND h.scheduled AND NOT h.paused
		FOR SHARE OF h`,root[:],lease).Scan(&raw,&until)
	if err!=nil{return denied}
	now:=time.Now()
	var plan fabric.Snapshot
	if !until.After(now) || fabric.ValidatePublication(root[:],nil,raw,now)!=nil ||
		json.Unmarshal(raw[:len(raw)-64],&plan)!=nil || time.Unix(plan.Expires,0).Before(until){return denied}
	if join.AuthorizeSync(ctx,tx,plan,route.Ingress,nil)!=nil{return denied}
	samples,err:=currentSamples(ctx,tx,raw,now)
	if err!=nil{return err}
	if err=applyFence(ctx,tx,root[:],plan,samples);err!=nil{return err}
    ready:=func(id string)bool{v:=samples[id];return v.link=="recent" && v.load<90}
	if !ready(route.Ingress){return denied}
	found:=false
	for _,edge:=range plan.Edges{
		if edge.From==route.Ingress{
			if !ready(edge.To){return denied}
			found=true
		}
	}
	if !found || len(plan.Sets[route.Ingress])==0{return denied}
	_,err=tx.ExecContext(ctx,`INSERT INTO rx_fabric_reservations(authority,lease,ingress)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`,root[:],lease,route.Ingress)
	return err
}

// Protect both sides of each reserved link. Even changing a different peer
// on a shared exit replaces its worker, so compare complete local proofs.
func disruptsSessions(ctx context.Context,tx *sql.Tx,root ed25519.PublicKey,prior fabric.Snapshot,next []byte,now time.Time)(bool,error){
	rows,err:=tx.QueryContext(ctx,`SELECT DISTINCT ingress FROM rx_fabric_reservations r
		JOIN rx_leases l ON l.id=r.lease WHERE authority=$1 AND l.expires>clock_timestamp()`,[]byte(root))
	if err!=nil{return false,err}
	defer rows.Close()
	protected:=map[string]bool{}
	for rows.Next(){
		var id string
		if err:=rows.Scan(&id);err!=nil{return false,err}
		protected[id]=true
	}
	if err:=rows.Err();err!=nil{return false,err}
	if len(protected)==0{return false,nil}
	var candidate fabric.Snapshot
	if len(next)<=64 || json.Unmarshal(next[:len(next)-64],&candidate)!=nil{return false,denied}
	for _,e:=range prior.Edges{if protected[e.From]{protected[e.To]=true}}
	keys:=map[string][32]byte{}
	for _,n:=range candidate.Nodes{keys[n.ID]=n.PublicKey}
	for _,n:=range prior.Nodes{
		if !protected[n.ID]{continue}
		before,after:=prior.Sets[n.ID],candidate.Sets[n.ID]
		if keys[n.ID]!=n.PublicKey || len(before)==0 ||
			(!bytes.Equal(before,after) && !fabric.CanRenew(before,after,now)){return true,nil}
		delete(protected,n.ID)
	}
	return len(protected)!=0,nil
}
