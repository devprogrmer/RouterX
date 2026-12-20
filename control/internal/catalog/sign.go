package catalog

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"time"
)

// The signing request uses a lowercase digest rather than a 32-element byte
// array. No client or admission handler accepts these unsigned fields.
type RuleInput struct {
	Game string
	Region string
	Application string
	Category string
	Transport string
	Target netip.AddrPort
	Pair string `json:",omitempty"`
}

type SignInput struct {
	Version uint64
	Expires int64
	Rules []RuleInput
    Titles []Title `json:",omitempty"`
    Markets []Market `json:",omitempty"`
	Direct []DirectHost `json:",omitempty"`
	PreviousSHA256 string `json:",omitempty"`
}

func SignRequest(raw []byte, key ed25519.PrivateKey, previous []byte, now time.Time) ([]byte,error) {
	var input SignInput
	if len(raw)>1<<20 || len(key)!=ed25519.PrivateKeySize || json.Unmarshal(raw,&input)!=nil ||
		input.Rules==nil || len(input.Rules)>4096 || input.Expires<=now.Unix() {
		return nil,Denied
	}
	canonical,e:=json.Marshal(input)
	if e!=nil || !bytes.Equal(bytes.TrimSpace(raw),canonical){return nil,Denied}
	var prior Catalog
    if previous!=nil {
		prior,e=Inspect(previous,key.Public().(ed25519.PublicKey))
		digest:=sha256.Sum256(previous)
		if e!=nil || input.PreviousSHA256!=hex.EncodeToString(digest[:]) || input.Version!=prior.Version+1{
			return nil,Denied
		}
	} else if input.PreviousSHA256!="" {return nil,Denied}

	p:=Catalog{Version:input.Version,Expires:input.Expires,Rules:make([]Rule,0,len(input.Rules))}
	p.Direct=input.Direct
	if input.Titles==nil && input.Markets!=nil{return nil,Denied}
    if input.Titles!=nil {p.Library=&Library{Titles:input.Titles,Markets:input.Markets,PreviousSHA256:input.PreviousSHA256}}
    if !Successor(prior,previous,p){return nil,Denied}
    for _,r:=range input.Rules{
		app,e:=hex.DecodeString(r.Application)
		if e!=nil || len(app)!=32 || hex.EncodeToString(app)!=r.Application{return nil,Denied}
		p.Rules=append(p.Rules,Rule{Game:r.Game,Region:r.Region,Application:[32]byte(app),
			Category:r.Category,Transport:r.Transport,Target:r.Target,Pair:r.Pair})
	}
	data,e:=json.Marshal(p)
	if e!=nil || len(data)>1<<20-ed25519.SignatureSize{return nil,Denied}
	if _,e=decode(data);e!=nil{return nil,Denied}
	return append(data,ed25519.Sign(key,append([]byte(Domain),data...))...),nil
}
