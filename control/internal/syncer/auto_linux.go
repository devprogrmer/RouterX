package syncer

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net"
	"net/netip"
	"sync"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/transport"
)

// Trusted controller provisioning only. No RPC accepts an adapter, a key,
// a budget or a list of destinations. Empty configuration is inert.
type AutoPath struct {
	From, To, Profile string
	Family            uint32
}

type AutoConfig struct {
	Revision uint64
	LowData  bool
	GameKey  [ed25519.PublicKeySize]byte
	Adapter  AutoAdapter
}

// Invite joins the existing opt-in RPC and stays until the job ends.
// OpenPair returns authenticated, isolated, frame-preserving test endpoints.
// Counters reports busy, capacity and cumulative wire bytes for that test.
// OpenClient checks native consent, binding and network policy and opens a
// separate authenticated test echo at the approved ingress, never the game.
// All operations must honor cancellation and transfer socket ownership.
type AutoAdapter interface {
	Invite(context.Context, PairRequest, string, int) error
	OpenPair(context.Context, PairRequest, string, [2]netip.AddrPort) (AutoLink, error)
	OpenClient(context.Context, AutoPath, fabric.Fence, AutoClient) (AutoLeg, error)
}

type AutoLeg struct {
	Conn          net.Conn
	Peer, Ingress [32]byte
	Profile       string
}

type AutoLink struct {
	// Authenticated identities in initiating order, supplied by the
	// provisioned adapter from the negotiated session, never a request.
	Leaves   [2][32]byte
	Profile  string
	Ends     [2]net.Conn
	Counters func() (busy, capacity, wire uint32)
}

var (
	ErrUnavailable = errors.New("qualification authority unavailable or changed")
	ErrIneligible  = errors.New("ineligible client or path")
	ErrLimited     = errors.New("qualification rate or capacity limit")
	ErrExpired     = errors.New("qualification expired")
	ErrClientLeg   = errors.New("client leg unconfirmed")
	ErrPairLeg     = errors.New("server pair unconfirmed")
)

const maxAutoPaths = 32
const maxConnects = 32

type Auto struct {
	mu         sync.Mutex
	controller *Controller
	routes     map[AutoPath]*autoRoute
	active     map[string]bool
	clients    chan struct{}
	changed    chan struct{}
	next       time.Time
	stopped    bool
	jobs       sync.WaitGroup
}

type autoRoute struct {
	key        AutoPath
	config     AutoConfig
	owner      context.Context
	unwatch    func() bool
	policy     pairPolicy
	epoch      context.Context
	invalidate context.CancelFunc
	cached     *autoEvidence
	flight     *autoFlight
	retry      time.Time
	failures   int
	last       error
}

type autoFlight struct {
	cancel              context.CancelFunc
	done                chan struct{}
	background, started bool
	waiters             int
	result              *autoEvidence
	err                 error
}

type autoEvidence struct {
	policy       pairPolicy
	request      PairRequest
	targets      [2]netip.AddrPort
	first, until time.Time
	metrics      PairMetrics
}

func newAuto(c *Controller) *Auto {
	return &Auto{controller: c, routes: make(map[AutoPath]*autoRoute), active: make(map[string]bool), clients: make(chan struct{}, maxConnects)}
}

func (k AutoPath) request(f fabric.Fence, until time.Time) PairRequest {
	return PairRequest{From: k.From, To: k.To, Profile: k.Profile, Family: k.Family, Fence: f, Bytes: transport.MaxPairBytes, Until: until}
}

// Watch binds a workload to an inventory lifetime. A material local change
// advances Revision. A superseded owner cannot remove a newer registration.
func (a *Auto) Watch(owner context.Context, k AutoPath, cfg AutoConfig) error {
	if a == nil {
		return ErrUnavailable
	}
	now := time.Now()
	r := k.request(fabric.Fence{Generation: 1}, now.Add(time.Second))
	if !r.Valid(now) || cfg.Revision == 0 || cfg.GameKey == [32]byte{} || cfg.Adapter == nil || owner.Err() != nil {
		return ErrIneligible
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped {
		return ErrUnavailable
	}
	var p pairPolicy
	if old := a.routes[k]; old != nil {
		if cfg.Revision <= old.config.Revision {
			return ErrIneligible
		}
		p = old.policy
		old.unwatch()
		old.invalidate()
	} else if len(a.routes) >= maxAutoPaths {
		return ErrLimited
	}
	p.nodes = [2]string{k.From, k.To}
	p.revision, p.family, p.delivery, p.lowData = cfg.Revision, k.Family, r.Workload().Delivery, cfg.LowData
	p.wire, p.quic, p.tls = k.Profile == transport.Wire, k.Profile == transport.Profile("udp"), k.Profile == transport.Profile("tls")
	row := &autoRoute{key: k, config: cfg, policy: p, owner: owner}
	row.epoch, row.invalidate = context.WithCancel(owner)
	a.routes[k] = row
	row.unwatch = context.AfterFunc(owner, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.routes[k] == row {
			delete(a.routes, k)
			row.invalidate()
		}
	})
	if row.ready() {
		a.start(row, true)
	}
	return nil
}

