package syncer

import (
    "context"
    "encoding/json"
    "strconv"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/pairview"
    "github.com/devprogrmer/RouterX/control/internal/transport"
)

// No request body or peer supplies a state. Derive direction labels from
// unique compatibility frames, and suitability only from the frozen decision.
func (plan pairPlan) report(current pairPolicy, now time.Time, job pairview.Job, row pairTrial) pairview.Report {
    r:=pairview.Report{Job:job,State:"denied",Forward:"skipped",Reverse:"skipped",
        Expires:min(row.request.Until.Unix(),now.Add(maxAge).Unix())}
    if !job.Valid() || job.ID=="" || row.job=="" || current!=plan.policy ||
        job.Generation!=strconv.FormatUint(current.fence.Generation,10) ||
        job.Profile!=row.request.Profile || job.Family!=int(row.request.Family) || job.From!=row.request.From || job.To!=row.request.To || plan.binding(row)!="" ||
        plan.start.IsZero() || now.Before(plan.start){return r}
    if !now.Before(current.expires) || !now.Before(row.request.Until){
        r.State="expired"
        return r
    }
    a:=row.result
    r.Evidence=&pairview.Measurements{Observed:now.Unix(),Authenticated:a.Handshake,Delivered:a.Delivered,Expected:samples}
    switch {
    case a.Payload=="canceled":r.State="cancelled";return r
    case !a.Handshake && a.Timeout:r.State="timeout";return r
    case !a.Handshake:r.State="auth_failed";return r
    }
    direction:=func(n int)string{
        if n==samples{return "passed"}
        if n>0 && n<samples{return "partial"}
        if a.Timeout{return "timeout"}
        return "inconclusive"
    }
    r.Forward,r.Reverse=direction(a.Delivered[0]),direction(a.Delivered[1])
    decision:=plan.decide(current,now,row)
    r.State="inconclusive"
    switch {
    case a.Timeout:r.State="timeout"
    case a.Payload=="partial":r.State="partial"
    case decision.Recommended==row.request.Profile && decision.Recommended!="":
        r.State="passed"
        m:=decision.Rows[0].Metrics
        r.Evidence.Observed=row.window.first.Unix()
        r.Evidence.Window=&pairview.Window{MedianUS:m.MedianUS,P95US:m.P95US,P99US:m.P99US,JitterUS:m.JitterUS,
            OverheadPermille:m.OverheadPermille,Returns:m.Returns,Attempts:row.window.attempts,SupportPermille:m.SupportPermille}
        r.Expires=min(r.Expires,row.window.first.Add(maxAge).Unix())
    case len(decision.Rows)==1:
        switch decision.Rows[0].Reason{
        case "capacity exhausted","tail budget exceeded","data budget exceeded":r.State="degraded"
        case "stale or invalid window":r.State,r.Forward,r.Reverse="expired","skipped","skipped"
        }
    }
    return r
}

// ClaimReview selects a pending operator request for one already approved
// controller workload. The queue supplies neither endpoints nor test budgets.
func (c *Controller) ClaimReview(ctx context.Context, req PairRequest)(pairview.Job,PairJob,error){
    var job pairview.Job
    if c.db==nil || !req.Valid(time.Now()){return job,PairJob{},transport.ErrPair}
    err:=c.db.QueryRowContext(ctx,`SELECT id,src,dst,profile,family FROM rx_pair_reviews
        WHERE pin=$1 AND src=$2 AND dst=$3 AND profile=$4 AND family=$5
        AND trial IS NULL AND outcome IS NULL AND expires>clock_timestamp()
        ORDER BY created,id LIMIT 1`,req.Fence.Digest[:],req.From,req.To,req.Profile,req.Family).
        Scan(&job.ID,&job.From,&job.To,&job.Profile,&job.Family)
    if err!=nil{return pairview.Job{},PairJob{},err}
    job.Generation=strconv.FormatUint(req.Fence.Generation,10)
    trial,err:=c.BeginReview(ctx,job,req)
    return job,trial,err
}

