package platform

import (
    "context"
    "database/sql"
    "strings"
    "time"
)

// Diagnostics are opt-in codes, not client-supplied logs or network addresses.
func openTicket(ctx context.Context,tx *sql.Tx,a account,p request)(any,error){
    if strings.TrimSpace(p.Text)=="" || len(p.Text)>3000{return nil,denied}
    switch p.Diagnostic{
    case "":
    case "connect_timeout","profile_expired","lease_busy":
        if !p.Consent{return nil,denied}
    default:return nil,denied
    }
    _,err:=tx.ExecContext(ctx,"INSERT INTO rx_tickets(account,question,diagnostic) VALUES($1,$2,nullif($3,''))",a.ID,p.Text,p.Diagnostic)
    if err!=nil{return nil,err}
    return true,audit(ctx,tx,a.ID,a.ID,"ticket_opened")
}

func ticketAction(ctx context.Context,tx *sql.Tx,a account,op string,p request)(any,error){
    var owner int64
    var answered,resolved bool
    if err:=tx.QueryRowContext(ctx,`SELECT account,reply IS NOT NULL,resolved IS NOT NULL
        FROM rx_tickets WHERE id=$1 AND (account=$2 OR $3) FOR UPDATE`,p.Target,a.ID,a.Role=="admin").Scan(&owner,&answered,&resolved);err!=nil{return nil,denied}
    if resolved{return nil,denied}
    kind:="ticket_answered"
    event:="reply:"+decimal(p.Target)
    en,fa:="Support replied","پشتیبانی پاسخ داد"
    switch op{
    case "admin-resolve":
        if a.Role!="admin" || !answered{return nil,denied}
        if _,err:=tx.ExecContext(ctx,"UPDATE rx_tickets SET resolved=now() WHERE id=$1",p.Target);err!=nil{return nil,err}
        kind,event="ticket_resolved","resolved:"+decimal(p.Target)
        en,fa="Ticket resolved","درخواست پشتیبانی حل شد"
    case "admin-reply","follow-up":
        if strings.TrimSpace(p.Text)=="" || len(p.Text)>3000{return nil,denied}
        if op=="admin-reply" && a.Role!="admin"{return nil,denied}
        if op=="follow-up" && owner!=a.ID{return nil,denied}
        if !answered && op=="admin-reply"{
            if _,err:=tx.ExecContext(ctx,"UPDATE rx_tickets SET reply=$1 WHERE id=$2",p.Text,p.Target);err!=nil{return nil,err}
        }else{
            var id int64
            if err:=tx.QueryRowContext(ctx,"INSERT INTO rx_thread(ticket,actor,message) VALUES($1,$2,$3) RETURNING id",p.Target,a.ID,p.Text).Scan(&id);err!=nil{return nil,err}
            event="message:"+decimal(id)
            if op=="follow-up"{return true,audit(ctx,tx,a.ID,owner,"ticket_followup")}
        }
    default:return nil,denied
    }
    if err:=notice(ctx,tx,owner,event,en,fa);err!=nil{return nil,err}
    return true,audit(ctx,tx,a.ID,owner,kind)
}

// Durable in-app delivery. An interrupted response leaves the notice
// unacknowledged. A later pull retries after the lease expires.
func inbox(ctx context.Context,tx *sql.Tx,a account)(any,error){
    rows,err:=tx.QueryContext(ctx,`UPDATE rx_notices SET attempts=attempts+1,
        retry_at=now()+make_interval(secs=>power(2,attempts))
        WHERE id IN (SELECT id FROM rx_notices WHERE account=$1 AND delivered IS NULL
          AND retry_at<=now() AND attempts<5 ORDER BY id LIMIT 20 FOR UPDATE SKIP LOCKED)
        RETURNING id,en,fa`,a.ID)
    if err!=nil{return nil,err}
    defer rows.Close()
    type delivery struct { ID int64; English,Persian string }
    batch:=[]delivery{}
    for rows.Next(){
        var d delivery
        if err=rows.Scan(&d.ID,&d.English,&d.Persian);err!=nil{return nil,err}
        batch=append(batch,d)
    }
    return batch,rows.Err()
}

func deliveryAction(ctx context.Context,tx *sql.Tx,a account,p request,retry bool)(any,error){
    if retry{
        err:=tx.QueryRowContext(ctx,"UPDATE rx_notices SET attempts=0,retry_at=now() WHERE account=$1 AND id=$2 AND delivered IS NULL AND attempts>=5 RETURNING id",a.ID,p.Target).Scan(&p.Target)
        return true,err
    }
    var at time.Time
    err:=tx.QueryRowContext(ctx,"UPDATE rx_notices SET delivered=coalesce(delivered,now()) WHERE account=$1 AND id=$2 AND attempts>0 RETURNING delivered",a.ID,p.Target).Scan(&at)
    return at,err
}

