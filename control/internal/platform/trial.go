package platform

import (
    "context"
    "database/sql"
    "encoding/hex"
    "time"
)

type trialPolicy struct {
    enabled bool
    starts, ends time.Time
    duration time.Duration
    daily, monthly, lifetime int64
    retentionDays, reviewThreshold int
}

type trialHistory struct {
    priorGrant, purchased bool
    daily, monthly, lifetime, matches int64
}

func (p trialPolicy) eligibility(now time.Time, h trialHistory) string {
    if !p.enabled || now.Before(p.starts) || !now.Before(p.ends) ||
        p.duration < time.Minute || p.duration%time.Minute != 0 ||
        p.retentionDays < 30 || p.retentionDays > 180 || p.reviewThreshold < 1 {
        return "unavailable"
    }
    if h.priorGrant || h.purchased {
        return "ineligible"
    }
    if h.daily >= p.daily || h.monthly >= p.monthly || h.lifetime >= p.lifetime {
        return "limit"
    }
    if h.matches >= int64(p.reviewThreshold) {
        return "review"
    }
    return "eligible"
}

type trialSignals struct {
    installation, registeredKey []byte
}

// The installation value is a random client token. The key must already
// belong to the authenticated account. Neither raw value enters the ledger.
func trialEvidence(ctx context.Context, tx *sql.Tx, account int64, installation string, key []byte) (trialSignals, error) {
    var signals trialSignals
    if len(installation) != 64 || len(key) != 32 {
        return signals, denied
    }
    raw, err := hex.DecodeString(installation)
    if err != nil {
        return signals, denied
    }
    var registered []byte
    if err = tx.QueryRowContext(ctx, `SELECT coalesce(p.key_id,b.key_hash,d.fingerprint)
        FROM rx_devices d
        LEFT JOIN rx_personal_keys p ON p.fingerprint=d.fingerprint AND p.account=d.account AND p.registered
        LEFT JOIN rx_phone_bindings b ON b.device=d.fingerprint AND b.account=d.account
        WHERE d.account=$1 AND d.fingerprint=$2 AND NOT d.revoked AND NOT d.suspended
        FOR SHARE OF d`, account, key).Scan(&registered); err != nil {
        if err == sql.ErrNoRows {
            return signals, denied
        }
        return signals, err
    }
    signals.installation = digest("trial-install-v1:"+string(raw))
    signals.registeredKey = digest("trial-key-v1:"+string(registered))
    return signals, nil
}

// The caller locks the campaign before reading cross-account counts and
// keeps that lock through grant insertion and signal retention.
func (s trialSignals) matches(ctx context.Context, tx *sql.Tx, account int64) (int64, error) {
    var count int64
    err := tx.QueryRowContext(ctx, `SELECT count(*) FROM rx_trial_signals
        WHERE account<>$1 AND expires>statement_timestamp()
        AND (installation=$2 OR registered_key=$3)`, account, s.installation, s.registeredKey).Scan(&count)
    return count, err
}

func (s trialSignals) retain(ctx context.Context, tx *sql.Tx, account int64, days int) error {
    if days < 30 || days > 180 {
        return denied
    }
    _, err := tx.ExecContext(ctx, `INSERT INTO rx_trial_signals(account,installation,registered_key,expires)
        VALUES($1,$2,$3,statement_timestamp()+$4::integer*interval '24 hours')
        ON CONFLICT(account) DO UPDATE SET installation=excluded.installation,
        registered_key=excluded.registered_key, expires=excluded.expires`,
        account, s.installation, s.registeredKey, days)
    return err
}

type trialResult struct {
    State string
    Until int64
    QuotaBytes, UsedBytes int64
}

// authorized already holds the account lock. The singleton row serializes
// grants across accounts. Read counts in a new statement after locking.
func claimTrial(ctx context.Context, tx *sql.Tx, a account, installation string, key []byte) (trialResult, error) {
    var result trialResult
    if a.Role != "player" { return result, denied }
    signals, err := trialEvidence(ctx, tx, a.ID, installation, key)
    if err != nil { return result, err }
    var p trialPolicy
    var minutes, devices, seats int
    var revision int64
    err = tx.QueryRowContext(ctx, `SELECT enabled,revision,starts,ends,minutes,devices,seats,
        daily,monthly,lifetime,retention,threshold FROM rx_trial_policy WHERE singleton FOR UPDATE`).
        Scan(&p.enabled,&revision,&p.starts,&p.ends,&minutes,&devices,&seats,
            &p.daily,&p.monthly,&p.lifetime,&p.retentionDays,&p.reviewThreshold)
    if err != nil { return result, err }
    if minutes > int((1<<63-1)/time.Minute) { return result, denied }
    p.duration = time.Duration(minutes)*time.Minute
    var now time.Time
    var h trialHistory
    var decision sql.NullBool
    err = tx.QueryRowContext(ctx, `SELECT statement_timestamp(),
        EXISTS(SELECT FROM rx_trial_grants WHERE account=$1),
        EXISTS(SELECT FROM rx_orders WHERE account=$1 AND paid IS NOT NULL),
        (SELECT decision FROM rx_trial_reviews WHERE account=$1),
        count(*) FILTER(WHERE starts>=date_trunc('day',statement_timestamp(),'UTC')),
        count(*) FILTER(WHERE starts>=date_trunc('month',statement_timestamp(),'UTC')),
        count(*) FROM rx_trial_grants`, a.ID).
        Scan(&now,&h.priorGrant,&h.purchased,&decision,&h.daily,&h.monthly,&h.lifetime)
    if err != nil { return result, err }
    if a.Until.After(now) { return trialResult{State:"active"}, nil }
    h.matches, err = signals.matches(ctx, tx, a.ID)
    if err != nil { return result, err }
    result.State = p.eligibility(now,h)
    if result.State=="eligible" && !decision.Valid {
        var pending bool
        if err=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT FROM rx_trial_reviews WHERE account=$1 AND decision IS NULL)",a.ID).Scan(&pending);err!=nil{return result,err}
        if pending {return trialResult{State:"review"},nil}
    }
    if decision.Valid && !decision.Bool {return trialResult{State:"declined"},nil}
    if result.State == "review" {
        if !decision.Valid {
            _, err = tx.ExecContext(ctx, `INSERT INTO rx_trial_reviews(account,opened)
                VALUES($1,$2) ON CONFLICT DO NOTHING`, a.ID,now)
            return result,err
        }

    } else if result.State != "eligible" { return result,nil }
    end := now.Add(p.duration)
    if _, err = tx.ExecContext(ctx, `INSERT INTO rx_trial_grants(account,revision,starts,ends,devices,seats,quota_bytes,warn_first,warn_last)
        SELECT $1,$2,$3,$4,$5,$6,quota_mb*1000000,warn_first,warn_last FROM rx_trial_policy WHERE singleton`,a.ID,revision,now,end,devices,seats); err != nil { return result,err }
    if err = signals.retain(ctx, tx, a.ID,p.retentionDays); err != nil { return result,err }
    if _, err = tx.ExecContext(ctx, "UPDATE rx_accounts SET active_until=$2,seats=$3 WHERE id=$1",a.ID,end,seats); err != nil {
        return result,err
    }
    return trialResult{State:"granted",Until:end.Unix()},audit(ctx,tx,a.ID,a.ID,"trial.granted")
}

