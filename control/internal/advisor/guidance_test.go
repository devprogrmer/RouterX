package advisor

import (
    "testing"
    "time"
)

func TestAdviceBoundaries(t *testing.T) {
    w:=window()
    w.Evidence=Evidence{100,100,100,100,100,10,3,3,8,1,true,true}
    w.Reserve.Incidents=2
    w.Reserve.RecentFailures=3
    w.Reserve.LoadPct=91
    now:=time.Unix(100,0)
    got,err:=Guidance(w,Action{3,90,"model"},now)
    if err!=nil || len(got)!=5 {t.Fatal(got,err)}
    for i,kind:=range []string{"routing","transport","incident","topology","capacity"} {
        if got[i].Domain!=kind || got[i].Path!="reserve" || got[i].Confidence!=90 ||
            got[i].Samples!=100 || got[i].Reason=="" || got[i].Suggestion=="" {t.Fatal(got)}
    }
    for _,d:=range []Action{{3,84,"model"},{-1,100,"model"},{6,100,"model"},{3,101,"model"},{0,95,"model"}} {
        if _,err:=Guidance(w,d,now);err==nil {t.Fatal(d)}
    }
    if _,err:=Guidance(w,Action{3,90,"model"},now.Add(31*time.Second));err==nil {t.Fatal("expired")}
    w.Primary=w.Reserve
    if got,err:=Guidance(w,Action{Source:"hold"},now);err!=nil || len(got)!=0 {t.Fatal(got,err)}
}
