package fabric

import (
 "bytes"
 "crypto/ed25519"
 "encoding/json"
 "net/netip"
 "time"
)

// Each lease describes one time-limited point-to-point adjacency. No routes to games or Internet prefixes are installed here.
type WireLease struct {
 LocalKey,PeerKey [32]byte
 Local,Remote netip.Addr
 Underlay netip.AddrPort
 Listen,Port uint16
 Ingress bool
 Expires int64
}
const WireDomain="routerx/fabric/wireguard/1\x00"

// Only unscoped private single-host overlays can be assigned.
func overlay(a netip.Addr) bool {
 return a.IsPrivate() && !a.Is4In6() && a.Zone()==""
}

func VerifyWire(pub ed25519.PublicKey,raw []byte,local [32]byte,now time.Time)(WireLease,error){
 var w WireLease
 if len(pub)!=32||len(raw)<=64||len(raw)>2048{return w,Invalid}
 body,sig:=raw[:len(raw)-64],raw[len(raw)-64:]
 if !ed25519.Verify(pub,append([]byte(WireDomain),body...),sig)||json.Unmarshal(body,&w)!=nil{return WireLease{},Invalid}
 data,err:=json.Marshal(w)
 if err!=nil||!bytes.Equal(body,data)||!w.valid(local,now){return WireLease{},Invalid}
 return w,nil
}

func (w WireLease) valid(local [32]byte,now time.Time) bool {
 if w.LocalKey!=local||local==[32]byte{}||w.PeerKey==local||w.PeerKey==[32]byte{}||
 !overlay(w.Local)||!overlay(w.Remote)||w.Local.BitLen()!=w.Remote.BitLen()||w.Local==w.Remote||
 w.Underlay.Addr().Is4In6()||w.Underlay.Addr()==w.Local||!w.Underlay.Addr().IsGlobalUnicast()||w.Underlay.Addr().Zone()!=""||w.Underlay.Addr()==w.Remote||w.Underlay.Port()==0||
 w.Port==0||w.Listen==0||w.Expires<=now.Unix()||w.Expires>now.Unix()+900{return false}
 return true
}
// CanExtend compares already verified leases. Never change identity, scope or
// forwarding parameters in place. A shortened or expired lease needs teardown.
func (w WireLease) CanExtend(next WireLease, now time.Time) bool {
 if w.Expires<=now.Unix() || next.Expires<=w.Expires || next.Expires>now.Unix()+900{return false}
 w.Expires=next.Expires
 return w==next
}
