package platform

import (
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/tls"
 "crypto/x509"
 "crypto/x509/pkix"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "math/big"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/join"
)

type enrollmentAuthority struct{
 ca *x509.Certificate
 signer ed25519.PrivateKey
}

func (s *Store) ConfigureEnrollment(dir string)error{
 path:=filepath.Join(dir,"node-ca.key")
 if _,e:=os.Stat(path);errors.Is(e,os.ErrNotExist){return nil}
 pair,e:=tls.LoadX509KeyPair(filepath.Join(dir,"node-ca.pem"),path)
 if e!=nil{return denied}
 key,ok:=pair.PrivateKey.(ed25519.PrivateKey)
 if !ok{return denied}
 ca,e:=x509.ParseCertificate(pair.Certificate[0])
 if e!=nil || !ca.IsCA || ca.KeyUsage&x509.KeyUsageCertSign==0{return denied}
 s.enroller=&enrollmentAuthority{ca,key}
 return nil
}

// Operator command only. Receive the CSR from authenticated inventory.
func(s *Store) Invite(ctx context.Context,dir string)error{
 if !join.Private(dir){return denied}
 raw,e:=os.ReadFile(filepath.Join(dir,"join.csr"))
 if e!=nil{return denied}
 csr,e:=join.Parse(raw)
 if e!=nil{return denied}
 node,e:=os.ReadFile(filepath.Join(dir,"node.id"))
 if e!=nil || csr.Subject.CommonName!=strings.TrimSpace(string(node)){return denied}
 voucher:=token()
 return s.transaction(ctx,func(tx *sql.Tx)error{
 if err:=allowNodeKeys(ctx,tx,csr);err!=nil{return err}
 var created string
 e:=tx.QueryRowContext(ctx,`INSERT INTO rx_enrollment(node,proof,request,expires)
 VALUES($1,$2,$3,now()+interval '5 minutes')
 ON CONFLICT(node) DO UPDATE SET proof=excluded.proof,request=excluded.request,expires=excluded.expires
 WHERE rx_enrollment.used IS NULL AND rx_enrollment.expires<=now() RETURNING node`,csr.Subject.CommonName,digest(voucher),digest(string(raw))).Scan(&created)
 if e!=nil{return denied}
 return join.Save(dir,"invite.once",[]byte(voucher))
 })
}

func(s *Store) redeem(ctx context.Context,claim join.Claim)([]byte,error){
 a:=s.enroller
 now:=time.Now()
 if a==nil || len(claim.Voucher)!=64 || now.Before(a.ca.NotBefore) || now.Add(15*time.Minute).After(a.ca.NotAfter){return nil,denied}
 csr,e:=join.Parse(claim.CSR)
 if e!=nil{return nil,denied}
 var leaf []byte
 err:=s.transaction(ctx,func(tx *sql.Tx)error{
  if err:=allowNodeKeys(ctx,tx,csr);err!=nil{return err}
  if err:=checkIssuer(ctx,tx,a.ca);err!=nil{return err}
  var id string
  err:=tx.QueryRowContext(ctx,`UPDATE rx_enrollment SET used=clock_timestamp()
 WHERE proof=$1 AND request=$2 AND node=$3 AND used IS NULL AND expires>clock_timestamp() RETURNING node`,
 digest(claim.Voucher),digest(string(claim.CSR)),csr.Subject.CommonName).Scan(&id)
  if err!=nil{return denied}
  serial,e:=rand.Int(rand.Reader,new(big.Int).Lsh(big.NewInt(1),128))
  if e!=nil{return e}
  expires:=now.Add(24*time.Hour)
  if expires.After(a.ca.NotAfter){expires=a.ca.NotAfter}
  tpl:=x509.Certificate{SerialNumber:serial.Add(serial,big.NewInt(1)),Subject:pkix.Name{CommonName:id,SerialNumber:csr.Subject.SerialNumber},
   NotBefore:now.Add(-time.Minute),NotAfter:expires,KeyUsage:x509.KeyUsageDigitalSignature,
   ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},BasicConstraintsValid:true}
  leaf,e=x509.CreateCertificate(rand.Reader,&tpl,a.ca,csr.PublicKey,a.signer)
  if e!=nil{return e}
  _,e=tx.ExecContext(ctx,"UPDATE rx_enrollment SET public_key=$1, wire_key=decode($2,'hex'),valid_until=$3,current_leaf=$5 WHERE node=$4",digest(string(csr.RawSubjectPublicKeyInfo)),csr.Subject.SerialNumber,expires,id,leaf)
  return e
 })
 if err!=nil{return nil,denied}
 return leaf,nil
}

func(s *Store) enrollmentHandler()http.HandlerFunc{
 var attempts limit
 return func(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if s.enroller==nil || r.TLS==nil || r.Header.Get("Content-Type")!="application/json" || r.Header.Get("Origin")!="" || !attempts.allow(r.RemoteAddr){
  w.WriteHeader(http.StatusForbidden);return
 }
 var claim join.Claim
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096))
 d.DisallowUnknownFields()
 if d.Decode(&claim)!=nil || d.Decode(new(any))!=io.EOF{w.WriteHeader(http.StatusBadRequest);return}
 ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second)
 defer cancel()
 leaf,e:=s.redeem(ctx,claim)
 if e!=nil{w.WriteHeader(http.StatusForbidden);return}
 w.Header().Set("Content-Type","application/pkix-cert")
 w.Write(leaf)
 }
}
