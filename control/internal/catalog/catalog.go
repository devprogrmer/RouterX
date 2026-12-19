// Package catalog validates offline game policy before issuing one relay binding.
package catalog

import (
 "github.com/devprogrmer/RouterX/control/internal/transport"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"regexp"
	"time"
)

const Domain = "routerx/catalog/1\x00"

var Denied = errors.New("game authorization denied")
var pairName = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{2,31}$")
var ident = regexp.MustCompile("^[a-z0-9][a-z0-9._-]{0,62}$")

type Rule struct {
	Game        string
	Region      string
	Application [32]byte
	Category    string
	Transport   string
	Target      netip.AddrPort
 Pair string `json:",omitempty"`
}
type Catalog struct {
	Version uint64
	Expires int64
	Rules   []Rule
    Library *Library `json:",omitempty"`
}
type Request struct {
	Game, Region, Category, Transport string
	Application                       [32]byte
	Peer                              [32]byte
}

func valid(r Rule) bool {
	if r.Pair!="" && (r.Transport!="adaptive" || !pairName.MatchString(r.Pair)){return false}
 a := r.Target.Addr()
	switch r.Category {
	case "gameplay", "voice", "authentication", "matchmaking":
	default:
		return false
	}
	return ident.MatchString(r.Game) && ident.MatchString(r.Region) && r.Application != [32]byte{} &&
		transport.Profile(r.Transport) != "" &&
		a.IsGlobalUnicast() && !a.Is4In6() && a.Zone() == "" && r.Target.Port() != 0
}

// Issue receives the authenticated identity and current revision from the trusted
// control plane. The request never chooses a target, lifetime or signing key.
func Issue(signed []byte, root ed25519.PublicKey, signer ed25519.PrivateKey, revision uint64, req Request, now time.Time) ([]byte, error) {
	return IssueUntil(signed,root,signer,revision,req,now,now.Add(5*time.Minute))
}

func IssueUntil(signed []byte, root ed25519.PublicKey, signer ed25519.PrivateKey, revision uint64, req Request, now, until time.Time) ([]byte,error){
 return IssueWithWeights(signed,root,signer,revision,req,now,until,nil)
}

// Only the offline signed catalog may identify a policy. Never derive pair
// identity from any user-controlled request field or model output.
func IssueWithWeights(signed []byte, root ed25519.PublicKey, signer ed25519.PrivateKey, revision uint64, req Request, now, until time.Time, lookup func(string)(int,int64,error)) ([]byte,error){
 if until.Unix()<=now.Unix() || len(root) != ed25519.PublicKeySize || len(signer) != ed25519.PrivateKeySize ||
		len(signed) <= ed25519.SignatureSize || len(signed) > 1<<20 || req.Peer == [32]byte{} || revision == 0 {
		return nil, Denied
	}
	policy,err:=Inspect(signed,root)
	if err!=nil || policy.Version!=revision || policy.Expires<=now.Unix(){return nil,Denied}
	var pair string
 var selected netip.AddrPort
	for _, r := range policy.Rules {
		if r.Game == req.Game && r.Region == req.Region && r.Application == req.Application && r.Category == req.Category && r.Transport == req.Transport {
			if selected.IsValid() {
				return nil, Denied
			}
			selected = r.Target
   pair=r.Pair
		}
	}
	if !selected.IsValid() {
		return nil, Denied
	}
	expires := min(now.Add(5*time.Minute).Unix(), policy.Expires,until.Unix())
	body := fmt.Appendf(req.Peer[:], "routerx/game/1 %s %s %d", req.Transport, selected, expires)
	if pair!="" && lookup!=nil {
  primary,version,err:=lookup(pair)
  if err!=nil || primary<20 || primary>80 || version<0{return nil,Denied}
  if version>0{
   body=fmt.Appendf(req.Peer[:],"routerx/game/2 adaptive %s %d %d %d",selected,expires,primary,version)
  }
 }
 return append(body, ed25519.Sign(signer, body)...), nil
}

func Fingerprint(leafDER []byte) [32]byte { return sha256.Sum256(leafDER) }

// Inspect also checks unselected rules. Expiration is separate so an expired
// bootstrap can still set a revision floor after a newer publication.
func Inspect(signed []byte, root ed25519.PublicKey) (Catalog, error) {
	if len(root)!=ed25519.PublicKeySize || len(signed)<=64 || len(signed)>1<<20{return Catalog{},Denied}
	data:=signed[:len(signed)-64]
	if !ed25519.Verify(root,append([]byte(Domain),data...),signed[len(data):]){return Catalog{},Denied}
	return decode(data)
}

func decode(data []byte) (Catalog,error) {
	var p Catalog
	if json.Unmarshal(data,&p)!=nil || p.Version==0 || p.Version>math.MaxInt64 ||
		p.Expires<=0 || p.Expires>253402300799 || p.Rules==nil || len(p.Rules)>4096{return Catalog{},Denied}
	canonical,e:=json.Marshal(p)
	if e!=nil || !bytes.Equal(canonical,data){return Catalog{},Denied}
	seen:=make(map[Request]bool,len(p.Rules))
	for _,r:=range p.Rules{
		q:=Request{Game:r.Game,Region:r.Region,Category:r.Category,Transport:r.Transport,Application:r.Application}
		if !valid(r)||seen[q]{return Catalog{},Denied}
		seen[q]=true
	}
	if !validLibrary(p){return Catalog{},Denied}
    return p,nil
}
