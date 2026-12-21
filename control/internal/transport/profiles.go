// Package transport binds authenticated offers to a single policy-selected profile.
// Capabilities restrict an existing authorization. They never authorize a target.
package transport

import (
    "fmt"
    "io"
    "strings"
    "sync/atomic"
)

const (
    Plan = "plan/1"
    Wire = "wireguard/1"
    WireIPv6 = "wireguard-ipv6/1"
    ManagedSet = "wireguard-set/1"
    Version = 1
)

type Result uint8

const (
    Compatible Result = iota
    Missing
    Malformed
    Unsupported
    Downgrade
    resultCount
)

var outcomes = [resultCount]string{"compatible", "missing", "malformed", "unsupported", "downgrade"}

// A missing offer on the original game API means one exact signed mode at
// revision 1. An explicit offer or a version floor never enters legacy mode.
func Game(mode string, offered []string, minimum uint16) Result {
    profile := Profile(mode)
    if profile == "" {
        return Unsupported
    }
    if mode == "dtls" && minimum == 0 {
        // A legacy request cannot opt into the independent UDP endpoint.
        return Missing
    }
    if offered == nil && minimum == 0 {
        return Compatible
    }
    return require(profile, offered, minimum)
}

func Profile(mode string) string {
    switch mode {
    case "udp":
        return "quic-datagram/1"
    case "dtls":
        return "dtls13-datagram/1"
    case "tcp":
        return "quic-stream/1"
    case "tls":
        return "tls-stream/1"
    case "adaptive":
        return "adaptive-datagram/1"
    case "redundant":
        return "redundant-datagram/1"
    default:
        return ""
    }
}

func FabricSet(offered []string,wire,ipv6,managed bool) Result {
    if r:=Fabric(offered,wire,ipv6);r!=Compatible || !managed{return r}
    return require(ManagedSet,offered,Version)
}

func Fabric(offered []string, wire, ipv6 bool) Result {
    if r := require(Plan, offered, Version); r != Compatible {
        return r
    }
    if ipv6 && !wire {
        return Malformed
    }
    if wire {
        if r := require(Wire, offered, Version); r != Compatible || !ipv6 {
            return r
        }
        return require(WireIPv6, offered, Version)
    }
    return Compatible
}

// A future token may coexist with an exact supported token. An unknown
// version alone is never an invitation to retry at an earlier version.
func require(profile string, offered []string, minimum uint16) Result {
    if minimum > Version {
        return Downgrade
    }
    if len(offered) == 0 {
        return Missing
    }
    if len(offered) > 16 {
        return Malformed
    }
    seen := make(map[string]bool, len(offered))
    for _, item := range offered {
        if !validProfileToken(item) || seen[item] {
            return Malformed
        }
        seen[item] = true
    }
    if !seen[profile] {
        return Unsupported
    }
    return Compatible
}

func validProfileToken(item string) bool {
    if len(item) > 48 {
        return false
    }
    name, revision, ok := strings.Cut(item, "/")
    if !ok || name == "" || len(revision) == 0 || len(revision) > 4 || revision[0] == '0' {
        return false
    }
    for _, c := range name {
        if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
            return false
        }
    }
    for _, c := range revision {
        if c < '0' || c > '9' {
            return false
        }
    }
    return true
}

// Counts compatibility decisions only. A match still needs a valid signed
// policy and committed seat. No user or peer data becomes a metric label.
type Counters struct {
    counts [resultCount]atomic.Uint64
}

func (c *Counters) Record(result Result) bool {
    if result >= resultCount {
        result = Malformed
    }
    c.counts[result].Add(1)
    return result == Compatible
}

func (c *Counters) WriteMetrics(w io.Writer) {
    fmt.Fprintln(w, "# HELP routerx_transport_decisions_total Game transport compatibility checks before seat reservation.")
    fmt.Fprintln(w, "# TYPE routerx_transport_decisions_total counter")
    for i, name := range outcomes {
        fmt.Fprintf(w, "routerx_transport_decisions_total{result=%q} %d\n", name, c.counts[i].Load())
    }
}
