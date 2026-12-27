package advisor

import "time"

// Advice contains fixed review codes only. It is never an execution input.
type Advice struct {
    Domain, Path, Reason, Suggestion string
    Confidence int
    Samples uint16
    CandidateTransport uint8 `json:",omitempty"`
}

func Guidance(w Window, d Action, now time.Time) ([]Advice,error) {
    if !w.Trusted(now) { return nil,Invalid }
    reason,err:=Explain(w)
    if err!=nil {return nil,err}
    if reason.Path=="both" || reason.Path=="neither" {
        if d.Delta!=0 {return nil,Invalid}
        return nil,nil
    }
    if d.Confidence<85 || d.Confidence>100 || d.Delta==0 || d.Delta>5 || d.Delta< -5 ||
        (d.Delta>0)!=(reason.Path=="reserve") {return nil,Invalid}
    worse,better,to:=w.Reserve,w.Primary,"prefer_primary"
    if d.Delta<0 {worse,better,to=w.Primary,w.Reserve,"prefer_reserve"}
    if unusable(better) {return nil,Invalid}
    var out []Advice
    add:=func(domain,why,what string,transport uint8){
        out=append(out,Advice{domain,reason.Path,why,what,d.Confidence,min(worse.Samples,better.Samples),transport})
    }
    add("routing",reason.Reason,to,0)
    if worse.Transport!=better.Transport && !better.Drift && better.RecentFailures==0 &&
        (worse.TailMS>better.TailMS || worse.LossPermille>better.LossPermille) {
        add("transport","paired_degradation","probe_alternative",better.Transport)
    }
    if worse.Incidents>0 || worse.Drift {
        cause:="incident_recurrence"
        if worse.Drift {cause="configuration_drift"}
        add("incident",cause,"inspect_incident_timeline",0)
    }
    if worse.RecentFailures>=2 || worse.Drift {
        add("topology","link_instability","review_disjoint_backup",0)
    }
    if worse.LoadPct>=90 {add("capacity","load_pressure","review_additional_capacity",0)}
    return out,nil
}
