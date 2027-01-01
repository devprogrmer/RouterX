package platform

import (
    "context"
    "database/sql"
    "time"
)

// A channel receives an opaque key, a recipient account and neutral text.
// No payment command or raw financial object crosses this boundary.
type alertTransport interface {
    deliver(ctx context.Context,key string,recipient int64,en,fa string)(string,error)
}

func (s *Store) DeliverAlerts(ctx context.Context)error{
    scheduleErr:=s.scheduleAlerts(ctx)
    // A crash after handoff is not evidence of non-delivery.
    if _,err:=s.db.ExecContext(ctx,`UPDATE rx_notice_delivery SET status='unknown',updated=clock_timestamp()
        WHERE status='sending' AND updated<clock_timestamp()-interval '5 minutes'`);err!=nil{return err}
    for range 20{
        var id,channel,fallback,en,fa string
        var recipient int64
        err:=s.db.QueryRowContext(ctx,`WITH next AS (
            SELECT d.id,n.account,p.en,p.fa,p.fallback FROM rx_notice_delivery d
            JOIN rx_notice_routes p ON p.revision=d.route JOIN rx_notices n ON n.id=d.notice
            WHERE d.status='queued' ORDER BY d.critical DESC,d.updated LIMIT 1 FOR UPDATE OF d SKIP LOCKED
        ) UPDATE rx_notice_delivery d SET status='sending',updated=clock_timestamp()
            FROM next WHERE d.id=next.id RETURNING d.id::text,d.channel,next.fallback,next.account,next.en,next.fa`).
            Scan(&id,&channel,&fallback,&recipient,&en,&fa)
        if err==sql.ErrNoRows{return scheduleErr}
        if err!=nil{return err}
        var allowed bool
        if err=s.db.QueryRowContext(ctx,`SELECT EXISTS(SELECT FROM rx_accounts WHERE id=$1 AND NOT blocked AND role='admin')
            OR EXISTS(SELECT FROM rx_live_refund_finance WHERE account=$1)`,recipient).Scan(&allowed);err!=nil{return err}
        outcome:="failed"
        if transport:=s.alertChannels[channel];transport!=nil && allowed{
            send,cancel:=context.WithTimeout(ctx,2*time.Second)
            status,e:=transport.deliver(send,id,recipient,en,fa)
            cancel()
            outcome="unknown"
            if e==nil && (status=="submitted" || status=="delivered" || status=="failed"){outcome=status}
        }
        if err=s.transaction(ctx,func(tx *sql.Tx)error{
            var critical bool
            if e:=tx.QueryRowContext(ctx,`UPDATE rx_notice_delivery SET status=$2,updated=clock_timestamp()
                WHERE id=$1 AND status='sending' RETURNING critical`,id,outcome).Scan(&critical);e!=nil{return e}
            if outcome!="failed" && outcome!="unknown"{return nil}
            if critical{
                // Record failure internally only. Never recurse into the broken channel.
                if _,e:=tx.ExecContext(ctx,`INSERT INTO rx_notices(account,event,en,fa)
                    SELECT id,'delivery.failure.'||$1::text,'Critical notification delivery needs review.',
                    'تحویل اعلان حیاتی نیاز به بررسی دارد.' FROM rx_accounts WHERE role='admin' AND NOT blocked
                    ON CONFLICT(account,event) DO NOTHING`,id);e!=nil{return e}
            }
            if outcome=="failed" && channel!=fallback && allowed{
                _,e:=tx.ExecContext(ctx,`UPDATE rx_notice_delivery SET channel=$2,
                    status=CASE WHEN $2='inbox' THEN 'inbox' ELSE 'queued' END,updated=clock_timestamp() WHERE id=$1`,id,fallback)
                return e
            }
            return nil
        });err!=nil{return err}
    }
    return scheduleErr
}

