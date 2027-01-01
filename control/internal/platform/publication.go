package platform

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"slices"
	"strings"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/catalog"
)

func gameCount(p catalog.Catalog) int {
	games:=map[string]bool{}
	for _,rule:=range p.Rules { games[rule.Game]=true }
	return len(games)
}

func (s *Store) initializeCatalog(ctx context.Context,root ed25519.PublicKey,seed catalog.Catalog,raw []byte) error {
	return s.transaction(ctx,func(tx *sql.Tx) error {
		_,err:=tx.ExecContext(ctx,`INSERT INTO rx_catalog(authority,revision,expires,games,rules,policy)
			SELECT $1::bytea,$2::bigint,$3::timestamptz,$4::int,$5::int,$6::bytea
			WHERE $3::timestamptz>clock_timestamp() ON CONFLICT(authority) DO NOTHING`,
			[]byte(root),int64(seed.Version),time.Unix(seed.Expires,0),gameCount(seed),len(seed.Rules),raw)
		if err!=nil{return err}
		var current []byte
		var revision int64
		if tx.QueryRowContext(ctx,"SELECT revision,policy FROM rx_catalog WHERE authority=$1 FOR SHARE",[]byte(root)).Scan(&revision,&current)!=nil{return denied}
		live,err:=catalog.Inspect(current,root)
		if err!=nil || live.Version!=uint64(revision) || live.Version<seed.Version ||
			(live.Version==seed.Version && !bytes.Equal(current,raw)){return denied}
		// Expired rules deny admission while operators can still replace them.
		return nil
	})
}

type catalogReview struct {
	Current, Next string
	Games, Rules, Added, Removed int
	Expires time.Time
	Titles []previewTitle
}

// Project only fields needed for publication review. A title without builds
// remains visible so a complete withdrawal cannot disappear from the diff.
type previewTitle struct {
	Game, Name, Revision string
    Persian, Aliases string
    Approved bool
	Withdrawn bool
	Builds []previewBuild
}

type previewBuild struct {
	Platform, Role, Version string
	Regions []string
    Channel, Edition, Publisher string
}

func previewTitles(old, next *catalog.Library) []previewTitle {
	if next == nil { return nil }
	active := make(map[string]bool)
	if old != nil {
		for _, t := range old.Titles { active[t.Game] = len(t.Builds) > 0 }
	}
	out := make([]previewTitle, 0, len(next.Titles))
	for _, t := range next.Titles {
		view := previewTitle{
            Persian:t.Persian,Aliases:t.Aliases,
			Game: t.Game, Name: t.Name, Revision: strconv.FormatUint(t.Revision, 10),
			Withdrawn: active[t.Game] && len(t.Builds) == 0,
			Builds: make([]previewBuild, 0, len(t.Builds)),
		}
		for _, b := range t.Builds {
            row:=previewBuild{Platform:b.Platform,Role:b.Role,Version:b.Version,Regions:b.Regions}
            if d:=b.Distribution;d!=nil {row.Channel,row.Edition,row.Publisher=d.Channel,d.Edition,d.Publisher}
            view.Builds = append(view.Builds,row)
		}
		out = append(out, view)
	}
	slices.SortFunc(out, func(a, b previewTitle) int {
		if a.Withdrawn != b.Withdrawn {
			if a.Withdrawn { return -1 }
			return 1
		}
		return strings.Compare(a.Game, b.Game)
	})
	return out
}

// Compare complete rules. A changed destination counts as removing the old
// permission and adding a new one. Return no application hashes or addresses.
func (s *Store) reviewCatalog(ctx context.Context,session string,raw []byte)(catalogReview,error){
	var review catalogReview
	v:=s.issuer
	if v==nil{return review,denied}
	err:=s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
        role,e:=deskScope(ctx,tx,a,session)
        if e!=nil || (role!="owner" && role!="catalog-review"){return denied}
		next,err:=catalog.Inspect(raw,v.root)
		if err!=nil || next.Expires<=time.Now().Unix(){return denied}
		var current []byte
		var revision int64
		if tx.QueryRowContext(ctx,"SELECT revision,policy FROM rx_catalog WHERE authority=$1",[]byte(v.root)).Scan(&revision,&current)!=nil{return denied}
		old,err:=catalog.Inspect(current,v.root)
		if err!=nil || old.Version!=uint64(revision) || !catalog.Successor(old,current,next){return denied}
		remaining:=make(map[catalog.Rule]bool,len(old.Rules))
		for _,r:=range old.Rules{remaining[r]=true}
		for _,r:=range next.Rules{
			if remaining[r]{delete(remaining,r)}else{review.Added++}
		}
		review.Removed=len(remaining)
		review.Current=strconv.FormatInt(revision,10)
		review.Next=strconv.FormatUint(next.Version,10)
		review.Games=gameCount(next)
		review.Titles=previewTitles(old.Library,next.Library)
        if next.Library!=nil {
            approved,e:=titleApprovals(ctx,tx,[]byte(v.root),raw,0)
            if e!=nil{return e}
            for i,t:=range review.Titles { review.Titles[i].Approved=approved[t.Game] }
        }
		review.Rules=len(next.Rules)
		review.Expires=time.Unix(next.Expires,0).UTC()
		return nil
	})
	return review,err
}

