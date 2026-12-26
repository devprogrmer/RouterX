package syncer

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/catalog"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/transport"
)

// The authenticated native admission handler supplies one T04 choice and
// the game bound to its approved build. This API never selects a fallback,
// accepts a target for dialing or treats a peer's server offer as client proof.
type AutoClient struct {
	Platform, Mode string
	Peer           [32]byte
	Game           netip.AddrPort
	Proof, Primary []byte
	Offers         []string
	Minimum        uint16
}

type AutoResult struct {
	Path       AutoPath
	Fence      fabric.Fence
	Revision   uint64
	ValidUntil time.Time
	Pair       PairMetrics
	ClientRTT  time.Duration
	Reused     bool
}

func (v AutoClient) eligible(k AutoPath, cfg AutoConfig, now time.Time) bool {
	if len(v.Offers) == 0 || len(v.Offers) > 16 || len(v.Proof) > 384 || len(v.Primary) > 384 {
		return false
	}
	for _, offer := range v.Offers {
		if len(offer) > 64 {
			return false
		}
	}
	if transport.Game(v.Mode, v.Offers, v.Minimum) != transport.Compatible ||
		!catalog.VerifyDelivery(v.Proof, cfg.GameKey[:], v.Peer, v.Mode, now) {
		return false
	}
	fields := strings.Split(string(v.Proof[32:len(v.Proof)-64]), " ")
	if fields[2] != v.Game.String() {
		return false
	}
	if v.Mode == "tls" && (v.Platform == "android" || len(v.Primary) > 0) {
		if !catalog.VerifyDelivery(v.Primary, cfg.GameKey[:], v.Peer, "tcp", now) {
			return false
		}
		primary := strings.Split(string(v.Primary[32:len(v.Primary)-64]), " ")
		if primary[2] != fields[2] || primary[3] != fields[3] ||
			transport.Game("tcp", v.Offers, v.Minimum) != transport.Compatible {
			return false
		}
	}
	switch v.Platform {
	case "windows":
		if v.Mode != "udp" && v.Mode != "adaptive" && v.Mode != "tcp" && v.Mode != "tls" {
			return false
		}
	case "android":
		if v.Mode != "udp" && v.Mode != "tcp" && v.Mode != "tls" {
			return false
		}
	default:
		return false
	}
	stream := v.Mode == "tcp" || v.Mode == "tls"
	delivery := k.request(fabric.Fence{}, time.Time{}).Workload().Delivery
	return stream == (delivery == pb.PairDelivery_PAIR_DELIVERY_STREAM)
}

// Connect qualifies exactly one approved path. Success confers no seat,
// forwarding authority, cached client status or permission to activate.
func (a *Auto) Connect(ctx context.Context, k AutoPath, v AutoClient) (AutoResult, error) {
	var zero AutoResult
	if a == nil {
		return zero, ErrUnavailable
	}
	if ctx.Err() != nil {
		return zero, ctx.Err()
	}
	select {
	case a.clients <- struct{}{}:
		defer func() { <-a.clients }()
	default:
		return zero, ErrLimited
	}
	a.mu.Lock()
	row := a.routes[k]
	if a.stopped || row == nil {
		a.mu.Unlock()
		return zero, ErrUnavailable
	}
	epoch, cfg := row.epoch, row.config
	a.jobs.Add(1)
	a.mu.Unlock()
	defer a.jobs.Done()
	if !v.eligible(k, cfg, time.Now()) {
		return zero, ErrIneligible
	}
	v.Offers = append([]string(nil), v.Offers...)
	v.Proof = bytes.Clone(v.Proof)
	v.Primary = bytes.Clone(v.Primary)
	life, cancel := context.WithTimeout(ctx, transport.MaxPairTime)
	defer cancel()
	detach := context.AfterFunc(epoch, cancel)
	defer detach()
	evidence, reused, err := a.obtain(life, row, epoch)
	if err != nil {
		if epoch.Err() != nil {
			return zero, ErrUnavailable
		}
		return zero, err
	}
	current := func() bool {
		return life.Err() == nil && epoch.Err() == nil && time.Now().Before(evidence.until)
	}
	check := func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if epoch.Err() != nil {
			return ErrUnavailable
		}
		if !time.Now().Before(evidence.until) {
			return ErrExpired
		}
		if !v.eligible(k, cfg, time.Now()) {
			return ErrIneligible
		}
		bounded, stop := context.WithTimeout(life, 2*time.Second)
		defer stop()
		if a.controller.checkPair(bounded, evidence.request, evidence.targets, evidence.policy.leaves, current) != nil {
			return ErrUnavailable
		}
		return nil
	}
	if err = check(); err != nil {
		return zero, err
	}
	expiry, _ := strconv.ParseInt(strings.Split(string(v.Proof[32:len(v.Proof)-64]), " ")[3], 10, 64)
	until := time.Unix(expiry, 0)
	if evidence.until.Before(until) {
		until = evidence.until
	}
	deadline := time.Now().Add(2 * time.Second)
	if until.Before(deadline) {
		deadline = until
	}
	probe, stop := context.WithDeadline(life, deadline)
	defer stop()
	rtt, err := clientEcho(probe, cfg.Adapter, k, evidence.policy, v)
	if ctx.Err() != nil {
		return zero, ctx.Err()
	}
	if epoch.Err() != nil {
		return zero, ErrUnavailable
	}
	if !time.Now().Before(until) {
		return zero, ErrExpired
	}
	if err != nil {
		return zero, err
	}
	if err = check(); err != nil {
		return zero, err
	}
	if !current() || !time.Now().Before(until) {
		return zero, ErrExpired
	}
	metrics := evidence.metrics
	metrics.Age = time.Since(evidence.first)
	return AutoResult{k, evidence.request.Fence, cfg.Revision, until, metrics, rtt, reused}, nil
}

