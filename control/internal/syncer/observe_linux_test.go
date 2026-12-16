package syncer

import (
	"encoding/base64"
	"testing"
)

func TestPeerObservation(t *testing.T){
	key:=[32]byte{1}
	token:=base64.StdEncoding.EncodeToString(key[:])
	for raw,want:=range map[string]string{
		token+"\t850\n":"recent", token+" 849":"quiet", token+" 0":"pending",
		token+" -1":"mismatch",token+" 1001":"mismatch","unknown 998":"mismatch",
		token+" 950\n"+token+" 900":"mismatch", "":"mismatch",
	}{
		if got:=handshake(raw,key,1000);got!=want{t.Fatalf("got %s, expected %s",got,want)}
	}
}
