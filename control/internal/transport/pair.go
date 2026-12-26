package transport

import pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"

// WireInventory describes adapter support, independent of enrollment and reachability.
func WireInventory() []*pb.PairCapability {
	return []*pb.PairCapability{
		{Profile: Wire, AddressFamily: 4, Delivery: pb.PairDelivery_PAIR_DELIVERY_DATAGRAM, CanInitiate: true, CanRespond: true},
		{Profile: Wire, AddressFamily: 6, Delivery: pb.PairDelivery_PAIR_DELIVERY_DATAGRAM, CanInitiate: true, CanRespond: true},
	}
}

type pairKey struct {
	profile  string
	family   uint32
	delivery pb.PairDelivery
}

// CheckInventory checks one bounded offer. A future token is syntactically
// valid, but cannot substitute for a supported version in MatchPair.
func CheckInventory(rows []*pb.PairCapability) Result {
	if len(rows) == 0 {
		return Missing
	}
	if len(rows) > 16 {
		return Malformed
	}
	seen := make(map[pairKey]bool, len(rows))
	for _, row := range rows {
		if row == nil || (!row.CanInitiate && !row.CanRespond) || !validProfileToken(row.Profile) {
			return Malformed
		}
		key := pairKey{row.Profile, row.AddressFamily, row.Delivery}
		if seen[key] {
			return Malformed
		}
		seen[key] = true
		if len(row.ProtoReflect().GetUnknown()) != 0 ||
			(row.AddressFamily != 4 && row.AddressFamily != 6) ||
			(row.Delivery != pb.PairDelivery_PAIR_DELIVERY_DATAGRAM && row.Delivery != pb.PairDelivery_PAIR_DELIVERY_STREAM) {
			return Unsupported
		}
	}
	return Compatible
}

// MatchPair checks authenticated reports in initiating order. Compatibility
// only identifies a preflight candidate. It cannot authorize a new link.
func MatchPair(from, to *pb.NodeReport, w *pb.PairWorkload) Result {
	if from.GetNodeId() == "" || to.GetNodeId() == "" || w == nil {
		return Missing
	}
	if from.NodeId == to.NodeId || w.MinimumVersion == 0 || !validProfileToken(w.Profile) {
		return Malformed
	}
	if w.MinimumVersion > Version {
		return Downgrade
	}
	if len(w.ProtoReflect().GetUnknown()) != 0 || w.Profile != Wire ||
		w.Delivery != pb.PairDelivery_PAIR_DELIVERY_DATAGRAM || (w.AddressFamily != 4 && w.AddressFamily != 6) {
		return Unsupported
	}
	for i, peer := range []*pb.NodeReport{from, to} {
		if r := matchRole(peer, w, i == 0); r != Compatible {
			return r
		}
	}
	return Compatible
}

// SupportsRole checks one authenticated offer before occupying a waiting slot.
func SupportsRole(peer *pb.NodeReport, w *pb.PairWorkload, initiate bool) bool {
	return peer != nil && w != nil && matchRole(peer, w, initiate) == Compatible
}

func matchRole(peer *pb.NodeReport, w *pb.PairWorkload, initiate bool) Result {
	if r := CheckInventory(peer.PairCapabilities); r != Compatible {
		return r
	}
	if r := Fabric(peer.Capabilities, true, w.AddressFamily == 6); r != Compatible {
		return r
	}
	for _, row := range peer.PairCapabilities {
		if row.Profile == w.Profile && row.AddressFamily == w.AddressFamily && row.Delivery == w.Delivery &&
			((initiate && row.CanInitiate) || (!initiate && row.CanRespond)) {
			return Compatible
		}
	}
	return Unsupported
}
