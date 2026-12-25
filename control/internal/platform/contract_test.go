package platform

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A valid envelope reaches the device certificate check (403). No database,
// listener, certificate or account is provisioned for this contract.
func FuzzRequestContract(f *testing.F) {
	for _, size := range []uint16{2, 8191, 8192, 8193} {
		f.Add(size)
	}
	f.Fuzz(func(t *testing.T, size uint16) {
		n := max(2, int(size)%8194)
		handler := new(Store).Handler()
		check := func(body string, want int) {
			t.Helper()
			r := httptest.NewRequest(http.MethodPost, "https://example.test/v1/device", strings.NewReader(body))
			defer r.Body.Close()
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-RouterX", "1")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || w.Body.Len() != 0 {
				t.Fatalf("length %d: status %d, want %d with empty non-cacheable response", len(body), w.Code, want)
			}
		}
		want := http.StatusForbidden
		if n > 8192 {
			want = http.StatusBadRequest
		}
		padding := strings.Repeat(" ", n-2)
		check("{}"+padding, want)
		check("{}"+padding+"{}", http.StatusBadRequest)
		check(`{"unexpected":0}`+padding, http.StatusBadRequest)
	})
}