// BeginReview keeps operator and controller IDs separate. Bind a new
// controller job before handing the ID to either authenticated peer.
func (c *Controller) BeginReview(ctx context.Context, job pairview.Job, req PairRequest) (PairJob,error) {
    if !job.Valid() || job.ID=="" || job.Profile!=req.Profile || job.Family!=int(req.Family) || job.From!=req.From || job.To!=req.To ||
        job.Generation!=strconv.FormatUint(req.Fence.Generation,10){return PairJob{},transport.ErrPair}
    trial,err:=c.BeginPair(ctx,req)
    if err!=nil{return PairJob{},err}
    result,err:=c.db.ExecContext(ctx,`UPDATE rx_pair_reviews SET trial=$1 WHERE id=$2 AND src=$3 AND dst=$4
        AND pin=$5 AND profile=$6 AND family=$7 AND expires>clock_timestamp() AND outcome IS NULL AND trial IS NULL`,
        trial.ID(),job.ID,job.From,job.To,req.Fence.Digest[:],req.Profile,req.Family)
    if err==nil {
        if n,e:=result.RowsAffected();e==nil && n==1{
            go c.observeReview(trial,job.ID)
            return trial,nil
        }
    }
    trial.Cancel()
    return PairJob{},transport.ErrPair
}

func (c *Controller) observeReview(trial PairJob,id string){
    timer:=time.NewTicker(250*time.Millisecond)
    defer timer.Stop()
    for {
        select{
        case <-trial.Done():return
        case <-timer.C:
            ctx,cancel:=context.WithTimeout(trial.state.ctx,time.Second)
            var live bool
            err:=c.db.QueryRowContext(ctx,`SELECT EXISTS(SELECT FROM rx_pair_reviews
                WHERE id=$1 AND trial=$2 AND expires>clock_timestamp() AND outcome IS NULL)`,id,trial.ID()).Scan(&live)
            cancel()
            if err!=nil || !live{trial.Cancel();return}
        }
    }
}

// completeReview owns the transition from an enrolled ready job to a
// one-shot operator report. Adapters are controller-owned. The operator
// supplies no callback, address, measurement, credential or policy override.
func (c *Controller) completeReview(ctx context.Context, job pairview.Job, j PairJob, plan pairPlan,
    open func(context.Context)([2]pairLane,error), measure func(context.Context)pairWindow,
    current func()pairPolicy)(pairTrial,error){
    if j.state==nil || current==nil || j.state.registry!=c.pairs{return pairTrial{},transport.ErrPair}
    defer j.Cancel()
    if current()!=plan.policy{return pairTrial{},transport.ErrPair}
    if err:=j.Start();err!=nil{return pairTrial{},err}
    row,err:=plan.compareTrial(j,open,measure)
    if err!=nil{return pairTrial{},err}
    if err=c.publishReview(ctx,job,plan,current(),row);err!=nil{return pairTrial{},err}
    return row,nil
}

// publishReview runs on the trusted controller after compareTrial finishes.
// A single prepared review accepts exactly one matching, post-request trial.
// Cancellation deletes the destination. A competing writer cannot overwrite it.
func (c *Controller) publishReview(ctx context.Context, job pairview.Job, plan pairPlan, current pairPolicy, row pairTrial) error {
    r:=plan.report(current,time.Now(),job,row)
    if !r.Valid() || r.State=="denied" || r.State=="expired" || c.db==nil{return transport.ErrPair}
    evidence,err:=json.Marshal(r.Evidence)
    if err!=nil{return err}
    pin:=current.fence.Digest
    result,err:=c.db.ExecContext(ctx,`UPDATE rx_pair_reviews SET evidence=$13,outcome=$1,forward_state=$2,reverse_state=$3,
        expires=least(expires,to_timestamp($4))
        WHERE id=$5 AND src=$6 AND dst=$7 AND pin=$8 AND outcome IS NULL
        AND trial=$12 AND created<=$9 AND expires>clock_timestamp() AND to_timestamp($4)>clock_timestamp()
        AND EXISTS(SELECT FROM rx_fabric_heads WHERE authority=$10 AND generation=$11 AND NOT paused
          AND sha256(substring(snapshot FROM 1 FOR octet_length(snapshot)-64))=$8)`,
        r.State,r.Forward,r.Reverse,r.Expires,job.ID,job.From,job.To,pin[:],plan.start,[]byte(c.pairs.service.root),current.fence.Generation,row.job,evidence)
    if err!=nil{return err}
    if n,e:=result.RowsAffected();e!=nil || n!=1{return transport.ErrPair}
    return nil
}
