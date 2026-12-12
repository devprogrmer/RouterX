// Package advisor recommends bounded relative weights for a pre-authorized
// path pair. It has no topology, signing, network management or shell rights.
package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"
)

type Sample struct {
	MedianMS, TailMS, JitterMS, LossPermille, LoadPct uint16
	Samples, RecentFailures, Incidents                uint16
	Transport                                         uint8
	Drift                                             bool
}

type Window struct {
	End              int64
	Primary, Reserve Sample
}

type Provider interface {
	Recommend(context.Context, Window) ([]byte, error)
}

type Action struct {
	Delta      int
	Confidence int
	Source     string
}

var Invalid = errors.New("invalid or stale path observations")

func cost(s Sample) (int, bool) {
	if s.Samples < 30 || s.TailMS < s.MedianMS || s.TailMS > 10000 || s.JitterMS > 10000 ||
		s.LossPermille > 1000 || s.LoadPct > 100 || s.Transport == 0 || s.Transport > 5 {
		return 0, false
	}
	c := int(s.MedianMS) + int(s.TailMS)/2 + int(s.JitterMS)*2 + int(s.LossPermille) +
		int(s.LoadPct)*2 + int(s.RecentFailures)*50 + int(s.Incidents)*5
	if s.Drift || s.LoadPct >= 95 || s.LossPermille >= 300 {
		c = 1 << 28
	}
	return c, true
}

func Evaluate(ctx context.Context, p Provider, w Window, now time.Time) (Action, error) {
	a, ok := cost(w.Primary)
	b, other := cost(w.Reserve)
	if !ok || !other || w.End > now.Unix() || w.End < now.Unix()-30 {
		return Action{}, Invalid
	}
	// Keep the current split inside a dead band. Unusable paths must still
	// be excluded by the data plane independently of any weight.
	if a-b < 25 && b-a < 25 {
		return Action{Source: "hold"}, nil
	}
	sign := 1
	if b < a {
		sign = -1
	}
	fallback := Action{sign * 3, 100, "deterministic"}
	if p == nil {
		return fallback, nil
	}
	deadline, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	data, err := p.Recommend(deadline, w)
	if err != nil || deadline.Err() != nil || len(data) > 256 {
		return fallback, nil
	}
	var r struct {
		Delta      int `json:"delta"`
		Confidence int `json:"confidence"`
	}
	if json.Unmarshal(data, &r) != nil || r.Confidence < 85 || r.Confidence > 100 ||
		r.Delta < -5 || r.Delta > 5 || sign*r.Delta <= 0 {
		return fallback, nil
	}
	// Enforce the advertised schema, including unique keys and their order.
	canonical, _ := json.Marshal(r)
	var compact bytes.Buffer
	if json.Compact(&compact, data) != nil || !bytes.Equal(compact.Bytes(), canonical) {
		return fallback, nil
	}
	return Action{r.Delta, r.Confidence, "model"}, nil
}
