package fabric

// LinkReport is an observation of one applied assignment. The signed digest
// binds it to a topology without sending keys, addresses or traffic counters.
type LinkReport struct {
	Node string
	Generation uint64
	Digest string
	Observed int64
	Link string
}

func (r LinkReport) ValidFor(wire bool) bool {
	if !wire {
		return r.Link=="unassigned" || r.Link=="unexpected"
	}
	switch r.Link {
	case "absent","mismatch","pending","recent","quiet":
		return true
	}
	return false
}