func clientEcho(ctx context.Context, adapter AutoAdapter, k AutoPath, p pairPolicy, v AutoClient) (time.Duration, error) {
	leg, err := adapter.OpenClient(ctx, k, p.fence, v)
	conn := leg.Conn
	if conn == nil {
		return 0, ErrClientLeg
	}
	closeLeg := sync.OnceFunc(func() { conn.Close() })
	defer closeLeg()
	if err != nil || leg.Peer != v.Peer || leg.Ingress != p.leaves[0] || leg.Profile != transport.Profile(v.Mode) {
		return 0, ErrClientLeg
	}
	deadline, _ := ctx.Deadline()
	if conn.SetDeadline(deadline) != nil {
		return 0, ErrClientLeg
	}
	stop := context.AfterFunc(ctx, closeLeg)
	defer stop()
	challenge := make([]byte, messageSize)
	rand.Read(challenge)
	lane := autoLane(conn, v.Mode == "tcp" || v.Mode == "tls")
	start := time.Now()
	if lane.send(challenge) != nil {
		return 0, ErrClientLeg
	}
	reply, err := lane.receive(ctx)
	if err != nil || ctx.Err() != nil || !bytes.Equal(challenge, reply) {
		return 0, ErrClientLeg
	}
	return time.Since(start), nil
}

func (a *Auto) obtain(ctx context.Context, row *autoRoute, epoch context.Context) (*autoEvidence, bool, error) {
	a.mu.Lock()
	if a.stopped || row.epoch != epoch || epoch.Err() != nil {
		a.mu.Unlock()
		return nil, false, ErrUnavailable
	}
	if !row.policy.expires.IsZero() && !time.Now().Before(row.policy.expires) {
		a.mu.Unlock()
		return nil, false, ErrExpired
	}
	if !row.ready() {
		a.mu.Unlock()
		return nil, false, ErrIneligible
	}
	now := time.Now()
	if e := row.cached; e != nil && now.Before(e.until) {
		a.mu.Unlock()
		return e, true, nil
	}
	if now.Before(row.retry) {
		err := errors.Join(ErrLimited, row.last)
		a.mu.Unlock()
		return nil, false, err
	}
	f := row.flight
	if f == nil {
		f = a.start(row, false)
	}
	f.waiters++
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		f.waiters--
		if f.waiters == 0 && !f.background && row.flight == f {
			f.cancel()
			row.flight = nil
		}
	}()
	select {
	case <-f.done:
		return f.result, false, f.err
	case <-ctx.Done():
		return nil, false, ctx.Err()
	}
}
