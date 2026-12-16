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
    var input struct {
        Session, Player, Address, Name string
        Certificate, Public, PlatformCA, RelayCA []byte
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
    err=s.authorized(ctx,input.Session,true,func(tx *sql.Tx,admin account)error{
        var player account
        if err:=tx.QueryRowContext(ctx,`SELECT id FROM rx_accounts WHERE handle=$1
            AND role='player' AND NOT blocked FOR UPDATE`,input.Player).Scan(&player.ID);err!=nil{return denied}
        return registerDevice(ctx,tx,admin.ID,player.ID,id[:],"operator_enrolled_phone")
    })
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
