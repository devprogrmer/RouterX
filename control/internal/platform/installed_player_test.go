//go:build windows && desktop_identity

package platform

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// The only exported certificate is a short-lived, non-CA leaf for a reserved
// name. Its private key and the service session stay inside their processes.
func TestInstalledPlayer(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" ||
		os.Getenv("RX_TEST_DB") != "host=127.0.0.1 port=55439 user=postgres dbname=postgres sslmode=disable" {
		t.Fatal("requires isolated Windows runner")
	}
	s := database(t)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(t, err)
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), DNSNames: []string{"player.routerx.test"},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(10*time.Minute),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, &key.PublicKey, key)
	must(t, err)
	path := filepath.Join(t.TempDir(), "player.cer")
	must(t, os.WriteFile(path, der, 0600))
	listener, err := net.Listen("tcp4", "127.0.0.1:443")
	must(t, err)
	defer listener.Close()
	var mu sync.Mutex
	counts := make(map[string]int)
	api := s.Handler()
	server := &http.Server{ReadHeaderTimeout: 5*time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "player.routerx.test" || r.TLS == nil {
			http.Error(w, "unexpected origin", 400)
			return
		}
		mu.Lock()
		counts[r.URL.Path]++
		mu.Unlock()
		api.ServeHTTP(w, r)
	})}
	defer server.Close()
	go server.Serve(tls.NewListener(listener, &tls.Config{MinVersion: tls.VersionTLS12,
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}))
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-File", "../../../desktop/installed-player.ps1", "-Leaf", path)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "PGPASSWORD=")
	must(t, cmd.Run())
	mu.Lock()
	defer mu.Unlock()
	for action, expected := range map[string]int{"register": 1, "login": 2, "me": 2, "player-summary": 1, "logout": 1} {
		if counts["/v1/"+action] != expected {
			t.Fatalf("unexpected request count for %s", action)
		}
	}
	var players, sessions int
	must(t, s.db.QueryRowContext(ctx, "SELECT count(*) FROM rx_accounts WHERE role='player'").Scan(&players))
	must(t, s.db.QueryRowContext(ctx, "SELECT count(*) FROM rx_sessions").Scan(&sessions))
	if players != 1 || sessions != 0 {
		t.Fatal("unexpected account or session state")
	}
	t.Log("Installed WebView2, native account IPC, WinHTTP TLS and PostgreSQL: one player, rejected login, session check, logout, zero remaining sessions")
}
