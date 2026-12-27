package advisor

import (
    "bytes"
    "encoding/json"
    "strings"
    "time"
)

// Evidence is an operator attestation for this logical pair. Votes are
// distinct consenting participants over the last 14 days, in the same slot.
// No cohort key, participant, node or address is accepted.
type Evidence struct {
    RouteAt, HealthAt, IncidentAt, ConfigAt, ISPAt int64
    Participants, Days, Recent, PrimaryVotes, ReserveVotes uint16
    PrimaryUp, ReserveUp bool
}

func (w Window) Trusted(now time.Time) bool {
    e:=w.Evidence
    for _,at:=range []int64{e.RouteAt,e.HealthAt,e.IncidentAt,e.ConfigAt,e.ISPAt} {
        if at<=0 || at>w.End || at<now.Unix()-30 || at<w.End-5 || w.End>now.Unix() { return false }
    }
    n,p,r:=int(e.Participants),int(e.PrimaryVotes),int(e.ReserveVotes)
    if n<10 || e.Days<3 || e.Days>14 || e.Days>e.Participants || e.Recent<3 ||
        e.Recent>e.Participants || int(e.Days)>n-int(e.Recent)+2 || p+r>n ||
        !e.PrimaryUp || !e.ReserveUp { return false }
    a,ok:=cost(w.Primary)
    b,valid:=cost(w.Reserve)
    if !ok || !valid || w.Primary.RecentFailures>w.Primary.Samples || w.Reserve.RecentFailures>w.Reserve.Samples { return false }
    // Contradictory strong cohort evidence requires operator investigation.
    return !(p*4>=3*n && a-b>=25 || r*4>=3*n && b-a>=25)
}

// UniqueJSON rejects ambiguous object keys before Go's case-insensitive
// decoding. Bound nesting even for unknown provider metadata.
func UniqueJSON(data []byte) bool {
    d:=json.NewDecoder(bytes.NewReader(data))
    var value func(int) bool
    value=func(depth int) bool {
        if depth>16 { return false }
        token,err:=d.Token()
        if err!=nil { return false }
        delim,ok:=token.(json.Delim)
        if !ok { return true }
        seen:=map[string]bool{}
        for d.More() {
            if delim=='{' {
                key,err:=d.Token()
                name,ok:=key.(string)
                name=strings.ToLower(name)
                if err!=nil || !ok || seen[name] { return false }
                seen[name]=true
            }
            if !value(depth+1) { return false }
        }
        _,err=d.Token()
        return err==nil
    }
    return json.Valid(data) && value(0)
}

// Complete compares the actual JSON tree with the typed projection. A
// missing zero, explicit null, alias or extra field changes the projection.
func Complete(data []byte,w Window) bool {
    var wire map[string]any
    if !UniqueJSON(data) || json.Unmarshal(data,&wire)!=nil { return false }
    for key:=range wire {
        if key!="Pair" && key!="Revision" && key!="Window" {return false}
    }
    raw,_:=json.Marshal(w)
    var expected any
    if json.Unmarshal(raw,&expected)!=nil { return false }
    a,_:=json.Marshal(wire["Window"])
    b,_:=json.Marshal(expected)
    return bytes.Equal(a,b)
}
