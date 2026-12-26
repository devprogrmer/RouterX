package transport

import (
	"crypto/ed25519"
	"crypto/sha256"
	"net/netip"
	"testing"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

func TestSignedPairScope(t *testing.T) {
	now := time.Now()
	root, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	req := fabric.PairRequest{Generation: 1, NotBefore: now.Unix()-1, Expires: now.Unix()+12, Enrolled: true, Port: 39000}
	for i, id := range []string{"entry", "east", "west"} {
		n := fabric.Node{ID: id, Role: "egress", Region: "ci", PublicKey: [32]byte{byte(i+1)}, MaxLinks: 1, State: "active"}
		if i == 0 {
			n.Role, n.MaxLinks = "ingress", 2
		}
		req.Members = append(req.Members, fabric.Member{Node: n, Pool: "ci", WireKey: [32]byte{byte(i+9)},
			Underlay: netip.AddrPortFrom(netip.AddrFrom16([16]byte{0x20, 1, 0xd, 0xb8, 15: byte(i+1)}), 39001),
			Overlay: netip.AddrFrom16([16]byte{0xfd, 15: byte(i+1)})})
	}
	spec := PairRequest{From: "entry", Profile: Wire, Family: 6, Bytes: MaxPairBytes, Until: now.Add(5*time.Second)}
	build := func() []byte {
		raw, err := fabric.BuildPairs(req, key, now)
		if err != nil {
			t.Fatal(err)
		}
		spec.Fence = fabric.Fence{Generation: 1, Digest: sha256.Sum256(raw[:len(raw)-64])}
		return raw
	}
	raw := build()
	for _, member := range req.Members[1:] {
		spec.To = member.Node.ID
		_, dst, err := ResolvePair(root, raw, spec, now)
		if err != nil || dst != [2]netip.AddrPort{req.Members[0].Underlay, member.Underlay} {
			t.Fatal("managed peer selection", err)
		}
	}
	reject := func(raw []byte, r PairRequest) {
		t.Helper()
		if _, dst, err := ResolvePair(root, raw, r, now); err == nil || dst != [2]netip.AddrPort{} {
			t.Fatal("untrusted assignment disclosed endpoints")
		}
	}
	late := spec
	late.Until = now.Add(14*time.Second)
	reject(raw, late)
	raw[len(raw)-1] ^= 1
	reject(raw, spec)
	req.Enrolled = false
	raw = build()
	reject(raw, spec)
}
