package platform

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/join"
	"github.com/devprogrmer/RouterX/control/internal/syncer"
	"github.com/devprogrmer/RouterX/control/internal/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

// Reuse the TCP connection and authenticated TLS session across revocation.
// A handshake-only implementation would continue delivering the old snapshot.
func checkConnectedRevocation(t *testing.T, s *Store, dir, state string, root, plan, ca []byte) {
	t.Helper()
	tmp := t.TempDir()
	must(t, exec.Command("bash", "../../../lab/pki.sh", tmp).Run())
	serverDir := filepath.Join(tmp, "server")
	for name, data := range map[string][]byte{
		"trust.der": ca, "fabric.pub": root, "snapshot.signed": plan,
		"enrollment.database": []byte(os.Getenv("RX_TEST_DB")),
	} {
		must(t, os.WriteFile(filepath.Join(serverDir, name), data, 0600))
	}
	server, err := syncer.Server(serverDir)
	must(t, err)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(t, err)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() { server.Stop(); must(t, <-done) }()

	pem, err := os.ReadFile(filepath.Join(tmp, "server.crt"))
	must(t, err)
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		t.Fatal("invalid fixture CA")
	}
	cert, err := join.Pair(dir, state)
	must(t, err)
	var handshakes atomic.Int32
	config := &tls.Config{
		MinVersion: tls.VersionTLS13, RootCAs: pool, ServerName: "relay.routerx.test",
		Certificates: []tls.Certificate{cert},
		VerifyConnection: func(tls.ConnectionState) error { handshakes.Add(1); return nil },
	}
	conn, err := grpc.NewClient("passthrough:///"+listener.Addr().String(),
		grpc.WithTransportCredentials(credentials.NewTLS(config)), grpc.WithDisableRetry())
	must(t, err)
	defer conn.Close()
	client := pb.NewFabricClient(conn)
	call := func(want codes.Code) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		res, err := client.Sync(ctx, &pb.NodeReport{NodeId: "renew-test", Capabilities: []string{transport.Plan, transport.Wire}})
		if status.Code(err) != want || (want == codes.OK) != (res != nil) {
			t.Fatalf("unexpected Sync outcome %v, want %v", status.Code(err), want)
		}
	}
	call(codes.OK)
	must(t, s.RevokeNode(t.Context(), dir))
	call(codes.PermissionDenied)
	must(t, s.RevokeNode(t.Context(), dir))
	if handshakes.Load() != 1 || s.AllowRenewal(t.Context(), dir, true) == nil ||
		join.Announce(t.Context(), dir, state) == nil || s.Invite(t.Context(), dir) == nil {
		t.Fatal("retired identity retained authority or transport was replaced")
	}
}
