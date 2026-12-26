package syncer

import (
	"context"
	"errors"
	"net/netip"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/transport"
)

// A single forwarding owner serializes health events, delivery and Close.
// Each profile owns a separate PAIR6 slot. Operator reviews have no handle
// to this selector. The exit adapter, never a review, attests the mapping.
type pairBinding struct {
	session [16]byte
	egress  netip.AddrPort
}

type warmPair struct {
	q    *qualification
	link *activePair
}

type pairSession struct {
	paths   []warmPair
	current int
	pin     pairBinding
	binding func(*activePair) pairBinding
	hold    time.Time
	wins    int
}

type pathLoss struct {
	profile string
	udp     bool
}

type pairEvent string

const (
	heldPair      pairEvent = "unchanged"
	switchedPair  pairEvent = "switched"
	reconnectPair pairEvent = "reconnect required"
	pairHold                = 2 * time.Second
)

func startPairSession(ctx context.Context, binding func(*activePair) pairBinding, candidates ...*qualification) (*pairSession, error) {
	if len(candidates) == 0 || len(candidates) > maxProfiles || candidates[0] == nil {
		return nil, transport.ErrPair
	}
	base := candidates[0]
	rows := make([]pairTrial, 0, len(candidates))
	for _, q := range candidates {
		if q == nil || q.authority == nil || q.plan != base.plan ||
			q.authority.controller != base.authority.controller || q.inventory.build != base.inventory.build ||
			q.assignment.Targets != base.assignment.Targets {
			return nil, transport.ErrPair
		}
		rows = append(rows, q.row)
	}
	d := base.plan.decide(base.inventory.policy, time.Now(), rows...)
	s := &pairSession{binding: binding, current: -1}
	for _, row := range d.Rows {
		if row.Cost == nil { continue }
		for _, q := range candidates {
			if q.row.request.Profile != row.Profile { continue }
			link, err := q.activateSlot(ctx, true)
			if err == nil { s.paths = append(s.paths, warmPair{q, link}) }
		}
	}
	for i, path := range s.paths {
		if path.ready(ctx, pathLoss{}, true) {
			s.current = i
			if binding != nil { s.pin = binding(path.link) }
			return s, nil
		}
	}
	return nil, errors.Join(transport.ErrPair, s.Close())
}

// A live lease can outlast the test window. Promotion cannot. Recheck
// ownership and the signed publication after actual two-way delivery.
func (p warmPair) ready(ctx context.Context, loss pathLoss, promote bool) bool {
	q := p.q
	profile := q.row.request.Profile
	if profile == loss.profile || (loss.udp && (profile == transport.Wire || profile == transport.Profile("udp"))) {
		return false
	}
	return p.live(ctx, promote) && p.link.probe(ctx) == nil &&
		q.authorized(ctx, promote) == nil && p.live(ctx, promote)
}

func (p warmPair) live(ctx context.Context, promote bool) bool {
	q := p.q
	select {
	case <-q.inventory.revoked:
		return false
	default:
	}
	return ctx.Err() == nil && q.authority.active.Load() == p.link &&
		time.Now().Unix() < q.assignment.LeaseUntil && q.authority.current() == q.inventory &&
		(!promote || q.eligible(ctx))
}

func (s *pairSession) continuous(ctx context.Context, p warmPair) bool {
	return s.binding != nil && s.pin.session != [16]byte{} && s.pin.egress.IsValid() &&
		s.pin.egress.Port() != 0 && !s.pin.egress.Addr().IsUnspecified() && s.binding(p.link) == s.pin && p.live(ctx, true)
}

// Called on trusted health rounds, never per packet. Hard failure bypasses
// the preference hold. A flapping primary must win three fresh round trips
// after the hold. A terminal decision cannot resurrect a stopped session.
func (s *pairSession) update(parent context.Context, loss pathLoss) pairEvent {
	if s.current < 0 { return reconnectPair }
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	incumbent := s.paths[s.current]
	if incumbent.ready(ctx, loss, false) {
		// A responding endpoint is insufficient if an established mapping
		// drifted. Do not silently adopt the new identity as the baseline.
		if (s.binding != nil && s.binding(incumbent.link) != s.pin) || !incumbent.live(ctx, false) {
			_ = s.Close()
			return reconnectPair
		}
		if s.current == 0 || time.Now().Before(s.hold) { return heldPair }
		primary := s.paths[0]
		if !primary.ready(ctx, loss, true) || !s.continuous(ctx, primary) {
			s.wins = 0
			return heldPair
		}
		s.wins++
		if s.wins < 3 { return heldPair }
		s.current, s.wins = 0, 0
		return switchedPair
	}
	s.wins = 0
	for i, path := range s.paths {
		if i == s.current || (i == 0 && time.Now().Before(s.hold)) { continue }
		if path.ready(ctx, loss, true) && s.continuous(ctx, path) {
			s.current = i
			s.hold = time.Now().Add(pairHold)
			return switchedPair
		}
	}
	_ = s.Close()
	return reconnectPair
}

func (s *pairSession) Close() error {
	s.current = -1
	var err error
	for _, p := range s.paths { err = errors.Join(err, p.link.Close()) }
	return err
}
