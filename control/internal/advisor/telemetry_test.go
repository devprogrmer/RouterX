package advisor

import (
    "encoding/json"
    "strings"
    "testing"
    "time"
)

func TestObservationContract(t *testing.T) {
    w := window()
    w.Evidence = Evidence{100,100,100,100,100,10,3,3,8,1,true,true}
    now := time.Unix(100,0)
    if !w.Trusted(now) { t.Fatal("complete cohort") }
    data,_ := json.Marshal(struct{Window Window}{w})
    if !Complete(data,w) { t.Fatal("complete wire observation") }
    for _, replacement := range []string{"", `"LoadPct":null,`, `"LoadPct":1,"LoadPct":0,`, `"address":"private",`, `"loadpct":0,`} {
        if Complete([]byte(strings.Replace(string(data),`"LoadPct":0,`,replacement,1)),w) { t.Fatal(replacement) }
    }
    for _, change := range []func(*Window){
        func(x *Window){x.Evidence.HealthAt=69},
        func(x *Window){x.Evidence.ISPAt=101},
        func(x *Window){x.Evidence.IncidentAt=85},
        func(x *Window){x.Evidence.Participants=9},
        func(x *Window){x.Evidence.PrimaryVotes=10},
        func(x *Window){x.Evidence.PrimaryUp=false},
        func(x *Window){x.Primary.RecentFailures=101},
        func(x *Window){x.Reserve.TailMS=1},
        func(x *Window){x.Evidence=Evidence{}},
    } {
        bad:=w
        change(&bad)
        if bad.Trusted(now) { t.Fatal(bad) }
    }
    w.Evidence.PrimaryVotes,w.Evidence.ReserveVotes=1,8
    if w.Trusted(now) { t.Fatal("contradictory cohort") }
}