func (r *autoRoute) ready() bool {
	_, err := freezePair(r.policy, time.Now())
	return err == nil && r.epoch.Err() == nil
}

// Called only after mutual TLS, signed reconciliation, DB enrollment and
// offer validation. Never attach ordinary Sync calls as trial participants.
func (a *Auto) observe(report *pb.NodeReport, f fabric.Fence, leaf [32]byte, expires time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped {
		return
	}
	for k, row := range a.routes {
		if report.NodeId != k.From && report.NodeId != k.To {
			continue
		}
		p := row.policy
		if f.Generation < p.fence.Generation || f.Generation == p.fence.Generation && f != p.fence {
			continue
		}
		if f != p.fence {
			p.fence, p.expires, p.leaves = f, expires, [2][32]byte{}
		}
		side := 0
		if report.NodeId == k.To {
			side = 1
		}
		offered := leaf
		if !transport.SupportsRole(report, k.request(f, expires).Workload(), side == 0) {
			offered = [32]byte{}
		}
		p.leaves[side] = offered
		if p == row.policy {
			continue
		}
		row.invalidate()
		row.epoch, row.invalidate = context.WithCancel(row.owner)
		row.policy, row.cached, row.flight = p, nil, nil
		row.last = nil
		if row.ready() {
			a.start(row, true)
		}
	}
}

// There is at most one pending trial per provisioned workload. Active
// participants are disjoint, including across generation replacement.
func (a *Auto) start(row *autoRoute, background bool) *autoFlight {
	ctx, cancel := context.WithTimeout(row.epoch, transport.MaxPairTime)
	f := &autoFlight{cancel: cancel, done: make(chan struct{}), background: background}
	row.flight = f
	p := row.policy
	a.jobs.Add(1)
	go func() {
		defer a.jobs.Done()
		defer cancel()
		err := a.acquire(ctx, row, f)
		var result *autoEvidence
		if err == nil {
			result, err = a.trial(ctx, row.key, row.config, p)
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if f.started {
			delete(a.active, row.key.From)
			delete(a.active, row.key.To)
		}
		if ctx.Err() != nil {
			result, err = nil, ctx.Err()
		}
		if row.flight == f {
			row.flight = nil
			row.cached, row.last = result, err
			if err == nil {
				row.failures, row.retry = 0, time.Time{}
			} else if !errors.Is(err, context.Canceled) {
				row.failures = min(row.failures+1, 4)
				row.retry = time.Now().Add(time.Second << (row.failures - 1))
			}
		}
		f.result, f.err = result, err
		close(f.done)
		a.wake()
	}()
	return f
}

func (a *Auto) wake() {
	if a.changed != nil {
		close(a.changed)
		a.changed = nil
	}
}

func (a *Auto) acquire(ctx context.Context, row *autoRoute, f *autoFlight) error {
	for {
		a.mu.Lock()
		k := row.key
		if a.stopped || ctx.Err() != nil || row.flight != f || a.routes[k] != row {
			a.mu.Unlock()
			return ErrUnavailable
		}
		if a.changed == nil {
			a.changed = make(chan struct{})
		}
		signal := a.changed
		now := time.Now()
		due := row.retry
		if a.next.After(due) {
			due = a.next
		}
		if now.Before(due) {
			a.mu.Unlock()
			timer := time.NewTimer(due.Sub(now))
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			}
			continue
		}
		if len(a.active) < 2*transport.MaxPairs && !a.active[k.From] && !a.active[k.To] {
			a.active[k.From], a.active[k.To], f.started = true, true, true
			a.next = now.Add(100 * time.Millisecond)
			a.mu.Unlock()
			return nil
		}
		a.mu.Unlock()
		select {
		case <-signal:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (a *Auto) close() {
	a.mu.Lock()
	a.stopped = true
	for _, row := range a.routes {
		row.unwatch()
		row.invalidate()
	}
	clear(a.routes)
	a.wake()
	a.mu.Unlock()
	a.jobs.Wait()
}
