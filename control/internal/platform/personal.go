package platform

import (
    "bytes"
    "context"
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/sha256"
    "crypto/tls"
    "crypto/x509"
    "crypto/x509/pkix"
    "database/sql"
    "encoding/hex"
    "errors"
    "math/big"
    "os"
    "path/filepath"
    "time"
)

// A separate server-only authority. Never reuse the node, relay or web key.
func (s *Store) ConfigurePersonal(dir string, roots *x509.CertPool) error {
    key := filepath.Join(dir,"personal-ca.key")
    if _,err:=os.Stat(key); errors.Is(err,os.ErrNotExist) { return nil }
    pair,err:=tls.LoadX509KeyPair(filepath.Join(dir,"personal-ca.pem"),key)
    if err!=nil || len(pair.Certificate)!=1 { return denied }
    ca,err:=x509.ParseCertificate(pair.Certificate[0])
    if err!=nil || !ca.IsCA || !ca.BasicConstraintsValid || ca.KeyUsage&x509.KeyUsageCertSign==0 ||
        ca.CheckSignatureFrom(ca)!=nil || time.Now().Before(ca.NotBefore) || time.Now().After(ca.NotAfter) { return denied }
    pair.Leaf=ca
    s.personal=&pair
    roots.AddCert(ca)
    return nil
}

