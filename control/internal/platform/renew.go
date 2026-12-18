package platform

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/x509"
 "crypto/x509/pkix"
 "database/sql"
 "encoding/json"
 "io"
 "math/big"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/join"
)

// The operator must independently approve the exact enrolled public request.
// A retry cannot slide an active authorization window forward.
func(s *Store) AllowRenewal(ctx context.Context,dir string,enable bool)error{
 if !join.Private(dir){return denied}
 raw,e:=os.ReadFile(filepath.Join(dir,"join.csr"))
 if e!=nil{return denied}
 csr,e:=join.Parse(raw)
 if e!=nil{return denied}
 node,e:=os.ReadFile(filepath.Join(dir,"node.id"))
 if e!=nil || csr.Subject.CommonName!=strings.TrimSpace(string(node)){return denied}
 var id string
 e=s.db.QueryRowContext(ctx,`UPDATE rx_enrollment SET renew_until=CASE
 WHEN NOT $3::boolean THEN NULL WHEN renew_until>now() THEN renew_until
 ELSE now()+interval '30 days' END
 WHERE node=$1 AND request=$2 AND used IS NOT NULL AND current_leaf IS NOT NULL
 AND (NOT $3 OR valid_until>now()) RETURNING node`,csr.Subject.CommonName,digest(string(raw)),enable).Scan(&id)
 if e!=nil{return denied}
 return nil
}

func(s *Store)renew(ctx context.Context,r join.Renewal)([]byte,error){
 a:=s.enroller
 now:=time.Now().UTC().Truncate(time.Second)
 if a==nil || r.At<now.Unix()-60 || r.At>now.Unix()+60 || len(r.Leaf)>2048{return nil,denied}
 old,e:=x509.ParseCertificate(r.Leaf)
 if e!=nil || old.IsCA || old.NotAfter.After(now.Add(6*time.Hour)){return nil,denied}
 roots:=x509.NewCertPool()
 roots.AddCert(a.ca)
 if _,e=old.Verify(x509.VerifyOptions{Roots:roots,CurrentTime:now,KeyUsages:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}});e!=nil{return nil,denied}
 key,ok:=old.PublicKey.(ed25519.PublicKey)
 if !ok || !ed25519.Verify(key,r.Message(),r.Signature){return nil,denied}
 var result []byte
 e=s.transaction(ctx,func(tx *sql.Tx)error{
  if err:=checkIssuer(ctx,tx,a.ca);err!=nil{return err}
  var current,previous []byte
  var until time.Time
  if e:=tx.QueryRowContext(ctx,`SELECT current_leaf,previous_hash,renew_until FROM rx_enrollment
   WHERE node=$1 AND public_key=$2 AND wire_key=decode($3,'hex') AND used IS NOT NULL
   AND renew_until>clock_timestamp() AND valid_until>clock_timestamp() FOR UPDATE`,
   old.Subject.CommonName,digest(string(old.RawSubjectPublicKeyInfo)),old.Subject.SerialNumber).Scan(&current,&previous,&until);e!=nil{return denied}
  if !bytes.Equal(current,old.Raw){
   if len(current)==0 || !bytes.Equal(previous,digest(string(old.Raw))){return denied}
   result=current
   return nil
  }
  expires:=now.Add(24*time.Hour)
  for _,limit:=range []time.Time{a.ca.NotAfter,until}{if expires.After(limit){expires=limit.Truncate(time.Second)}}
  if !expires.After(old.NotAfter.Add(time.Minute)){return denied}
  serial,e:=rand.Int(rand.Reader,new(big.Int).Lsh(big.NewInt(1),128))
  if e!=nil{return e}
  tpl:=x509.Certificate{SerialNumber:serial.Add(serial,big.NewInt(1)),
   Subject:pkix.Name{CommonName:old.Subject.CommonName,SerialNumber:old.Subject.SerialNumber},
   NotBefore:now.Add(-time.Minute),NotAfter:expires,KeyUsage:x509.KeyUsageDigitalSignature,
   ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},BasicConstraintsValid:true}
  result,e=x509.CreateCertificate(rand.Reader,&tpl,a.ca,key,a.signer)
  if e!=nil{return e}
  _,e=tx.ExecContext(ctx,"UPDATE rx_enrollment SET previous_hash=$1,current_leaf=$2,valid_until=$3 WHERE node=$4",
   digest(string(old.Raw)),result,expires,old.Subject.CommonName)
  return e
 })
 if e!=nil{return nil,denied}
 return result,nil
}

func(s *Store)renewalHandler()http.HandlerFunc{
 var attempts limit
 return func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  if s.enroller==nil || r.TLS==nil || r.Header.Get("Content-Type")!="application/json" || r.Header.Get("Origin")!="" || !attempts.allow(r.RemoteAddr){
   w.WriteHeader(http.StatusForbidden);return
  }
  var request join.Renewal
  d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096))
  d.DisallowUnknownFields()
  if d.Decode(&request)!=nil || d.Decode(new(any))!=io.EOF{w.WriteHeader(http.StatusBadRequest);return}
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second)
  defer cancel()
  cert,e:=s.renew(ctx,request)
  if e!=nil{w.WriteHeader(http.StatusForbidden);return}
  w.Header().Set("Content-Type","application/pkix-cert")
  w.Write(cert)
 }
}
