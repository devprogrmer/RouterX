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
    var registered int64
    if err = tx.QueryRowContext(ctx, `SELECT account FROM rx_devices
        WHERE account=$1 AND fingerprint=$2 AND NOT revoked AND NOT suspended
        FOR SHARE`, account, key).Scan(&registered); err != nil {
        if err == sql.ErrNoRows {
            return signals, denied
        }
        return signals, err
    }
    signals.installation = digest("trial-install-v1:"+string(raw))
    signals.registeredKey = digest("trial-key-v1:"+string(key))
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
    if result.State == "review" {
        if !decision.Valid {
            _, err = tx.ExecContext(ctx, `INSERT INTO rx_trial_reviews(account,opened)
                VALUES($1,$2) ON CONFLICT DO NOTHING`, a.ID,now)
            return result,err
        }
        if !decision.Bool { return trialResult{State:"declined"}, nil }
    } else if result.State != "eligible" { return result,nil }
    end := now.Add(p.duration)
    if _, err = tx.ExecContext(ctx, `INSERT INTO rx_trial_grants(account,revision,starts,ends,devices,seats)
        VALUES($1,$2,$3,$4,$5,$6)`,a.ID,revision,now,end,devices,seats); err != nil { return result,err }
    if err = signals.retain(ctx, tx, a.ID,p.retentionDays); err != nil { return result,err }
    if _, err = tx.ExecContext(ctx, "UPDATE rx_accounts SET active_until=$2,seats=$3 WHERE id=$1",a.ID,end,seats); err != nil {
        return result,err
    }
    return trialResult{State:"granted",Until:end.Unix()},audit(ctx,tx,a.ID,a.ID,"trial.granted")
}
