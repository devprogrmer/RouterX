package fabric

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"net/netip"
	"sort"
	"time"
)

const MaxManagedPeers = 16
const managedDomain = "routerx/fabric/managed-peers/1\x00"

// Each worker receives just its own signed, pool-scoped set. A standalone
// wire-set signature is deliberately invalid on the managed channel.
type managedPeers struct {
	Pool string
	Peers []WireLease
}

func signManaged(domain string, value any, key ed25519.PrivateKey) ([]byte,error) {
	body,err:=json.Marshal(value)
	if err!=nil{return nil,err}
	return append(body,ed25519.Sign(key,append([]byte(domain),body...))...),nil
}

// Within a pool and address-family class every ingress can use every exit.
// Take the largest remaining capacities first so a flexible early allocation
// cannot strand a later ingress needing several distinct peers.
func buildManaged(s Snapshot, members []Member, port uint16, key ed25519.PrivateKey, prior Snapshot, now time.Time,load map[string]uint8) ([]byte,error) {
	remaining:=make(map[string]uint16)
	previous:=make(map[Edge]bool)
	for _,e:=range prior.Edges{previous[e]=true}
	for _,m:=range members{
		if m.Node.State=="active" && m.Node.Role=="egress"{remaining[m.Node.ID]=m.Node.MaxLinks}
	}
	groups:=make(map[string]managedPeers)
	add:=func(a,b Member){
		g:=groups[a.Node.ID]
		g.Pool=a.Pool
		g.Peers=append(g.Peers,WireLease{
			LocalKey:a.WireKey,PeerKey:b.WireKey,Local:a.Overlay,Remote:b.Overlay,
			Underlay:b.Underlay,Listen:a.Underlay.Port(),Port:port,
			Ingress:a.Node.Role=="ingress",Expires:s.Expires,
		})
		groups[a.Node.ID]=g
	}
	for index,a:=range members{
		if a.Node.State!="active" || a.Node.Role!="ingress"{continue}
		var exits []Member
		for _,b:=range members{
			if remaining[b.Node.ID]>0 && a.Pool==b.Pool && a.Overlay.BitLen()==b.Overlay.BitLen() &&
				a.Underlay.Addr().BitLen()==b.Underlay.Addr().BitLen(){exits=append(exits,b)}
		}
		if len(exits)<int(a.Node.MaxLinks){
			if load==nil{return nil,Invalid}
			// Never issue a partial set or borrow another pool's capacity.
			s.Nodes[index].State="quarantine"
			continue
		}
		sort.Slice(exits,func(i,j int)bool{
			x,y:=exits[i].Node,exits[j].Node
			if remaining[x.ID]!=remaining[y.ID]{return remaining[x.ID]>remaining[y.ID]}
			px,py:=previous[Edge{a.Node.ID,x.ID}],previous[Edge{a.Node.ID,y.ID}]
			if load!=nil{
				// Keep the incumbent unless another equally capable exit
				// improves on its load by more than ten percentage points.
				lx,ly:=int(load[x.ID]),int(load[y.ID])
				if px{lx-=10}
				if py{ly-=10}
				if lx!=ly{return lx<ly}
			}
			if px!=py{return px}
			if (x.Region==a.Node.Region)!=(y.Region==a.Node.Region){return x.Region==a.Node.Region}
			return x.ID<y.ID
		})
		for _,b:=range exits[:a.Node.MaxLinks]{
			remaining[b.Node.ID]--
			s.Edges=append(s.Edges,Edge{a.Node.ID,b.Node.ID})
			add(a,b)
			add(b,a)
		}
	}
	if (len(groups)==0 && load==nil) || len(s.Edges)>4096{return nil,Invalid}
	if _,err:=s.validate(now.Unix());err!=nil{return nil,err}
	s.Sets=make(map[string][]byte,len(groups))
	total:=0
	for id,g:=range groups{
		raw,err:=signManaged(managedDomain,g,key)
		total+=len(raw)
		if err!=nil || len(raw)>MaxWireSet || total>1<<20{return nil,Invalid}
		s.Sets[id]=raw
	}
	raw,err:=signManaged(Domain,s,key)
	if err!=nil || ValidatePublication(key.Public().(ed25519.PublicKey),nil,raw,now)!=nil{return nil,Invalid}
	return raw,nil
}

