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