// SweepTrials is safe to repeat. A late sweep never extends access or the
// matching window, both of which are enforced at read time.
func (s *Store) SweepTrials(ctx context.Context) error {
    return s.transaction(ctx,func(tx *sql.Tx)error{
        if _,err:=tx.ExecContext(ctx,`DELETE FROM rx_trial_signals WHERE account IN
            (SELECT account FROM rx_trial_signals WHERE expires<=statement_timestamp()
            ORDER BY expires LIMIT 500 FOR UPDATE SKIP LOCKED)`);err!=nil{return err}
        _,err:=tx.ExecContext(ctx,`INSERT INTO rx_notices(account,event,en,fa)
            SELECT g.account,'trial.expiring','Your trial is ending soon. Check your subscription for the end time.',
            'دورهٔ آزمایشی شما به‌زودی پایان می‌یابد. زمان پایان را در بخش اشتراک ببینید.'
            FROM rx_trial_grants g WHERE g.stopped IS NULL AND g.ends>statement_timestamp()
            AND g.ends<=statement_timestamp()+least(interval '24 hours',(g.ends-g.starts)/4)
            AND NOT EXISTS(SELECT FROM rx_notices n WHERE n.account=g.account AND n.event='trial.expiring')
            ORDER BY g.ends LIMIT 500 ON CONFLICT(account,event) DO NOTHING`)
        return err
    })
}

// Never surrender remaining trial time on an order retry or a return hint.
// A separate confirmed action requires a paid period already queued.
func activatePurchased(ctx context.Context,tx *sql.Tx,a account,consent bool)error{
    if a.Role!="player" || !consent{return denied}
    var stopped time.Time
    err:=tx.QueryRowContext(ctx,`UPDATE rx_trial_grants g SET stopped=statement_timestamp()
        WHERE account=$1 AND stopped IS NULL AND starts<=statement_timestamp() AND ends>statement_timestamp()
        AND EXISTS(SELECT FROM rx_paid_periods p JOIN rx_orders o ON o.id=p.sale
            WHERE p.account=g.account AND p.starts>=g.ends AND o.account=g.account
            AND o.paid IS NOT NULL AND o.reversed IS NULL)
        RETURNING stopped`,a.ID).Scan(&stopped)
    if err!=nil{return err}
    if err=projectPurchases(ctx,tx,a.ID);err!=nil{return err}
    return audit(ctx,tx,a.ID,a.ID,"trial.converted")
}

func trialStatus(ctx context.Context,tx *sql.Tx,id int64)(trialResult,error){
    var result trialResult
    err:=tx.QueryRowContext(ctx,`SELECT CASE
        WHEN g.stopped IS NOT NULL THEN 'converted'
        WHEN g.ends<=statement_timestamp() THEN 'expired'
        WHEN g.ends IS NOT NULL AND EXISTS(SELECT FROM rx_paid_periods p
            WHERE p.account=$1 AND p.starts>=g.ends) THEN 'queued'
        WHEN g.ends IS NOT NULL THEN 'active'
        WHEN NOT t.enabled OR t.starts>statement_timestamp() OR t.ends<=statement_timestamp() THEN 'unavailable'
        WHEN EXISTS(SELECT FROM rx_orders WHERE account=$1 AND paid IS NOT NULL) THEN 'ineligible'
        WHEN r.decision IS FALSE THEN 'declined'
        WHEN r.account IS NOT NULL AND r.decision IS NULL THEN 'review'
        ELSE 'available' END,
        coalesce(extract(epoch FROM coalesce(g.stopped,g.ends))::bigint,0),coalesce(g.quota_bytes,0),coalesce(g.used_bytes,0)
        FROM rx_trial_policy t LEFT JOIN rx_trial_grants g ON g.account=$1
        LEFT JOIN rx_trial_reviews r ON r.account=$1 WHERE t.singleton`,id).Scan(&result.State,&result.Until,&result.QuotaBytes,&result.UsedBytes)
    return result,err
}
