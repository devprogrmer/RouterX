// Package pairview defines the operator projection. No addresses, raw errors,
// keys or account identifiers belong in this wire contract.
package pairview

import "regexp"

type Job struct {
    From, To string
    Generation string
    ID, Profile string
    Family int
}

// Measurements are optional. A zero value is never substituted for a
// statistic the controller could not compute.
type Measurements struct {
    Observed int64
    Authenticated bool
    Delivered [2]int
    Expected int
    Window *Window
}
type Window struct {
    MedianUS, P95US, P99US, JitterUS uint64
    OverheadPermille uint64
    Returns, Attempts, SupportPermille int
}

type Report struct {
    Evidence *Measurements
    Job Job
    State, Forward, Reverse string
    Expires int64
}

var node = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}$")
var generation = regexp.MustCompile("^[1-9][0-9]{0,19}$")
var identifier = regexp.MustCompile("^[a-f0-9]{32}$")

func (j Job) Valid() bool {
    if j.Profile!="wireguard/1" && j.Profile!="quic-datagram/1" && j.Profile!="tls-stream/1"{return false}
    if j.Family!=4 && j.Family!=6{return false}
    return node.MatchString(j.From) && node.MatchString(j.To) && j.From != j.To &&
        generation.MatchString(j.Generation) && (j.ID == "" || identifier.MatchString(j.ID))
}

var Labels = map[string][2]string{
    "running":{"Checking","در حال بررسی"},
    "ready":{"Ready for review","آمادهٔ بررسی"},
    "skipped":{"Skipped","انجام نشد"},
    "unsupported":{"Unsupported","پشتیبانی نمی‌شود"},
    "denied":{"Denied","دسترسی رد شد"},
    "auth_failed":{"Authentication failed","احراز هویت ناموفق بود"},
    "timeout":{"Timed out","مهلت به پایان رسید"},
    "partial":{"Partial","ناقص"},
    "degraded":{"Degraded","افت کیفیت"},
    "passed":{"Passed","موفق"},
    "inconclusive":{"Inconclusive","نتیجه نامشخص است"},
    "expired":{"Expired","منقضی شد"},
    "cancelled":{"Cancelled","لغو شد"},
}

func (r Report) Valid() bool {
    for _, state := range []string{r.State,r.Forward,r.Reverse} {
        if _,ok:=Labels[state]; !ok { return false }
    }
    if e:=r.Evidence;e!=nil{
        if e.Observed<=0 || e.Expected<1 || e.Expected>128{return false}
        for _,n:=range e.Delivered{if n<0 || n>e.Expected{return false}}
        if w:=e.Window;w!=nil && (w.Returns<100 || w.Returns>w.Attempts || w.Attempts!=128 ||
            w.SupportPermille!=w.Returns*1000/w.Attempts || w.MedianUS>w.P95US || w.P95US>w.P99US){return false}
    }
    if r.State=="passed"{
        e:=r.Evidence
        if e==nil || !e.Authenticated || e.Window==nil || e.Delivered!=[2]int{e.Expected,e.Expected}{return false}
    }
    return r.Job.Valid() && r.Job.ID!="" && r.Expires>0 &&
        (r.State!="passed" || r.Forward=="passed" && r.Reverse=="passed")
}
