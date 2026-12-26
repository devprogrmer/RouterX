package syncer

import (
	"context"
	"crypto/sha256"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
    "github.com/devprogrmer/RouterX/control/internal/pairview"
	"github.com/devprogrmer/RouterX/control/internal/transport"
)

func frozenFixture(t *testing.T) (pairPlan,time.Time) {
	t.Helper()
	now := time.Unix(1_800_000_000,0)
	p := pairPolicy{
		nodes:[2]string{"entry","exit"}, leaves:[2][32]byte{{1},{2}},
		fence:fabric.Fence{Generation:7,Digest:[32]byte{3}},revision:9,
		family:4,delivery:pb.PairDelivery_PAIR_DELIVERY_DATAGRAM,
		wire:true,quic:true,tls:true,expires:now.Add(4*time.Second),
	}
	plan,err := freezePair(p,now.Add(-11*time.Second))
	if err != nil { t.Fatal(err) }
	return plan,now
}

func syntheticTrial(p pairPolicy, now time.Time, profile string, delay uint32, losses ...int) pairTrial {
	w := pairWindow{job:"synthetic-"+profile, first:now.Add(-time.Second),last:now,
		attempts:pairRounds,busy:70,capacity:100}
	for i := range w.rttUS { w.rttUS[i] = delay }
	for _,i := range losses { w.rttUS[i] = 0 }
	w.payloadBytes = uint32((2*pairRounds-len(losses))*messageSize)
	w.wireBytes = w.payloadBytes+w.payloadBytes/4
	return pairTrial{
		request:PairRequest{From:p.nodes[0],To:p.nodes[1],Profile:profile,Family:p.family,
			Fence:p.fence,Bytes:transport.MaxPairBytes,Until:p.expires},
		result:pairResult{Handshake:true,Delivered:[2]int{samples,samples},Payload:"complete"},
		leaves:p.leaves,revision:p.revision,job:w.job,window:w,
	}
}

func TestPairQualification(t *testing.T) {
	plan, now := frozenFixture(t)
	wire := syntheticTrial(plan.policy, now, transport.Wire, 1000)
	quic := syntheticTrial(plan.policy, now, transport.Profile("udp"), 1000)
	stream := syntheticTrial(plan.policy, now, transport.Profile("tls"), 1000)
	for _, row := range []*pairTrial{&wire, &quic} {
		row.result = pairResult{Handshake:true, Timeout:true, Payload:"none"}
	}
	d := plan.decide(plan.policy, now, wire, quic, stream)
	if d.Recommended != "" || d.Reason != "inconclusive" || len(d.Rows)!=3 {
		t.Fatal("unsafe fallback",d)
	}
	for _, row := range d.Rows {
		if row.Cost != nil { t.Fatal("failed candidate ranked") }
		t.Logf("PAIR8 no safe datagram profile=%s reason=%s",row.Profile,row.Reason)
	}
	wire = syntheticTrial(plan.policy, now, transport.Wire, 1000)
	if plan.decide(plan.policy, now, wire, quic, stream).Recommended != transport.Wire {
		t.Fatal("healthy candidate failed to recover")
	}
}

