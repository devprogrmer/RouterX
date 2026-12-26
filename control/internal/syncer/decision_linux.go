package syncer

import (
	"cmp"
	"context"
	"crypto/sha256"
	"slices"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/transport"
)

// Pair policy v1 is a value snapshot owned by the controller. No maps,
// protobuf pointers, operator-supplied scores or per-carrier thresholds.
const (
	pairRounds = 128
	minReturns = 100
	maxAge = 10 * time.Second
	maxTailUS = 250_000
	maxProfiles = 3
)

type pairPolicy struct {
	nodes [2]string
	leaves [2][32]byte
	fence fabric.Fence
	revision uint64
	family uint32
	delivery pb.PairDelivery
	wire, quic, tls, lowData bool
	expires time.Time
}

func (p pairPolicy) allows(profile string) bool {
	switch profile {
	case transport.Wire:
		return p.wire
	case transport.Profile("udp"):
		return p.quic
	case transport.Profile("tls"):
		return p.tls
	}
	return false
}

type pairPlan struct {
	policy pairPolicy
	start time.Time
}

func freezePair(p pairPolicy, now time.Time) (pairPlan, error) {
	if now.IsZero() || !now.Before(p.expires) || p.revision == 0 ||
		p.nodes[0] == "" || p.nodes[1] == "" || p.nodes[0] == p.nodes[1] ||
		p.leaves[0] == [32]byte{} || p.leaves[1] == [32]byte{} || p.leaves[0] == p.leaves[1] ||
		p.fence.Generation == 0 || p.fence.Digest == [32]byte{} ||
		(p.family != 4 && p.family != 6) ||
		(p.delivery != pb.PairDelivery_PAIR_DELIVERY_DATAGRAM && p.delivery != pb.PairDelivery_PAIR_DELIVERY_STREAM) {
		return pairPlan{}, transport.ErrPair
	}
	return pairPlan{p, now}, nil
}

// One slot per unique sequence in send order. A zero in the attempted
// prefix means loss. Unattempted slots never become zero-latency samples.
// Bytes cover the measured window only, excluding setup and PAIR3 frames.
type pairWindow struct {
	job string
	first, last time.Time
	attempts int
	rttUS [pairRounds]uint32
	busy, capacity uint32
	payloadBytes, wireBytes uint32
}

type pairTrial struct {
	request PairRequest
	leaves [2][32]byte
	revision uint64
	result pairResult
	window pairWindow
	job string
}

// Run the existing compatibility check and consume only this job's trusted
// measurement source. No network collector or destination is installed here.
// Snapshot participants before Finish rechecks authority and clears them.
func (plan pairPlan) compareTrial(j PairJob, open func(context.Context) ([2]pairLane,error),
	measure func(context.Context) pairWindow) (pairTrial, error) {
	if j.state == nil || open == nil {
		return pairTrial{}, transport.ErrPair
	}
	defer j.Cancel()
	s := j.state
	s.mu.Lock()
	if !s.started || s.closed || !plan.start.Before(s.request.Until) {
		s.mu.Unlock()
		return pairTrial{}, transport.ErrPair
	}
	row := pairTrial{request:s.request, job:s.id, revision:plan.policy.revision}
	for i, peer := range s.peers {
		row.leaves[i] = sha256.Sum256(peer.leaf.Raw)
	}
	s.mu.Unlock()
	now := time.Now()
	if plan.start.IsZero() || now.Before(plan.start) || !now.Before(plan.policy.expires) ||
		plan.binding(row) != "" || row.request.Until.After(plan.policy.expires) {
		return pairTrial{}, transport.ErrPair
	}
	result, err := j.compare(open)
	row.result = result
	if err == nil && result.Payload == "complete" && measure != nil {
		// Pre-debit the entire remaining measurement allowance. Never mint
		// an additional budget on top of PAIR3 setup and message debits.
		s.mu.Lock()
		allowance := s.left
		s.mu.Unlock()
		if allowance < (pairRounds+minReturns)*messageSize {
			return pairTrial{}, transport.ErrPair
		}
		if _, err := j.Reserve(allowance); err != nil {
			return pairTrial{}, err
		}
		row.window = measure(s.ctx)
		if row.window.job != row.job || row.window.wireBytes > allowance ||
			row.window.first.Before(now) || row.window.last.After(time.Now()) {
			return pairTrial{}, transport.ErrPair
		}
	}
	if err := j.Finish(); err != nil {
		return pairTrial{}, err
	}
	return row,nil
}

