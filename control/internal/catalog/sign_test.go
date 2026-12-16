package catalog

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestOfflineCatalogSigning(t *testing.T) {
	pub,key,err:=ed25519.GenerateKey(nil)
	if err!=nil{t.Fatal(err)}
	raw:=func(v SignInput)[]byte{
		t.Helper()
		b,e:=json.Marshal(v)
		if e!=nil{t.Fatal(e)}
		return b
	}
	app:=Fingerprint([]byte("test game"))
	rule:=RuleInput{Game:"match",Region:"ci",Application:hex.EncodeToString(app[:]),Category:"gameplay",
		Transport:"udp",Target:netip.MustParseAddrPort("192.0.2.1:49100")}
	first:=SignInput{Version:8,Expires:110,Rules:[]RuleInput{rule}}
	old,e:=SignRequest(raw(first),key,nil,time.Unix(100,0))
	if e!=nil{t.Fatal(e)}
	digest:=sha256.Sum256(old)
	next:=SignInput{Version:9,Expires:210,Rules:[]RuleInput{rule},PreviousSHA256:hex.EncodeToString(digest[:])}
	now:=time.Unix(150,0)
	// Expired history is valid only as authenticated revision evidence.
	signed,e:=SignRequest(raw(next),key,old,now)
	if e!=nil{t.Fatal(e)}
	review,e:=Inspect(signed,pub)
	if e!=nil || review.Version!=9 || len(review.Rules)!=1 || review.Rules[0].Application!=app{t.Fatal("wrong catalog")}
	manual:=next
	manual.Rules=[]RuleInput{}
	empty,e:=SignRequest(raw(manual),key,old,now)
	if e!=nil{t.Fatal(e)}
	denied,e:=Inspect(empty,pub)
	if e!=nil || len(denied.Rules)!=0{t.Fatal("signed withdrawal lost")}

	for _,change:=range []func(*SignInput){
		func(v *SignInput){v.Version++},
		func(v *SignInput){v.PreviousSHA256=""},
		func(v *SignInput){v.Expires=150},
		func(v *SignInput){v.Rules[0].Application=strings.ToUpper(rule.Application)},
		func(v *SignInput){v.Rules[0].Category="downloads"},
		func(v *SignInput){v.Rules[0].Pair="unexpected"},
		func(v *SignInput){v.Rules=nil},
		func(v *SignInput){v.Rules=append(v.Rules,rule)},
	}{
		bad:=next
		bad.Rules=[]RuleInput{rule}
		change(&bad)
		if _,e:=SignRequest(raw(bad),key,old,now);e==nil{t.Fatal("invalid signing input accepted")}
	}
	old[len(old)-1]^=1
	digest=sha256.Sum256(old)
	next.PreviousSHA256=hex.EncodeToString(digest[:])
	if _,e:=SignRequest(raw(next),key,old,now);e==nil{t.Fatal("accepted altered prior document")}
}
