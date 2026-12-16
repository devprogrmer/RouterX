// Generates ephemeral assignments for hosted systemd and portal tests.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
 "net/netip"
 "github.com/devprogrmer/RouterX/control/internal/catalog"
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
	if len(os.Args)==3 && os.Args[2]=="portal" {
		pub,priv,e:=ed25519.GenerateKey(nil)
		if e!=nil{panic(e)}
		_,issuer,e:=ed25519.GenerateKey(nil)
		if e!=nil{panic(e)}
		store:=func(path string,data []byte){
			if err:=os.WriteFile(dir+"/"+path,data,0600);err!=nil{panic(err)}
		}
		store("server/issuer.seed",issuer.Seed())
		store("server/catalog.pub",pub)
		store("server/catalog.version",[]byte("41"))
		r:=catalog.Rule{Game:"match",Region:"ci",Category:"gameplay",Transport:"udp",
			Application:sha256.Sum256([]byte("disposable")),Target:netip.MustParseAddrPort("192.0.2.1:49100")}
		write:=func(path string,v uint64,rules ...catalog.Rule){
			data:=must(json.Marshal(catalog.Catalog{Version:v,Expires:now+3600,Rules:rules}))
			store(path,append(data,ed25519.Sign(priv,append([]byte(catalog.Domain),data...))...))
		}
		write("server/catalog.signed",41,r)
		other:=r
		other.Game="second"
		write("replacement.signed",42,r,other)
		write("unauthorized.signed",43,r)
		for _, specs:=range [][3]string{{"entry","ingress","north"},{"middle","relay","west"},{"other","egress","south"}} {
			n:=fabric.Node{ID:specs[0],Role:specs[1],Region:specs[2],State:"active",MaxLinks:4,PublicKey:sha256.Sum256([]byte("portal-fixture-"+specs[0]))}
			if n.ID=="middle"{n.MaxLinks=2}
			s.Nodes=append(s.Nodes,n)
		}
		s.Edges=[]fabric.Edge{{From:"entry",To:"middle"},{From:"middle",To:"ci"}}
	}
	b := must(json.Marshal(s))
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		panic(err)
	}
	if len(os.Args)==2 {
		write := func(name string) {
			data := must(json.Marshal(s))
			blob := append(data, ed25519.Sign(priv, append([]byte(fabric.Domain), data...))...)
			if err := os.WriteFile(dir+"/"+name,blob,0600); err != nil { panic(err) }
		}
		s.Generation = 2
		s.Nodes = append(s.Nodes, fabric.Node{ID:"spare", Role:"egress", State:"active", Region:"lab", PublicKey:sha256.Sum256([]byte("spare")), MaxLinks:4})
		write("second.signed")
		s.Nodes[1].Region = "other"
		write("conflict.signed")
		s.Generation = 3
		s.Expires = now-1
		s.NotBefore = now-60
		write("expired.signed")
	}
	signed := append(b, ed25519.Sign(priv, append([]byte(fabric.Domain), b...))...)
	for path, data := range map[string][]byte{"client/fabric.pub": pub, "server/fabric.pub": pub, "server/snapshot.signed": signed} {
		if err := os.WriteFile(dir+"/"+path, data, 0600); err != nil {
			panic(err)
		}
	}
}
