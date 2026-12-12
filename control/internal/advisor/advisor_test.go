package advisor

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fixture string

func (f fixture) Recommend(ctx context.Context, _ Window) ([]byte, error) {
	if f == "timeout" {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return []byte(f), nil
}

func window() Window {
	return Window{End: 100, Primary: Sample{Samples: 100, MedianMS: 40, TailMS: 50, Transport: 1}, Reserve: Sample{Samples: 100, MedianMS: 85, TailMS: 90, Transport: 2}}
}
func TestGuard(t *testing.T) {
	now := time.Unix(100, 0)
	w := window()
	for _, bad := range []fixture{
		"timeout", "garbage", fixture(strings.Repeat("x", 257)),
		`{"delta":4,"confidence":90,"shell":"injected"}`,
		`{"delta":9,"delta":4,"confidence":90}`,
		`{"delta":4,"confidence":90} {}`,
		`{"delta":4,"confidence":84}`,
		`{"delta":-4,"confidence":90}`,
		`{"delta":6,"confidence":90}`,
	} {
		got, err := Evaluate(t.Context(), bad, w, now)
		if err != nil || got != (Action{3, 100, "deterministic"}) {
			t.Fatal(got, err)
		}
	}
	for _, end := range []int64{0, 69, 101} {
		w.End = end
		if _, err := Evaluate(t.Context(), nil, w, now); err != Invalid {
			t.Fatal(end)
		}
	}
	w.End = 100
	w.Primary.Drift = true
	if a, _ := Evaluate(t.Context(), nil, w, now); a.Delta != -3 {
		t.Fatal(a)
	}
	w.Primary = w.Reserve
	if a, _ := Evaluate(t.Context(), nil, w, now); a.Source != "hold" {
		t.Fatal(a)
	}
}
func TestProviders(t *testing.T) {
	for _, kind := range []string{"local", "openai", "anthropic", "gemini"} {
		t.Run(kind, func(t *testing.T) {
			const content = `{"delta":4,"confidence":91}`
			var srv *httptest.Server
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" {
					t.Error("wrong verb")
				}
				switch kind {
				case "gemini":
					if r.Header.Get("x-goog-api-key") == "" {
						t.Error("missing key")
					}
					fmt.Fprintf(w, `{"candidates":[{"content":{"parts":[{"text":%q}]}}]}`, content)
				case "anthropic":
					if r.Header.Get("x-api-key") == "" || r.Header.Get("anthropic-version") == "" {
						t.Error("missing headers")
					}
					fmt.Fprintf(w, `{"content":[{"type":"text","text":%q}]}`, content)
				default:
					if kind != "local" && r.Header.Get("Authorization") == "" {
						t.Error("missing auth")
					}
					fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, content)
				}
			})
			if kind == "local" {
				srv = httptest.NewServer(handler)
			} else {
				srv = httptest.NewTLSServer(handler)
			}
			defer srv.Close()
			if kind != "local" {
				if _, err := New(kind, srv.URL, "test", "fixture", false); err == nil {
					t.Fatal("missing opt in")
				}
			}
			p, err := New(kind, srv.URL, "test", "fixture", true)
			if err != nil {
				t.Fatal(err)
			}
			p.(*model).client.Transport = srv.Client().Transport
			got, err := Evaluate(t.Context(), p, window(), time.Unix(100, 0))
			if err != nil || got != (Action{4, 91, "model"}) {
				t.Fatal(got, err)
			}
		})
	}
	if _, err := New("local", "http://example.invalid", "test", "", false); err == nil {
		t.Fatal("remote local model")
	}
}
