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

func TestDirectHostsNeverBecomeRelayTargets(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(100, 0)
	app := Fingerprint([]byte("game"))
	id := hex.EncodeToString(app[:])
	rule := RuleInput{Game: "arena", Region: "eu", Application: id, Category: "gameplay",
		Transport: "udp", Target: netip.MustParseAddrPort("192.0.2.1:49100")}
	input := SignInput{Version: 1, Expires: 600, Rules: []RuleInput{rule}}
	sign := func(entries ...DirectHost) ([]byte, error) {
		t.Helper()
		input.Direct = entries
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		return SignRequest(raw, key, nil, now)
	}
	update := DirectHost{id, "update", netip.MustParseAddr("192.0.2.5")}
	bulk := DirectHost{id, "bulk", netip.MustParseAddr("2001:db8::6")}
	signed, err := sign(update, bulk)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := Inspect(signed, pub)
	if err != nil || len(policy.Direct) != 2 || policy.Direct[0] != update || policy.Direct[1] != bulk {
		t.Fatal("lost direct policy")
	}
	req := Request{Game: "arena", Region: "eu", Application: app, Peer: Fingerprint([]byte("player")), Transport: "udp"}
	for _, category := range []string{"update", "bulk", "downloads", "gameplay"} {
		req.Category = category
		_, err := Issue(signed, pub, key, 1, req, now)
		if (err == nil) != (category == "gameplay") {
			t.Fatalf("unexpected admission for %s", category)
		}
	}
	for _, bad := range []DirectHost{
		update, {id, "bulk", update.Host}, {id, "voice", bulk.Host},
		{strings.Repeat("a", 64), "bulk", bulk.Host}, {id, "bulk", rule.Target.Addr()},
		{id, "update", netip.MustParseAddr("::ffff:192.0.2.1")}, {id, "bulk", netip.IPv6Loopback()},
	} {
		if _, err := sign(update, bad); err == nil {
			t.Fatalf("accepted conflicting or invalid host %v", bad)
		}
	}
	// A second region and different port cannot override a host exclusion.
	extra := rule
	extra.Region, extra.Category, extra.Transport = "us", "voice", "tcp"
	extra.Target = netip.AddrPortFrom(bulk.Host, 443)
	input.Rules = append(input.Rules, extra)
	if _, err := sign(update, bulk); err == nil {
		t.Fatal("cross-region overlap")
	}
	// Enforce the same boundary at the reader, even for a signed document.
	policy.Rules[0].Target = extra.Target
	raw, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	sig := ed25519.Sign(key, append([]byte(Domain), raw...))
	if _, err := Inspect(append(raw, sig...), pub); err == nil {
		t.Fatal("reader accepted a signed overlap")
	}
}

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
