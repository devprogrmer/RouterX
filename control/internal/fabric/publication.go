package fabric

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"
)

// ReadSnapshot opens exactly one generation. Publication replaces the file,
// never the directory that systemd mounts inside a service.
func ReadSnapshot(dir string) ([]byte, error) {
	file, err := os.Open(filepath.Join(dir, "snapshot.signed"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 1<<20+1))
	if err != nil || len(raw) > 1<<20 || len(raw) <= ed25519.SignatureSize {
		return nil, Invalid
	}
	return raw, nil
}

// ValidatePublication permits a host that missed renewals to catch up.
// Authenticate the previous generation even if expired. Only a current,
// fully validated assignment can replace it. Exact retries are idempotent.
func ValidatePublication(root ed25519.PublicKey, previous, next []byte, now time.Time) error {
	if len(root) != ed25519.PublicKeySize || len(next) <= 64 || len(next) > 1<<20 {
		return Invalid
	}
	var fence Fence
	var enrolled bool
	if previous != nil {
		if len(previous) <= 64 || len(previous) > 1<<20 {
			return Invalid
		}
		data := previous[:len(previous)-64]
		var old Snapshot
		if !ed25519.Verify(root, append([]byte(Domain), data...), previous[len(data):]) ||
			json.Unmarshal(data, &old) != nil || old.Generation == 0 {
			return Invalid
		}
		canonical, err := json.Marshal(old)
		if err != nil || !bytes.Equal(canonical, data) {
			return Invalid
		}
		fence = Fence{Generation: old.Generation, Digest: sha256.Sum256(data)}
		enrolled = old.Enrolled
	}
	var candidate Snapshot
	if json.Unmarshal(next[:len(next)-64], &candidate) != nil || len(candidate.Nodes) == 0 || enrolled && !candidate.Enrolled {
		return Invalid
	}
	first := candidate.Nodes[0]
	_, err := Reconcile(root, next, first.ID, first.PublicKey, fence, nil, now)
	return err
}
