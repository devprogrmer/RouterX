package platform

import (
    "bytes"
    "context"
    "crypto/x509"
    "encoding/json"
    "io"
    "net/http"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/join"
)

func (s *Store) acceptCapability(ctx context.Context, raw []byte) error {
    var c join.Capability
    if s.enroller == nil || len(raw)>4096 || json.Unmarshal(raw,&c)!=nil || len(c.Leaf)>2048 { return denied }
    canonical,err:=json.Marshal(c)
    if err!=nil || !bytes.Equal(raw,canonical) { return denied }
    leaf,err:=x509.ParseCertificate(c.Leaf)
    now:=time.Now()
    if err!=nil || leaf.IsCA || !c.ValidFor(leaf,now,10) { return denied }
    roots:=x509.NewCertPool()
    roots.AddCert(s.enroller.ca)
    if _,err=leaf.Verify(x509.VerifyOptions{Roots:roots, CurrentTime:now,
        KeyUsages:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}});err!=nil { return denied }

    // One high water mark per enrollment. Only a strictly newer proof may
    // replace it, even when two identical requests arrive concurrently.
    result,err:=s.db.ExecContext(ctx,`INSERT INTO rx_node_capabilities(node,observed,proof)
        SELECT node,$2,$3 FROM rx_enrollment
        WHERE node=$1 AND used IS NOT NULL AND current_leaf=$4 AND valid_until>clock_timestamp()
        AND public_key=$5 AND wire_key=decode($6,'hex')
        ON CONFLICT(node) DO UPDATE SET observed=EXCLUDED.observed, proof=EXCLUDED.proof
        WHERE rx_node_capabilities.observed<EXCLUDED.observed`,
        leaf.Subject.CommonName,c.At,raw,leaf.Raw,digest(string(leaf.RawSubjectPublicKeyInfo)),leaf.Subject.SerialNumber)
    if err!=nil { return denied }
    if n,e:=result.RowsAffected();e!=nil || n!=1 { return denied }
    return nil
}

func (s *Store) capabilityHandler() http.HandlerFunc {
    var attempts limit
    return func(w http.ResponseWriter,r *http.Request) {
        w.Header().Set("Cache-Control","no-store")
        if r.TLS==nil || r.Header.Get("Content-Type")!="application/json" || r.Header.Get("Origin")!="" ||
            !attempts.allow(r.RemoteAddr) {
            w.WriteHeader(http.StatusForbidden)
            return
        }
        ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second)
        defer cancel()
        raw,err:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096))
        if err!=nil || s.acceptCapability(ctx,raw)!=nil {
            w.WriteHeader(http.StatusForbidden)
            return
        }
        w.WriteHeader(http.StatusNoContent)
    }
}
