//go:build pair3

package syncer

import (
	"bytes"
	"context"
	"errors"
	"net"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Only in TestHostedPair's private network namespace. A new namespace for
// the NAT row prevents cached conntrack tuples from bypassing translation.
func pairFilter(t *testing.T, nat bool) {
	ctx := t.Context()
	command(t, ctx, "nft", "add table ip pair8")
	t.Cleanup(func() { command(t, context.Background(), "nft", "delete table ip pair8") })
	if nat {
		command(t, ctx, "nft", "add chain ip pair8 post { type nat hook postrouting priority srcnat; }")
		command(t, ctx, "nft", "add rule ip pair8 post udp sport 39001 udp dport 39002 snat to 192.0.2.3:39999")
		return
	}
	// Input loss lets local writes complete. OUTPUT would return EPERM
	// directly to QUIC, exercising a different failure from silent loss.
	command(t, ctx, "nft", "add chain ip pair8 incoming { type filter hook input priority filter; }")
	command(t, ctx, "nft", "add rule ip pair8 incoming udp dport { 39001, 39002 } drop")
}

func sendPair(t *testing.T, j PairJob, lane pairLane, p []byte) {
	t.Helper()
	_, err := j.Reserve(uint32(len(p)+64))
	requirePair(t, err)
	requirePair(t, lane.send(p))
}

func readPair(t *testing.T, j PairJob, lane pairLane, want []byte, lost bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(j.state.ctx, 100*time.Millisecond)
	defer cancel()
	p, err := lane.receive(ctx)
	if lost {
		var timeout net.Error
		if !errors.As(err, &timeout) || !timeout.Timeout() || j.state.ctx.Err()!=nil {
			t.Fatal("expected isolated packet timeout", err)
		}
		return
	}
	requirePair(t, err)
	if !bytes.Equal(p,want) { t.Fatal("wrong echo") }
}

func mtuPair(t *testing.T, j PairJob, lanes [2]pairLane) {
	for i, name := range []string{"rxleft","rxright"} {
		command(t,j.state.ctx,"ip","-n",name,"link","set",name,"mtu",[]string{"1280","1400"}[i])
	}
	_,err := j.Reserve(1400)
	requirePair(t,err)
	if !errors.Is(lanes[0].send(make([]byte,1280)),unix.EMSGSIZE) { t.Fatal("oversized DF payload accepted") }
	// Normal 128-byte frames must still pass in both directions.
}

func tracePair(t *testing.T, j PairJob, lanes [2]pairLane) {
	var seen received
	var result pairResult
	for _,seq := range []int{2,0,2,3,1} {
		sendPair(t,j,lanes[0],frame(j.ID(),0,seq))
	}
	for _,seq := range []int{2,0,2,3,1} {
		ctx,cancel := context.WithTimeout(j.state.ctx,time.Second)
		p,err := lanes[1].receive(ctx)
		cancel()
		requirePair(t,err)
		requirePair(t,seen.record(&result,j.ID(),0,p))
		if int(p[1])!=seq { t.Fatal("unexpected sequence") }
	}
	if result.Delivered[0]!=4 || result.Duplicates[0]!=1 { t.Fatal(result) }
}

func pairUsage(t *testing.T) (int64,int64) {
	var r unix.Rusage
	requirePair(t,unix.Getrusage(unix.RUSAGE_SELF,&r))
	return (r.Utime.Nano()+r.Stime.Nano())/1000,r.Maxrss
}

func pairTX(t *testing.T) int64 {
	var total int64
	for _,name := range []string{"rxleft","rxright"} {
		fields := strings.Fields(command(t,t.Context(),"ip","netns","exec",name,"wg","show",name,"transfer"))
		if len(fields)!=3 { t.Fatal("missing peer counters") }
		n,err := strconv.ParseInt(fields[2],10,64)
		requirePair(t,err)
		total+=n
	}
	return total
}

func measurePair(t *testing.T, j PairJob, lanes [2]pairLane, mode string) {
	seed,err := strconv.Atoi(mode[len(mode)-3:])
	requirePair(t,err)
	retry := strings.HasPrefix(mode,"retry")
	// Drop only marked first replies after decryption. UDP header = 64 bits.
	nft := func(rule string) { command(t,j.state.ctx,"ip","netns","exec","rxleft","nft",rule) }
	nft("add table ip loss")
	nft("add chain ip loss in { type filter hook input priority filter; }")
	nft("add rule ip loss in udp dport 39100 @th,64,8 2 drop")
	tx := pairTX(t)
	cpu,_ := pairUsage(t)
	start := time.Now()
	var rtt []int64
	var failures, attempts int
	for seq:=0; seq<pairRounds; seq++ {
		begin := time.Now()
		for attempt:=0; attempt<2; attempt++ {
			attempts++
			p := frame(j.ID(),0,seq)
			sendPair(t,j,lanes[0],p)
			readPair(t,j,lanes[1],p,false)
			time.Sleep(time.Duration((seed+seq*7)%4)*time.Millisecond)
			lost := (seq+seed)%16==0 && attempt==0
			p[0]=1
			if lost { p[0]=2 }
			sendPair(t,j,lanes[1],p)
			readPair(t,j,lanes[0],p,lost)
			if !lost {
				rtt=append(rtt,time.Since(begin).Microseconds())
				break
			}
			failures++
			if !retry { break }
		}
	}
	elapsed:=time.Since(start)
	end,rss:=pairUsage(t)
	wire:=pairTX(t)-tx
	nft("delete table ip loss")
	slices.Sort(rtt)
	n:=len(rtt)
	useful:=int64(n*2*messageSize)
	if failures!=8 || n<minReturns || retry && n!=128 || !retry && n!=120 || wire<=useful { t.Fatal(mode,failures,n,wire) }
	pct:=func(k int) int64 { return rtt[(n*k+99)/100-1] }
	t.Logf("PAIR8 v1 %s attempts=%d timeouts=%d returned=%d elapsed_us=%d p50_us=%d p95_us=%d p99_us=%d cpu_us=%d peak_KiB=%d goodput_bps=%.0f wg_tx_B=%d excess_B=%d",
		mode,attempts,failures,n,elapsed.Microseconds(),pct(50),pct(95),pct(99),end-cpu,rss,float64(8*useful)/elapsed.Seconds(),wire,wire-useful)
}
