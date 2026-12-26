// Package pairview defines the operator projection. No addresses, raw errors,
// keys or account identifiers belong in this wire contract.
package pairview

import "regexp"

type Job struct {
    From, To string
    Generation string
    ID string
}

type Report struct {
    Job Job
    State, Forward, Reverse string
    Expires int64
}

var node = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}$")
var generation = regexp.MustCompile("^[1-9][0-9]{0,19}$")
var identifier = regexp.MustCompile("^[a-f0-9]{32}$")

func (j Job) Valid() bool {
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
    return r.Job.Valid() && r.Job.ID!="" && r.Expires>0 &&
        (r.State!="passed" || r.Forward=="passed" && r.Reverse=="passed")
}
