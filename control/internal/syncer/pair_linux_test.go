package syncer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

func TestPairSlots(t *testing.T) {
	p := pairRegistry{jobs: make(map[string]*pairState)}
	a := PairRequest{From: "a", To: "b"}
	p.jobs["held"] = &pairState{request: a}
	for _, r := range []PairRequest{{From: "a", To: "c"}, {From: "c", To: "b"}, {From: "b", To: "a"}} {
		if p.available(r) {
			t.Fatal("overlapping job")
		}
	}
	for _, id := range []string{"c", "d", "e"} {
		r := PairRequest{From: id, To: id + "-peer"}
		if !p.available(r) {
			t.Fatal("disjoint job refused")
		}
		p.jobs[id] = &pairState{request: r}
	}
	if p.available(PairRequest{From: "x", To: "y"}) {
		t.Fatal("global limit exceeded")
	}
}

func TestPairAuthorization(t *testing.T) {
	withPair(t, nil)
}

// Issue a dual-role leaf from the disposable node CA before enrollment.
func preparePairLeaf(t *testing.T, dir string) {
	prepareRoleLeaf(t, dir, "unrelated")
}

func prepareRoleLeaf(t *testing.T, dir, name string) {
	t.Helper()
	ext := filepath.Join(dir, "pair.ext")
	if err := os.WriteFile(ext, []byte("extendedKeyUsage=clientAuth,serverAuth\nsubjectAltName=DNS:relay.routerx.test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "openssl", "x509", "-req", "-in", name+"/leaf.csr", "-CA", "client.crt", "-CAkey", "client.key", "-days", "1", "-extfile", ext, "-out", name+"/leaf.pem")
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

type pairFixture struct {
	player bool
	advance func() fabric.Fence
	ipv6 bool
	prepare func(string) [2][32]byte
	run func(*Controller, string, string, [2]pb.FabricClient, PairRequest, []fabric.Member)
}

func withPair(t *testing.T, fixture *pairFixture) {
	dsn := os.Getenv("RX_TEST_DB")
	if dsn == "" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" {
		t.Fatal("requires disposable hosted PostgreSQL")
	}
	dir := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"../../../lab/pki.sh", dir}
	if fixture != nil && fixture.player {
		args = append(args, "managed")
	}
	must(exec.Command("bash", args...).Run())
	keys := [2][32]byte{{1}, {2}}
	if fixture != nil {
		keys = fixture.prepare(dir)
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	must(err)
	for _, name := range []string{"client", "unrelated", "server"} {
		must(os.WriteFile(filepath.Join(dir, name, "fabric.pub"), pub, 0600))
	}
	serverDir := filepath.Join(dir, "server")
	must(os.WriteFile(filepath.Join(serverDir, "enrollment.database"), []byte(dsn), 0600))
	c, err := Server(serverDir)
	must(err)
	defer c.Stop()
	// Session-local enrollment rows cannot affect other packages sharing CI PostgreSQL.
	c.db.SetMaxOpenConns(1)
	execSQL := func(query string, args ...any) {
		t.Helper()
		_, err := c.db.ExecContext(t.Context(), query, args...)
		must(err)
	}
	execSQL("CREATE TEMP TABLE rx_enrollment(node text primary key, public_key bytea, wire_key bytea, current_leaf bytea, used timestamptz, valid_until timestamptz)")
	execSQL("CREATE TEMP TABLE rx_fabric_heads(authority bytea primary key, generation bigint, snapshot bytea, paused boolean default false)")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	go c.Serve(listener)
	now := time.Now()
	req := fabric.PairRequest{Generation: 7, NotBefore: now.Unix()-1, Expires: now.Unix()+180, Port: 39100, Enrolled: true}
	var clients [2]pb.FabricClient
	for i, name := range []string{"client", "unrelated"} {
		id, err := load(filepath.Join(dir, name))
		must(err)
		id.tls.ServerName = "relay.routerx.test"
		conn, err := grpc.NewClient("passthrough:///"+listener.Addr().String(), grpc.WithTransportCredentials(credentials.NewTLS(id.tls)), grpc.WithDisableRetry())
		must(err)
		defer conn.Close()
		clients[i] = pb.NewFabricClient(conn)
		node := fabric.Node{ID: []string{"entry", "exit"}[i], Region: "ci", Role: []string{"ingress", "egress"}[i], State: "active", MaxLinks: 1, PublicKey: id.key}
		wire := keys[i]
		req.Members = append(req.Members, fabric.Member{Node: node, Pool: "ci", WireKey: wire,
			Overlay: netip.AddrFrom4([4]byte{10, 0, 0, byte(i+1)}),
			Underlay: netip.AddrPortFrom(netip.AddrFrom4([4]byte{192,0,2,byte(i+1)}), uint16(39001+i))})
		if fixture != nil && fixture.ipv6 {
			req.Members[i].Underlay = [2]netip.AddrPort{
				netip.MustParseAddrPort("[2001:db8::1]:39001"),
				netip.MustParseAddrPort("[2001:db8::2]:39002"),
			}[i]
		}
		execSQL("INSERT INTO rx_enrollment VALUES ($1,$2,$3,$4,now(),now()+interval '1 hour')", node.ID, id.key[:], wire[:], id.tls.Certificates[0].Certificate[0])
	}
	publish := func() fabric.Fence {
		blob, err := fabric.BuildPairs(req, priv, time.Now())
		must(err)
		must(os.WriteFile(filepath.Join(serverDir, "snapshot.signed"), blob, 0600))
		execSQL("INSERT INTO rx_fabric_heads(authority,generation,snapshot) VALUES($1,$2,$3) ON CONFLICT(authority) DO UPDATE SET generation=$2,snapshot=$3", []byte(pub), req.Generation, blob)
		return fabric.Fence{Generation: req.Generation, Digest: sha256.Sum256(blob[:len(blob)-64])}
	}
	spec := PairRequest{From: "entry", To: "exit", Fence: publish(), Profile: transport.Wire, Family: 4, Bytes: 4096, Until: time.Now().Add(14*time.Second)}
	if fixture != nil {
		if fixture.ipv6 { spec.Family = 6 }
		fixture.advance=func() fabric.Fence{req.Generation++;return publish()}
		fixture.run(c, dir, listener.Addr().String(), clients, spec, req.Members)
		return
	}
	var log bytes.Buffer
	c.pairs.audit = slog.New(slog.NewJSONHandler(&log, nil))
	begin := func() PairJob {
		t.Helper()
		job, err := c.BeginPair(t.Context(), spec)
		must(err)
		return job
	}
	deny := func(bad PairRequest) {
		t.Helper()
		if job, err := c.BeginPair(t.Context(), bad); err == nil {
			job.Cancel()
			t.Fatal("invalid job allocated")
		}
	}
	for _, change := range []func(*PairRequest){
		func(r *PairRequest) { r.From = "entry:80" }, func(r *PairRequest) { r.To = "192.0.2.2" },
		func(r *PairRequest) { r.To = "unknown" }, func(r *PairRequest) { r.To = r.From },
		func(r *PairRequest) { r.From, r.To = r.To, r.From }, func(r *PairRequest) { r.Profile = "wireguard/0" },
		func(r *PairRequest) { r.Family = 6 }, func(r *PairRequest) { r.Fence.Generation-- },
		func(r *PairRequest) { r.Fence.Digest[0]++ }, func(r *PairRequest) { r.Bytes = 0 },
		func(r *PairRequest) { r.Bytes = 65537 }, func(r *PairRequest) { r.Until = now },
		func(r *PairRequest) { r.Until = now.Add(time.Hour) },
	} {
		bad := spec
		change(&bad)
		deny(bad)
	}
	report := func(i int) *pb.NodeReport {
		return &pb.NodeReport{NodeId: req.Members[i].Node.ID, AppliedGeneration: spec.Fence.Generation,
			AppliedSha256: bytes.Clone(spec.Fence.Digest[:]), Capabilities: []string{transport.Plan, transport.Wire},
			PairCapabilities: transport.WireInventory()}
	}
	join := func(ctx context.Context, i int, id string, r *pb.NodeReport) error {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		_, err := clients[i].Sync(metadata.AppendToOutgoingContext(ctx, pairHeader, id), r)
		return err
	}
	attach := func(ctx context.Context, j PairJob) chan error {
		t.Helper()
		results := make(chan error, 2)
		for i := range clients {
			node, fence := req.Members[i].Node.ID, spec.Fence
			go func() { results <- AwaitPair(ctx, clients[i], node, j.ID(), fence) }()
		}
		select {
		case <-j.Ready():
		case err := <-results:
			t.Fatal("peer returned before start", err)
		case <-time.After(4*time.Second):
			t.Fatal("pair readiness timed out")
		}
		return results
	}
	execSQL("UPDATE rx_fabric_heads SET paused=true")
	deny(spec)
	execSQL("UPDATE rx_fabric_heads SET paused=false,generation=generation+1")
	deny(spec)
	execSQL("UPDATE rx_fabric_heads SET generation=generation-1")
	job := begin()
	deny(spec)
	if _, err := job.Reserve(1); err == nil { t.Fatal("no sessions") }
	bad := report(0)
	bad.AppliedGeneration--
	if join(t.Context(), 0, job.ID(), bad) == nil || join(t.Context(), 1, job.ID(), report(0)) == nil {
		t.Fatal("stale or foreign peer")
	}
	bad = report(0)
	bad.HealthyPeers = []string{"192.0.2.7:53"}
	if join(t.Context(), 0, job.ID(), bad) == nil { t.Fatal("unsolicited target") }
	bad = report(0)
	bad.AppliedSha256[0]++
	if join(t.Context(), 0, job.ID(), bad) == nil { t.Fatal("wrong assignment digest") }
	bad = report(0)
	bad.PairCapabilities[0].CanInitiate = false
	if join(t.Context(), 0, job.ID(), bad) == nil { t.Fatal("wrong initiating role") }
	results := attach(t.Context(), job)
	if join(t.Context(), 0, job.ID(), report(0)) == nil { t.Fatal("duplicate session") }
	var wg sync.WaitGroup
	wins := make(chan bool, 8)
	for range 8 {
		wg.Go(func() { wins <- job.Start() == nil })
	}
	wg.Wait()
	close(wins)
	count := 0
	for win := range wins { if win { count++ } }
	if count != 1 { t.Fatal("single-use start", count) }
	if _, err := job.Reserve(0); err == nil { t.Fatal("zero debit") }
	targets, err := job.Reserve(4096)
	must(err)
	if targets != [2]netip.AddrPort{req.Members[0].Underlay, req.Members[1].Underlay} { t.Fatal("incorrect signed targets") }
	if _, err := job.Reserve(1); err == nil { t.Fatal("budget exceeded") }
	must(job.Finish())
	must(<-results)
	must(<-results)
	if job.Start() == nil || join(t.Context(), 0, job.ID(), report(0)) == nil { t.Fatal("replayed job") }
	checkClosed := func(j PairJob) {
		t.Helper()
		select {
		case <-j.Done():
		case <-time.After(2*time.Second):
			t.Fatal("job leaked")
		}
		if dst, err := j.Reserve(1); err == nil || dst != [2]netip.AddrPort{} { t.Fatal("closed job disclosed target") }
	}
	ctx, cancel := context.WithCancel(t.Context())
	lost := begin()
	attach(ctx, lost)
	cancel()
	checkClosed(lost)
	stale := begin()
	attach(t.Context(), stale)
	req.Generation++
	spec.Fence = publish()
	if stale.Start() == nil { t.Fatal("generation changed") }
	checkClosed(stale)
	revoked := begin()
	attach(t.Context(), revoked)
	must(revoked.Start())
	execSQL("UPDATE rx_enrollment SET used=NULL WHERE node='exit'")
	if dst, err := revoked.Reserve(1); err == nil || dst != [2]netip.AddrPort{} { t.Fatal("revocation ignored") }
	checkClosed(revoked)
	deny(spec)
	execSQL("UPDATE rx_enrollment SET used=now()")
	cancelled := begin()
	cancelled.Cancel()
	checkClosed(cancelled)
	spec.Until = time.Now().Add(400*time.Millisecond)
	checkClosed(begin())
	for _, word := range []string{"start", "cancel", "result", "expired"} {
		if !strings.Contains(log.String(), word) { t.Fatal("missing audit event", word) }
	}
	for _, word := range []string{"entry", "exit", "192.0.2.", "39001", job.ID(), dsn} {
		if strings.Contains(log.String(), word) { t.Fatal("sensitive audit") }
	}
}
