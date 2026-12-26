package syncer

import (
	"net"
	"testing"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/transport"
)

func TestPairFailover(t *testing.T) {
	for _, fault := range []string{"recover", "closed", "drift", "late-revoke", "unknown", "udp", "stale", "revoked", "session", "egress", "all", "single"} {
		t.Run(fault, func(t *testing.T) {
			exerciseEnrolledDecision(t, nil, &activationCase{fault: fault}, &activationCase{})
		})
	}
}

func exerciseFailover(t *testing.T, fixtures []*activationCase, q []*qualification) {
	ctx := t.Context()
	fault := fixtures[0].fault
	primary, spare := q[0], q[1]
	if primary.row.job == spare.row.job || primary.spent == spare.spent {
		t.Fatal("shared evidence")
	}
	if _, err := startPairSession(ctx, nil, primary, primary); err == nil {
		t.Fatal("duplicate accepted")
	}

	// The same exit socket must actually deliver each numbered session packet.
	sink, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127,0,0,1)})
	if err != nil { t.Fatal(err) }
	defer sink.Close()
	exit, err := net.DialUDP("udp4", nil, sink.LocalAddr().(*net.UDPAddr))
	if err != nil { t.Fatal(err) }
	defer exit.Close()
	pin := pairBinding{session: [16]byte{7}, egress: exit.LocalAddr().(*net.UDPAddr).AddrPort()}
	drift := false
	proof := func(link *activePair) pairBinding {
		id := pin
		if drift { id.session[0]++ }
		if link.owner == spare.authority {
			switch fault {
			case "late-revoke": close(fixtures[1].revoked)
			case "session": id.session[0]++
			case "egress": id.egress = sink.LocalAddr().(*net.UDPAddr).AddrPort()
			}
		}
		return id
	}
	// Supply the slower path first. A stale standby must not block admission.
	if fault == "single" { spare.until = time.Now().Add(-time.Second) }
	if fault == "unknown" { proof = nil }
	s, err := startPairSession(ctx, proof, spare, primary)
	if err != nil { t.Fatal(err) }
	defer s.Close()
	if s.current != 0 || s.paths[0].q != primary || (len(s.paths)==2) != (fault!="single") {
		t.Fatal("ranking or admission")
	}

	sent, received := 0, 0
	deliver := func() {
		t.Helper()
		sent++
		link := s.paths[s.current].link
		packet := append(pin.session[:16:16], byte(sent))
		var got [17]byte
		deadline := time.Now().Add(time.Second)
		for _, end := range link.ends {
			if err := end.SetDeadline(deadline); err != nil { t.Fatal(err) }
		}
		done := make(chan error,1)
		go func(){ _, e := link.ends[0].Write(packet); done <- e }()
		n, e := link.ends[1].Read(got[:])
		writeErr := <-done
		if e != nil || writeErr != nil || n != len(packet) { t.Fatal("pair delivery",e,writeErr) }
		if err := sink.SetDeadline(deadline); err != nil { t.Fatal(err) }
		if _, e = exit.Write(got[:]); e != nil { t.Fatal(e) }
		n, from, e := sink.ReadFromUDPAddrPort(got[:])
		if e != nil || from != pin.egress || n != len(packet) || string(got[:]) != string(packet) {
			t.Fatal("mapping or payload changed",e)
		}
		received++
	}
	deliver()
	retest, err := primary.authority.controller.BeginPair(ctx, primary.row.request)
	if err != nil { t.Fatal(err) }
	if retest.Start() == nil { t.Fatal("unpaired test") }
	retest.Cancel()
	if s.current != 0 { t.Fatal("operator changed live selection") }
	deliver()
	var gap, recovery time.Duration
	switch fault {
	case "stale": spare.until = time.Now().Add(-time.Second)
	case "revoked": close(fixtures[1].revoked)
	case "all":
		for _, p := range s.paths { if err := p.link.Close(); err != nil { t.Fatal(err) } }
	}
	start := time.Now()
	event := pathLoss{profile: transport.Wire, udp: fault=="udp"}
	if fault == "drift" {
		drift = true
		event = pathLoss{}
	}
	if fault == "closed" {
		if err := s.paths[0].link.Close(); err != nil { t.Fatal(err) }
		// Count the triggering failed send separately from packets sent
		// after selecting the spare. Never retry a game input implicitly.
		sent++
		if n, e := s.paths[0].link.ends[0].Write(append(pin.session[:16:16], byte(sent))); n != 0 || e == nil {
			t.Fatal("closed path accepted input")
		}
		event = pathLoss{}
	}
	result := s.update(ctx, event)
	if fault == "closed" {
		if result != switchedPair || s.current != 1 { t.Fatal("closed primary retained") }
		deliver()
		gap = time.Since(start)
		if s.update(ctx, pathLoss{profile:transport.Profile("udp")}) != reconnectPair { t.Fatal("unsafe bounce") }
	} else if fault == "recover" {
		if result != switchedPair || s.current != 1 { t.Fatal("missing switch",result) }
		deliver()
		gap = time.Since(start)
		begin := time.Now()
		for range 4 {
			if s.update(ctx, pathLoss{}) != heldPair { t.Fatal("early failback") }
		}
		if s.update(ctx,event) != heldPair { t.Fatal("flap") }
		time.Sleep(pairHold)
		for range 2 {
			if s.update(ctx, pathLoss{}) != heldPair { t.Fatal("premature recovery") }
		}
		if s.update(ctx,event) != heldPair { t.Fatal("flap after hold") }
		for range 2 {
			if s.update(ctx,pathLoss{}) != heldPair || s.current != 1 { t.Fatal("unconfirmed recovery") }
			deliver()
		}
		if s.update(ctx,pathLoss{}) != switchedPair || s.current != 0 { t.Fatal("no recovery") }
		deliver()
		recovery = time.Since(begin)
		if recovery < pairHold { t.Fatal("hold violated") }
	} else if result != reconnectPair || s.current != -1 || s.update(ctx,pathLoss{}) != reconnectPair {
		t.Fatal("missing terminal reconnect",result)
	}
	expectedLoss := 0
	if fault == "closed" { expectedLoss = 1 }
	if sent-received != expectedLoss { t.Fatal("unexpected packet loss") }
	if err := s.Close(); err != nil { t.Fatal(err) }
	c := primary.authority.controller.pairs
	c.mu.Lock()
	left := len(c.jobs)
	c.mu.Unlock()
	opened, closed := int32(0), int32(0)
	for i, a := range fixtures {
		opened += a.opens.Load()
		closed += a.closes.Load()
		if q[i].authority.active.Load() != nil { t.Fatal("active slot leaked") }
	}
	if left != 0 || opened != closed || opened != int32(2*len(s.paths)) { t.Fatal("cleanup",left,opened,closed) }
	t.Logf("PAIR7 case=%s decision=%s interruption_us=%d recovery_us=%d sent=%d received=%d loss=%d opened=%d closed=%d jobs=%d",
		fault,result,gap.Microseconds(),recovery.Microseconds(),sent,received,sent-received,opened,closed,left)
}
