package fabric
import("crypto/ed25519";"encoding/json";"slices";"time")

// The topology binds the two signed halves to specific mTLS node identities.
// WireGuard private keys stay on their respective nodes.
type WirePair struct{
 Edge Edge
 Forward,Reverse []byte
}
func(s Snapshot)assignment(root ed25519.PublicKey,local string,now time.Time)([]byte,error){
 if s.Sets!=nil{return s.managedAssignment(root,local,now)}
 if len(s.Wires)>len(s.Nodes)/2{return nil,Invalid}
 used:=map[string]bool{}
 keys:=map[[32]byte]bool{}
 var out []byte
 unpack:=func(raw []byte)(WireLease,error){
 var v WireLease
 if len(raw)<=64 || len(raw)>2048 || json.Unmarshal(raw[:len(raw)-64],&v)!=nil{return v,Invalid}
 return VerifyWire(root,raw,v.LocalKey,now)
 }
 for _,w:=range s.Wires{
 edge:=w.Edge
 if used[edge.From]||used[edge.To]||!slices.Contains(s.Edges,edge){return nil,Invalid}
 f,e1:=unpack(w.Forward);r,e2:=unpack(w.Reverse)
 if e1!=nil || e2!=nil || !f.Ingress || r.Ingress || f.Expires>s.Expires || r.Expires!=f.Expires ||
 f.PeerKey!=r.LocalKey || r.PeerKey!=f.LocalKey || f.Local!=r.Remote || f.Remote!=r.Local ||
 f.Underlay.Addr().BitLen()!=r.Underlay.Addr().BitLen() || f.Listen!=r.Underlay.Port() || r.Listen!=f.Underlay.Port() || f.Port!=r.Port ||
 keys[f.LocalKey] || keys[r.LocalKey]{return nil,Invalid}
 keys[f.LocalKey]=true;keys[r.LocalKey]=true
 used[edge.From]=true;used[edge.To]=true
 switch local{case edge.From:out=w.Forward;case edge.To:out=w.Reverse}
 }
 return out,nil
}
