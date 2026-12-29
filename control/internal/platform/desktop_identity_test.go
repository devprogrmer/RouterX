//go:build desktop_identity

package platform

import (
	"context"
	"encoding/pem"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Exercise the compiled Frame forms with an actual TLS Handler and PostgreSQL.
// The adapter is confined to the hosted browser suite. Windows separately
// exercises native policy, session isolation and the installed application.
func TestDesktopIdentity(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" ||
		os.Getenv("RX_TEST_DB") != "host=/var/run/postgresql dbname=routerx_identity sslmode=disable" {
		t.Fatal("requires the disposable hosted identity database")
	}
	s := database(t)
	srv := httptest.NewTLSServer(s.Handler())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	root, err := filepath.Abs("../../../desktop")
	must(t, err)
	cmd := exec.CommandContext(ctx, filepath.Join(root, "node_modules/.bin/playwright"),
		"test", "--config", "playwright.identity.config.ts")
	cmd.Dir = root
	// Only the public fixture leaf is trusted by this test's HTTPS client.
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "CI=true",
		"RX_ACCOUNT_URL=" + srv.URL, "RX_ACCOUNT_CERT=" + string(cert),
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	must(t, cmd.Run())
	var players, active int
	must(t, s.db.QueryRowContext(ctx, "SELECT count(*) FROM rx_accounts WHERE role='player'").Scan(&players))
	must(t, s.db.QueryRowContext(ctx, "SELECT count(*) FROM rx_sessions").Scan(&active))
	if players != 1 || active != 0 {
		t.Fatal("expected a single registered player and no surviving sessions")
	}
	t.Log("Frame UX2: one player, rotated recovery, zero surviving sessions")
}