func (s *Store) personalProof(ctx context.Context,tx *sql.Tx,a account,raw,op string,p request)(any,error) {
    if s.personal==nil || a.Role!="player" { return nil,denied }
    session:=digest(raw)
    if op=="windows-challenge" {
        nonce:=token()
        _,err:=tx.ExecContext(ctx,`INSERT INTO rx_personal_challenges VALUES($1,$2,clock_timestamp()+interval '90 seconds')
            ON CONFLICT(session_digest) DO UPDATE SET proof=excluded.proof,expires=excluded.expires`,session,digest(nonce))
        return map[string]string{"challenge":nonce},err
    }
    if len(p.Challenge)!=64 || len(p.PublicKey)!=130 || len(p.Signature)!=128 {return nil,denied}
    pub,e:=hex.DecodeString(p.PublicKey)
    sig,f:=hex.DecodeString(p.Signature)
    if e!=nil || f!=nil {return nil,denied}
    x,y:=elliptic.Unmarshal(elliptic.P256(),pub)
    if x==nil {return nil,denied}
    k:=&ecdsa.PublicKey{Curve:elliptic.P256(),X:x,Y:y}
    hash:=sha256.Sum256([]byte("RouterX Windows enrollment v1\n"+p.Challenge))
    if !ecdsa.Verify(k,hash[:],new(big.Int).SetBytes(sig[:32]),new(big.Int).SetBytes(sig[32:])) {return nil,denied}
    var once int
    if tx.QueryRowContext(ctx,`DELETE FROM rx_personal_challenges WHERE session_digest=$1 AND proof=$2
        AND expires>clock_timestamp() RETURNING 1`,session,digest(p.Challenge)).Scan(&once)!=nil{return nil,denied}
    key:=digest(string(pub))
    var old,prior []byte
    var owner int64
    var registered bool
    err:=tx.QueryRowContext(ctx,`SELECT account,certificate,registered,predecessor FROM rx_personal_keys
        WHERE key_id=$1 FOR UPDATE`,key).Scan(&owner,&old,&registered,&prior)
    if err==nil {
        if owner!=a.ID {return nil,denied}
        cert,e:=x509.ParseCertificate(old)
        if e!=nil {return nil,denied}
        if registered {prior=digest(string(old))}
        if prior!=nil {
            var active bool
            if tx.QueryRowContext(ctx,"SELECT NOT revoked AND NOT suspended FROM rx_devices WHERE fingerprint=$1 AND account=$2",prior,a.ID).Scan(&active)!=nil || !active {return nil,denied}
        }
        if time.Until(cert.NotAfter)>24*time.Hour && cert.CheckSignatureFrom(s.personal.Leaf)==nil {
            return map[string]string{"certificate":hex.EncodeToString(old)},nil
        }
    } else if !errors.Is(err,sql.ErrNoRows) {return nil,err}
    if prior==nil {
        policy,policyErr:=accessFor(ctx,tx,a.ID)
        if policyErr!=nil{return nil,policyErr}
        var count int
        if tx.QueryRowContext(ctx,`SELECT (SELECT count(*) FROM rx_devices WHERE account=$1 AND NOT revoked)
            + (SELECT count(*) FROM rx_personal_keys WHERE account=$1 AND NOT registered AND predecessor IS NULL AND pending_until>clock_timestamp() AND key_id<>$2)`,a.ID,key).Scan(&count)!=nil || count>=policy.devices {return nil,denied}
    }
    now:=time.Now()
    if s.personalNow!=nil {now=s.personalNow()}
    ca:=s.personal.Leaf
    if now.Before(ca.NotBefore) || now.Add(7*24*time.Hour).After(ca.NotAfter){return nil,denied}
    serial,err:=rand.Int(rand.Reader,new(big.Int).Lsh(big.NewInt(1),128))
    if err!=nil{return nil,err}
    template:=&x509.Certificate{SerialNumber:serial,Subject:pkix.Name{CommonName:"RouterX personal client"},
        NotBefore:now.Add(-time.Minute),NotAfter:now.Add(7*24*time.Hour),BasicConstraintsValid:true,
        KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
    der,err:=x509.CreateCertificate(rand.Reader,template,ca,k,s.personal.PrivateKey)
    if err!=nil{return nil,err}
    if len(old)==0 {
        _,err=tx.ExecContext(ctx,`INSERT INTO rx_personal_keys(key_id,account,certificate,fingerprint,pending_until)
            VALUES($1,$2,$3,$4,clock_timestamp()+interval '10 minutes')`,key,a.ID,der,digest(string(der)))
    } else {
        _,err=tx.ExecContext(ctx,`UPDATE rx_personal_keys SET certificate=$2,fingerprint=$3,
            predecessor=$4,registered=false,pending_until=clock_timestamp()+interval '10 minutes' WHERE key_id=$1`,key,der,digest(string(der)),prior)
    }
    if err!=nil{return nil,err}
    return map[string]string{"certificate":hex.EncodeToString(der)},audit(ctx,tx,a.ID,a.ID,"personal_certificate_issued")
}

// Only called after the TLS stack verified the client chain and possession.
func (s *Store) bindClient(ctx context.Context,tx *sql.Tx,a account,leaf *x509.Certificate) error {
    fp:=digest(string(leaf.Raw))
    if s.personal==nil || leaf.CheckSignatureFrom(s.personal.Leaf)!=nil {
        return device(ctx,tx,a,hex.EncodeToString(fp),false)
    }
    if a.Role!="player" {return denied}
    var prior,der []byte
    var registered bool
    if tx.QueryRowContext(ctx,`SELECT predecessor,certificate,registered FROM rx_personal_keys
        WHERE account=$1 AND fingerprint=$2 FOR UPDATE`,a.ID,fp).Scan(&prior,&der,&registered)!=nil || !bytes.Equal(der,leaf.Raw){return denied}
    if registered {
        var active bool
        if tx.QueryRowContext(ctx,"SELECT NOT revoked AND NOT suspended FROM rx_devices WHERE account=$1 AND fingerprint=$2",a.ID,fp).Scan(&active)!=nil || !active{return denied}
        return nil
    }
    if err:=enrollDevice(ctx,tx,a.ID,a.ID,fp,prior,"personal_device_bound");err!=nil{return err}
    _,err:=tx.ExecContext(ctx,"UPDATE rx_personal_keys SET registered=true,predecessor=NULL,pending_until=NULL WHERE fingerprint=$1",fp)
    return err
}
