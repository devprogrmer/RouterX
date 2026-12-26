package syncer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"log/slog"
	"net/netip"
	"sync"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/join"
	"github.com/devprogrmer/RouterX/control/internal/transport"
	"google.golang.org/grpc/metadata"
)

const pairHeader = "routerx-pair-job"

type PairRequest = transport.PairRequest

// AwaitPair opts an enrolled worker into a single authorization on its existing
// authenticated control client. Never apply the empty completion response.
func AwaitPair(ctx context.Context, client pb.FabricClient, node, id string, applied fabric.Fence) error {
	return awaitPair(ctx, client, node, id, applied, transport.WireInventory())
}

func awaitPair(ctx context.Context, client pb.FabricClient, node, id string, applied fabric.Fence, offers []*pb.PairCapability) error {
	if len(id) != 32 || applied.Generation == 0 || client == nil {
		return transport.ErrPair
	}
	ctx, cancel := context.WithTimeout(ctx, transport.MaxPairTime)
	defer cancel()
	report := &pb.NodeReport{NodeId: node, AppliedGeneration: applied.Generation, AppliedSha256: applied.Digest[:],
		Capabilities: []string{transport.Plan, transport.Wire, transport.WireIPv6, transport.ManagedSet},
		PairCapabilities: offers}
	reply, err := client.Sync(metadata.AppendToOutgoingContext(ctx, pairHeader, id), report)
	if err != nil || reply == nil || len(reply.SignedSnapshot) != 0 || reply.RetryAfterSeconds != 0 {
		return transport.ErrPair
	}
	return nil
}

type pairRegistry struct {
	mu      sync.Mutex
	jobs    map[string]*pairState
	highest fabric.Fence
	stopped bool
	service *service
	audit   *slog.Logger
}

type participant struct {
	ctx    context.Context
	leaf   *x509.Certificate
	report *pb.NodeReport
}

type pairState struct {
	mu       sync.Mutex
	registry *pairRegistry
	id       string
	request  PairRequest
	ctx      context.Context
	cancel   context.CancelFunc
	peers    [2]participant
	ready    chan struct{}
	done     chan struct{}
	started  bool
	closed   bool
	finished bool
	left     uint32
}

// PairJob is a controller-local capability. Copies share the same spend and
// lifecycle. The opaque ID alone allows neither start nor endpoint access.
type PairJob struct{ state *pairState }

func (j PairJob) ID() string             { return j.state.id }
func (j PairJob) Ready() <-chan struct{} { return j.state.ready }
func (j PairJob) Done() <-chan struct{}  { return j.state.done }

func (p *pairRegistry) stop() {
	p.mu.Lock()
	p.stopped = true
	var jobs []PairJob
	for _, j := range p.jobs {
		jobs = append(jobs, PairJob{j})
	}
	p.mu.Unlock()
	for _, j := range jobs {
		j.Cancel()
	}
}

// BeginPair is for the trusted operator controller only. Nodes cannot submit
// jobs through Sync. Hold admission slots even during database validation.
func (c *Controller) BeginPair(ctx context.Context, r PairRequest) (PairJob, error) {
	p := c.pairs
	if p == nil || c.db == nil || ctx.Err() != nil || !r.Valid(time.Now()) {
		return PairJob{}, transport.ErrPair
	}
	p.mu.Lock()
	if !p.available(r) {
		p.mu.Unlock()
		return PairJob{}, transport.ErrPair
	}
	var nonce [16]byte
	rand.Read(nonce[:])
	id := hex.EncodeToString(nonce[:])
	if p.jobs[id] != nil {
		p.mu.Unlock()
		return PairJob{}, transport.ErrPair
	}
	life, cancel := context.WithDeadline(ctx, r.Until)
	j := &pairState{registry: p, id: id, request: r, ctx: life, cancel: cancel,
		ready: make(chan struct{}), done: make(chan struct{}), left: r.Bytes}
	p.jobs[id] = j
	p.mu.Unlock()

	j.mu.Lock()
	defer j.mu.Unlock()
	if _, err := j.validate(false); err != nil {
		j.end("denied")
		return PairJob{}, transport.ErrPair
	}
	j.event("admitted")
	context.AfterFunc(life, func() {
		j.mu.Lock()
		defer j.mu.Unlock()
		j.end("cancel")
	})
	return PairJob{j}, nil
}

// Called only under the registry lock. Waiting and validating jobs count too.
func (p *pairRegistry) available(r PairRequest) bool {
	if p.stopped || len(p.jobs) >= transport.MaxPairs {
		return false
	}
	for _, existing := range p.jobs {
		a := existing.request
		if a.From == r.From || a.To == r.From || a.From == r.To || a.To == r.To {
			return false
		}
	}
	return true
}

