package fabric

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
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
	PreviousSHA256 string `json:",omitempty"`
	Schedule bool `json:",omitempty"`
	Enrolled bool `json:",omitempty"`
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
	return NextPairs(request,key,nil,now)
}

// NextPairs retains still-authorized adjacencies before allocating unused
// exits. A prior snapshot is only a preference. It never authorizes a node.
func NextPairs(request PairRequest, key ed25519.PrivateKey, previous []byte, now time.Time) ([]byte,error) {
	if request.Schedule{return nil,Invalid}
	return nextPairs(request,key,previous,now,nil)
}

// ScheduledPairs requires the deployment authority's verified health view.
// The standalone planner cannot silently ignore the scheduling requirement.
func ScheduledPairs(request PairRequest,key ed25519.PrivateKey,previous []byte,now time.Time,load map[string]uint8)([]byte,error){
	if !request.Schedule || load==nil{return nil,Invalid}
	return nextPairs(request,key,previous,now,load)
}

func nextPairs(request PairRequest, key ed25519.PrivateKey, previous []byte, now time.Time,load map[string]uint8) ([]byte,error) {
	if len(key)!=ed25519.PrivateKeySize || request.Port==0 || len(request.Members)==0 || len(request.Members)>1024 {
		return nil,Invalid
	}
	members:=append([]Member(nil),request.Members...)
	sort.Slice(members,func(i,j int)bool{return members[i].Node.ID<members[j].Node.ID})
	s:=Snapshot{Generation:request.Generation,NotBefore:request.NotBefore,Expires:request.Expires,Enrolled:request.Enrolled}
	keys:=map[[32]byte]bool{}
	overlays:=map[netip.Addr]bool{}
	endpoints:=map[netip.AddrPort]bool{}
	for _,m:=range members{
		if !identifier.MatchString(m.Pool) || (m.Node.Role!="ingress" && m.Node.Role!="egress") ||
			m.WireKey==[32]byte{} || keys[m.WireKey] || !overlay(m.Overlay) ||
			overlays[m.Overlay] || m.Underlay.Addr().Is4In6() || !m.Underlay.Addr().IsGlobalUnicast() || m.Underlay.Addr().Zone()!="" ||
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
	multi:=false
	for _,m:=range members{
		if m.Node.MaxLinks>MaxManagedPeers{return nil,Invalid}
		if m.Node.State=="active" && m.Node.MaxLinks>1{multi=true}
	}
	var prior Snapshot
	var selected []pair
	used:=map[string]bool{}
	if request.PreviousSHA256!="" || previous!=nil {
		if len(previous)<=ed25519.SignatureSize || len(previous)>1<<20{return nil,Invalid}
		digest:=sha256.Sum256(previous)
		if hex.EncodeToString(digest[:])!=request.PreviousSHA256{return nil,Invalid}
		if json.Unmarshal(previous[:len(previous)-ed25519.SignatureSize],&prior)!=nil ||
			len(prior.Nodes)==0 || prior.Generation+1!=s.Generation {return nil,Invalid}
		first:=prior.Nodes[0]
		if prior.Enrolled && !s.Enrolled{return nil,Invalid}
		root:=key.Public().(ed25519.PublicKey)
		if _,e:=Reconcile(root,previous,first.ID,first.PublicKey,Fence{},nil,now);e!=nil{return nil,e}
		if multi || request.Schedule{return buildManaged(s,members,request.Port,key,prior,now,load)}
		current:=map[string]Member{}
		identities:=map[string][32]byte{}
		for _,m:=range members{current[m.Node.ID]=m}
		for _,n:=range prior.Nodes{identities[n.ID]=n.PublicKey}
		for _,wire:=range prior.Wires{
			a,b:=current[wire.Edge.From],current[wire.Edge.To]
			if a.Node.State!="active" || b.Node.State!="active" || a.Pool!=b.Pool ||
				a.Node.Role!="ingress" || b.Node.Role!="egress" ||
				a.Node.PublicKey!=identities[a.Node.ID] || b.Node.PublicKey!=identities[b.Node.ID] {continue}
			f,e:=VerifyWire(root,wire.Forward,a.WireKey,now)
			r,other:=VerifyWire(root,wire.Reverse,b.WireKey,now)
			if e!=nil || other!=nil || f.Underlay!=b.Underlay || r.Underlay!=a.Underlay ||
				f.Local!=a.Overlay || r.Local!=b.Overlay || f.Port!=request.Port {continue}
			selected=append(selected,pair{a,b})
			s.Edges=append(s.Edges,wire.Edge)
			used[a.Node.ID],used[b.Node.ID]=true,true
		}
	}
	// Assign all possible same-region peers before spending spare capacity.
	if multi || request.Schedule{return buildManaged(s,members,request.Port,key,prior,now,load)}
	for _,local:=range []bool{true,false}{
		for _,a:=range members{
			if a.Node.State!="active" || a.Node.Role!="ingress" || used[a.Node.ID]{continue}
			for _,b:=range members{
				if b.Overlay.BitLen()!=a.Overlay.BitLen() || b.Underlay.Addr().BitLen()!=a.Underlay.Addr().BitLen() ||
                    b.Pool!=a.Pool || b.Node.State!="active" || b.Node.Role!="egress" || used[b.Node.ID] ||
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
