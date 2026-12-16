package platform

import (
    "bytes"
    "crypto/ecdsa"
    "crypto/ed25519"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/sha256"
    "crypto/x509"
    "crypto/x509/pkix"
    "encoding/json"
    "encoding/pem"
    "math/big"
    "os"
    "path/filepath"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

func TestManagedPhoneEnrollment(t *testing.T) {
    ctx:=t.Context()
    s:=database(t)
    player,op:="phone-player","phone-operator"
    register:=func(name string)string{
        secret:=token()
        _,err:=s.register(ctx,name,secret,"",false);must(t,err)
        session,err:=s.login(ctx,name,secret);must(t,err)
        return session
    }
    playerSession,admin:=register(player),register(op)
    _,err:=s.db.ExecContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle=$1",op)
    must(t,err)

    gen:=func()*ecdsa.PrivateKey{
        key,err:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);must(t,err)
        return key
    }
    ca,phone,server:=gen(),gen(),gen()
    now:=time.Now()
    root:=&x509.Certificate{SerialNumber:big.NewInt(1),Subject:pkix.Name{CommonName:"fixture"},
        NotBefore:now.Add(-time.Hour),NotAfter:now.Add(time.Hour),KeyUsage:x509.KeyUsageCertSign,
        IsCA:true,BasicConstraintsValid:true}
    rootDER,err:=x509.CreateCertificate(rand.Reader,root,root,&ca.PublicKey,ca);must(t,err)
    const name="game.test"
    issue:=func(serial int64,key *ecdsa.PrivateKey,usage x509.ExtKeyUsage)[]byte{
        cert:=&x509.Certificate{SerialNumber:big.NewInt(serial),NotBefore:root.NotBefore,
            NotAfter:root.NotAfter,DNSNames:[]string{name},ExtKeyUsage:[]x509.ExtKeyUsage{usage}}
        data,err:=x509.CreateCertificate(rand.Reader,cert,root,&key.PublicKey,ca);must(t,err)
        return data
    }
    leaf:=issue(2,phone,x509.ExtKeyUsageClientAuth)
    host:=issue(3,server,x509.ExtKeyUsageServerAuth)
    dir:=t.TempDir()
    must(t,os.WriteFile(filepath.Join(dir,"trust.der"),rootDER,0600))
    must(t,os.WriteFile(filepath.Join(dir,"leaf.pem"),pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:host}),0600))
    id:=sha256.Sum256(leaf)
    q:=catalog.Request{Peer:id,Category:"gameplay",Transport:"udp"}
    mobilePub,mobileKey,err:=ed25519.GenerateKey(rand.Reader);must(t,err)
    authority,signer,err:=ed25519.GenerateKey(rand.Reader);must(t,err)
    s.issuer=&issuer{signer:signer,mobile:&mobileIssuer{key:mobileKey,routes:map[catalog.Request]mobileRoute{q:{}}}}
    public,err:=x509.MarshalPKIXPublicKey(&phone.PublicKey);must(t,err)
    input:=map[string]any{"Session":admin,"Player":player,"Address":"192.0.2.1:443","Name":name,
        "Certificate":leaf,"Public":public,"PlatformCA":rootDER,"RelayCA":rootDER}
    attempt:=func(ok bool)[]byte{
        t.Helper()
        data,err:=json.Marshal(input);must(t,err)
        result,err:=s.EnrollPhone(ctx,dir,data)
        if (err==nil)!=ok || (len(result)>0)!=ok{t.Fatal("unexpected enrollment decision")}
        return result
    }
    for field,bad:=range map[string]any{"Session":playerSession,"Player":op,"Name":"wrong.test",
        "Address":"127.0.0.1:80","Public":leaf,"Certificate":host,"PlatformCA":host,"RelayCA":leaf}{
        prev:=input[field]
        input[field]=bad
        attempt(false)
        input[field]=prev
    }
    s.observation.fingerprint=id
    attempt(false)
    s.observation.fingerprint=[32]byte{}
    s.issuer.delivery=map[[32]byte]catalog.Request{id:q}
    attempt(false)
    s.issuer.delivery=nil
    result:=attempt(true)
    var fields map[string][]byte
    must(t,json.Unmarshal(result,&fields))
    if len(fields)!=7 || !bytes.Equal(fields["leaf.der"],leaf) ||
       !bytes.Equal(fields["authority.pub"],authority) || !bytes.Equal(fields["catalog.pub"],mobilePub){
        t.Fatal("incorrect public policy")
    }
    attempt(false)
    var count int
    must(t,s.db.QueryRowContext(ctx,`SELECT count(*) FROM rx_events e JOIN rx_accounts a ON e.actor=a.id
        JOIN rx_accounts p ON e.subject=p.id WHERE e.kind='operator_enrolled_phone'
        AND a.handle=$1 AND p.handle=$2`,op,player).Scan(&count))
    if count!=1{t.Fatal("operator audit mismatch")}
}
