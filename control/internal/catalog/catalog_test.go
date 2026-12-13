package catalog

import (
	"crypto/ed25519"
	"encoding/json"
	"net/netip"
	"testing"
	"time"
)

func TestAuthorization(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	_, signer, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	app := Fingerprint([]byte("binary"))
	r := Rule{"game", "eu", app, "gameplay", "udp", netip.MustParseAddrPort("192.0.2.1:5000"),""}
	q := Request{r.Game, r.Region, r.Category, r.Transport, app, Fingerprint([]byte("client"))}
	sign := func(rules ...Rule) []byte {
		b, e := json.Marshal(Catalog{7, 2000, rules})
		if e != nil {
			t.Fatal(e)
		}
		return append(b, ed25519.Sign(key, append([]byte(Domain), b...))...)
	}
	blob := sign(r)
	issue := func(b []byte, revision uint64, req Request, now int64) []byte {
		grant, _ := Issue(b, pub, signer, revision, req, time.Unix(now, 0))
		return grant
	}
	got := issue(blob, 7, q, 1900)
	if len(got) <= 96 || string(got[32:len(got)-64]) != "routerx/game/1 udp 192.0.2.1:5000 2000" || !ed25519.Verify(signer.Public().(ed25519.PublicKey), got[:len(got)-64], got[len(got)-64:]) {
		t.Fatal("invalid binding")
	}
	if issue(blob, 8, q, 1900) != nil || issue(blob, 7, q, 2000) != nil || issue(sign(r, r), 7, q, 1900) != nil {
		t.Fatal("stale or ambiguous")
	}
	for _, change := range []func(*Request){
		func(x *Request) { x.Game = "unrelated" }, func(x *Request) { x.Region = "other" }, func(x *Request) { x.Transport = "tcp" },
		func(x *Request) { x.Application[0] ^= 1 }, func(x *Request) { x.Peer = [32]byte{} }, func(x *Request) { x.Category = "updates" },
	} {
		bad := q
		change(&bad)
		if issue(blob, 7, bad, 1900) != nil {
			t.Fatal("unauthorized")
		}
	}
	r.Category = "downloads"
	q.Category = r.Category
	if issue(sign(r), 7, q, 1900) != nil {
		t.Fatal("download permitted")
	}
	blob[0] ^= 1
	if issue(blob, 7, q, 1900) != nil {
		t.Fatal("tampered catalog")
	}
}