func TestPairDecisionGates(t *testing.T) {
	plan,now := frozenFixture(t)
	p := plan.policy
	for _,tc := range []struct{
		name,reason string
		mutate func(*pairTrial)
	}{
		{"wrong leaf","identity mismatch",func(r *pairTrial){r.leaves[1][0]++}},
		{"role reversal","identity mismatch",func(r *pairTrial){r.request.From,r.request.To = r.request.To,r.request.From}},
		{"revoked","policy denied",func(r *pairTrial){r.revision--}},
		{"unknown version","policy denied",func(r *pairTrial){r.request.Profile="wireguard/2"}},
		{"fork","assignment changed",func(r *pairTrial){r.request.Fence.Digest[0]++}},
		{"generation","assignment changed",func(r *pairTrial){r.request.Fence.Generation++}},
		{"family","incompatible workload",func(r *pairTrial){r.request.Family=6}},
		{"stream","incompatible workload",func(r *pairTrial){r.request.Profile=transport.Profile("tls")}},
		{"expired","job expired",func(r *pairTrial){r.request.Until=now}},
		{"authentication","handshake failed",func(r *pairTrial){r.result.Handshake=false}},
		{"missing forward","missing forward delivery",func(r *pairTrial){r.result.Delivered[0]=0}},
		{"missing reverse","missing return delivery",func(r *pairTrial){r.result.Delivered[1]=0}},
		{"partial","incomplete compatibility check",func(r *pairTrial){r.result.Delivered[1]--}},
		{"timeout","incomplete compatibility check",func(r *pairTrial){r.result.Timeout=true}},
		{"canceled","incomplete compatibility check",func(r *pairTrial){r.result.Payload="canceled"}},
		{"different job","unbound measurements",func(r *pairTrial){r.window.job="other"}},
		{"compatibility only","insufficient attempts",func(r *pairTrial){r.window=pairWindow{}}},
		{"too few","insufficient attempts",func(r *pairTrial){r.window.attempts--}},
		{"too many","invalid attempt count",func(r *pairTrial){r.window.attempts++}},
		{"old","stale or invalid window",func(r *pairTrial){r.window.first=now.Add(-maxAge-time.Nanosecond)}},
		{"pre-plan","stale or invalid window",func(r *pairTrial){r.window.first=plan.start.Add(-1)}},
		{"future","stale or invalid window",func(r *pairTrial){r.window.last=now.Add(1)}},
		{"backwards","stale or invalid window",func(r *pairTrial){r.window.last=r.window.first.Add(-1)}},
		{"no load data","missing counters",func(r *pairTrial){r.window.capacity=0}},
		{"overflow","invalid counters",func(r *pairTrial){r.window.wireBytes=^uint32(0)}},
		{"load","capacity exhausted",func(r *pairTrial){r.window.busy=95}},
		{"bad payload","inconsistent payload accounting",func(r *pairTrial){r.window.payloadBytes--}},
		{"all lost","missing return delivery",func(r *pairTrial){r.window.rttUS=[pairRounds]uint32{}}},
		{"99 replies","insufficient returns",func(r *pairTrial){clear(r.window.rttUS[99:])}},
		{"p99","tail budget exceeded",func(r *pairTrial){r.window.rttUS[1],r.window.rttUS[2]=250001,250001}},
	} {
		t.Run(tc.name,func(t *testing.T){
			r := syntheticTrial(p,now,transport.Wire,1)
			tc.mutate(&r)
			d := plan.decide(p,now,r)
			if d.Recommended!="" || d.Reason!="inconclusive" || len(d.Rows)!=1 ||
				d.Rows[0].Cost!=nil || d.Rows[0].Reason!=tc.reason {t.Fatalf("gate: %+v",d)}
		})
	}
}

func TestPairFrozenBudgets(t *testing.T) {
	base,now := frozenFixture(t)
	p := base.policy
	p.lowData = true
	plan,err := freezePair(p,base.start)
	if err!=nil {t.Fatal(err)}
	a := syntheticTrial(p,now,transport.Wire,maxTailUS)
	a.window.first = now.Add(-maxAge)
	a.window.busy=94
	if d:=plan.decide(p,now,a);d.Recommended!=transport.Wire {t.Fatal(d)}
	a.window.wireBytes++
	if d:=plan.decide(p,now,a);d.Rows[0].Reason!="data budget exceeded" || d.Rows[0].Cost!=nil {t.Fatal(d)}
	p.lowData=false
	if d:=plan.decide(p,now,a);d.Recommended!="" || len(d.Rows)!=0 {t.Fatal("budget changed",d)}
	p=plan.policy
	p.wire=false
	if d:=plan.decide(p,now,a);d.Recommended!="" || len(d.Rows)!=0 {t.Fatal("revocation",d)}
	p=plan.policy
	if d:=plan.decide(p,p.expires,a);d.Recommended!="" || len(d.Rows)!=0 {t.Fatal("expiry",d)}
	if _,err:=freezePair(pairPolicy{},now);err==nil{t.Fatal("empty scope")}
	if d:=plan.decide(p,now,a,a);d.Reason!="ambiguous evidence"{t.Fatal(d)}
	if d:=plan.decide(p,now,a,a,a,a);d.Reason!="invalid candidate count"{t.Fatal(d)}
	if d:=plan.decide(p,now);d.Recommended!=""{t.Fatal(d)}
	p.delivery=pb.PairDelivery_PAIR_DELIVERY_STREAM
	stream,err:=freezePair(p,base.start)
	if err!=nil{t.Fatal(err)}
	tls:=syntheticTrial(p,now,transport.Profile("tls"),45000)
	if d:=stream.decide(p,now,a,tls);d.Recommended!=tls.request.Profile || d.Rows[1].Cost!=nil {t.Fatal(d)}
}

