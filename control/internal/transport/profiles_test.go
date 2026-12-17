package transport

import (
    "bytes"
    "strings"
    "testing"
)

func TestVersionFence(t *testing.T) {
    for _, mode := range []string{"tcp", "tls", "adaptive", "udp", "redundant"} {
        profile := Profile(mode)
        if Game(mode, nil, 0) != Compatible || Game(mode, []string{profile, "future/2"}, 1) != Compatible ||
            Game(mode, nil, 1) != Missing || Game(mode, []string{}, 0) != Missing ||
            Game(mode, []string{profile}, 2) != Downgrade || Game(mode, []string{Wire}, 0) != Unsupported {
            t.Fatal(mode)
        }
    }
    for _, invalid := range []string{"", "/1", "udp", "udp/01", "udp/0", "UDP/1", "udp/-1",
        "udp/1/2", "udp/10000", "udp/１", "plan/1", strings.Repeat("a", 47)+"/1"} {
        if Fabric([]string{Plan, invalid}, false, false) != Malformed {
            t.Fatal(invalid)
        }
    }
    if Fabric([]string{Plan, Wire}, true, true) != Unsupported ||
        Fabric([]string{Plan, WireIPv6}, true, true) != Unsupported ||
        Fabric([]string{Plan, Wire, WireIPv6}, true, true) != Compatible ||
        Fabric([]string{Plan}, false, true) != Malformed {
        t.Fatal("IPv6 overlay version was not enforced")
    }
    if Fabric(make([]string, 17), true, false) != Malformed || Fabric([]string{Plan}, true, false) != Unsupported ||
        Fabric([]string{Plan, Wire}, true, false) != Compatible || Fabric([]string{"plan/2", Wire}, false, false) != Unsupported ||
        Game("wireguard", []string{Wire}, 1) != Unsupported || Game("udp", []string{Profile("tcp")}, 0) != Unsupported {
        t.Fatal("scope or version confusion")
    }
}

func TestDecisionMetrics(t *testing.T) {
    var c Counters
    if c.Record(Missing) || c.Record(255) || !c.Record(Compatible) {
        t.Fatal("incorrect decision")
    }
    var buf bytes.Buffer
    c.WriteMetrics(&buf)
    for _, want := range []string{"missing", "malformed", "compatible"} {
        if !strings.Contains(buf.String(), "result=\""+want+"\"} 1\n") {
            t.Fatal("missing metric", want)
        }
    }
}
