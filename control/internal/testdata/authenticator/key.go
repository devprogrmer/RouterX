package authenticator

import (
    "crypto/ecdsa"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "encoding/binary"
    "encoding/json"
    "testing"

    "github.com/fxamacker/cbor/v2"
)

const Origin="https://relay.routerx.test:39509"

// Answer signs a disposable test challenge using the caller's independent key.
func Answer(t *testing.T,key *ecdsa.PrivateKey,id []byte,count *uint32,challenge string,register bool,flags byte)json.RawMessage{
    t.Helper()
    enc:=base64.RawURLEncoding.EncodeToString
    kind:="webauthn.get"
    if register{kind="webauthn.create";flags|=0x40}
    client,err:=json.Marshal(map[string]any{"type":kind,"origin":Origin,"challenge":challenge,"crossOrigin":false})
    if err!=nil{t.Fatal(err)}
    reply:=map[string]any{"clientDataJSON":enc(client)}
    (*count)++
    rp:=sha256.Sum256([]byte("relay.routerx.test"))
    data:=append(rp[:],flags)
    data=binary.BigEndian.AppendUint32(data,*count)
    if register{
        data=append(data,make([]byte,16)...)
        data=binary.BigEndian.AppendUint16(data,uint16(len(id)))
        data=append(data,id...)
        pub:=key.PublicKey
        cose,e:=cbor.Marshal(map[int]any{1:2,3:-7,-1:1,-2:pub.X.FillBytes(make([]byte,32)),-3:pub.Y.FillBytes(make([]byte,32))})
        if e!=nil{t.Fatal(e)}
        att,e:=cbor.Marshal(map[string]any{"fmt":"none","attStmt":map[string]any{},"authData":append(data,cose...)})
        if e!=nil{t.Fatal(e)}
        reply["attestationObject"]=enc(att)
    }else{
        reply["authenticatorData"]=enc(data)
        h:=sha256.Sum256(client)
        signed:=sha256.Sum256(append(data,h[:]...))
        sig,e:=ecdsa.SignASN1(rand.Reader,key,signed[:])
        if e!=nil{t.Fatal(e)}
        reply["signature"]=enc(sig)
    }
    raw,err:=json.Marshal(map[string]any{"id":enc(id),"rawId":enc(id),"type":"public-key","response":reply,"clientExtensionResults":map[string]any{}})
    if err!=nil{t.Fatal(err)}
    return raw
}
