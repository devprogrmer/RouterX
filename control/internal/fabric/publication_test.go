package fabric

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"
)

func TestPublicationAfterMissedRenewals(t *testing.T) {
	key, seed, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	signed := func(g uint64, start int64, region string) []byte {
		s := Snapshot{Generation: g, NotBefore: start, Expires: start+60, Nodes: []Node{
			{ID: "node", Role: "egress", State: "active", PublicKey: [32]byte{1}, MaxLinks: 1, Region:region},
		}}
		body, err := json.Marshal(s)
		if err != nil { t.Fatal(err) }
		return append(body, ed25519.Sign(seed, append([]byte(Domain), body...))...)
	}
	old, next := signed(7, 100, "a"), signed(10, 200, "b")
	now := time.Unix(210, 0)
	for _, prior := range [][]byte{nil, old, next} {
		if ValidatePublication(key, prior, next, now) != nil { t.Fatal("valid publication denied") }
	}
	for _, invalid := range [][]byte{old, signed(9,200,"a"), signed(10,200,"a"), signed(11,211,"a"), signed(12,200,""), nil} {
		if ValidatePublication(key, next, invalid, now) == nil { t.Fatal("invalid update published") }
	}
	old[len(old)-1] ^= 1
	if ValidatePublication(key, old, next, now) == nil { t.Fatal("accepted forged prior generation") }
}
