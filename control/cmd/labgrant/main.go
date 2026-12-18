// Lab-only catalog issuer. No persistent signing keys or external services.
package main

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"github.com/devprogrmer/RouterX/control/internal/catalog"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
func key() ed25519.PrivateKey {
	_, k, err := ed25519.GenerateKey(nil)
	if err != nil {
		panic(err)
	}
	return k
}
func main() {
	root := os.Args[1]
	transport := os.Args[2]
	target := netip.MustParseAddrPort(os.Args[3])
	identity := "client"
	if strings.HasPrefix(transport, "exit-") {
		identity = "unrelated"
	}
	peer := catalog.Fingerprint(must(os.ReadFile(filepath.Join(root, identity, "leaf.der"))))
	app := catalog.Fingerprint([]byte("synthetic-origin"))
	rule := catalog.Rule{Game: "lab", Region: "ci", Category: "gameplay", Application: app, Transport: transport, Target: target}
	if transport=="adaptive"{rule.Pair="ci-test"}
 authority, signer := key(), key()
	now := time.Now()
	data := must(json.Marshal(catalog.Catalog{Version: 1, Expires: now.Unix() + 60, Rules: []catalog.Rule{rule}}))
	signed := append(data, ed25519.Sign(authority, append([]byte(catalog.Domain), data...))...)
	req := catalog.Request{Game: "lab", Region: "ci", Category: "gameplay", Application: app, Transport: transport, Peer: peer}
	var grant []byte
	switch transport {
	case "exit-tcp", "exit-udp", "transit-tcp", "transit-udp",
		"exit-aa", "exit-ap", "transit-aa", "transit-ap":
		// Internal grants use a separate fixture authority. Never extend the public catalog to issue node links.
		body := fmt.Appendf(peer[:], "routerx/game/1 %s %s %d", transport, target, now.Unix()+60)
		grant = append(body, ed25519.Sign(signer, body)...)
	default:
		grant = must(catalog.IssueWithWeights(signed, authority.Public().(ed25519.PublicKey), signer, 1, req, now,now.Add(time.Minute),func(pair string)(int,int64,error){
 if pair!="ci-test"{panic("unexpected policy")}
 return 60,42,nil
 }))
	}
	for name, b := range map[string][]byte{"game.grant": grant, "authority.pub": signer.Public().(ed25519.PublicKey)} {
		if err := os.WriteFile(filepath.Join(root, "server", name), b, 0600); err != nil {
			panic(err)
		}
	}
}

