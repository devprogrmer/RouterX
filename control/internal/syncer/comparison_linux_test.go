package syncer

import (
	"context"
	"testing"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/transport"
)

func TestComparison(t *testing.T) {
	for _, profile := range []string{transport.Wire, transport.Profile("udp"), transport.Profile("tls")} {
		w := (PairRequest{Profile: profile, Family: 4}).Workload()
		a := &pb.NodeReport{NodeId: "a", Capabilities: []string{transport.Plan, transport.Wire}}
		b := &pb.NodeReport{NodeId: "b", Capabilities: a.Capabilities}
		a.PairCapabilities = []*pb.PairCapability{{Profile: profile, Delivery: w.Delivery, AddressFamily: 4, CanInitiate: true}}
		b.PairCapabilities = transport.WireInventory()
		if profile != transport.Wire && transport.MatchPair(a,b,w) == transport.Compatible {
			t.Fatal("legacy upgrade")
		}
		b.PairCapabilities = []*pb.PairCapability{{Profile: profile, Delivery: w.Delivery, AddressFamily: 4, CanRespond: true}}
		if transport.MatchPair(a,b,w) != transport.Compatible {
			t.Fatal("compatible peers refused")
		}
		w.Delivery = pb.PairDelivery_PAIR_DELIVERY_STREAM
		if profile == transport.Profile("tls") {
			w.Delivery = pb.PairDelivery_PAIR_DELIVERY_DATAGRAM
		}
		a.PairCapabilities[0].Delivery, b.PairCapabilities[0].Delivery = w.Delivery, w.Delivery
		if transport.MatchPair(a,b,w) == transport.Compatible {
			t.Fatal("delivery confusion")
		}
	}
	var seen received
	r := pairResult{Handshake:true}
	for _, p := range [][]byte{nil, frame("old",0,1), frame("job",1,1), frame("job",0,samples), append(frame("job",0,1),0)} {
		if seen.record(&r,"job",0,p) == nil { t.Fatal("invalid message") }
	}
	for _, seq := range []int{2,0,2,1} {
		if seen.record(&r,"job",0,frame("job",0,seq)) != nil { t.Fatal("valid frame") }
	}
	r.classify(context.DeadlineExceeded)
	if r.Payload != "partial" || !r.Timeout || r.Delivered != [2]int{3,0} || r.Duplicates != [2]int{1,0} {
		t.Fatal(r)
	}
}
