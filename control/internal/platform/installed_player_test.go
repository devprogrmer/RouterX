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
	"net/http/httptest"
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
	roots:=personalFixture(t,s)
    api := s.Handler()
	server := &http.Server{ReadHeaderTimeout: 5*time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "player.routerx.test" || r.TLS == nil || r.URL.Path=="/rejected" {
            t.Error("request reached a rejected credential destination")
			http.Error(w, "unexpected origin", 400)
			return
		}
		mu.Lock()
		if r.URL.Path=="/v1/device" {
            if len(r.TLS.VerifiedChains)==0 {t.Error("registration without mTLS")}
        } else if len(r.TLS.PeerCertificates)>0 {t.Error("unexpected client identity disclosure")}
        counts[r.URL.Path]++
		attempt := counts[r.URL.Path]
		mu.Unlock()
		if r.URL.Path=="/v1/login" && attempt==5 {
            w.Header().Set("Location","https://player.routerx.test/rejected")
            w.WriteHeader(http.StatusTemporaryRedirect)
            return
        }
        if r.URL.Path == "/v1/player-history" && attempt == 2 {
			if err := seedNativeUsage(r.Context(), s, "desktop_player"); err != nil {
				t.Error("could not seed consented history")
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		if r.URL.Path == "/v1/player-summary" && attempt == 1 {
			if err:=seedPlayerActivity(r.Context(),s,"desktop_player");err!=nil{
				t.Error("could not prepare disposable billing activity")
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		if r.URL.Path=="/v1/player-summary" && attempt==1 {
            // Select the secondary fixture, irrespective of random ordering.
            var position string
            err:=s.db.QueryRowContext(r.Context(),`SELECT n::text FROM (
                SELECT row_number() OVER (ORDER BY encode(sha256(d.fingerprint),'hex')) n,k.key_id
                FROM rx_devices d LEFT JOIN rx_personal_keys k USING(fingerprint,account)
                WHERE NOT d.revoked) q WHERE key_id IS NULL`).Scan(&position)
            if err!=nil || os.WriteFile(path+".secondary",[]byte(position),0600)!=nil {
                t.Error("missing secondary device selection")
                w.WriteHeader(500)
                return
            }
        }
        if r.URL.Path == "/v1/me" && attempt == 3 {
			// Expire the one real session before authorization. The next
			// successful login must remove it through normal cleanup.
			result, err := s.db.ExecContext(r.Context(), "UPDATE rx_sessions SET expires=now()-interval '1 second'")
			if err != nil {
				t.Error("could not expire fixture session")
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if n, err := result.RowsAffected(); err != nil || n != 1 {
				t.Error("expected exactly one session to expire")
			}
		}
		if r.URL.Path == "/v1/logout" && attempt == 1 {
			// Lose the acknowledgement only after the actual API commits.
			reply := httptest.NewRecorder()
			api.ServeHTTP(reply, r)
			if reply.Code != http.StatusOK || reply.Body.String() != "true\n" {
				t.Error("logout did not commit before response loss")
			}
			panic(http.ErrAbortHandler)
		}
		api.ServeHTTP(w, r)
	})}
	defer server.Close()
	go server.Serve(tls.NewListener(listener, &tls.Config{MinVersion: tls.VersionTLS12, ClientAuth:tls.VerifyClientCertIfGiven,ClientCAs:roots,
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}))
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-File", "../../../desktop/installed-player.ps1", "-Leaf", path)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "PGPASSWORD=")
	if err := cmd.Run(); err != nil {
        mu.Lock()
        for _, op := range []string{"register", "login", "windows-challenge", "windows-enroll", "device", "me", "player-summary", "logout"} {
            t.Logf("Installed player %s requests=%d", op, counts["/v1/"+op])
        }
        mu.Unlock()
        var issued, registered int
        if e:=s.db.QueryRowContext(ctx,"SELECT count(*),count(*) FILTER (WHERE registered) FROM rx_personal_keys").Scan(&issued,&registered);e==nil{
            t.Logf("Personal certificates issued=%d registered=%d",issued,registered)
        }
        t.Fatal(err)
    }
	mu.Lock()
	defer mu.Unlock()
	// Four additional authenticated panel reopens must each recheck identity.
	for action, expected := range map[string]int{"register": 1, "login": 5, "windows-challenge":3, "windows-enroll":3, "device":3, "me": 9, "player-summary": 1, "player-history": 2, "history-enable": 1, "history-erase": 1, "inbox": 1, "ack": 1, "ticket": 1, "logout": 2} {
		if counts["/v1/"+action] != expected {
			t.Fatalf("unexpected request count for %s", action)
		}
	}
	var delivered int
	must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_notices WHERE event='review' AND delivered IS NOT NULL AND attempts=1").Scan(&delivered))
	if delivered!=1 { t.Fatal("missing installed notification acknowledgement") }
	var tickets int
	must(t, s.db.QueryRowContext(ctx, `SELECT count(*) FROM rx_tickets t JOIN rx_accounts a ON a.id=t.account
		WHERE a.handle='desktop_player' AND t.question='Hosted connection question' AND t.diagnostic IS NULL`).Scan(&tickets))
	if tickets != 1 {
		t.Fatal("expected one player ticket without diagnostics")
	}
	var players, sessions int
	must(t, s.db.QueryRowContext(ctx, "SELECT count(*) FROM rx_accounts WHERE role='player'").Scan(&players))
	must(t, s.db.QueryRowContext(ctx, "SELECT count(*) FROM rx_sessions").Scan(&sessions))
	if players != 1 || sessions != 0 {
		t.Fatal("unexpected account or session state")
	}
	verifyNativeCenter(t,s,"desktop_player")
    var bound bool
    must(t,s.db.QueryRowContext(ctx,`SELECT count(*)=1 AND bool_and(k.registered AND NOT d.revoked)
        FROM rx_personal_keys k JOIN rx_devices d USING(fingerprint,account)
        JOIN rx_accounts a ON a.id=k.account WHERE a.handle='desktop_player'`).Scan(&bound))
    if !bound {t.Fatal("missing unique active Windows binding")}
    t.Log("Installed WebView2, native account IPC, WinHTTP TLS and PostgreSQL: one player, rejected login, summary, ticket, expiry, lost logout response, confirmed logout, zero remaining sessions")
}
