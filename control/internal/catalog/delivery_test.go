package catalog

import (
	"crypto/ed25519"
	"testing"
	"time"
)

func TestVerifiedGrantReceipt(t *testing.T) {
	pub,key,err:=ed25519.GenerateKey(nil)
	if err!=nil{t.Fatal(err)}
	device:=Fingerprint([]byte("disposable"))
	makeGrant:=func(text string)[]byte{
		body:=append(device[:],text...)
		return append(body,ed25519.Sign(key,body)...)
	}
	now:=time.Unix(100,0)
	grant:=makeGrant("routerx/game/1 udp 192.0.2.1:49100 400")
	if !VerifyDelivery(grant,pub,device,"udp",now) ||
		!VerifyDelivery(makeGrant("routerx/game/2 adaptive [2001:db8::1]:49100 300 65 7"),pub,device,"adaptive",now){
		t.Fatal("valid grant refused")
	}
	if VerifyDelivery(grant,pub,device,"tls",now) || VerifyDelivery(grant,pub,[32]byte{1},"udp",now){
		t.Fatal("wrong relay assignment")
	}
	grant[0]^=1
	if VerifyDelivery(grant,pub,device,"udp",now){t.Fatal("altered proof")}
	for _,bad:=range []string{"routerx/game/1 udp 192.0.2.1:49100 100","routerx/game/1 udp 192.0.2.1:49100 401",
		"routerx/game/1 udp 127.0.0.1:49100 200","routerx/game/1 udp 192.0.2.1:0 200","routerx/game/2 udp 192.0.2.1:49100 200 65 7"}{
		if VerifyDelivery(makeGrant(bad),pub,device,"udp",now){t.Fatal("invalid grant accepted")}
	}
	if VerifyDelivery(makeGrant("routerx/game/1 exit-udp 192.0.2.1:49100 300"),pub,device,"exit-udp",now){t.Fatal("internal link issued to game relay")}
}
