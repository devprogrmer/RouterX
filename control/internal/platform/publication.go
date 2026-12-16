package platform

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"io"
	"net/http"
	"strconv"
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

func (s *Store) publishCatalog(ctx context.Context,session string,raw []byte) error {
	v:=s.issuer
	if v==nil{return denied}
	return s.authorized(ctx,session,true,func(tx *sql.Tx,a account) error {
		p,err:=catalog.Inspect(raw,v.root)
		if err!=nil || p.Version<=v.revision || p.Expires<=time.Now().Unix(){return denied}
		// Exclusive update serializes with admission's shared row lock.
		result,err:=tx.ExecContext(ctx,`UPDATE rx_catalog SET revision=$2,expires=$3,games=$4,rules=$5,
			policy=$6,updated=clock_timestamp() WHERE authority=$1 AND revision<$2 AND $3>clock_timestamp()`,
			[]byte(v.root),int64(p.Version),time.Unix(p.Expires,0),gameCount(p),len(p.Rules),raw)
		if err!=nil{return err}
		if n,e:=result.RowsAffected();e!=nil || n!=1{return denied}
		return audit(ctx,tx,a.ID,a.ID,"catalog_revision_"+strconv.FormatUint(p.Version,10))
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
	if s.publishCatalog(ctx,c.Value,raw)!=nil {w.WriteHeader(http.StatusForbidden);return}
	w.WriteHeader(http.StatusNoContent)
}
