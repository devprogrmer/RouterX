package platform

import (
	"bytes"
	"context"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/join"
)

// Invitations and redemptions take the shared side before reading tombstones.
// Retirement holds the exclusive side through commit, including pending invites.
func allowNodeKeys(ctx context.Context, tx *sql.Tx, csr *x509.CertificateRequest) error {
	wire, err := hex.DecodeString(csr.Subject.SerialNumber)
	if err != nil || len(wire) != 32 || wire[31]&128 != 0 {
		return denied
	}
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock_shared(7358422)"); err != nil {
		return err
	}
	var retired bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM rx_retired_nodes
		WHERE public_key=$1 OR wire_key=$2)`, digest(string(csr.RawSubjectPublicKeyInfo)), wire).Scan(&retired)
	if err != nil || retired {
		return denied
	}
	return nil
}

// Pin the first issuing key. A stale service process cannot mint a new
// enrollment or renew an old identity after an authority change.
func checkIssuer(ctx context.Context, tx *sql.Tx, ca *x509.Certificate) error {
	pin := digest(string(ca.RawSubjectPublicKeyInfo))
	if _, err := tx.ExecContext(ctx, `INSERT INTO rx_node_issuers(pin,active)
		VALUES($1,true) ON CONFLICT DO NOTHING`, pin); err != nil {
		return err
	}
	var ok bool
	if err := tx.QueryRowContext(ctx, `SELECT active FROM rx_node_issuers
		WHERE pin=$1 AND retired IS NULL FOR SHARE`, pin).Scan(&ok); err != nil || !ok {
		return denied
	}
	return nil
}

func (s *Store) RevokeNode(ctx context.Context, dir string) error {
	if !join.Private(dir) {
		return denied
	}
	raw, err := os.ReadFile(filepath.Join(dir, "join.csr"))
	if err != nil {
		return denied
	}
	csr, err := join.Parse(raw)
	if err != nil {
		return denied
	}
	name, err := os.ReadFile(filepath.Join(dir, "node.id"))
	if err != nil || strings.TrimSpace(string(name)) != csr.Subject.CommonName {
		return denied
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(7358422)"); err != nil {
			return err
		}
		hash := digest(string(raw))
		result, err := tx.ExecContext(ctx, `WITH removed AS (
			DELETE FROM rx_enrollment WHERE node=$1 AND request=$2 AND current_leaf IS NOT NULL
			RETURNING public_key,wire_key,request)
			INSERT INTO rx_retired_nodes(public_key,wire_key,request) SELECT * FROM removed`,
			csr.Subject.CommonName, hash)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			// A repeated command must never remove a replacement by name.
			var retired bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM rx_retired_nodes WHERE request=$1)", hash).Scan(&retired); err != nil || !retired {
				return denied
			}
			return nil
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM rx_link_reports WHERE node=$1", csr.Subject.CommonName)
		return err
	})
}

func authorityFile(dir, name string) (*x509.Certificate, error) {
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil || len(raw) > 8192 {
		return nil, denied
	}
	block, rest := pem.Decode(raw)
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, denied
	}
	ca, err := x509.ParseCertificate(block.Bytes)
	if err != nil || !ca.IsCA || ca.PublicKeyAlgorithm != x509.Ed25519 ||
		ca.KeyUsage&x509.KeyUsageCertSign == 0 || ca.CheckSignatureFrom(ca) != nil {
		return nil, denied
	}
	return ca, nil
}

// Offline operator cutover. No cross-signing or grace period for compromised keys.
func (s *Store) RotateNodeCA(ctx context.Context, dir string) error {
	if !join.Private(dir) {
		return denied
	}
	before, err := authorityFile(dir, "previous-node-ca.pem")
	if err != nil {
		return err
	}
	after, err := authorityFile(dir, "node-ca.pem")
	now := time.Now()
	if err != nil || now.Before(after.NotBefore) || now.Add(24*time.Hour).After(after.NotAfter) ||
		bytes.Equal(before.RawSubjectPublicKeyInfo, after.RawSubjectPublicKeyInfo) {
		return denied
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(7358422)"); err != nil {
			return err
		}
		var pin []byte
		if err := tx.QueryRowContext(ctx, `UPDATE rx_node_issuers SET retired=clock_timestamp()
			WHERE pin=$1 AND retired IS NULL RETURNING pin`, digest(string(before.RawSubjectPublicKeyInfo))).Scan(&pin); err != nil {
			return denied
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO rx_node_issuers(pin,active) VALUES($1,true)",
			digest(string(after.RawSubjectPublicKeyInfo))); err != nil {
			return denied
		}
		_, err := tx.ExecContext(ctx, `WITH removed AS (
			DELETE FROM rx_enrollment RETURNING node,public_key,wire_key,request),
			cleared AS (DELETE FROM rx_link_reports WHERE node IN (SELECT node FROM removed))
			INSERT INTO rx_retired_nodes(public_key,wire_key,request)
			SELECT public_key,wire_key,request FROM removed WHERE public_key IS NOT NULL`)
		return err
	})
}
