// Package catalog validates offline game policy before issuing one relay binding.
package catalog

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"regexp"
	"time"
)

const Domain = "routerx/catalog/1\x00"

var Denied = errors.New("game authorization denied")
var ident = regexp.MustCompile("^[a-z0-9][a-z0-9._-]{0,62}$")

type Rule struct {
	Game        string
	Region      string
	Application [32]byte
	Category    string
	Transport   string
	Target      netip.AddrPort
}
type Catalog struct {
	Version uint64
	Expires int64
	Rules   []Rule
}
type Request struct {
	Game, Region, Category, Transport string
	Application                       [32]byte
	Peer                              [32]byte
}

func valid(r Rule) bool {
	a := r.Target.Addr()
	switch r.Category {
	case "gameplay", "voice", "authentication", "matchmaking":
	default:
		return false
	}
	return ident.MatchString(r.Game) && ident.MatchString(r.Region) && r.Application != [32]byte{} &&
		(r.Transport == "tcp" || r.Transport == "tls" || r.Transport == "udp" || r.Transport == "redundant" || r.Transport == "adaptive") &&
		a.IsGlobalUnicast() && !a.Is4In6() && a.Zone() == "" && r.Target.Port() != 0
}

// Issue receives the authenticated identity and current revision from the trusted
// control plane. The request never chooses a target, lifetime or signing key.
func Issue(signed []byte, root ed25519.PublicKey, signer ed25519.PrivateKey, revision uint64, req Request, now time.Time) ([]byte, error) {
	return IssueUntil(signed,root,signer,revision,req,now,now.Add(5*time.Minute))
}

func IssueUntil(signed []byte, root ed25519.PublicKey, signer ed25519.PrivateKey, revision uint64, req Request, now, until time.Time) ([]byte,error){
 if until.Unix()<=now.Unix() || len(root) != ed25519.PublicKeySize || len(signer) != ed25519.PrivateKeySize ||
		len(signed) <= ed25519.SignatureSize || len(signed) > 1<<20 || req.Peer == [32]byte{} || revision == 0 {
		return nil, Denied
	}
	data, sig := signed[:len(signed)-64], signed[len(signed)-64:]
	if !ed25519.Verify(root, append([]byte(Domain), data...), sig) {
		return nil, Denied
	}
	var policy Catalog
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if dec.Decode(&policy) != nil || dec.Decode(new(any)) != io.EOF ||
		policy.Version != revision || policy.Expires <= now.Unix() || len(policy.Rules) > 4096 {
		return nil, Denied
	}
	canonical, err := json.Marshal(policy)
	if err != nil || !bytes.Equal(canonical, data) {
		return nil, Denied
	}
	var selected netip.AddrPort
	for _, r := range policy.Rules {
		if !valid(r) {
			return nil, Denied
		}
		if r.Game == req.Game && r.Region == req.Region && r.Application == req.Application && r.Category == req.Category && r.Transport == req.Transport {
			if selected.IsValid() {
				return nil, Denied
			}
			selected = r.Target
		}
	}
	if !selected.IsValid() {
		return nil, Denied
	}
	expires := min(now.Add(5*time.Minute).Unix(), policy.Expires,until.Unix())
	body := fmt.Appendf(req.Peer[:], "routerx/game/1 %s %s %d", req.Transport, selected, expires)
	return append(body, ed25519.Sign(signer, body)...), nil
}

func Fingerprint(leafDER []byte) [32]byte { return sha256.Sum256(leafDER) }