// Optional messages only link recipients to the protected report. Counts,
// amounts, identifiers and user details never enter the external template.
func (s *Store) scheduleAlerts(ctx context.Context)error{
    return s.transaction(ctx,func(tx *sql.Tx)error{
        var zone string
        var calendar financialClock
        var at time.Time
        var policy int64
        var quietStart,quietEnd,scheduled int
        var enabled bool
        e:=tx.QueryRowContext(ctx,`SELECT f.revision,f.calendar_name,f.zone_name,f.start_minute,clock_timestamp(),
            p.quiet_start,p.quiet_end,p.schedule_minute,p.daily OR p.weekly OR p.monthly OR p.summary OR p.analytics OR p.near_limit OR p.reminders>0
            FROM (SELECT * FROM rx_notice_routes ORDER BY revision DESC LIMIT 1) p
            CROSS JOIN (SELECT * FROM rx_refund_policy ORDER BY revision DESC LIMIT 1) f`).
            Scan(&policy,&calendar.Calendar,&zone,&calendar.StartMinute,&at,&quietStart,&quietEnd,&scheduled,&enabled)
        if e!=nil || !enabled{return e}
        calendar.Zone=zone
        loc,e:=calendar.location()
        if e!=nil{return e}
        local:=at.In(loc)
        minute:=local.Hour()*60+local.Minute()
        if quietStart<quietEnd && minute>=quietStart && minute<quietEnd ||
            quietStart>quietEnd && (minute>=quietStart || minute<quietEnd){return nil}
        w,e:=calendar.window(at)
        if e!=nil{return e}
        c,e:=capacity(ctx,tx,policy,false)
        if e!=nil{return e}
        near:=func(used,limit int64)bool{return limit>0 && used>=limit-limit/10}
        approaching:=near(c.DayUsed,c.DayLimit)||near(c.MonthUsed,c.MonthLimit)||near(c.DayCount,c.DayMax)||near(c.MonthCount,c.MonthMax)
        start:=w.Day.In(loc)
        week:=start.AddDate(0,0,-int(start.Weekday()+1)%7)
        _,e=tx.ExecContext(ctx,`WITH route AS (SELECT * FROM rx_notice_routes ORDER BY revision DESC LIMIT 1),
          topics AS (
           SELECT v.topic,v.bucket,v.en,v.fa FROM route p CROSS JOIN LATERAL (VALUES
             ('daily',$1::text,p.daily,'Daily report available.','گزارش روزانه در دسترس است.'),
             ('weekly',$2::text,p.weekly,'Weekly report available.','گزارش هفتگی در دسترس است.'),
             ('monthly',$3::text,p.monthly,'Monthly report available.','گزارش ماهانه در دسترس است.'),
             ('summary',$1::text,p.summary,'Review recent financial activity.','فعالیت مالی اخیر را بررسی کنید.'),
             ('analytics',$1::text,p.analytics,'Review refund statistics.','آمار بازپرداخت را بررسی کنید.'),
             ('near',$1::text,p.near_limit AND $4::boolean,'Review the remaining capacity.','ظرفیت باقی‌مانده را بررسی کنید.')
           ) v(topic,bucket,enabled,en,fa) WHERE v.enabled AND ($5::boolean OR v.topic='near')
           UNION ALL
           SELECT 'reminder',r.request_id::text||'.'||ceil(extract(epoch FROM r.expires-$6::timestamptz)/(p.repeat_minutes*60))::text,
             'A review deadline is approaching.','مهلت بررسی رو به پایان است.'
           FROM rx_refunds r CROSS JOIN route p WHERE r.state='finance' AND r.expires>$6
             AND r.expires<=$6+make_interval(mins=>p.reminders*p.repeat_minutes)
          ), created AS (
           INSERT INTO rx_notices(account,event,en,fa)
           SELECT a.id,'optional.'||t.topic||'.'||t.bucket,t.en,t.fa FROM rx_accounts a CROSS JOIN topics t
           WHERE a.role='admin' AND NOT a.blocked ON CONFLICT(account,event) DO NOTHING RETURNING id
          ) INSERT INTO rx_notice_delivery(notice,route,critical,channel,status)
            SELECT id,revision,false,channel,CASE WHEN channel='inbox' THEN 'inbox' ELSE 'queued' END FROM created,route`,
            start.Format(time.DateOnly),week.Format(time.DateOnly),w.Month.In(loc).Format(time.DateOnly),approaching,minute>=scheduled,at)
        return e
    })
}
