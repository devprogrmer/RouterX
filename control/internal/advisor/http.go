package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
    "sync/atomic"
	"time"
)

type model struct {
    retryAfter atomic.Int64
	kind, endpoint, name, key string
	client                    *http.Client
}

var denied = errors.New("provider unavailable")
var modelName = regexp.MustCompile("^[A-Za-z0-9._:-]{1,100}$")

// The operator supplies a full endpoint, outside the recommendation request.
// Only loopback local inference can use cleartext. Redirects are forbidden.
func New(kind, endpoint, name, key string, optIn bool) (Provider, error) {
	if kind == "off" || kind == "" {
		return nil, nil
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Hostname() == "" || !modelName.MatchString(name) {
		return nil, denied
	}
	switch kind {
	case "local":
        key=""
		if (u.Scheme != "http" && u.Scheme != "https") || (u.Hostname() != "127.0.0.1" && u.Hostname() != "::1") {
			return nil, denied
		}
	case "openai", "anthropic", "gemini":
		if !optIn || key == "" || u.Scheme != "https" {
			return nil, denied
		}
	default:
		return nil, denied
	}
	return &model{kind:kind, endpoint:endpoint, name:name, key:key, client:&http.Client{Timeout: 1500 * time.Millisecond,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (m *model) Recommend(ctx context.Context, w Window) ([]byte, error) {
	if time.Now().UnixNano()<m.retryAfter.Load() { return nil,denied }
    // Never disclose cohort sizes, votes or exact observation times.
    metrics, _ := json.Marshal(struct{Primary, Reserve Sample}{w.Primary,w.Reserve})
	prompt := "Compare two game paths. Respond only with JSON in this order: {\"delta\":3,\"confidence\":90}. Delta is a signed integer -5..5 percentage points for Primary, negative favors Reserve. Confidence is an integer 0..100. Prefer low loss, low jitter, low load, no drift and fewer failures. " + string(metrics)
	type obj = map[string]any
	input := obj{"model": m.name, "messages": []obj{{"role": "user", "content": prompt}}}
	if m.kind == "anthropic" {
		input["max_tokens"] = 96
	}
	if m.kind == "gemini" {
		input = obj{"contents": []obj{{"parts": []obj{{"text": prompt}}}}, "generationConfig": obj{"responseMimeType": "application/json"}}
	}
	body, _ := json.Marshal(input)
	req, err := http.NewRequestWithContext(ctx, "POST", m.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, denied
	}
	req.Header.Set("Content-Type", "application/json")
	switch m.kind {
	case "anthropic":
		req.Header.Set("x-api-key", m.key)
		req.Header.Set("anthropic-version", "2023-06-01")
	case "gemini":
		req.Header.Set("x-goog-api-key", m.key)
	default:
		if m.key != "" {
			req.Header.Set("Authorization", "Bearer "+m.key)
		}
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, denied
	}
	defer resp.Body.Close()
	if resp.StatusCode==http.StatusTooManyRequests { m.retryAfter.Store(time.Now().Add(time.Minute).UnixNano()) }
    if resp.StatusCode != 200 {
		return nil, denied
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16385))
	if err != nil || len(data) > 16384 {
		return nil, denied
	}
	return envelope(m.kind,data)
}
