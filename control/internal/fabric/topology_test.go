package fabric

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"
)

func TestLease(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	node := func(id, role string, k byte) Node { return Node{id, "lab", role, [32]byte{k}, "active", 4} }
	s := Snapshot{2, 100, 200, []Node{node("i", "ingress", 1), node("a", "relay", 2), node("b", "relay", 3), node("e", "egress", 4)},
		[]Edge{{"i", "a"}, {"a", "b"}, {"b", "e"}},nil,nil,false}
	signed := func() []byte {
		b, e := json.Marshal(s)
		if e != nil {
			t.Fatal(e)
		}
		return append(b, ed25519.Sign(key, append([]byte(Domain), b...))...)
	}
	run := func(f Fence, links ...Link) Plan {
		p, e := Reconcile(pub, signed(), "i", [32]byte{1}, f, links, time.Unix(150, 0))
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	old := Link{"b", [32]byte{3}}
	p := run(Fence{}, old)
	if len(p.Establish) != 1 || len(p.Drain) != 0 || len(p.Revoke) != 0 {
		t.Fatal(p)
	}
	ready := p.Establish[0]
	if ready.Peer != "a" {
		t.Fatal(p)
	}
	if v := run(p.Next, old, ready); len(v.Establish) != 0 || len(v.Drain) != 1 || v.Drain[0] != old {
		t.Fatal(v)
	}
	if v := run(p.Next, ready); len(v.Establish)+len(v.Drain)+len(v.Revoke) != 0 {
		t.Fatal(v)
	}
	if v := run(p.Next, Link{"a", [32]byte{99}}); len(v.Revoke) != 1 || len(v.Establish) != 1 {
		t.Fatal(v)
	}
	reject := func(b []byte, at int64, f Fence) {
		if _, e := Reconcile(pub, b, "i", [32]byte{1}, f, nil, time.Unix(at, 0)); e == nil {
			t.Fatal("unsafe graph accepted")
		}
	}
	reject(signed(), 99, Fence{})
	reject(signed(), 200, Fence{})
	reject(signed(), 150, Fence{Generation: 3})
	broken := signed()
	broken[0] ^= 1
	reject(broken, 150, Fence{})
	s.Expires++
	reject(signed(), 150, p.Next)
	s.Generation++
	s.Edges = append(s.Edges, Edge{"b", "a"})
	reject(signed(), 150, p.Next)
	s.Edges = s.Edges[:3]
	s.Nodes[1].MaxLinks = 1
	reject(signed(), 150, p.Next)
	s.Nodes[1].MaxLinks = 4
	s.Nodes[1].State = "quarantine"
	reject(signed(), 150, p.Next)
	s.Edges = []Edge{{"i", "b"}, {"b", "e"}}
	if v := run(p.Next, ready); len(v.Revoke) != 1 || len(v.Establish) != 1 {
		t.Fatal(v)
	}
}