func openManaged(root ed25519.PublicKey, raw []byte, now time.Time)(managedPeers,error){
	var g managedPeers
	if len(root)!=ed25519.PublicKeySize || len(raw)<=ed25519.SignatureSize || len(raw)>MaxWireSet{return g,Invalid}
	body:=raw[:len(raw)-ed25519.SignatureSize]
	if !ed25519.Verify(root,append([]byte(managedDomain),body...),raw[len(body):]) ||
		json.Unmarshal(body,&g)!=nil || !identifier.MatchString(g.Pool) || len(g.Peers)==0 ||
		!(WireSet{Peers:g.Peers}).validPeers(g.Peers[0].LocalKey,now){return managedPeers{},Invalid}
	canonical,err:=json.Marshal(g)
	if err!=nil || !bytes.Equal(body,canonical){return managedPeers{},Invalid}
	return g,nil
}

func VerifyAssignment(root ed25519.PublicKey,raw []byte,local [32]byte,now time.Time)([]WireLease,error){
	if w,err:=VerifyWire(root,raw,local,now);err==nil{return []WireLease{w},nil}
	g,err:=openManaged(root,raw,now)
	if err!=nil || g.Peers[0].LocalKey!=local{return nil,Invalid}
	return g.Peers,nil
}

// AssignedLeases decodes already authenticated local proofs for reporting
// and renewal comparisons. It does not confer authority to install routes.
func AssignedLeases(raw []byte) []WireLease{
	if len(raw)<=64 || len(raw)>MaxWireSet{return nil}
	body:=raw[:len(raw)-64]
	var g managedPeers
	if json.Unmarshal(body,&g)==nil && len(g.Peers)>0{return g.Peers}
	var w WireLease
	if json.Unmarshal(body,&w)!=nil || w.Expires==0{return nil}
	return []WireLease{w}
}

func CanRenew(before,after []byte,now time.Time)bool{
	old,next:=AssignedLeases(before),AssignedLeases(after)
	if len(old)==0 || len(old)!=len(next){return false}
	var a,b managedPeers
	if json.Unmarshal(before[:len(before)-64],&a)!=nil || json.Unmarshal(after[:len(after)-64],&b)!=nil || a.Pool!=b.Pool{return false}
	for i,w:=range old{if !w.CanExtend(next[i],now){return false}}
	return true
}

// Match every signed half to exactly one reciprocal edge. Reject aliases
// across pools, even if a malformed issuer signed each group separately.
func (s Snapshot) managedAssignment(root ed25519.PublicKey,local string,now time.Time)([]byte,error){
	if len(s.Wires)!=0 || len(s.Sets)==0 || len(s.Sets)>len(s.Nodes){return nil,Invalid}
	owners:=map[[32]byte]string{}
	hosts:=map[netip.Addr]bool{}
	endpoints:=map[netip.AddrPort]bool{}
	groups:=map[string]managedPeers{}
	halves:=map[Edge]WireLease{}
	for _,n:=range s.Nodes{
		raw,ok:=s.Sets[n.ID]
		if !ok{
			if n.State=="active" && n.Role=="ingress"{return nil,Invalid}
			continue
		}
		g,err:=openManaged(root,raw,now)
		if err!=nil || n.State!="active" || n.Role=="relay" || n.MaxLinks>MaxManagedPeers ||
			len(g.Peers)>int(n.MaxLinks) || n.Role=="ingress" && len(g.Peers)!=int(n.MaxLinks){return nil,Invalid}
		w:=g.Peers[0]
		if w.Ingress!=(n.Role=="ingress") || w.Expires!=s.Expires || hosts[w.Local] || owners[w.LocalKey]!=""{return nil,Invalid}
		hosts[w.Local]=true
		owners[w.LocalKey]=n.ID
		groups[n.ID]=g
	}
	if len(groups)!=len(s.Sets){return nil,Invalid}
	targets:=map[string]netip.AddrPort{}
	for id,g:=range groups{
		for _,w:=range g.Peers{
			peer:=owners[w.PeerKey]
			if peer=="" || groups[peer].Pool!=g.Pool || hosts[w.Underlay.Addr()]{return nil,Invalid}
			if target,ok:=targets[peer];ok{
				if target!=w.Underlay{return nil,Invalid}
			}else{
				if endpoints[w.Underlay]{return nil,Invalid}
				targets[peer]=w.Underlay
				endpoints[w.Underlay]=true
			}
			halves[Edge{id,peer}]=w
		}
	}
	if len(halves)!=2*len(s.Edges){return nil,Invalid}
	for _,edge:=range s.Edges{
		f,ok:=halves[edge]
		r,back:=halves[Edge{edge.To,edge.From}]
		if !ok || !back || !f.Ingress || r.Ingress || f.Local!=r.Remote || f.Remote!=r.Local ||
			f.Listen!=r.Underlay.Port() || r.Listen!=f.Underlay.Port() || f.Port!=r.Port ||
			f.Underlay.Addr().BitLen()!=r.Underlay.Addr().BitLen(){return nil,Invalid}
	}
	return s.Sets[local],nil
}