func TestPairRanking(t *testing.T) {
	plan,now:=frozenFixture(t)
	p:=plan.policy
	safe:=syntheticTrial(p,now,transport.Wire,40000)
	fast:=syntheticTrial(p,now,transport.Profile("udp"),20000,1,2,3)
	check:=func(a,b pairTrial, winner,why string) PairDecision {
		t.Helper()
		d:=plan.decide(p,now,a,b)
		if d.Recommended!=winner || d.Reason!=why || !reflect.DeepEqual(d,plan.decide(p,now,b,a)) {
			t.Fatalf("order-dependent or wrong choice: %+v",d)
		}
		return d
	}
	d:=check(safe,fast,transport.Wire,"lower gaming cost")
	if d.Rows[0].Cost.Total()!=41250 || d.Rows[1].Cost.Total()!=52656 ||
		d.Rows[1].Metrics.LongestBurst!=3 || d.Rows[1].Metrics.Returns!=125 {t.Fatal(d)}
	t.Logf("stable=%d fast-lossy=%d winner=%s",d.Rows[0].Cost.Total(),d.Rows[1].Cost.Total(),d.Recommended)
	// Same total. The lower-support candidate saves exactly the loss + burst penalty.
	tie:=syntheticTrial(p,now,transport.Profile("udp"),29532,0)
	check(tie,safe,transport.Wire,"more measured returns")
	tie=syntheticTrial(p,now,transport.Profile("udp"),40000)
	check(tie,safe,tie.request.Profile,"profile order")
	tie.window.first=tie.window.first.Add(-time.Second)
	check(tie,safe,transport.Wire,"fresher evidence")
	tie.window.first=safe.window.first
	tie.window.busy=90
	check(tie,safe,transport.Wire,"lower gaming cost")
	tie.window.busy=70
	tie.window.wireBytes+=128
	check(tie,safe,transport.Wire,"lower gaming cost")
	tie.window.wireBytes=safe.window.wireBytes
	tie.window.rttUS[126],tie.window.rttUS[127]=90000,90000
	d=check(tie,safe,transport.Wire,"lower gaming cost")
	m:=d.Rows[1].Metrics
	if m.MedianUS!=40000 || m.P95US!=40000 || m.P99US!=90000 || m.JitterUS!=393 ||
		d.Rows[1].Cost.Delay!=50000 || d.Rows[1].Cost.Variation!=786 {t.Fatal(m)}
	tie.window.busy=95
	check(tie,safe,transport.Wire,"only eligible profile")
}

func TestPairSampleFloor(t *testing.T) {
	plan,now:=frozenFixture(t)
	var prior uint64
	for lost:=0; lost<=pairRounds; lost++ {
		holes:=make([]int,lost)
		for i:=range holes {holes[i]=i}
		r:=syntheticTrial(plan.policy,now,transport.Wire,30000,holes...)
		d:=plan.decide(plan.policy,now,r)
		a:=d.Rows[0]
		if lost>28 {
			if a.Cost!=nil || d.Recommended!="" || d.Reason!="inconclusive" {
				t.Fatal("unsupported tail estimate",lost)
			}
			continue
		}
		if a.Cost==nil || a.Cost.Total()<=prior || a.Metrics.LongestBurst!=lost ||
			a.Metrics.P99US!=30000 || a.Metrics.SupportPermille!=(128-lost)*1000/128 {
			t.Fatal("non-monotone loss or confidence",lost,a)
		}
		prior=a.Cost.Total()
	}
}

// Exercise the real PAIR2 authority and PAIR3 frame checker with an in-memory
// channel. Synthetic timings are independent of runner or database speed.
func TestEnrolledDecision(t *testing.T) {
    exerciseEnrolledDecision(t,nil)
}

type reviewFixture func(*Controller,string,PairRequest) (pairview.Job,func())

