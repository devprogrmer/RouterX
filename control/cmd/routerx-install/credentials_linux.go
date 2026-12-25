package main

import (
	"bytes"
	"crypto/ed25519"
	"os"
	"strings"
	"syscall"
)

func protectedFile(path string) bool {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 {
		return false
	}
	stat, ok := st.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == 0 && stat.Nlink == 1
}

// Verify role credentials before copying any part of a release. Compare the
// public half derived from each seed, not just the supplied verification pins.
func credentialAllowed(path, name string, release []byte) bool {
	switch name {
	case "key.pem", "key.der", "wire.key", "database", "delivery.key", "node-ca.key", "enrollment.database", "issuer.seed", "mobile.seed":
		if !protectedFile(path) {
			return false
		}
	}
	raw, err := bounded(path, 1<<20)
	defer clear(raw)
	if err != nil {
		return false
	}
	if strings.HasSuffix(name, ".pub") {
		return len(raw) == ed25519.PublicKeySize && !bytes.Equal(raw, release)
	}
	if strings.HasSuffix(name, ".seed") {
		if len(raw) != ed25519.SeedSize || bytes.Equal(raw, make([]byte, ed25519.SeedSize)) {
			return false
		}
		key := ed25519.NewKeyFromSeed(raw)
		defer clear(key)
		return !bytes.Equal(key.Public().(ed25519.PublicKey), release)
	}
	return true
}
