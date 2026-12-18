package fabric

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRestartAndInterruptedUpdate(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	local := [32]byte{1}
	issue := func(gen uint64, region string) error {
		s := Snapshot{gen, 10, 20, []Node{{"exit", region, "egress", local, "active", 1}}, nil,nil,nil,false}
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		signed := append(b, ed25519.Sign(priv, append([]byte(Domain), b...))...)
		_, err = Apply(dir, pub, signed, "exit", local, nil, time.Unix(15, 0))
		return err
	}
	if err := issue(8, "east"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".generation-interrupted"), []byte{0}, 0600); err != nil {
		t.Fatal(err)
	}
	if issue(7, "east") == nil || issue(8, "west") == nil {
		t.Fatal("rollback or fork")
	}
	if err := issue(8, "east"); err != nil {
		t.Fatal(err)
	}
	if err := issue(9, "west"); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(filepath.Join(dir, "generation"), 1); err != nil {
		t.Fatal(err)
	}
	if issue(10, "east") == nil {
		t.Fatal("corrupt fence did not fail closed")
	}
}

