package join

import (
    "bytes"
    "context"
    "crypto/ed25519"
    "crypto/sha256"
    "crypto/tls"
    "crypto/x509"
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "os"
    "path/filepath"
    "strings"
    "time"
)

// Software support only. No selectable role, peer, endpoint or tenant.
type Capability struct {
    Leaf []byte
    At int64
    WireVersion uint8
    IPv4, IPv6 bool
    MaxLinks uint8
    Signature []byte
}

func (c Capability) Message() []byte {
    return []byte(fmt.Sprintf("RouterX/node-capability/v1\n%x\n%d\n%d\n%t\n%t\n%d",
        sha256.Sum256(c.Leaf), c.At, c.WireVersion, c.IPv4, c.IPv6, c.MaxLinks))
}

// The caller must separately authenticate the leaf against the enrollment
// authority and compare it with the current database record.
func (c Capability) ValidFor(leaf *x509.Certificate, now time.Time, lifetime int64) bool {
    if leaf == nil || !bytes.Equal(leaf.Raw, c.Leaf) || c.At > now.Unix()+1 ||
        c.At < now.Unix()-lifetime || (!c.IPv4 && !c.IPv6) {
        return false
    }
    if !(c.WireVersion==1 && c.MaxLinks==1 || c.WireVersion==2 && c.MaxLinks>=2 && c.MaxLinks<=16){return false}
    key, ok := leaf.PublicKey.(ed25519.PublicKey)
    return ok && ed25519.Verify(key, c.Message(), c.Signature)
}

func Announce(ctx context.Context, dir, state string) error {
    if !Private(state) || CheckState(dir, state) != nil { return denied }
    pair, err := Pair(dir, state)
    if err != nil { return denied }
    key, ok := pair.PrivateKey.(ed25519.PrivateKey)
    if !ok { return denied }
    c := Capability{Leaf:pair.Certificate[0], At:time.Now().Unix(), WireVersion:2, IPv4:true, IPv6:true, MaxLinks:16}
    c.Signature = ed25519.Sign(key, c.Message())
    data, err := json.Marshal(c)
    if err != nil { return denied }

    target, err := os.ReadFile(filepath.Join(dir, "enroll.url"))
    if err != nil { return denied }
    dest, err := url.Parse(strings.TrimSpace(string(target)))
    if err != nil || dest.Scheme != "https" || dest.Hostname() == "" || dest.Path != "/v1/enroll" ||
        dest.User != nil || dest.RawQuery != "" || dest.Fragment != "" || dest.RawPath != "" { return denied }
    dest.Path = "/v1/node-capability"
    roots := x509.NewCertPool()
    pem, err := os.ReadFile(filepath.Join(dir, "join-ca.pem"))
    if err != nil || !roots.AppendCertsFromPEM(pem) { return denied }
    tr := &http.Transport{TLSClientConfig:&tls.Config{RootCAs:roots, MinVersion:tls.VersionTLS13}}
    defer tr.CloseIdleConnections()
    client := &http.Client{Timeout:4*time.Second, Transport:tr,
        CheckRedirect:func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
    req, err := http.NewRequestWithContext(ctx, http.MethodPost, dest.String(), bytes.NewReader(data))
    if err != nil { return denied }
    req.Header.Set("Content-Type","application/json")
    resp, err := client.Do(req)
    if err != nil { return denied }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusNoContent { return denied }
    return nil
}