// PairMetrics contains observed units. Score components are microsecond
// equivalents, not predicted latency. Confidence is evidence support, not
// a statistical probability of future success.
type PairMetrics struct {
	MedianUS, P95US, P99US, JitterUS uint64
	Returns, Lost, LongestBurst int
	HeadroomPermille, OverheadPermille uint64
	SupportPermille int
	Age time.Duration
}

type PairCost struct {
	Delay, Variation, Loss, Burst, Load, Overhead uint64
}

func (c PairCost) Total() uint64 {
	return c.Delay + c.Variation + c.Loss + c.Burst + c.Load + c.Overhead
}

type PairAssessment struct {
	Profile, Reason string
	Metrics PairMetrics
	Cost *PairCost // nil for every rejected or inconclusive candidate
}

type PairDecision struct {
	Recommended, Reason string
	Rows []PairAssessment
}

func (plan pairPlan) binding(row pairTrial) string {
	p, r := plan.policy, row.request
	switch {
	case [2]string{r.From,r.To} != p.nodes || row.leaves != p.leaves:
		return "identity mismatch"
	case row.revision != p.revision || !p.allows(r.Profile):
		return "policy denied"
	case r.Fence != p.fence:
		return "assignment changed"
	case r.Family != p.family || r.Workload().Delivery != p.delivery:
		return "incompatible workload"
	}
	return ""
}

func (plan pairPlan) gate(row pairTrial, now time.Time) (PairMetrics,string) {
	var m PairMetrics
	p, r, w, a := plan.policy, row.request, row.window, row.result
	if reason := plan.binding(row); reason != "" {
		return m,reason
	}
	switch {
	case !now.Before(r.Until) || r.Until.After(p.expires):
		return m,"job expired"
	case !a.Handshake:
		return m,"handshake failed"
	case a.Delivered[0] <= 0:
		return m,"missing forward delivery"
	case a.Delivered[1] <= 0:
		return m,"missing return delivery"
	case a.Timeout || a.Payload != "complete" || a.Delivered != [2]int{samples,samples}:
		return m,"incomplete compatibility check"
	case w.attempts == 0:
		return m,"insufficient attempts"
	case row.job == "" || row.job != w.job:
		return m,"unbound measurements"
	case w.attempts < 0 || w.attempts > pairRounds:
		return m,"invalid attempt count"
	case w.attempts < pairRounds:
		return m,"insufficient attempts"
	case w.first.Before(plan.start) || w.last.Before(w.first) || w.last.After(now) || now.Sub(w.first) > maxAge:
		return m,"stale or invalid window"
	case w.capacity == 0 || w.payloadBytes == 0 || w.wireBytes == 0:
		return m,"missing counters"
	case w.busy > w.capacity || w.wireBytes < w.payloadBytes || w.wireBytes > r.Bytes || r.Bytes > transport.MaxPairBytes:
		return m,"invalid counters"
	}
	m.Age = now.Sub(w.first)
	load := uint64(w.busy)*1000/uint64(w.capacity)
	m.HeadroomPermille = 1000-load
	extra, payload := uint64(w.wireBytes-w.payloadBytes), uint64(w.payloadBytes)
	m.OverheadPermille = (extra*1000+payload-1)/payload
	if load >= 950 {
		return m,"capacity exhausted"
	}
	if p.lowData && extra*4 > payload {
		return m,"data budget exceeded"
	}

	var ordered [pairRounds]uint32
	var prev uint32
	var delta uint64
	burst := 0
	for _, us := range w.rttUS {
		if us == 0 {
			m.Lost++
			burst++
			m.LongestBurst = max(m.LongestBurst,burst)
			continue
		}
		if prev != 0 {
			delta += uint64(max(prev,us)-min(prev,us))
		}
		prev, burst = us, 0
		ordered[m.Returns] = us
		m.Returns++
	}
	if m.Returns == 0 {
		return m,"missing return delivery"
	}
	m.SupportPermille = m.Returns*1000/pairRounds
	if m.Returns < minReturns {
		return m,"insufficient returns"
	}
	// Every forward attempt contributes one message and each reply one more.
	if payload != uint64((pairRounds+m.Returns)*messageSize) {
		return m,"inconsistent payload accounting"
	}
	m.JitterUS = delta/uint64(m.Returns-1)
	slices.Sort(ordered[:m.Returns])
	nearest := func(p int) uint64 { return uint64(ordered[(m.Returns*p+99)/100-1]) }
	m.MedianUS, m.P95US, m.P99US = nearest(50), nearest(95), nearest(99)
	if m.P99US > maxTailUS {
		return m,"tail budget exceeded"
	}
	return m,"eligible"
}

