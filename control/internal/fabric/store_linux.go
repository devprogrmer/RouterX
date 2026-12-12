package fabric

import (
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Apply serializes writers in a service-owned directory on a local filesystem.
// The caller must enforce Until even if no subsequent snapshot arrives.
func Apply(dir string, root ed25519.PublicKey, signed []byte, local string, key [32]byte, observed []Link, now time.Time) (Plan, error) {
	st, err := os.Lstat(dir)
	if err != nil {
		return Plan{}, err
	}
	if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return Plan{}, errors.New("state directory must be private")
	}
	d, err := os.Open(dir)
	if err != nil {
		return Plan{}, err
	}
	defer d.Close()
	if err = syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return Plan{}, err
	}
	path := filepath.Join(dir, "generation")
	prior, err := readFence(path)
	if err != nil {
		return Plan{}, err
	}
	p, err := Reconcile(root, signed, local, key, prior, observed, now)
	if err != nil {
		return Plan{}, err
	}
	if prior != p.Next {
		if err = writeFence(dir, path, p.Next); err != nil {
			return Plan{}, err
		}
	}
	if err = d.Sync(); err != nil {
		return Plan{}, err
	}
	return p, nil
}

func readFence(path string) (Fence, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Fence{}, nil
	}
	if err != nil {
		return Fence{}, err
	}
	defer f.Close()
	var raw [40]byte
	st, err := f.Stat()
	if err != nil {
		return Fence{}, err
	}
	if !st.Mode().IsRegular() || st.Size() != int64(len(raw)) {
		return Fence{}, Invalid
	}
	if _, err = io.ReadFull(f, raw[:]); err != nil {
		return Fence{}, err
	}
	var v Fence
	v.Generation = binary.BigEndian.Uint64(raw[:8])
	copy(v.Digest[:], raw[8:])
	if v.Generation == 0 || v.Digest == [32]byte{} {
		return Fence{}, Invalid
	}
	return v, nil
}

func writeFence(dir, path string, v Fence) error {
	f, err := os.CreateTemp(dir, ".generation-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	raw := binary.BigEndian.AppendUint64(nil, v.Generation)
	raw = append(raw, v.Digest[:]...)
	if _, err = f.Write(raw); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
