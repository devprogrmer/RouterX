package transport

import (
	"os"
	"testing"
)

// Independent literals from docs/PROTOCOL.md, never derived from Profile.
func TestV04Peers(t *testing.T) {
	legacy := os.Getenv("RX_GENERATION") == "legacy"
	modes := []string{"udp", "tcp", "tls", "adaptive", "redundant", "dtls"}
	tokens := []string{"quic-datagram/1", "quic-stream/1", "tls-stream/1",
		"adaptive-datagram/1", "redundant-datagram/1", "dtls13-datagram/1"}
	count := 0
	for i, mode := range modes {
		check := func(offer []string, floor uint16, want Result) {
			t.Helper()
			if legacy && mode == "dtls" {
				want = Unsupported
			}
			if got := Game(mode, offer, floor); got != want {
				t.Fatalf("%s %v floor %d: got %d want %d", mode, offer, floor, got, want)
			}
			count++
		}
		for j, token := range tokens {
			want := Unsupported
			if i == j {
				want = Compatible
			}
			check([]string{token}, 1, want)
		}
		implicit := Compatible
		if mode == "dtls" {
			implicit = Missing
		}
		check(nil, 0, implicit)
		check([]string{}, 0, Missing)
		check(nil, 1, Missing)
		check(tokens[:5], 1, implicitOffer(i))
		check(tokens, 1, Compatible)
		check([]string{tokens[i], "future/2"}, 1, Compatible)
		check([]string{tokens[i]}, 2, Downgrade)
		check([]string{tokens[i], tokens[i]}, 1, Malformed)
		check([]string{tokens[i], "future/02"}, 1, Malformed)
		check([]string{"future/2"}, 1, Unsupported)
	}
	for mask := 0; mask < 8; mask++ {
		var offer []string
		for i, token := range []string{"plan/1", "wireguard/1", "wireguard-ipv6/1"} {
			if mask&(1<<i) != 0 {
				offer = append(offer, token)
			}
		}
		for _, required := range []int{1, 3, 7} {
			got := Fabric(offer, required != 1, required == 7)
			if (got == Compatible) != (mask&required == required) {
				t.Fatalf("fabric %v required %d result %d", offer, required, got)
			}
			count++
		}
	}
	t.Logf("%s: %d decisions", os.Getenv("RX_GENERATION"), count)
}

func implicitOffer(index int) Result {
	if index == 5 {
		return Unsupported
	}
	return Compatible
}