// Check both leaves against one primary database snapshot, including on an
// established connection. A refreshed certificate needs a new session.
func (j *pairState) validate(live bool) ([2]netip.AddrPort, error) {
	var empty [2]netip.AddrPort
	p := j.registry
	s := p.service
	r := j.request
	if j.closed || j.ctx.Err() != nil {
		return empty, transport.ErrPair
	}
	raw, err := fabric.ReadSnapshot(s.dir)
	if err != nil {
		return empty, transport.ErrPair
	}
	plan, targets, err := transport.ResolvePair(s.root, raw, r, time.Now())
	if err != nil {
		return empty, transport.ErrPair
	}
	ctx, cancel := context.WithTimeout(j.ctx, 2*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return empty, transport.ErrPair
	}
	defer tx.Rollback()
	// A valid signature alone cannot establish that publication has caught up
	// with revocation, a scheduling pause or a newer controller generation.
	var current bool
	if tx.QueryRowContext(ctx, `SELECT snapshot=$2 FROM rx_fabric_heads
		WHERE authority=$1 AND generation=$3 AND NOT paused FOR SHARE`,
		[]byte(s.root), raw, r.Fence.Generation).Scan(&current) != nil || !current {
		return empty, transport.ErrPair
	}
	var locked int
	if tx.QueryRowContext(ctx, `SELECT count(*) FROM (SELECT node FROM rx_enrollment
		WHERE node IN ($1,$2) ORDER BY node FOR SHARE) AS members`, r.From, r.To).Scan(&locked) != nil || locked != 2 {
		return empty, transport.ErrPair
	}
	for i, id := range [2]string{r.From, r.To} {
		peer := j.peers[i]
		if live && (peer.ctx == nil || peer.ctx.Err() != nil || peer.leaf == nil) {
			return empty, transport.ErrPair
		}
		if join.AuthorizeSync(ctx, tx, plan, id, peer.leaf) != nil {
			return empty, transport.ErrPair
		}
	}
	if tx.Commit() != nil {
		return empty, transport.ErrPair
	}
	again, err := fabric.ReadSnapshot(s.dir)
	if err != nil || !bytes.Equal(raw, again) || j.ctx.Err() != nil || !time.Now().Before(r.Until) {
		return empty, transport.ErrPair
	}
	if live {
		for _, peer := range j.peers {
			if peer.ctx.Err() != nil || !time.Now().Before(peer.leaf.NotAfter) {
				return empty, transport.ErrPair
			}
		}
		if transport.MatchPair(j.peers[0].report, j.peers[1].report, r.Workload()) != transport.Compatible {
			return empty, transport.ErrPair
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stopped || r.Fence.Generation < p.highest.Generation ||
		r.Fence.Generation == p.highest.Generation && r.Fence != p.highest {
		return empty, transport.ErrPair
	}
	p.highest = r.Fence
	return targets, nil
}

// A matching opt-in Sync stays open as the live control session. Ordinary
// pulls never attach. Disconnect consumes the job even before both peers join.
func (p *pairRegistry) attach(ctx context.Context, id string, leaf *x509.Certificate, r *pb.NodeReport, fence fabric.Fence) error {
	p.mu.Lock()
	j := p.jobs[id]
	p.mu.Unlock()
	if j == nil {
		return transport.ErrPair
	}
	j.mu.Lock()
	spec := j.request
	i := 0
	if r.NodeId == spec.To {
		i = 1
	}
	if j.closed || j.ctx.Err() != nil || ctx.Err() != nil || j.peers[i].ctx != nil ||
		(i == 0 && r.NodeId != spec.From) || spec.Fence != fence || r.AppliedGeneration != fence.Generation ||
		!bytes.Equal(r.AppliedSha256, fence.Digest[:]) || len(r.HealthyPeers) != 0 || len(r.ProtoReflect().GetUnknown()) != 0 ||
		!transport.SupportsRole(r, spec.Workload(), i == 0) {
		j.mu.Unlock()
		return transport.ErrPair
	}
	j.peers[i] = participant{ctx, leaf, r}
	if j.peers[0].ctx != nil && j.peers[1].ctx != nil {
		close(j.ready)
	}
	j.mu.Unlock()
	select {
	case <-ctx.Done():
		PairJob{j}.Cancel()
	case <-j.done:
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.finished {
		return transport.ErrPair
	}
	return nil
}

func (j PairJob) Start() error {
	s := j.state
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || s.closed || s.peers[0].ctx == nil || s.peers[1].ctx == nil {
		return transport.ErrPair
	}
	if _, err := s.validate(true); err != nil {
		s.end("denied")
		return err
	}
	s.started = true
	s.event("start")
	return nil
}

// Reserve debits the shared bidirectional budget before each bounded operation.
// Index 0 is the initiator, 1 the responder. No caller-supplied destination.
func (j PairJob) Reserve(n uint32) ([2]netip.AddrPort, error) {
	s := j.state
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.started || s.closed || n == 0 || n > s.left {
		return [2]netip.AddrPort{}, transport.ErrPair
	}
	targets, err := s.validate(true)
	if err != nil {
		s.end("denied")
		return [2]netip.AddrPort{}, err
	}
	s.left -= n
	return targets, nil
}

// Finish records authorization completion only. It never asserts reachability.
func (j PairJob) Finish() error {
	s := j.state
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.started || s.closed {
		return transport.ErrPair
	}
	if _, err := s.validate(true); err != nil {
		s.end("denied")
		return err
	}
	s.end("result")
	return nil
}

func (j PairJob) Cancel() {
	s := j.state
	s.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.end("cancel")
}

func (j *pairState) event(kind string) {
	tag := sha256.Sum256([]byte(j.id))
	j.registry.audit.Info("pair authorization", "event", kind, "correlation", hex.EncodeToString(tag[:12]))
}

// Called with the job locked. Registry operations never wait for a job lock.
func (j *pairState) end(kind string) {
	if j.closed {
		return
	}
	if j.ctx.Err() == context.DeadlineExceeded || !time.Now().Before(j.request.Until) {
		kind = "expired"
	} else if j.ctx.Err() != nil {
		kind = "cancel"
	}
	j.closed, j.finished = true, kind == "result"
	j.cancel()
	j.peers = [2]participant{}
	j.registry.mu.Lock()
	delete(j.registry.jobs, j.id)
	j.registry.mu.Unlock()
	j.event(kind)
	close(j.done)
}
