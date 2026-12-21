package transport

import (
	"bytes"
	"testing"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestPairWireCompatibility(t *testing.T) {
	// Frozen fields 1..5 from the pre-inventory NodeReport.
	old := []byte("\x0a\x01a\x10\x01\x1a\x01x\x22\x06plan/1\x2a\x01b")
	var report pb.NodeReport
	if err := proto.Unmarshal(old, &report); err != nil || report.NodeId != "a" ||
		report.AppliedGeneration != 1 || string(report.AppliedSha256) != "x" ||
		report.GetPairCapabilities() != nil || len(report.Capabilities) != 1 || report.Capabilities[0] != Plan ||
		len(report.HealthyPeers) != 1 || report.HealthyPeers[0] != "b" {
		t.Fatal("legacy report changed", err)
	}
	report.PairCapabilities = WireInventory()
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(&report)
	if err != nil || !bytes.HasPrefix(data, append(bytes.Clone(old), 0x32)) {
		t.Fatal("legacy fields or inventory tag changed", err)
	}
	// Decode the new wire payload with only the original five fields known.
	node := protodesc.ToDescriptorProto(report.ProtoReflect().Descriptor())
	node.Field = node.Field[:5]
	fd, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:        proto.String("legacy.proto"),
		Syntax:      proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{node},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	legacy := dynamicpb.NewMessage(fd.Messages().Get(0))
	if err := (proto.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, legacy); err != nil {
		t.Fatal(err)
	}
	if got, err := (proto.MarshalOptions{Deterministic: true}).Marshal(legacy); err != nil || !bytes.Equal(got, old) {
		t.Fatal("old reader cannot recover original report", err)
	}
	var decoded pb.NodeReport
	if err := proto.Unmarshal(data, &decoded); err != nil || !proto.Equal(&report, &decoded) {
		t.Fatal("inventory round trip", err)
	}
	if proto.Unmarshal(data[:len(data)-1], &decoded) == nil {
		t.Fatal("accepted truncated offer")
	}
}

func TestPairInventory(t *testing.T) {
	const datagram = pb.PairDelivery_PAIR_DELIVERY_DATAGRAM
	const stream = pb.PairDelivery_PAIR_DELIVERY_STREAM
	type report = pb.NodeReport
	type workload = pb.PairWorkload
	for _, tc := range []struct {
		name string
		edit func(*report, *report, *workload)
		want Result
	}{
		{"v4", func(a, b *report, w *workload) {}, Compatible},
		{"v6", func(a, b *report, w *workload) { w.AddressFamily = 6 }, Compatible},
		{"legacy initiator", func(a, b *report, w *workload) { a.PairCapabilities = nil }, Missing},
		{"legacy responder", func(a, b *report, w *workload) { b.PairCapabilities = nil }, Missing},
		{"anonymous", func(a, b *report, w *workload) { b.NodeId = "" }, Missing},
		{"self", func(a, b *report, w *workload) { b.NodeId = a.NodeId }, Malformed},
		{"no row", func(a, b *report, w *workload) { a.PairCapabilities[0] = nil }, Malformed},
		{"duplicate", func(a, b *report, w *workload) { b.PairCapabilities[1] = b.PairCapabilities[0] }, Malformed},
		{"overflow", func(a, b *report, w *workload) { a.PairCapabilities = make([]*pb.PairCapability, 17) }, Malformed},
		{"zero version", func(a, b *report, w *workload) { b.PairCapabilities[0].Profile = "wireguard/0" }, Malformed},
		{"future only", func(a, b *report, w *workload) { a.PairCapabilities[0].Profile = "wireguard/2" }, Unsupported},
		{"unsupported family", func(a, b *report, w *workload) { w.AddressFamily = 5 }, Unsupported},
		{"unknown offer family", func(a, b *report, w *workload) { a.PairCapabilities[0].AddressFamily = 7 }, Unsupported},
		{"unknown constraints", func(a, b *report, w *workload) {
			w.ProtoReflect().SetUnknown([]byte{0x28, 1})
		}, Unsupported},
		{"cannot initiate", func(a, b *report, w *workload) { a.PairCapabilities[0].CanInitiate = false }, Unsupported},
		{"mixed families", func(a, b *report, w *workload) { b.PairCapabilities = b.PairCapabilities[1:] }, Unsupported},
		{"wrong direction", func(a, b *report, w *workload) { b.PairCapabilities[0].CanRespond = false }, Unsupported},
		{"no role", func(a, b *report, w *workload) {
			a.PairCapabilities[0].CanInitiate, a.PairCapabilities[0].CanRespond = false, false
		}, Malformed},
		{"unknown delivery", func(a, b *report, w *workload) { a.PairCapabilities[0].Delivery = 99 }, Unsupported},
		{"stream", func(a, b *report, w *workload) {
			w.Delivery, a.PairCapabilities[0].Delivery, b.PairCapabilities[0].Delivery = stream, stream, stream
		}, Unsupported},
		{"no floor", func(a, b *report, w *workload) { w.MinimumVersion = 0 }, Malformed},
		{"downgrade", func(a, b *report, w *workload) { w.MinimumVersion = 2 }, Downgrade},
		{"legacy v6 absent", func(a, b *report, w *workload) { w.AddressFamily = 6; b.Capabilities = b.Capabilities[:2] }, Unsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &report{NodeId: "a", Capabilities: []string{Plan, Wire, WireIPv6}, PairCapabilities: WireInventory()}
			b := proto.Clone(a).(*report)
			b.NodeId = "b"
			w := &workload{Profile: Wire, MinimumVersion: 1, AddressFamily: 4, Delivery: datagram}
			tc.edit(a, b, w)
			if got := MatchPair(a, b, w); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