// Match src/routing.rs Candidate::cost units. Scale percentages for the
// 128-slot window. The return floor is stricter than its 30% loss cutoff.
func pairCost(m PairMetrics) *PairCost {
	return &PairCost{
		Delay:(5*m.MedianUS+3*m.P95US+2*m.P99US)/10,
		Variation:2*m.JitterUS,
		Loss:uint64(m.Lost)*700_000/pairRounds,
		Burst:uint64(m.LongestBurst)*5000,
		Load:(max(300,m.HeadroomPermille)-m.HeadroomPermille)*50,
		Overhead:m.OverheadPermille*5,
	}
}

func compareAssessment(a,b PairAssessment) int {
	if a.Cost == nil || b.Cost == nil {
		if a.Cost != nil { return -1 }
		if b.Cost != nil { return 1 }
		return cmp.Compare(a.Profile,b.Profile)
	}
	return cmp.Or(cmp.Compare(a.Cost.Total(),b.Cost.Total()),
		cmp.Compare(b.Metrics.SupportPermille,a.Metrics.SupportPermille),
		cmp.Compare(a.Metrics.Age,b.Metrics.Age),
		cmp.Compare(a.Profile,b.Profile))
}

// Decide only on trusted controller inputs. Advice carries no activation
// token or endpoint. Current authority can veto, never retune, a frozen plan.
func (plan pairPlan) decide(current pairPolicy, now time.Time, trials ...pairTrial) PairDecision {
	if plan.start.IsZero() || current != plan.policy || now.Before(plan.start) || !now.Before(current.expires) {
		return PairDecision{Reason:"policy changed or expired"}
	}
	if len(trials) == 0 || len(trials) > maxProfiles {
		return PairDecision{Reason:"invalid candidate count"}
	}
	for i,t := range trials {
		for _,other := range trials[:i] {
			if t.request.Profile == other.request.Profile || t.job == other.job {
				return PairDecision{Reason:"ambiguous evidence"}
			}
		}
	}
	out := PairDecision{Reason:"inconclusive"}
	for _,t := range trials {
		m, reason := plan.gate(t,now)
		out.Rows = append(out.Rows,PairAssessment{Profile:t.request.Profile,Reason:reason,Metrics:m})
	}
	for i := range out.Rows {
		a := &out.Rows[i]
		if a.Reason == "eligible" {
			a.Cost = pairCost(a.Metrics)
		}
	}
	slices.SortFunc(out.Rows,compareAssessment)
	first := out.Rows[0]
	if first.Cost == nil { return out }
	out.Recommended, out.Reason = first.Profile,"only eligible profile"
	if len(out.Rows) > 1 && out.Rows[1].Cost != nil {
		second := out.Rows[1]
		switch {
		case first.Cost.Total() != second.Cost.Total(): out.Reason = "lower gaming cost"
		case first.Metrics.SupportPermille != second.Metrics.SupportPermille: out.Reason = "more measured returns"
		case first.Metrics.Age != second.Metrics.Age: out.Reason = "fresher evidence"
		default: out.Reason = "profile order"
		}
	}
	return out
}
