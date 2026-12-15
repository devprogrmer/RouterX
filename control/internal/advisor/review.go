package advisor

// Review contains fixed codes for the operator. The model never chooses
// these values and they cannot trigger commands, grants or topology changes.
type Review struct {
	Path string
	Reason string
}

func unusable(s Sample) bool {
	return s.Drift || s.LoadPct >= 95 || s.LossPermille >= 300
}

type term struct {
	name string
	points int
}

// Keep the explanation and the actual cost calculation in lockstep.
func terms(s Sample) [7]term {
	return [7]term{
		{"median", int(s.MedianMS)},
		{"tail", int(s.TailMS)/2},
		{"jitter", int(s.JitterMS)*2},
		{"loss", int(s.LossPermille)},
		{"capacity", int(s.LoadPct)*2},
		{"failures", int(s.RecentFailures)*50},
		{"incidents", int(s.Incidents)*5},
	}
}

// Explain identifies the largest adverse score difference, not a causal
// diagnosis. Hard exclusions take precedence over the weighted score.
func Explain(w Window) (Review, error) {
	a, ok := cost(w.Primary)
	b, valid := cost(w.Reserve)
	if !ok || !valid {
		return Review{}, Invalid
	}
	if unusable(w.Primary) && unusable(w.Reserve) {
		return Review{"both","unavailable"}, nil
	}
	if a-b<25 && b-a<25 {
		return Review{"neither","stable"}, nil
	}
	path, worse, better := "primary", w.Primary, w.Reserve
	if b>a {
		path, worse, better = "reserve", w.Reserve, w.Primary
	}
	if worse.Drift {
		return Review{path,"drift"}, nil
	}
	if worse.LossPermille >= 300 {
		return Review{path,"severe_loss"}, nil
	}
	if worse.LoadPct >= 95 {
		return Review{path,"saturated"}, nil
	}
	other := terms(better)
	max, reason := 0, ""
	for i, t := range terms(worse) {
		if diff:=t.points-other[i].points;diff>max {
			max, reason = diff, t.name
		}
	}
	return Review{path,reason}, nil
}
