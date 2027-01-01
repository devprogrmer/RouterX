package platform

import (
    "context"
    "io"
    "mime"
    "net/http"
    "net/url"
    "regexp"
    "strings"
    "time"
)

var checkoutAttempt = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

// A return carries no session authority. Only the stored attempt determines
// the processor and sale. Never echo provider fields or redirect to caller input.
func (s *Store) checkoutReturn(l *limit) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Cache-Control", "no-store")
        w.Header().Set("Referrer-Policy", "no-referrer")
        attempt := r.PathValue("attempt")
        if r.TLS == nil || !checkoutAttempt.MatchString(attempt) || r.Method == "HEAD" {
            w.WriteHeader(400)
            return
        }
        if !l.allow(r.RemoteAddr) {
            w.WriteHeader(429)
            return
        }
        raw := r.URL.RawQuery
        const max = 4096
        if r.Method == "POST" {
            typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
            if err != nil || typ != "application/x-www-form-urlencoded" || raw != "" {
                w.WriteHeader(400)
                return
            }
            body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, max))
            if err != nil {
                w.WriteHeader(400)
                return
            }
            raw = string(body)
        } else if r.ContentLength != 0 || len(raw) > max {
            w.WriteHeader(400)
            return
        }
        form, err := url.ParseQuery(raw)
        if err != nil || len(form) == 0 || len(form) > 32 {
            w.WriteHeader(400)
            return
        }
        hints := make(map[string]string, len(form))
        for key, values := range form {
            if len(values) != 1 || key == "" || strings.ContainsAny(key+values[0], "\x00\r\n") {
                w.WriteHeader(400)
                return
            }
            hints[key] = values[0]
        }
        ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
        defer cancel()
        var provider, sale string
        err = s.db.QueryRowContext(ctx, "SELECT provider,sale FROM rx_checkout WHERE attempt=$1 AND dispatched IS NOT NULL AND reference IS NOT NULL", attempt).Scan(&provider, &sale)
        if err != nil || !matchesSale(hints, sale) || s.paymentReturn(ctx, provider, sale, hints) != nil {
            w.WriteHeader(400)
            return
        }
        // Browsers return to a fixed local page. The fragment is only a
        // display hint matched against the authenticated account dashboard.
        if r.Header.Get("Sec-Fetch-Mode")=="navigate" {
            http.Redirect(w,r,"/payment-return/"+attempt,http.StatusSeeOther)
            return
        }
        w.WriteHeader(204)
    }
}

func matchesSale(hints map[string]string, sale string) bool {
    for _, key := range []string{"order_id", "clientRefId", "factorNumber"} {
        if value, ok := hints[key]; ok && value != sale {
            return false
        }
    }
    return true
}