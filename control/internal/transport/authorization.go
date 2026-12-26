package transport

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net/netip"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

// PairRequest deliberately has no host, address, port, job ID or role override.
type PairRequest struct {
	From, To string
	Fence    fabric.Fence
	Profile  string
	Family   uint32
	Bytes    uint32
	Until    time.Time
}

const (
	MaxPairBytes = 64 << 10
	MaxPairTime  = 15 * time.Second
	MaxPairs     = 4
)

var ErrPair = errors.New("pair authorization denied")

func (r PairRequest) Valid(now time.Time) bool {
	return r.From != r.To && len(r.From) > 0 && len(r.To) > 0 && len(r.From) <= 63 && len(r.To) <= 63 &&
		pairDelivery(r.Profile) != 0 && (r.Family == 4 || r.Family == 6) && r.Fence.Generation != 0 &&
		r.Bytes > 0 && r.Bytes <= MaxPairBytes && r.Until.After(now) && !r.Until.After(now.Add(MaxPairTime))
}

func (r PairRequest) Workload() *pb.PairWorkload {
	return &pb.PairWorkload{Profile: r.Profile, MinimumVersion: Version, AddressFamily: r.Family,
		Delivery: pairDelivery(r.Profile)}
}

// Only exact pair contracts qualify. Game profiles alone grant no peer role.
func pairDelivery(profile string) pb.PairDelivery {
	switch profile {
	case Wire, "quic-datagram/1":
		return pb.PairDelivery_PAIR_DELIVERY_DATAGRAM
	case "tls-stream/1":
		return pb.PairDelivery_PAIR_DELIVERY_STREAM
	default:
		return 0
	}
}

// ResolvePair only establishes the signed scope. The controller must also check
// live enrollment, authenticated reports and budget before releasing targets.
func ResolvePair(root ed25519.PublicKey, raw []byte, r PairRequest, now time.Time) (fabric.Snapshot, [2]netip.AddrPort, error) {
	var s fabric.Snapshot
	var empty [2]netip.AddrPort
	if !r.Valid(now) || len(raw) <= ed25519.SignatureSize || len(raw) > 1<<20 ||
		json.Unmarshal(raw[:len(raw)-ed25519.SignatureSize], &s) != nil || !s.Enrolled {
		return fabric.Snapshot{}, empty, ErrPair
	}
	var leases [2][]fabric.WireLease
	for i, id := range [2]string{r.From, r.To} {
		for _, node := range s.Nodes {
			if node.ID != id || node.State != "active" || node.Role != [2]string{"ingress", "egress"}[i] {
				continue
			}
			plan, err := fabric.Reconcile(root, raw, id, node.PublicKey, r.Fence, nil, now)
			if err != nil || plan.Next != r.Fence {
				return fabric.Snapshot{}, empty, ErrPair
			}
			leases[i] = fabric.AssignedLeases(plan.Wire)
			break
		}
	}
	// Managed pools may contain several signed peers. Never select by position.
	for _, a := range leases[0] {
		for _, b := range leases[1] {
			if a.Ingress && !b.Ingress && a.PeerKey == b.LocalKey && b.PeerKey == a.LocalKey &&
				a.Remote == b.Local && b.Remote == a.Local && a.Underlay != b.Underlay &&
				a.Underlay.Addr().Is6() == (r.Family == 6) && b.Underlay.Addr().Is6() == (r.Family == 6) &&
				!r.Until.After(time.Unix(a.Expires, 0)) && !r.Until.After(time.Unix(b.Expires, 0)) {
				return s, [2]netip.AddrPort{b.Underlay, a.Underlay}, nil
			}
		}
	}
	return fabric.Snapshot{}, empty, ErrPair
}
