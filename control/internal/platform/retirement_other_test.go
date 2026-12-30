//go:build !linux

package platform

import (
	"os"
	"path/filepath"
	"testing"
)

// The live Sync server only exists on Linux. On other platforms verify the
// committed retirement against the exact enrollment request in PostgreSQL.
func checkRevocation(t *testing.T, s *Store, dir, _ string, _, _, _ []byte) {
	t.Helper()
	csr, err := os.ReadFile(filepath.Join(dir, "join.csr"))
	must(t, err)
	ctx := t.Context()
	must(t, s.RevokeNode(ctx, dir))
	var active, retired bool
	must(t, s.db.QueryRowContext(ctx, `SELECT
		EXISTS (SELECT FROM rx_enrollment WHERE request=$1),
		EXISTS (SELECT FROM rx_retired_nodes WHERE request=$1)`, digest(string(csr))).Scan(&active, &retired))
	if active || !retired {
		t.Fatal("enrollment request was not retired")
	}
}
