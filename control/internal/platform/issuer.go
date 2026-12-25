package platform

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"io"
	"os"
	"path/filepath"
)

// Accept systemd credentials or equivalent owner-only private files. Check
// the descriptor against the original directory entry before reading it.
func privateSeed(dir, name string) ([]byte, error) {
	path := filepath.Join(dir, name)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, denied
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, denied
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !os.SameFile(info, st) || st.Size() != ed25519.SeedSize {
		return nil, denied
	}
	// systemd grants DynamicUser a named read ACL on its private mount.
	// Its mask appears as group-read in stat. Never infer a mount from
	// the environment alone or grant this exception to host files.
	mode := st.Mode().Perm()
	mounted := os.Geteuid() != 0 && dir == "/run/credentials/routerx-platform.service" &&
		dir == os.Getenv("CREDENTIALS_DIRECTORY")
	if mode != 0400 && mode != 0600 && !(mounted && mode == 0440) {
		return nil, denied
	}
	seed, err := io.ReadAll(io.LimitReader(f, ed25519.SeedSize+1))
	if err != nil || len(seed) != ed25519.SeedSize || bytes.Equal(seed, make([]byte, ed25519.SeedSize)) {
		clear(seed)
		return nil, denied
	}
	return seed, nil
}

// One durable head per independently provisioned catalog. Keep retired pins
// even when the corresponding catalog or delivery records are archived.
func (v *issuer) pin(ctx context.Context, tx *sql.Tx) error {
	key := v.signer.Public().(ed25519.PublicKey)
	if bytes.Equal(key, v.root) {
		return denied
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO rx_issuer_history(authority,pin)
		SELECT $1::bytea,$2::bytea WHERE NOT EXISTS
		(SELECT FROM rx_issuer_history WHERE authority=$1) ON CONFLICT DO NOTHING`, []byte(v.root), []byte(key))
	if err != nil {
		return err
	}
	return v.authorize(ctx, tx)
}

func (v *issuer) authorize(ctx context.Context, tx *sql.Tx) error {
	var ok int
	return tx.QueryRowContext(ctx, `SELECT 1 FROM rx_issuer_history
		WHERE authority=$1 AND pin=$2 AND retired IS NULL AND revoked IS NULL FOR SHARE`,
		[]byte(v.root), []byte(v.signer.Public().(ed25519.PublicKey))).Scan(&ok)
}

// ChangeIssuer is available only to the offline operator CLI. Input is raw
// public pins, never a signing secret. Revocation needs no replacement.
func (s *Store) ChangeIssuer(ctx context.Context, op string, pins []byte) error {
	size := 3 * ed25519.PublicKeySize
	switch op {
	case "revoke-issuer":
		size -= ed25519.PublicKeySize
	case "rotate-issuer", "recover-issuer":
	default:
		return denied
	}
	if len(pins) != size {
		return denied
	}
	root, old, next := pins[:32], pins[32:64], pins[64:]
	return s.transaction(ctx, func(tx *sql.Tx) error {
		var revoked bool
		err := tx.QueryRowContext(ctx, `SELECT revoked IS NOT NULL FROM rx_issuer_history
			WHERE authority=$1 AND pin=$2 AND retired IS NULL FOR UPDATE`, root, old).Scan(&revoked)
		if err != nil || revoked != (op == "recover-issuer") {
			return denied
		}
		if op == "revoke-issuer" {
			_, err = tx.ExecContext(ctx, `UPDATE rx_issuer_history SET revoked=clock_timestamp()
				WHERE authority=$1 AND pin=$2`, root, old)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE rx_issuer_history SET retired=clock_timestamp()
				WHERE authority=$1 AND pin=$2`, root, old)
			if err == nil {
				_, err = tx.ExecContext(ctx, "INSERT INTO rx_issuer_history(authority,pin) VALUES($1,$2)", root, next)
			}
		}
		if err != nil {
			return denied
		}
		// Also withdraw pre-migration deliveries without a lease binding.
		_, err = tx.ExecContext(ctx, `UPDATE rx_leases SET expires=clock_timestamp()
			WHERE expires>clock_timestamp() AND (issuer_root=$1 OR id IN
			(SELECT lease FROM rx_grant_delivery WHERE authority=$1))`, root)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM rx_grant_delivery WHERE authority=$1", root); err != nil {
			return err
		}
		// Legacy pending setup payloads carry pins without a catalog identifier.
		_, err = tx.ExecContext(ctx, "DELETE FROM rx_phone_setup WHERE issuer_root=$1 OR issuer_root IS NULL", root)
		return err
	})
}