func (s *Store) publishCatalog(ctx context.Context,session string,raw []byte,expected int64) error {
	v:=s.issuer
	if v==nil{return denied}
	return s.authorized(ctx,session,true,func(tx *sql.Tx,a account) error {
		p,err:=catalog.Inspect(raw,v.root)
		if err!=nil || p.Version<=v.revision || p.Expires<=time.Now().Unix(){return denied}
		var current []byte
        if tx.QueryRowContext(ctx,"SELECT policy FROM rx_catalog WHERE authority=$1 AND revision=$2 FOR UPDATE",[]byte(v.root),expected).Scan(&current)!=nil{return denied}
        old,err:=catalog.Inspect(current,v.root)
        if err!=nil || old.Version!=uint64(expected) || !catalog.Successor(old,current,p){return denied}
        if p.Library!=nil {
            approved,e:=titleApprovals(ctx,tx,[]byte(v.root),raw,a.ID)
            if e!=nil{return e}
            for _,t:=range p.Library.Titles {
                // Emergency removals cannot require a new grant of access.
                if len(t.Builds)>0 && !approved[t.Game] {return denied}
            }
        }
        // Exclusive update serializes with admission's shared row lock.
		result,err:=tx.ExecContext(ctx,`UPDATE rx_catalog SET revision=$2,expires=$3,games=$4,rules=$5,
			policy=$6,updated=clock_timestamp() WHERE authority=$1 AND revision=$7 AND revision<$2 AND $3>clock_timestamp()`,
			[]byte(v.root),int64(p.Version),time.Unix(p.Expires,0),gameCount(p),len(p.Rules),raw,expected)
		if err!=nil{return err}
		if n,e:=result.RowsAffected();e!=nil || n!=1{return denied}
		prior, published := catalog.Fingerprint(current), catalog.Fingerprint(raw)
		if _,err:=tx.ExecContext(ctx,`INSERT INTO rx_catalog_changes
			(authority,revision,prior_revision,prior_digest,policy_digest)
			VALUES ($1,$2,$3,$4,$5)`,[]byte(v.root),int64(p.Version),expected,prior[:],published[:]);err!=nil{
			return err
		}
		revision:=strconv.FormatUint(p.Version,10)
  if err:=logOperation(ctx,tx,a.ID,"admin-catalog",request{Reason:"signed-successor"},revision);err!=nil{return err}
  return audit(ctx,tx,a.ID,a.ID,"catalog_revision_"+revision)
	})
}

func(s *Store) uploadCatalog(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Cache-Control","no-store")
	c,e:=r.Cookie(cookie)
	if e!=nil || len(c.Value)!=64 || r.TLS==nil || r.Header.Get("X-RouterX")!="1" ||
		r.Header.Get("Content-Type")!="application/octet-stream" ||
		(r.Header.Get("Origin")!="" && r.Header.Get("Origin")!="https://"+r.Host) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,1<<20))
	if e!=nil{w.WriteHeader(http.StatusBadRequest);return}
	ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second)
	defer cancel()
    if r.URL.Path!="/v1/admin-catalog-preview" {
        p:=s.privileged
        op:=strings.TrimPrefix(r.URL.Path,"/v1/")
        proof:=r.Header.Get("X-RouterX-Proof")
        if p==nil || r.URL.RawQuery!="" || "https://"+r.Host!=p.origin || r.Header.Get("Origin")!=p.origin ||
            len(r.Header.Values("X-RouterX-Proof"))!=1 || len(proof)>8192 || proof==""{
            w.WriteHeader(http.StatusForbidden);return
        }
        field:="If-Match"
        budget:=&p.catalogPublish
        if proof!="begin"{budget=&p.catalogPublishProof}
        if op=="admin-catalog-approve" || op=="admin-catalog-withdraw" {
            field="X-RouterX-Game"
            budget=&p.catalogReview
            if proof!="begin"{budget=&p.catalogReviewProof}
        }else if op!="admin-catalog"{w.WriteHeader(http.StatusForbidden);return}
        if len(r.Header.Values(field))!=1 || !budget.allow(r.RemoteAddr){w.WriteHeader(http.StatusForbidden);return}
        binding,_:=json.Marshal([]any{field,r.Header.Get(field),digest(string(raw))})
        options,err:=s.boundProof(ctx,r,c.Value,op,binding,proof)
        if err!=nil{w.WriteHeader(http.StatusForbidden);return}
        if options!=nil{
            w.Header().Set("Content-Type","application/json")
            json.NewEncoder(w).Encode(options)
            return
        }
    }
    if r.URL.Path=="/v1/admin-catalog-approve" || r.URL.Path=="/v1/admin-catalog-withdraw" {
        games:=r.Header.Values("X-RouterX-Game")
        if len(games)!=1 || s.decideTitle(ctx,c.Value,raw,games[0],r.URL.Path=="/v1/admin-catalog-approve")!=nil {
            w.WriteHeader(http.StatusForbidden)
            return
        }
        w.WriteHeader(http.StatusNoContent)
        return
    }
	if r.URL.Path=="/v1/admin-catalog-preview" {
		review,err:=s.reviewCatalog(ctx,c.Value,raw)
		if err!=nil{w.WriteHeader(http.StatusForbidden);return}
		w.Header().Set("Content-Type","application/json")
		json.NewEncoder(w).Encode(review)
		return
	}
	header:=r.Header.Get("If-Match")
	value,err:=strconv.Unquote(header)
	expected,parseErr:=strconv.ParseInt(value,10,64)
	if err!=nil || parseErr!=nil || expected<=0 || header!=strconv.Quote(strconv.FormatInt(expected,10)){
		w.WriteHeader(http.StatusPreconditionRequired)
		return
	}
	if s.publishCatalog(ctx,c.Value,raw,expected)!=nil {w.WriteHeader(http.StatusForbidden);return}
	w.WriteHeader(http.StatusNoContent)
}
