package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "time"
)

func changeTrialPolicy(ctx context.Context,tx *sql.Tx,a account,p request)error{
    if a.Role!="admin" || p.Version<=0 || p.Reason!="policy" || !p.Starts.Before(p.Ends) ||
        p.Starts.IsZero() || p.TrialMinutes<1 || int64(p.TrialMinutes)>int64((1<<63-1)/time.Minute) ||
        p.TrialDevices<1 || p.TrialDevices>10 || p.Seats<1 || p.Seats>p.TrialDevices ||
        p.TrialRetention<30 || p.TrialRetention>180 || p.TrialThreshold<1 ||
        p.TrialDaily<1 || p.TrialMonthly<p.TrialDaily || p.TrialLifetime<int64(p.TrialMonthly) {
        return denied
    }
    mb:=p.TrialVolume
    if mb<0 || mb>9000000000 {return denied}
    switch p.TrialUnit {
    case "GB": mb*=1000
    case "MB":
    case "": if mb!=0{return denied}
    default: return denied
    }
    if mb>9000000000{return denied}
    first,last:=p.TrialWarnFirst,p.TrialWarnLast
    if first==0 && last==0 {first,last=80,95}
    if first<1 || first>=last || last>=100{return denied}
    _,err:=tx.ExecContext(ctx,`WITH changed AS (
        UPDATE rx_trial_policy SET revision=revision+1,enabled=$1,starts=$2,ends=$3,minutes=$4,
        devices=$5,seats=$6,daily=$7,monthly=$8,lifetime=$9,retention=$10,threshold=$11,quota_mb=$13,warn_first=$14,warn_last=$15
        WHERE singleton RETURNING *
    ) INSERT INTO rx_trial_history(revision,actor,policy) SELECT revision,$12,to_jsonb(changed) FROM changed`,
        p.Available,p.Starts,p.Ends,p.TrialMinutes,p.TrialDevices,p.Seats,p.TrialDaily,p.TrialMonthly,
        p.TrialLifetime,p.TrialRetention,p.TrialThreshold,a.ID,mb,first,last)
    return err
}

func decideTrial(ctx context.Context,tx *sql.Tx,a account,p request)error{
    if a.Role!="admin" || p.Target<=0 || p.Target==a.ID || p.Version<=0 ||
        (p.Reason!="review" && p.Reason!="abuse" && p.Reason!="support"){return denied}
    var accountID int64
    return tx.QueryRowContext(ctx,`UPDATE rx_trial_reviews SET decision=$1,reason=$2,
        reviewer=$3,decided=clock_timestamp() WHERE account=$4 AND decision IS NULL
        RETURNING account`,p.Available,p.Reason,a.ID,p.Target).Scan(&accountID)
}

func trialOverview(ctx context.Context,tx *sql.Tx,views map[string]json.RawMessage)error{
    var policy,queue json.RawMessage
    err:=tx.QueryRowContext(ctx,`SELECT
        (SELECT json_agg(p) FROM (SELECT t.*,
            (SELECT count(*) FROM rx_trial_grants) AS grants,
            (SELECT count(*) FROM rx_trial_grants g WHERE EXISTS
                (SELECT FROM rx_orders o WHERE o.account=g.account AND o.paid>=g.starts AND o.reversed IS NULL)) AS conversions
            FROM rx_trial_policy t) p),
        (SELECT coalesce(json_agg(q),'[]') FROM (SELECT account,opened FROM rx_trial_reviews
            WHERE decision IS NULL ORDER BY opened,account LIMIT 100) q)`).Scan(&policy,&queue)
    if err==nil{views["trial_policy"],views["trial_queue"]=policy,queue}
    return err
}
