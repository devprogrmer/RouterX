package fabric

import (
    "bytes"
    "crypto/ed25519"
    "encoding/json"
    "net/netip"
    "time"
)

// An isolated link can carry several disjoint host adjacencies with a single
// direction, port, expiry and local identity. Sign the entire membership
// together so individually valid leases cannot be spliced or truncated.
const wireSetDomain = "routerx/fabric/wire-set/1\x00"
const MaxWireSet = 16384

type WireSet struct {
    Peers []WireLease
}

func (s WireSet) valid(local [32]byte, now time.Time) bool {
    return len(s.Peers)>=2 && s.validPeers(local,now)
}

func (s WireSet) validPeers(local [32]byte, now time.Time) bool {
    if len(s.Peers)==0 || len(s.Peers)>MaxManagedPeers {return false}
    first:=s.Peers[0]
    keys:=map[[32]byte]bool{}
    hosts:=map[netip.Addr]bool{first.Local:true}
    endpoints:=map[netip.AddrPort]bool{}
    for _,w:= range s.Peers {
        if !w.valid(local,now) || w.Local!=first.Local || w.Listen!=first.Listen ||
            w.Ingress!=first.Ingress || w.Port!=first.Port || w.Expires!=first.Expires ||
            hosts[w.Remote] || keys[w.PeerKey] || endpoints[w.Underlay] {
            return false
        }
        hosts[w.Remote]=true
        keys[w.PeerKey]=true
        endpoints[w.Underlay]=true
    }
    for endpoint:= range endpoints {
        if hosts[endpoint.Addr()] {return false}
    }
    return true
}

func SignWireSet(request []byte,key ed25519.PrivateKey,now time.Time)([]byte,error) {
    var s WireSet
    if len(key)!=ed25519.PrivateKeySize || len(request)>MaxWireSet ||
        json.Unmarshal(request,&s)!=nil || len(s.Peers)==0 || !s.valid(s.Peers[0].LocalKey,now) {
        return nil,Invalid
    }
    body,err:=json.Marshal(s)
    if err!=nil || len(body)+ed25519.SignatureSize>MaxWireSet || !bytes.Equal(body,bytes.TrimSpace(request)){return nil,Invalid}
    return append(body,ed25519.Sign(key,append([]byte(wireSetDomain),body...))...),nil
}

// VerifyLinks accepts standalone proofs only. Managed sets use a separate domain.
func VerifyLinks(pub ed25519.PublicKey,raw []byte,local [32]byte,now time.Time)([]WireLease,error) {
    if w,err:=VerifyWire(pub,raw,local,now);err==nil{return []WireLease{w},nil}
    if len(pub)!=ed25519.PublicKeySize || len(raw)<=ed25519.SignatureSize || len(raw)>MaxWireSet{return nil,Invalid}
    body:=raw[:len(raw)-ed25519.SignatureSize]
    if !ed25519.Verify(pub,append([]byte(wireSetDomain),body...),raw[len(body):]){return nil,Invalid}
    var s WireSet
    if json.Unmarshal(body,&s)!=nil || !s.valid(local,now){return nil,Invalid}
    canonical,err:=json.Marshal(s)
    if err!=nil || !bytes.Equal(body,canonical){return nil,Invalid}
    return s.Peers,nil
}
