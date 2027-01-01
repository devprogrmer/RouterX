package platform

import (
    "testing"
    "time"
)

func TestFinancialClock(t *testing.T){
    parse:=func(s string)time.Time{
        d,e:=time.Parse(time.RFC3339,s)
        if e!=nil{t.Fatal(e)}
        return d
    }
    c:=financialClock{"jalali","Asia/Tehran",0}
    for _,tc:=range []struct{at,month,next string}{
        {"2025-03-20T20:29:59Z","2025-02-18T20:30:00Z","2025-03-20T20:30:00Z"},
        {"2025-03-20T20:30:00Z","2025-03-20T20:30:00Z","2025-04-20T20:30:00Z"},
        {"2026-03-20T20:29:59Z","2026-02-19T20:30:00Z","2026-03-20T20:30:00Z"},
        {"2024-03-19T20:30:00Z","2024-03-19T20:30:00Z","2024-04-19T20:30:00Z"},
    }{
        w,e:=c.window(parse(tc.at))
        if e!=nil || !w.Month.Equal(parse(tc.month)) || !w.NextMonth.Equal(parse(tc.next)){t.Fatal(tc,w,e)}
    }
    c=financialClock{"gregorian","America/New_York",150}
    w,e:=c.window(parse("2024-03-10T07:00:00Z"))
    if e!=nil || !w.Day.Equal(parse("2024-03-10T07:00:00Z")) || w.NextDay.Sub(w.Day)!=23*time.Hour+30*time.Minute{t.Fatal("gap",w,e)}
    c.StartMinute=90
    w,e=c.window(parse("2024-11-03T05:45:00Z"))
    if e!=nil || !w.NextDay.Equal(parse("2024-11-03T06:30:00Z")) || w.NextDay.Sub(w.Day)!=25*time.Hour{t.Fatal("fold",w,e)}
    c=financialClock{"gregorian","UTC",0}
    w,e=c.window(parse("2024-02-29T12:00:00Z"))
    if e!=nil || w.NextMonth.Sub(w.Month)!=29*24*time.Hour{t.Fatal("leap day",w,e)}
    for _,bad:=range []financialClock{{"jalali","Local",0},{"jalali","UTC",1440},{"invalid","UTC",0},{"jalali","../etc",0}}{
        if _,e:=bad.window(time.Now());e==nil{t.Fatal("unsafe clock",bad)}
    }
}
