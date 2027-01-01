package platform

import (
    "context"
    "database/sql"
    "encoding/hex"
)

// Resolve each field independently at the admission boundary. The account
// row serializes all registration and seat decisions, including operator
// phone enrollment. Read counts only AFTER acquiring the lock so a waiting
// READ COMMITTED transaction sees the preceding commit.
type accessPolicy struct {
    devices, seats, cooldown int
    replacements, window int
}

func accessFor(ctx context.Context, tx *sql.Tx, id int64) (accessPolicy, error) {
    var p accessPolicy
    var locked int64
    if err := tx.QueryRowContext(ctx, "SELECT id FROM rx_accounts WHERE id=$1 FOR UPDATE", id).Scan(&locked); err != nil {
        return p, err
    }
    err := tx.QueryRowContext(ctx, `WITH active AS (
        SELECT o.plan,o.seats FROM rx_paid_periods r JOIN rx_orders o ON o.id=r.sale AND o.account=r.account
        WHERE r.account=$1 AND r.starts<=statement_timestamp() AND r.ends>statement_timestamp()
          AND o.paid IS NOT NULL AND o.reversed IS NULL
    )
    SELECT least(t.devices,coalesce(u.devices,b.devices,g.devices)),
           least(t.seats,coalesce(u.seats,o.seats,b.seats,plan.seats,g.seats)),
           coalesce(u.replacements,b.replacements,g.replacements),
           coalesce(u.window_seconds,b.window_seconds,g.window_seconds),
           coalesce(u.cooldown_seconds,b.cooldown_seconds,g.cooldown_seconds)
    FROM rx_accounts a CROSS JOIN rx_access_policy g
    LEFT JOIN rx_trial_grants t ON t.account=a.id AND t.starts<=statement_timestamp()
        AND coalesce(t.stopped,t.ends)>statement_timestamp()
    LEFT JOIN active o ON a.active_until>statement_timestamp()
    LEFT JOIN rx_policy_membership m ON m.account=a.id AND m.expires>statement_timestamp()
        AND a.active_until>statement_timestamp()
    LEFT JOIN rx_plans plan ON plan.code=coalesce(o.plan,m.plan)
    LEFT JOIN rx_access_policy b ON b.plan=plan.code AND (b.expires IS NULL OR b.expires>statement_timestamp())
    LEFT JOIN rx_access_policy u ON u.account=a.id AND (u.expires IS NULL OR u.expires>statement_timestamp())
    WHERE a.id=$1 AND g.account IS NULL AND g.plan IS NULL`, id).
        Scan(&p.devices, &p.seats, &p.replacements, &p.window, &p.cooldown)
    return p, err
}

// Existing leases keep their signed deadline. New reservations and renewal
// must stop while the player has yet to select a permitted device set.
func allowPlay(ctx context.Context, tx *sql.Tx, id int64, device []byte) (int, error) {
    p, err := accessFor(ctx, tx, id)
    if err != nil {
        return 0, err
    }
    var allowed bool
    err = tx.QueryRowContext(ctx, `SELECT
        EXISTS(SELECT FROM rx_accounts WHERE id=$1 AND NOT blocked AND active_until>statement_timestamp())
        AND EXISTS(SELECT FROM rx_devices WHERE account=$1 AND fingerprint=$2 AND NOT revoked AND NOT suspended)
        AND (SELECT count(*) FROM rx_devices WHERE account=$1 AND NOT revoked AND NOT suspended)<=$3
        AND (SELECT count(*) FROM rx_leases WHERE account=$1 AND expires>clock_timestamp())<=$4`,
        id, device, p.devices, p.seats).Scan(&allowed)
    if err != nil {
        return 0, err
    }
    if !allowed {
        return 0, denied
    }
    return p.seats, nil
}

// The first never-used slot is preferred. Reusing any occupied historical
// capacity costs one replacement, independently of the new key or network.
// Only authenticated certificate renewal can supply a predecessor.
func enrollDevice(ctx context.Context, tx *sql.Tx, actor, id int64, key, prior []byte, reason string) error {
    p, err := accessFor(ctx, tx, id)
    if err != nil {
        return err
    }
    var slot int64
    var charge bool
    if prior != nil {
        err = tx.QueryRowContext(ctx, `SELECT h.slot FROM rx_device_history h
            JOIN rx_devices d USING(account,fingerprint)
            WHERE h.account=$1 AND h.fingerprint=$2 AND NOT d.revoked AND NOT d.suspended
            FOR UPDATE OF d`, id, prior).Scan(&slot)
        if err != nil {
            return denied
        }
        if err = revokeDevice(ctx, tx, actor, id, hex.EncodeToString(prior)); err != nil {
            return err
        }
        if reason == "personal_device_bound" {
            reason = "personal_certificate_renewed"
        }
    } else {
        var allowed bool
        err = tx.QueryRowContext(ctx, `SELECT
            (SELECT count(*) FROM rx_devices WHERE account=$1 AND NOT revoked) +
            (SELECT count(*) FROM rx_personal_keys WHERE account=$1 AND NOT registered
             AND predecessor IS NULL AND pending_until>statement_timestamp() AND fingerprint<>$2) < $3`,
            id, key, p.devices).Scan(&allowed)
        if err != nil || !allowed {
            return denied
        }
        err = tx.QueryRowContext(ctx, `SELECT n, EXISTS(
              SELECT FROM rx_device_history WHERE account=$1 AND slot=n) AS used
            FROM generate_series(1,$2::int) n
            WHERE NOT EXISTS(SELECT FROM rx_device_history h JOIN rx_devices d USING(account,fingerprint)
                WHERE h.account=$1 AND h.slot=n AND NOT d.revoked)
            ORDER BY used,n LIMIT 1`, id, p.devices).Scan(&slot, &charge)
        if err != nil {
            return err
        }
        if charge {
            err = tx.QueryRowContext(ctx, `SELECT
                count(*) FILTER (WHERE enrolled>statement_timestamp()-make_interval(secs=>$2)) < $3
                AND coalesce(max(enrolled)<=statement_timestamp()-make_interval(secs=>$4),true)
                FROM rx_device_history WHERE account=$1 AND replacement`,
                id, p.window, p.replacements, p.cooldown).Scan(&allowed)
            if err != nil || !allowed {
                return denied
            }
        }
    }
    if _, err = tx.ExecContext(ctx, "INSERT INTO rx_devices(fingerprint,account) VALUES($1,$2)", key, id); err != nil {
        return err
    }
    if _, err = tx.ExecContext(ctx, `INSERT INTO rx_device_history
        (fingerprint,account,slot,actor,reason,enrolled,replacement)
        VALUES($1,$2,$3,$4,$5,clock_timestamp(),$6)`, key, id, slot, actor, reason, charge); err != nil {
        return err
    }
    return audit(ctx, tx, actor, id, reason)
}
