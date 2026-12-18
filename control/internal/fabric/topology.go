// Package fabric verifies controller leases and plans make-before-break changes.
// It is pure so a node can retry against actual link state after an interruption.
package fabric

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"time"
)

const Domain = "routerx/fabric/1\x00"

var Invalid = errors.New("invalid or stale fabric snapshot")
var identifier = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}$")

type Node struct {
	ID, Region, Role string
	PublicKey        [32]byte
	State            string
	MaxLinks         uint16
}
type Edge struct{ From, To string }
type Snapshot struct {
	Generation         uint64
	NotBefore, Expires int64
	Nodes              []Node
	Edges              []Edge
 Wires []WirePair `json:",omitempty"`
 Sets map[string][]byte `json:",omitempty"`
 Enrolled bool `json:",omitempty"`
}
type Fence struct {
	Generation uint64
	Digest     [32]byte
}
type Link struct {
	Peer    string
	PeerKey [32]byte
}
type Plan struct {
 Wire []byte
 WireIPv6 bool `json:"-"`
 ManagedSet bool `json:"-"`
 Next                     Fence
	Until                    int64
	Establish, Drain, Revoke []Link
}

func (s Snapshot) validate(now int64) (map[string]Node, error) {
	if s.Generation == 0 || s.NotBefore <= 0 || s.NotBefore > now || s.Expires <= now || s.Expires-s.NotBefore > 900 ||
		len(s.Nodes) == 0 || len(s.Nodes) > 1024 || len(s.Edges) > 4096 {
		return nil, Invalid
	}
	nodes := make(map[string]Node)
	keys := make(map[[32]byte]bool)
	inbound := make(map[string]int)
	out := make(map[string][]string)
	for _, n := range s.Nodes {
		if !identifier.MatchString(n.ID) || !identifier.MatchString(n.Region) || n.MaxLinks == 0 || n.MaxLinks > 64 ||
			nodes[n.ID].ID != "" || n.PublicKey == [32]byte{} || keys[n.PublicKey] {
			return nil, Invalid
		}
		switch n.Role {
		case "ingress", "relay", "egress":
		default:
			return nil, Invalid
		}
		switch n.State {
		case "active", "drain", "quarantine":
		default:
			return nil, Invalid
		}
		nodes[n.ID] = n
		keys[n.PublicKey] = true
	}
	for _, e := range s.Edges {
		a, b := nodes[e.From], nodes[e.To]
		if a.State != "active" || b.State != "active" || a.Role == "egress" || b.Role == "ingress" || slices.Contains(out[a.ID], b.ID) {
			return nil, Invalid
		}
		out[a.ID] = append(out[a.ID], b.ID)
		inbound[b.ID]++
	}
	var queue []string
	for id, n := range nodes {
		if inbound[id]+len(out[id]) > int(n.MaxLinks) {
			return nil, Invalid
		}
		if n.State == "active" && n.Role != "egress" && len(out[id]) == 0 {
			return nil, Invalid
		}
		if inbound[id] == 0 {
			queue = append(queue, id)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, peer := range out[queue[i]] {
			inbound[peer]--
			if inbound[peer] == 0 {
				queue = append(queue, peer)
			}
		}
	}
	if len(queue) != len(nodes) {
		return nil, Invalid
	}
	return nodes, nil
}

// Reconcile takes only authenticated, healthy outbound links as observed.
// Revoke is immediate. Drain must wait for the replacement to become healthy.
func Reconcile(root ed25519.PublicKey, signed []byte, local string, key [32]byte, prior Fence, observed []Link, now time.Time) (Plan, error) {
	if len(root) != 32 || len(signed) <= 64 || len(signed) > 1<<20 || len(observed) > 128 {
		return Plan{}, Invalid
	}
	data, sig := signed[:len(signed)-64], signed[len(signed)-64:]
	if !ed25519.Verify(root, append([]byte(Domain), data...), sig) {
		return Plan{}, Invalid
	}
	var s Snapshot
	if json.Unmarshal(data, &s) != nil {
		return Plan{}, Invalid
	}
	canonical, err := json.Marshal(s)
	if err != nil || !bytes.Equal(canonical, data) {
		return Plan{}, Invalid
	}
	next := Fence{s.Generation, sha256.Sum256(data)}
	if next.Generation < prior.Generation || next.Generation == prior.Generation && next != prior {
		return Plan{}, Invalid
	}
	nodes, err := s.validate(now.Unix())
	self, ok := nodes[local]
	if err != nil || !ok || self.PublicKey != key {
		return Plan{}, Invalid
	}
	wire,err:=s.assignment(root,local,now)
 if err!=nil{return Plan{},err}
 p := Plan{Next: next, Until: s.Expires,Wire:wire,ManagedSet:s.Sets!=nil}
 if len(wire)>0 {
  // assignment verified the complete pair and both signatures above.
  leases:=AssignedLeases(wire)
  if len(leases)==0{return Plan{},Invalid}
  p.WireIPv6=leases[0].Local.Is6()
 }
	desired := map[Link]bool{}
	for _, e := range s.Edges {
		if e.From != local {
			continue
		}
		link := Link{e.To, nodes[e.To].PublicKey}
		desired[link] = true
		if !slices.Contains(observed, link) {
			p.Establish = append(p.Establish, link)
		}
	}
	for _, link := range observed {
		n, present := nodes[link.Peer]
		switch {
		case !present || self.State == "quarantine" || n.State == "quarantine" || n.PublicKey != link.PeerKey:
			p.Revoke = append(p.Revoke, link)
		case !desired[link] && len(p.Establish) == 0:
			p.Drain = append(p.Drain, link)
		}
	}
	return p, nil
}