func exerciseEnrolledDecision(t *testing.T, operator reviewFixture, activation ...*activationCase) {
	withPair(t,&pairFixture{
		prepare:func(string)[2][32]byte{return [2][32]byte{{1},{2}}},
		run:func(c *Controller,dir,_ string,clients [2]pb.FabricClient,r PairRequest,_ []fabric.Member){
			r.Bytes=transport.MaxPairBytes
			p:=pairPolicy{nodes:[2]string{r.From,r.To},fence:r.Fence,revision:1,family:r.Family,
				delivery:r.Workload().Delivery,wire:true,expires:r.Until}
			for i,name:=range []string{"client","unrelated"}{
				id,err:=load(filepath.Join(dir,name))
				if err!=nil{t.Fatal(err)}
				p.leaves[i]=sha256.Sum256(id.tls.Certificates[0].Certificate[0])
			}
            review:=pairview.Job{From:r.From,To:r.To,Generation:"7",Profile:r.Profile,Family:int(r.Family),ID:"0123456789abcdef0123456789abcdef"}
            var retrieve func()
            if operator!=nil {
                review,retrieve=operator(c,dir,r)
            }else{
            if _,err:=c.db.ExecContext(t.Context(),`CREATE TEMP TABLE rx_pair_reviews(
                profile text, family integer, evidence jsonb, trial text UNIQUE, outcome text, forward_state text, reverse_state text, expires timestamptz, created timestamptz,
                id text PRIMARY KEY,src text,dst text,pin bytea)`);err!=nil{t.Fatal(err)}
            }
            reviews:=[]pairview.Job{review}
            if len(activation)>1{
                p.quic=true
                second:=review
                second.Profile=transport.Profile("udp")
                second.ID="abcdef0123456789abcdef0123456789"
                reviews=append(reviews,second)
            }
            if operator==nil{
                for _,job:=range reviews{
                    if _,err:=c.db.ExecContext(t.Context(),`INSERT INTO rx_pair_reviews(id,src,dst,pin,expires,created,profile,family)
                        VALUES($1,$2,$3,$4,$5,clock_timestamp(),$6,$7)`,job.ID,r.From,r.To,r.Fence.Digest[:],r.Until,job.Profile,r.Family);err!=nil{t.Fatal(err)}
                }
            }
            var qualified []*qualification
            plan,err:=freezePair(p,time.Now())
            if err!=nil{t.Fatal(err)}
            for index,review:=range reviews{
            r.Profile=review.Profile
            claimed,j,err:=c.ClaimReview(t.Context(),r)
            if claimed!=review{t.Fatal("wrong review",err)}
			if err!=nil{t.Fatal(err)}
			defer j.Cancel()
			done:=make(chan error,2)
			for i,client:=range clients{
				offers:=transport.WireInventory()
                if index==1{offers=[]*pb.PairCapability{{Profile:r.Profile,AddressFamily:r.Family,Delivery:p.delivery,CanInitiate:true,CanRespond:true}}}
                go func(){done<-awaitPair(t.Context(),client,p.nodes[i],j.ID(),r.Fence,offers)}()
			}
			select{
			case <-j.Ready():
			case <-j.Done():t.Fatal("job expired")
			case err:=<-done:t.Fatal("premature exit",err)
			}
			// The controller starts and finishes the bound review.
			open:=func(context.Context)([2]pairLane,error){
				var lanes [2]pairLane
				for i:=range lanes{
					q:=make(chan []byte,samples)
					lanes[i].send=func(b []byte)error{q<-b;return nil}
					lanes[1-i].receive=func(ctx context.Context)([]byte,error){
						select{case b:=<-q:return b,nil;case <-ctx.Done():return nil,ctx.Err()}
					}
				}
				return lanes,nil
			}
			measure:=func(context.Context)pairWindow{
				w:=syntheticTrial(p,time.Now(),r.Profile,uint32(30000+index*20000)).window
				w.job,w.first=j.ID(),w.last
				return w
			}
            var row pairTrial
            var q *qualification
            if len(activation)==0 {
                row,err=c.completeReview(t.Context(),review,j,plan,open,measure,func()pairPolicy{return p})
            }else{
                auth:=activation[index].configure(t,c,p)
                activation[index].inventory.profile=r.Profile
                q,err=auth.qualify(t.Context(),review,j,plan,open,measure)
                if err==nil{row=q.row}
            }
			if err!=nil{t.Fatal(err)}
			for range clients{if err:=<-done;err!=nil{t.Fatal(err)}}
			if d:=plan.decide(p,time.Now(),row);d.Recommended!=r.Profile{t.Fatal(d)}
			if _,err:=j.Reserve(1);err==nil{t.Fatal("finished job still authorized")}
            if err:=c.publishReview(t.Context(),review,plan,p,row);err==nil{t.Fatal("duplicate result")}
            if retrieve!=nil {retrieve();return}
            if len(activation)>1{qualified=append(qualified,q);continue}
            if len(activation)==1{activation[0].check(t,q)}
            var passed bool
            if err:=c.db.QueryRowContext(t.Context(),`SELECT outcome='passed' AND forward_state='passed'
                AND reverse_state='passed' AND evidence->'Window'->>'P95US'='30000' FROM rx_pair_reviews WHERE id=$1`,review.ID).Scan(&passed);err!=nil || !passed{t.Fatal("projection",err)}
            }
            if len(qualified)>0{exerciseFailover(t,activation,qualified)}
		},
	})
}
