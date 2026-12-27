package platform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/join"
)

func (s *Store) receiveLink(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Cache-Control","no-store")
	if r.TLS==nil || len(r.TLS.VerifiedChains)==0 || len(r.TLS.VerifiedChains[0])==0 ||
		r.Header.Get("Content-Type")!="application/json" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
 if !s.telemetry.links.admit(w,3){return}
 defer s.telemetry.links.leave()
	var report fabric.LinkReport
	raw,err:=io.ReadAll(http.MaxBytesReader(w,r.Body,1024))
	if err!=nil || json.Unmarshal(raw,&report)!=nil{
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	canonical,e:=json.Marshal(report)
	now:=time.Now()
	if e!=nil || !bytes.Equal(raw,canonical) || report.Observed<now.Unix()-8 || report.Observed>now.Unix()+1{
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	identity:=sha256.Sum256(r.TLS.VerifiedChains[0][0].RawSubjectPublicKeyInfo)
	blob:=s.currentPlan()
	p,e:=fabric.Reconcile(s.observation.key,blob,report.Node,identity,fabric.Fence{},nil,now)
	if e!=nil || p.Next.Generation!=report.Generation || hex.EncodeToString(p.Next.Digest[:])!=report.Digest ||
		!report.ValidFor(len(p.Wire)>0){
		w.WriteHeader(http.StatusForbidden)
		return
	}
	ctx,cancel:=context.WithTimeout(r.Context(),time.Second)
	defer cancel()
	var plan fabric.Snapshot
	if json.Unmarshal(blob[:len(blob)-64],&plan)!=nil ||
		join.AuthorizeSync(ctx,s.db,plan,report.Node,r.TLS.VerifiedChains[0][0])!=nil{
		w.WriteHeader(http.StatusForbidden)
		return
	}
	result,e:=s.db.ExecContext(ctx,`INSERT INTO rx_link_reports(node,digest,observed,link,load_pct,stable_since)
		VALUES($1,$2,$3,$4,$5,$3) ON CONFLICT(node) DO UPDATE SET
		stable_since=CASE WHEN rx_link_reports.digest=EXCLUDED.digest AND rx_link_reports.link=EXCLUDED.link
		  AND EXCLUDED.observed-rx_link_reports.observed<15
		  AND (rx_link_reports.load_pct<75)=(EXCLUDED.load_pct<75)
		  THEN coalesce(rx_link_reports.stable_since,EXCLUDED.observed) ELSE EXCLUDED.observed END,
		load_pct=EXCLUDED.load_pct,
		digest=EXCLUDED.digest,observed=EXCLUDED.observed,link=EXCLUDED.link
		WHERE rx_link_reports.observed<EXCLUDED.observed`,report.Node,p.Next.Digest[:],report.Observed,report.Link,report.LoadPct)
	if e!=nil{w.WriteHeader(http.StatusServiceUnavailable);return}
	if n,e:=result.RowsAffected();e!=nil||n!=1{w.WriteHeader(http.StatusConflict);return}
	w.WriteHeader(http.StatusNoContent)
}

type linkView struct {
	Node string `json:"node"`
	Region string `json:"region"`
	Link string `json:"link"`
	Observed int64 `json:"observed"`
	FreshUntil int64 `json:"fresh_until"`
	Load *int `json:"load_pct"`
}

type linkReader interface {
	QueryContext(context.Context,string,...any)(*sql.Rows,error)
}

func (s *Store) linkViews(ctx context.Context,db linkReader,raw []byte,nodes []publicNode,now time.Time)([]linkView,error){
	out:=make([]linkView,0,len(nodes))
	if len(nodes)==0{return out,nil}
	// The caller passes only nodes from the verified and unexpired snapshot.
	if len(raw)<=64{return nil,denied}
	digest:=sha256.Sum256(raw[:len(raw)-64])
	rows,e:=db.QueryContext(ctx,"SELECT node,observed,link,load_pct FROM rx_link_reports WHERE digest=$1",digest[:])
	if e!=nil{return nil,e}
	defer rows.Close()
	values:=map[string]linkView{}
	for rows.Next(){
		var v linkView
		if e=rows.Scan(&v.Node,&v.Observed,&v.Link,&v.Load);e!=nil{return nil,e}
		values[v.Node]=v
	}
	if e=rows.Err();e!=nil{return nil,e}
	for _,n:=range nodes{
		v,ok:=values[n.Node]
		v.Node=n.Node
		v.Region=n.Region
		if !ok{
			v.Link="missing"
		}else{
			v.FreshUntil=min(v.Observed+15,n.Expires.Unix())
			if v.FreshUntil<=now.Unix() || v.Observed>now.Unix()+1{v.Link="stale";v.Load=nil}
		}
		out=append(out,v)
	}
	return out,nil
}
