package platform

import (
    "bytes"
    "context"
    "crypto/ed25519"
    "crypto/rand"
    "crypto/sha256"
    "crypto/x509"
    "database/sql"
    "encoding/json"
    "errors"
    "math/big"
    "os"
    "path/filepath"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

type approvedPhone struct{
    tx *sql.Tx
    ref,player string
    requestExpiry time.Time
    owner,admin int64
    public,leaf,previous,selector []byte
    relay [32]byte
}

// This configuration belongs exclusively to the isolated worker. Each
// registered relay slot must be reserved for this account in delivery.json.
type phoneProvisioner struct {
    Name,Address string
    PlatformCA,RelayCA []byte
    Slots map[string][]string
    ca *x509.Certificate
    key ed25519.PrivateKey
}

func (s *Store) RunPhoneIssuer(ctx context.Context,dir string)error{
    var p phoneProvisioner
    raw,e:=os.ReadFile(filepath.Join(dir,"phone-issuer.json"))
    if e!=nil || len(raw)>1<<20 || json.Unmarshal(raw,&p)!=nil || len(p.Slots)==0{return denied}
    der,e:=os.ReadFile(filepath.Join(dir,"trust.der"))
    if e!=nil{return denied}
    p.ca,e=x509.ParseCertificate(der)
    if e!=nil || !p.ca.IsCA || p.ca.KeyUsage&x509.KeyUsageCertSign==0{return denied}
    seed,e:=privateSeed(dir,"phone-issuer.seed")
    defer clear(seed)
    if e!=nil{return denied}
    p.key=ed25519.NewKeyFromSeed(seed)
    defer clear(p.key)
    if !p.key.Public().(ed25519.PublicKey).Equal(p.ca.PublicKey) || s.issuer==nil ||
       s.issuer.mobile==nil || bytes.Equal(p.key,s.issuer.signer) || bytes.Equal(p.key,s.issuer.mobile.key){return denied}
    ticker:=time.NewTicker(5*time.Second)
    defer ticker.Stop()
    for{
        select{
        case <-ctx.Done():return nil
        case <-ticker.C:
            batch,cancel:=context.WithTimeout(ctx,4*time.Second)
            err:=s.processPhones(batch,dir,&p)
            cancel()
            if err!=nil && ctx.Err()==nil{return err}
        }
    }
}

func(s *Store)processPhones(ctx context.Context,dir string,p *phoneProvisioner)error{
    rows,err:=s.db.QueryContext(ctx,`SELECT reference::text FROM rx_phone_requests
      WHERE decision='approved' AND approved_until>clock_timestamp() AND expires>clock_timestamp()
      ORDER BY attempted_at NULLS FIRST, decided_at LIMIT 16`)
    if err!=nil{return err}
    var refs []string
    for rows.Next(){var ref string;if err=rows.Scan(&ref);err!=nil{rows.Close();return err};refs=append(refs,ref)}
    rows.Close()
    if err=rows.Err();err!=nil{return err}
    for _,ref:=range refs{
        if ctx.Err()!=nil{return ctx.Err()}
        if err=s.provisionPhone(ctx,dir,p,ref);err!=nil{
            if _,err=s.db.ExecContext(ctx,`UPDATE rx_phone_requests SET attempted_at=clock_timestamp()
                WHERE reference::text=$1 AND decision='approved'`,ref);err!=nil{return err}
        }
    }
    return nil
}

func(s *Store)provisionPhone(ctx context.Context,dir string,p *phoneProvisioner,ref string)error{
    return s.transaction(ctx,func(tx *sql.Tx)error{
        j:=approvedPhone{ref:ref,tx:tx}
        var approved time.Time
        v:=s.issuer
        if v==nil || v.mobile==nil || p==nil || p.ca==nil || len(p.key)!=ed25519.PrivateKeySize || v.authorize(ctx,tx)!=nil{return denied}
        if tx.QueryRowContext(ctx,`SELECT r.account,a.handle,r.decided_by,r.public_key,r.decided_at
          FROM rx_phone_requests r JOIN rx_accounts a ON a.id=r.account JOIN rx_accounts m ON m.id=r.decided_by
          WHERE r.reference::text=$1 AND a.role='player' AND NOT a.blocked AND a.active_until>clock_timestamp()
          AND m.role='admin' AND NOT m.blocked AND r.decision='approved' AND r.verified_at IS NOT NULL
          AND r.approved_until>clock_timestamp() AND r.expires>clock_timestamp()
          FOR UPDATE OF a,m,r SKIP LOCKED`,ref).Scan(&j.owner,&j.player,&j.admin,&j.public,&approved)!=nil{return denied}
        if _,err:=accessFor(ctx,tx,j.owner);err!=nil{return err}
        if approved.Before(p.ca.NotBefore) || !time.Now().Before(p.ca.NotAfter){return denied}
        // Persist no certificate outside this transaction. The same approval
        // produces identical Ed25519 certificate bytes after a rollback.
        pub,err:=x509.ParsePKIXPublicKey(j.public)
        if err!=nil{return denied}
        serial:=sha256.Sum256(append([]byte("RouterX phone v1/"+ref+"/"),j.public...))
        deadline:=approved.Add(30*24*time.Hour)
        if deadline.After(p.ca.NotAfter){deadline=p.ca.NotAfter}
        template:=&x509.Certificate{SerialNumber:new(big.Int).SetBytes(serial[:19]),NotBefore:approved.UTC().Truncate(time.Second),
            NotAfter:deadline.UTC().Truncate(time.Second),KeyUsage:x509.KeyUsageDigitalSignature,
            ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
        j.leaf,err=x509.CreateCertificate(rand.Reader,template,p.ca,pub,p.key)
        if err!=nil{return err}
        leaf,err:=x509.ParseCertificate(j.leaf)
        if err!=nil || !bytes.Equal(leaf.RawSubjectPublicKeyInfo,j.public) || leaf.CheckSignatureFrom(p.ca)!=nil{return denied}
        peer:=sha256.Sum256(j.leaf)
        if _,err=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(hashtextextended(encode($1::bytea,'hex'),73))",j.public);err!=nil{return err}
        var previousRelay []byte
        err=tx.QueryRowContext(ctx,`SELECT b.device,b.relay FROM rx_phone_bindings b JOIN rx_devices d
          ON d.fingerprint=b.device WHERE b.key_hash=sha256($1::bytea) AND b.account=$2 AND NOT d.revoked
          AND NOT d.suspended AND b.expires<$3 FOR UPDATE OF d`,j.public,j.owner,leaf.NotAfter).Scan(&j.previous,&previousRelay)
        if err!=nil && !errors.Is(err,sql.ErrNoRows){return err}
        var active bool
        if tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT FROM rx_phone_bindings b JOIN rx_devices d ON d.fingerprint=b.device
           WHERE b.key_hash=sha256($1::bytea) AND NOT d.revoked AND b.device<>coalesce($2::bytea,''::bytea))`,
           j.public,j.previous).Scan(&active)!=nil || active{return denied}
        var policy []byte
        var revision uint64
        if tx.QueryRowContext(ctx,`SELECT policy,revision FROM rx_catalog WHERE authority=$1 AND expires>clock_timestamp()
           FOR SHARE`,[]byte(v.root)).Scan(&policy,&revision)!=nil || revision<v.revision{return denied}
        parsed,e:=catalog.Inspect(policy,v.root)
        if e!=nil || parsed.Version!=revision || parsed.Expires<=time.Now().Unix(){return denied}
        for _,slot:=range p.Slots[j.player]{
            relay,e:=deliveryID(slot)
            if e!=nil || (previousRelay!=nil && !bytes.Equal(previousRelay,relay[:])){continue}
            q,ok:=v.delivery[relay]
            if !ok || q.Peer!=sha256.Sum256([]byte("RouterX managed slot v1/"+j.player+"/"+slot)){continue}
            scoped,e:=v.scopedPhone(peer,relay,selectorDigest(q))
            if e!=nil{continue}
            actual:=scoped.delivery[relay]
            if _,ok:=mobileIdentity(parsed,actual,scoped.mobile.routes[actual].Package);!ok{continue}
            if _,e=catalog.IssueUntil(policy,v.root,v.signer,revision,actual,time.Now(),leaf.NotAfter);e!=nil{continue}
            var used bool
            if tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT FROM rx_phone_bindings b JOIN rx_devices d ON d.fingerprint=b.device
              WHERE b.relay=$1 AND NOT d.revoked AND b.device<>coalesce($2::bytea,''::bytea))`,relay[:],j.previous).Scan(&used)!=nil || used{continue}
            j.relay,j.selector=relay,selectorDigest(q)
            break
        }
        if j.selector==nil{return denied}
        body,e:=json.Marshal(map[string]any{"Personal":true,"Request":ref,"Player":j.player,"Address":p.Address,
            "Name":p.Name,"PlatformCA":p.PlatformCA,"RelayCA":p.RelayCA,"Certificate":j.leaf,"Public":j.public})
        if e!=nil{return e}
        _,e=s.enrollPhone(ctx,dir,body,&j)
        return e
    })
}
