package platform

import (
    "strings"
    "time"
    _ "time/tzdata"
)

type financialClock struct {
    Calendar, Zone string
    StartMinute int
}

type financialWindow struct { Day, NextDay, Month, NextMonth time.Time }

func (c financialClock) location() (*time.Location,error) {
    if c.Calendar!="jalali" && c.Calendar!="gregorian" || c.StartMinute<0 || c.StartMinute>=1440 ||
        len(c.Zone)>64 || c.Zone!="UTC" && !strings.Contains(c.Zone,"/") ||
        strings.Contains(c.Zone,"..") || strings.HasPrefix(c.Zone,"/") ||
        strings.HasPrefix(c.Zone,"right/") || strings.HasPrefix(c.Zone,"posix/") {return nil,denied}
    return time.LoadLocation(c.Zone)
}

// UTC dates here are civil labels only. Resolve each boundary separately.
// Choose the later occurrence in a fold and the first available minute in a gap.
func (c financialClock) boundary(date time.Time,loc *time.Location)(time.Time,error){
    label:=date.Add(time.Duration(c.StartMinute)*time.Minute)
    var best time.Time
    bestMinute:=1440
    for n:=-15*60;n<=15*60;n++{
        instant:=label.Add(time.Duration(n)*time.Minute)
        wall:=instant.In(loc)
        if wall.Year()!=date.Year() || wall.YearDay()!=date.YearDay(){continue}
        minute:=wall.Hour()*60+wall.Minute()
        if minute>=c.StartMinute && minute<=bestMinute{best,bestMinute=instant,minute}
    }
    if best.IsZero(){return time.Time{},denied}
    return best,nil
}

// Borkowski, The Persian calendar for 3000 years, Table II.
// Restrict the 33-year pattern to a bounded modern interval. Never extrapolate
// across a break year. 1403-01-01 was 2024-03-20.
func jalaliMonth(date time.Time)(time.Time,time.Time,error){
    if date.Year()<1970 || date.Year()>2200{return time.Time{},time.Time{},denied}
    start:=time.Date(2024,3,20,0,0,0,0,time.UTC)
    length:=func(year int)int{
        switch year%33{case 1,5,9,13,17,22,26,30:return 366}
        return 365
    }
    y:=1403
    for date.Before(start){y--;start=start.AddDate(0,0,-length(y))}
    for !date.Before(start.AddDate(0,0,length(y))){start=start.AddDate(0,0,length(y));y++}
    for m:=1;m<=12;m++{
        days:=30
        if m<=6{days=31}else if m==12{days=length(y)-336}
        end:=start.AddDate(0,0,days)
        if date.Before(end){return start,end,nil}
        start=end
    }
    return time.Time{},time.Time{},denied
}

func (c financialClock) window(now time.Time)(financialWindow,error){
    var w financialWindow
    loc,e:=c.location()
    if e!=nil{return w,e}
    y,m,d:=now.In(loc).Date()
    date:=time.Date(y,m,d,0,0,0,0,time.UTC)
    if w.Day,e=c.boundary(date,loc);e!=nil{return w,e}
    if now.Before(w.Day){
        date=date.AddDate(0,0,-1)
        if w.Day,e=c.boundary(date,loc);e!=nil{return w,e}
    }
    if w.NextDay,e=c.boundary(date.AddDate(0,0,1),loc);e!=nil{return w,e}
    first:=date.AddDate(0,0,1-date.Day())
    next:=first.AddDate(0,1,0)
    if c.Calendar=="jalali"{
        if first,next,e=jalaliMonth(date);e!=nil{return w,e}
    }
    if w.Month,e=c.boundary(first,loc);e!=nil{return w,e}
    if w.NextMonth,e=c.boundary(next,loc);e!=nil{return w,e}
    if now.Before(w.Day)||!now.Before(w.NextDay)||now.Before(w.Month)||!now.Before(w.NextMonth){return w,denied}
    return w,nil
}
