package fabric

import (
	"crypto/ed25519"
	"encoding/json"
	"net/netip"
	"sort"
	"time"
)

// PairRequest is operator-approved input. The node identity digest and
// WireGuard public key come from enrollment. Private node keys stay on nodes.
// Only members of the same pool can be matched.
type PairRequest struct {
	Generation uint64
	NotBefore, Expires int64
	Port uint16
	Members []Member
}

type Member struct {
	Node Node
	Pool string
	WireKey [32]byte
	Overlay netip.Addr
	Underlay netip.AddrPort
}

// BuildPairs matches each active ingress with one active egress. Prefer local
// regions, then use stable node IDs. Spare exits remain unassigned. Never issue
// a partial generation when the approved pool has insufficient capacity.
func BuildPairs(request PairRequest, key ed25519.PrivateKey, now time.Time) ([]byte, error) {
	if len(key)!=ed25519.PrivateKeySize || request.Port==0 || len(request.Members)==0 || len(request.Members)>1024 {
		return nil,Invalid
	}
	members:=append([]Member(nil),request.Members...)
	sort.Slice(members,func(i,j int)bool{return members[i].Node.ID<members[j].Node.ID})
	s:=Snapshot{Generation:request.Generation,NotBefore:request.NotBefore,Expires:request.Expires}
	keys:=map[[32]byte]bool{}
	overlays:=map[netip.Addr]bool{}
	endpoints:=map[netip.AddrPort]bool{}
	for _,m:=range members{
		if !identifier.MatchString(m.Pool) || (m.Node.Role!="ingress" && m.Node.Role!="egress") ||
			m.WireKey==[32]byte{} || keys[m.WireKey] || !m.Overlay.Is4() || !m.Overlay.IsPrivate() ||
			overlays[m.Overlay] || !m.Underlay.Addr().IsGlobalUnicast() || m.Underlay.Addr().Zone()!="" ||
			m.Underlay.Port()==0 || endpoints[m.Underlay] {
			return nil,Invalid
		}
		keys[m.WireKey]=true
		overlays[m.Overlay]=true
		endpoints[m.Underlay]=true
		s.Nodes=append(s.Nodes,m.Node)
	}
	for addr:=range endpoints{
		if overlays[addr.Addr().Unmap()]{return nil,Invalid}
	}
	type pair struct{ left,right Member }
	var selected []pair
	used:=map[string]bool{}
	// Assign all possible same-region peers before spending spare capacity.
	for _,local:=range []bool{true,false}{
		for _,a:=range members{
			if a.Node.State!="active" || a.Node.Role!="ingress" || used[a.Node.ID]{continue}
			for _,b:=range members{
				if b.Pool!=a.Pool || b.Node.State!="active" || b.Node.Role!="egress" || used[b.Node.ID] ||
					(local && a.Node.Region!=b.Node.Region){continue}
				selected=append(selected,pair{a,b})
				s.Edges=append(s.Edges,Edge{a.Node.ID,b.Node.ID})
				used[a.Node.ID],used[b.Node.ID]=true,true
				break
			}
			if !local && !used[a.Node.ID]{return nil,Invalid}
		}
	}
	if _,err:=s.validate(now.Unix());err!=nil{return nil,err}
	sign:=func(domain string,value any)([]byte,error){
		body,err:=json.Marshal(value)
		if err!=nil{return nil,err}
		return append(body,ed25519.Sign(key,append([]byte(domain),body...))...),nil
	}
	lease:=func(a,b Member,ingress bool)([]byte,error){
		return sign(WireDomain,WireLease{
			LocalKey:a.WireKey,PeerKey:b.WireKey,Local:a.Overlay,Remote:b.Overlay,
			Underlay:b.Underlay,Listen:a.Underlay.Port(),Port:request.Port,Ingress:ingress,Expires:s.Expires,
		})
	}
	for i,p:=range selected{
		forward,e:=lease(p.left,p.right,true)
		if e!=nil{return nil,e}
		reverse,e:=lease(p.right,p.left,false)
		if e!=nil{return nil,e}
		s.Wires=append(s.Wires,WirePair{s.Edges[i],forward,reverse})
	}
	blob,err:=sign(Domain,s)
	if err!=nil{return nil,err}
	first:=s.Nodes[0]
	if _,err=Reconcile(key.Public().(ed25519.PublicKey),blob,first.ID,first.PublicKey,Fence{},nil,now);err!=nil{return nil,err}
	return blob,nil
}
