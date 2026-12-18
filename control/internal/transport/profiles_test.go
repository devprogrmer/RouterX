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

func TestNativeUDPRequiresExplicitVersion(t *testing.T) {
    const profile = "dtls13-datagram/1"
    for _, test := range []struct {
        name string
        offers []string
        floor uint16
        want Result
    }{
        {"legacy", nil, 0, Missing},
        {"implicit", []string{profile}, 0, Missing},
        {"no offer", nil, 1, Missing},
        {"QUIC only", []string{"quic-datagram/1"}, 1, Unsupported},
        {"new version", []string{"dtls13-datagram/2"}, 1, Unsupported},
        {"downgrade", []string{profile}, 2, Downgrade},
        {"duplicate", []string{profile,profile}, 1, Malformed},
        {"mixed", []string{profile,"quic-datagram/1"}, 1, Compatible},
    } {
        t.Run(test.name,func(t *testing.T){
            if got:=Game("dtls",test.offers,test.floor); got!=test.want {
                t.Fatalf("got %v, want %v",got,test.want)
            }
        })
    }
    if Game("udp",[]string{profile},1)!=Unsupported {t.Fatal("DTLS offer selected QUIC")}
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
