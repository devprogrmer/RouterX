// Generates an ephemeral single-node assignment for the hosted systemd test.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"os"
	"time"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
func main() {
	dir := os.Args[1]
	leaf := must(x509.ParseCertificate(must(os.ReadFile(dir + "/client/leaf.der"))))
	key := sha256.Sum256(leaf.RawSubjectPublicKeyInfo)
	now := time.Now().Unix()
	s := fabric.Snapshot{Generation: 1, NotBefore: now - 1, Expires: now + 300, Nodes: []fabric.Node{
		{ID: "ci", Role: "egress", State: "active", Region: "lab", PublicKey: key, MaxLinks: 4},
	}}
	b := must(json.Marshal(s))
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		panic(err)
	}
	signed := append(b, ed25519.Sign(priv, append([]byte(fabric.Domain), b...))...)
	for path, data := range map[string][]byte{"client/fabric.pub": pub, "server/fabric.pub": pub, "server/snapshot.signed": signed} {
		if err := os.WriteFile(dir+"/"+path, data, 0600); err != nil {
			panic(err)
		}
	}
}