func relief(ctx context.Context,tx *sql.Tx,a account,op string,p request)(any,error){
    if a.Role!="admin" || p.Incident<=0{return nil,denied}
    if op=="admin-relief"{
        if !p.Available{
            if _,err:=tx.ExecContext(ctx,"UPDATE rx_relief SET enabled=false,version=version+1,actor=$2 WHERE incident=$1",p.Incident,a.ID);err!=nil{return nil,err}
        }else{
            if p.Seconds<=0 || p.Seconds>int64((1<<63-1)/time.Second) || p.MinimumSeconds<0{return nil,denied}
            _,err:=tx.ExecContext(ctx,`INSERT INTO rx_relief(incident,enabled,minimum,seconds,actor) VALUES($1,true,$2,$3,$4)
                ON CONFLICT(incident) DO UPDATE SET enabled=true,minimum=excluded.minimum,seconds=excluded.seconds,
                version=rx_relief.version+1,actor=excluded.actor`,p.Incident,p.MinimumSeconds,p.Seconds,a.ID)
            if err!=nil{return nil,err}
        }
        _,err:=tx.ExecContext(ctx,`INSERT INTO rx_relief_history(incident,version,actor,enabled,minimum,seconds)
            SELECT incident,version,actor,enabled,minimum,seconds FROM rx_relief WHERE incident=$1`,p.Incident)
        if err!=nil{return nil,err}
        return true,audit(ctx,tx,a.ID,a.ID,"relief_policy_"+decimal(p.Incident))
    }
    var seconds,version int64
    var start,end time.Time
    if err:=tx.QueryRowContext(ctx,`SELECT r.seconds,r.version,b.updated,e.updated FROM rx_relief r
        JOIN rx_incidents b ON b.id=r.incident AND b.revision=1
        JOIN rx_incidents e ON e.id=r.incident AND e.revision=3
        WHERE r.incident=$1 AND r.enabled AND e.updated>b.updated
        AND extract(epoch FROM e.updated-b.updated)>=r.minimum FOR SHARE OF r`,p.Incident).Scan(&seconds,&version,&start,&end);err!=nil{return nil,denied}
    var id int64
    if err:=tx.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE id=$1 AND NOT blocked AND role='player' FOR UPDATE",p.Target).Scan(&id);err!=nil{return nil,denied}
    // Operators identify the affected player. Independently require an
    // overlapping purchased service period, including stacked renewals.
    if !overlapsService(ctx,tx,id,start,end){return nil,denied}
    if op=="admin-preview-relief"{
        err:=tx.QueryRowContext(ctx,`INSERT INTO rx_affected(incident,account,version,previewed_by) VALUES($1,$2,$3,$4)
            ON CONFLICT(incident,account) DO UPDATE SET version=excluded.version,previewed_by=excluded.previewed_by
            WHERE rx_affected.approved IS NULL RETURNING version`,p.Incident,id,version,a.ID).Scan(&version)
        if err!=nil{return nil,denied}
        return map[string]int64{"seconds":seconds,"version":version},audit(ctx,tx,a.ID,id,"relief_preview_"+decimal(p.Incident))
    }
    if op!="admin-approve-relief" || p.Revision!=version{return nil,denied}
    if err:=tx.QueryRowContext(ctx,`UPDATE rx_affected SET approved_by=$1,approved=clock_timestamp()
        WHERE incident=$2 AND account=$3 AND version=$4 AND approved IS NULL RETURNING account`,a.ID,p.Incident,id,version).Scan(&id);err!=nil{return nil,denied}
    source:="incident:"+decimal(p.Incident)
    if _,err:=tx.ExecContext(ctx,"INSERT INTO rx_credits(account,source,seconds) VALUES($1,$2,$3)",id,source,seconds);err!=nil{return nil,err}
    if err:=projectPurchases(ctx,tx,id);err!=nil{return nil,err}
    if err:=notice(ctx,tx,id,source,"Outage credit applied","اعتبار جبران اختلال ثبت شد");err!=nil{return nil,err}
    return true,audit(ctx,tx,a.ID,id,"relief_approved_"+decimal(p.Incident))
}

func overlapsService(ctx context.Context,tx *sql.Tx,id int64,start,end time.Time)bool{
    rows,err:=tx.QueryContext(ctx,`SELECT paid,days,months FROM rx_orders WHERE account=$1 AND paid<$2
        AND reversed IS NULL ORDER BY paid,id`,id,end)
    if err!=nil{return false}
    defer rows.Close()
    var until time.Time
    for rows.Next(){
        var at time.Time
        var days,months int
        if rows.Scan(&at,&days,&months)!=nil{return false}
        if at.After(until){until=at.UTC()}
        if months>0{until=addTerm(until,months)}else{until=until.AddDate(0,0,days)}
    }
    return rows.Err()==nil && until.After(start)
}
