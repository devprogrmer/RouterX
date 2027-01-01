package platform

import (
    "bytes"
    "context"
    "crypto/ecdsa"
    "crypto/ed25519"
    "crypto/elliptic"
    "crypto/sha256"
    "crypto/x509"
    "database/sql"
    "encoding/base64"
    "encoding/hex"
    "encoding/json"
    "encoding/pem"
    "net/netip"
    "os"
    "path/filepath"
    "strings"
    "time"
)

// Local provisioning only. The operator supplies a separately issued leaf.
// No key generation, signing authority or client private key on this path.
func (s *Store) EnrollPhone(ctx context.Context,dir string,body []byte)([]byte,error) {
    return s.enrollPhone(ctx,dir,body,nil)
}

// The worker passes an already locked decision and a transaction. No public
// field can select this path or replace the administrator's live session.
func (s *Store) enrollPhone(ctx context.Context,dir string,body []byte,job *approvedPhone)([]byte,error){
    var input struct {
        Session, Player, Address, Name string
        Personal bool
        Request string
        Certificate, Public, PlatformCA, RelayCA, Previous []byte
    }
    reader:=json.NewDecoder(bytes.NewReader(body))
    reader.DisallowUnknownFields()
    if len(body)>49152 || !json.Valid(body) || reader.Decode(&input)!=nil ||
        !handle.MatchString(input.Player) || len(input.Name)>253 || !strings.Contains(input.Name,"."){return nil,denied}
    for _,label:=range strings.Split(input.Name,"."){
        if !mobileDNSLabel.MatchString(label){return nil,denied}
    }
    if _,err:=netip.ParseAddr(input.Name);err==nil{return nil,denied}
    addr,err:=netip.ParseAddrPort(input.Address)
    if err!=nil || addr.String()!=input.Address || addr.Port()==0 || addr.Addr().Zone()!="" ||
        !addr.Addr().IsGlobalUnicast() || addr.Addr().Is4In6(){return nil,denied}

    roots:=func(raw []byte)*x509.CertPool{
        pool:=x509.NewCertPool()
        ca,e:=x509.ParseCertificate(raw)
        if e!=nil || len(raw)>8192 || !ca.IsCA || time.Now().Before(ca.NotBefore) || !time.Now().Before(ca.NotAfter){return nil}
        pool.AddCert(ca)
        return pool
    }
    trusted,err:=os.ReadFile(filepath.Join(dir,"trust.der"))
    if err!=nil{return nil,denied}
    clients,servers:=roots(trusted),roots(input.PlatformCA)
    if clients==nil || servers==nil || roots(input.RelayCA)==nil{return nil,denied}
    host,err:=os.ReadFile(filepath.Join(dir,"leaf.pem"))
    if err!=nil{return nil,denied}
    if !validPhoneHost(host,input.Name,servers){return nil,denied}
    leaf,err:=x509.ParseCertificate(input.Certificate)
    if err!=nil || leaf.IsCA || len(input.Certificate)>8192 ||
        !bytes.Equal(leaf.RawSubjectPublicKeyInfo,input.Public) || len(leaf.ExtKeyUsage)!=1 ||
        leaf.ExtKeyUsage[0]!=x509.ExtKeyUsageClientAuth{return nil,denied}
    pk,ok:=leaf.PublicKey.(*ecdsa.PublicKey)
    if !ok || pk.Curve!=elliptic.P256(){return nil,denied}
    if _,err=leaf.Verify(x509.VerifyOptions{Roots:clients,KeyUsages:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}});err!=nil{return nil,denied}

    id:=sha256.Sum256(leaf.Raw)
    v:=s.issuer
    if v==nil || v.mobile==nil || id==s.observation.fingerprint{return nil,denied}
    if _,relay:=v.delivery[id];relay{return nil,denied}
    if job!=nil {
        if !input.Personal || input.Request!=job.ref || input.Player!=job.player ||
           !bytes.Equal(input.Public,job.public) || !bytes.Equal(input.Certificate,job.leaf){return nil,denied}
        v,err=v.scopedPhone(id,job.relay,job.selector)
        if err!=nil{return nil,denied}
    }
    matched:=false
    for q:=range v.mobile.routes{
        if q.Peer==id && q.Category=="gameplay"{matched=true;break}
    }
    if !matched{return nil,denied}
    policy,err:=json.Marshal(map[string][]byte{
        "leaf.der":leaf.Raw,"trust.der":input.RelayCA,"platform-ca.der":input.PlatformCA,
        "platform.addr":[]byte(input.Address),"platform.name":[]byte(input.Name),
        "catalog.pub":v.mobile.key.Public().(ed25519.PublicKey),"authority.pub":v.signer.Public().(ed25519.PublicKey),
    })
    if err!=nil || len(policy)>49152{return nil,denied}
    commit:=func(tx *sql.Tx,admin account)error{
        if v.authorize(ctx,tx)!=nil{return denied}
        var player account
        if err:=tx.QueryRowContext(ctx,`SELECT id FROM rx_accounts WHERE handle=$1
            AND role='player' AND NOT blocked FOR UPDATE`,input.Player).Scan(&player.ID);err!=nil{return denied}
        if job!=nil {
            if player.ID!=job.owner || admin.ID!=job.admin{return denied}
            var consumed time.Time
            if tx.QueryRowContext(ctx,`DELETE FROM rx_phone_requests WHERE account=$1 AND reference::text=$2
               AND public_key=$3 AND decided_by=$4 AND verified_at IS NOT NULL AND decision='approved'
               AND least(expires,approved_until)>clock_timestamp() AND approved_until IS NOT NULL RETURNING expires`,
               player.ID,job.ref,input.Public,admin.ID).Scan(&consumed)!=nil{return denied}
            job.requestExpiry=consumed
        } else if input.Request!="" {
            if !input.Personal || len(input.Request)!=36{return denied}
            updated,e:=tx.ExecContext(ctx,`DELETE FROM rx_phone_requests WHERE account=$1
                AND reference::text=$2 AND public_key=$3 AND expires>clock_timestamp()
                AND verified_at IS NULL AND decision='pending'`,player.ID,input.Request,input.Public)
            if e!=nil{return e}
            if n,e:=updated.RowsAffected();e!=nil||n!=1{return denied}
        } else if input.Personal {
            // Keep the manual path for independently verified keys only when
            // there is no active portal request for this player.
            var pending bool
            if e:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT FROM rx_phone_requests
                WHERE account=$1 AND expires>clock_timestamp())`,player.ID).Scan(&pending);e!=nil||pending{return denied}
        }
        var predecessor []byte
        if input.Previous!=nil {
            // Previous may have expired. Its exact DER must still identify a live
            // enrollment on this account. A lost key needs fresh enrollment.
            old,e:=x509.ParseCertificate(input.Previous)
            if e!=nil || input.Personal || len(input.Previous)>8192 ||
                !bytes.Equal(old.RawSubjectPublicKeyInfo,input.Public) || !leaf.NotAfter.After(old.NotAfter){return denied}
            prior:=sha256.Sum256(input.Previous)
            predecessor=prior[:]
            if e=audit(ctx,tx,admin.ID,player.ID,"phone_certificate_replaced");e!=nil{return e}
            body:=append([]byte("RXD1"),prior[:]...)
            body=append(body,policy...)
            policy,e=json.Marshal(struct{Replacement []byte}{append(body,ed25519.Sign(v.mobile.key,body)...)})
            if e!=nil || len(policy)>65536{return denied}
        }
        if job!=nil && job.previous!=nil{
            predecessor=job.previous
            if len(predecessor)!=32{return denied}
            body:=append([]byte("RXD1"),predecessor...)
            body=append(body,policy...)
            var e error
            policy,e=json.Marshal(struct{Replacement []byte}{append(body,ed25519.Sign(v.mobile.key,body)...)})
            if e!=nil || len(policy)>65536{return denied}
            if e=audit(ctx,tx,admin.ID,player.ID,"phone_certificate_replaced");e!=nil{return e}
        }
        if e:=enrollDevice(ctx,tx,admin.ID,player.ID,id[:],predecessor,"operator_enrolled_phone");e!=nil{return e}
        if job!=nil{
            if _,e:=tx.ExecContext(ctx,`INSERT INTO rx_phone_bindings
              (device,account,reference,key_hash,certificate,authority,relay,selector,expires)
              VALUES($1,$2,$3,sha256($4::bytea),$5,$6,$7,$8,$9)`,id[:],player.ID,job.ref,input.Public,
              leaf.Raw,[]byte(v.root),job.relay[:],job.selector,leaf.NotAfter);e!=nil{return e}
        }
        if !input.Personal{return nil}
        if _,e:=tx.ExecContext(ctx,"DELETE FROM rx_phone_setup WHERE expires<=clock_timestamp()");e!=nil{return e}
        deadline:=min(time.Now().Add(24*time.Hour).Unix(),leaf.NotAfter.Unix())
        if job!=nil{deadline=min(deadline,job.requestExpiry.Unix())}
        payload,e:=json.Marshal(struct{
            Expires int64
            Profile json.RawMessage
        }{deadline,policy})
        if e!=nil{return e}
        _,e=tx.ExecContext(ctx,`INSERT INTO rx_phone_setup(device,payload,expires,issuer_root) VALUES($1,$2,$3,$4)`,
            id[:],payload,time.Unix(deadline,0),[]byte(v.root))
        return e
    }
    if job==nil{
        err=s.authorized(ctx,input.Session,true,commit)
    }else{
        err=commit(job.tx,account{ID:job.admin,Role:"admin"})
    }
    if err!=nil{return nil,denied}
    return policy,nil
}

func validPhoneHost(raw []byte,name string,roots *x509.CertPool)bool{
    block,_:=pem.Decode(raw)
    if block==nil || block.Type!="CERTIFICATE"{return false}
    cert,e:=x509.ParseCertificate(block.Bytes)
    if e!=nil{return false}
    _,e=cert.Verify(x509.VerifyOptions{DNSName:name,Roots:roots})
    return e==nil
}

// Only the enrolled player can request the public configuration. No setup
// file, enrollment code or infrastructure value is included in a snapshot.
func(s *Store)phoneSetup(ctx context.Context,tx *sql.Tx,a account,device string)(any,error){
    id,err:=deliveryID(device)
    if err!=nil || a.Role!="player"{return nil,denied}
    var bound bool
    if tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT FROM rx_phone_bindings WHERE device=$1 AND account=$2)",id[:],a.ID).Scan(&bound)!=nil{return nil,denied}
    if bound{
        if s.issuer==nil || s.issuer.authorize(ctx,tx)!=nil{return nil,denied}
        scoped,e:=s.issuer.forPhone(ctx,tx,id)
        if e!=nil || scoped==s.issuer{return nil,denied}
        choices,e:=scoped.choices(ctx,tx,id,digest("setup-check"),false)
        if e!=nil || len(choices)==0{return nil,denied}
    }
    var payload []byte
    err=tx.QueryRowContext(ctx,`SELECT p.payload FROM rx_phone_setup p
        JOIN rx_devices d ON d.fingerprint=p.device
        WHERE p.device=$1 AND d.account=$2 AND NOT d.revoked AND NOT d.suspended
        AND p.expires>clock_timestamp() FOR SHARE OF p`,id[:],a.ID).Scan(&payload)
    if err!=nil{return nil,denied}
    if err=audit(ctx,tx,a.ID,a.ID,"phone_setup_downloaded");err!=nil{return nil,err}
    sum:=sha256.Sum256(payload)
    return struct{
        File []byte
        Code string
    }{payload,hex.EncodeToString(sum[:16])},nil
}

// Only canonical public P-256 SubjectPublicKeyInfo is accepted. A pending
// request grants no admission and never substitutes for ownership checks.
func phoneRequest(ctx context.Context,tx *sql.Tx,a account,op string,p request)(any,error){
    if op=="submit-phone-key" {
        if a.Role!="player" || len(p.Device)!=124{return nil,denied}
        der,e:=base64.StdEncoding.Strict().DecodeString(p.Device)
        if e!=nil || len(der)!=91{return nil,denied}
        key,e:=x509.ParsePKIXPublicKey(der)
        pub,ok:=key.(*ecdsa.PublicKey)
        if e!=nil||!ok||pub.Curve!=elliptic.P256(){return nil,denied}
        canonical,e:=x509.MarshalPKIXPublicKey(pub)
        if e!=nil||!bytes.Equal(der,canonical){return nil,denied}
        if _,e=tx.ExecContext(ctx,"DELETE FROM rx_phone_requests WHERE expires<=clock_timestamp()");e!=nil{return nil,e}
        var ref string
        if e=tx.QueryRowContext(ctx,`INSERT INTO rx_phone_requests(account,public_key,expires)
            SELECT $1,$2,clock_timestamp()+make_interval(secs=>request_seconds) FROM rx_phone_policy WHERE singleton ON CONFLICT DO NOTHING
            RETURNING reference::text`,a.ID,der).Scan(&ref);e!=nil{return nil,denied}
        return ref,audit(ctx,tx,a.ID,a.ID,"phone_key_submitted")
    }
    if len(p.Pair)!=36{return nil,denied}
    if op=="cancel-phone-key" && a.Role=="player" {
        var owner int64
        if e:=tx.QueryRowContext(ctx,`DELETE FROM rx_phone_requests WHERE account=$1
            AND reference::text=$2 RETURNING account`,a.ID,p.Pair).Scan(&owner);e!=nil{return nil,denied}
        return true,audit(ctx,tx,a.ID,owner,"phone_key_cancelled")
    }
    if op!="download-phone-key" || a.Role!="admin"{return nil,denied}
    var owner int64
    var raw []byte
    if e:=tx.QueryRowContext(ctx,`SELECT r.account,r.public_key FROM rx_phone_requests r
        JOIN rx_accounts a ON a.id=r.account WHERE r.reference::text=$1 AND NOT a.blocked
        AND r.expires>clock_timestamp() FOR SHARE OF r`,p.Pair).Scan(&owner,&raw);e!=nil{return nil,denied}
    return raw,audit(ctx,tx,a.ID,owner,"phone_key_downloaded")
}
