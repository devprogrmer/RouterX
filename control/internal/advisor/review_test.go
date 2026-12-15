package advisor

import "testing"

func TestExplain(t *testing.T) {
	good:=Sample{Samples:30,Transport:1,MedianMS:40,TailMS:50}
	for _,tc:=range []struct{
		change func(*Sample)
		reason string
	}{
		{func(s *Sample){s.Drift=true;s.LoadPct=99},"drift"},
		{func(s *Sample){s.LoadPct=95},"saturated"},
		{func(s *Sample){s.LossPermille=300;s.LoadPct=99},"severe_loss"},
		{func(s *Sample){s.MedianMS=90;s.TailMS=90},"median"},
		{func(s *Sample){s.TailMS=140},"tail"},
		{func(s *Sample){s.JitterMS=21},"jitter"},
		{func(s *Sample){s.LossPermille=25},"loss"},
		{func(s *Sample){s.LoadPct=50},"capacity"},
		{func(s *Sample){s.RecentFailures=2},"failures"},
		{func(s *Sample){s.Incidents=6},"incidents"},
	}{
		bad:=good
		tc.change(&bad)
		for _,path:=range []string{"primary","reserve"}{
			w:=Window{Primary:bad,Reserve:good}
			if path=="reserve"{w.Primary,w.Reserve=w.Reserve,w.Primary}
			got,e:=Explain(w)
			if e!=nil || got!=(Review{path,tc.reason}){t.Fatalf("%s %s: %v %v",path,tc.reason,got,e)}
		}
	}
	near:=good
	near.JitterMS=12
	if got,e:=Explain(Window{Primary:good,Reserve:near});e!=nil||got!=(Review{"neither","stable"}){t.Fatal(got,e)}
	near.Drift=true
	if got,e:=Explain(Window{Primary:near,Reserve:near});e!=nil||got!=(Review{"both","unavailable"}){t.Fatal(got,e)}
	if _,e:=Explain(Window{});e!=Invalid{t.Fatal("missing samples accepted")}
}
