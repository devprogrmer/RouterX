package syncer

import (
	"encoding/base64"
	"testing"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

func TestPeerObservation(t *testing.T){
	key:=[32]byte{1}
	token:=base64.StdEncoding.EncodeToString(key[:])
	second:=[32]byte{2}
	other:=base64.StdEncoding.EncodeToString(second[:])
	leases:=[]fabric.WireLease{{PeerKey:key},{PeerKey:second}}
	for raw,want:=range map[string]string{
		token+" 950\n"+other+" 900":"recent", other+" 0\n"+token+" 840":"pending",
		token+" 990":"mismatch",token+" 990\n"+token+" 990":"mismatch",
	}{
		if got:=peerHealth(raw,leases,1000);got!=want{t.Fatal(got,want)}
	}
	for raw,want:=range map[string]string{
		token+"\t850\n":"recent", token+" 849":"quiet", token+" 0":"pending",
		token+" -1":"mismatch",token+" 1001":"mismatch","unknown 998":"mismatch",
		token+" 950\n"+token+" 900":"mismatch", "":"mismatch",
	}{
		if got:=handshake(raw,key,1000);got!=want{t.Fatalf("got %s, expected %s",got,want)}
	}
}
