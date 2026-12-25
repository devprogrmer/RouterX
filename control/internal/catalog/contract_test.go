package catalog

import (
	"bytes"
	"encoding/json"
	"net/netip"
	"reflect"
	"testing"
)

func FuzzCatalogContract(f *testing.F) {
	f.Add(uint64(1), uint16(1))
	f.Add(uint64(1<<63-1), uint16(65535))
	f.Add(uint64(1<<63), uint16(0))
	f.Fuzz(func(t *testing.T, version uint64, port uint16) {
		rule := Rule{
			Game: "arena", Region: "eu", Application: [32]byte{1},
			Category: "gameplay", Transport: "udp",
			Target: netip.AddrPortFrom(netip.MustParseAddr("192.0.2.1"), port),
		}
		want := Catalog{Version: version, Expires: 2000, Rules: []Rule{rule}}
		raw, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		got, err := decode(raw)
		if version == 0 || version >= 1<<63 || port == 0 {
			if err == nil {
				t.Fatal("invalid version or port accepted")
			}
			return
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatal("catalog changed on decode", err)
		}
		again, err := json.Marshal(got)
		if err != nil || !bytes.Equal(again, raw) {
			t.Fatal("unstable wire representation")
		}
		if _, err := decode(append(raw, ' ')); err == nil {
			t.Fatal("noncanonical JSON accepted")
		}
	})
}
