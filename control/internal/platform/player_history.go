package platform

import (
    "context"
    "database/sql"
)

type gameUsage struct {
    Game   string `json:"game"`
    Week   string `json:"week"`
    Month  string `json:"month"`
}

type usageHistory struct {
    Enabled bool        `json:"enabled"`
    More    bool        `json:"more"`
    Games   []gameUsage `json:"games"`
}

// Only the authenticated actor can read or clear this projection. No device,
// worker, reservation, address or payment identifiers cross the native bridge.
func playerHistory(ctx context.Context, tx *sql.Tx, owner int64) (usageHistory, error) {
    out := usageHistory{Games: []gameUsage{}}
    var day string
    err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM rx_history_consent WHERE account=$1),
        (statement_timestamp() AT TIME ZONE 'UTC')::date::text`, owner).Scan(&out.Enabled, &day)
    if err != nil || !out.Enabled {
        return out, err
    }
    if _, err = tx.ExecContext(ctx, "DELETE FROM rx_history_daily WHERE account=$1 AND day<$2::date-29", owner, day); err != nil {
        return out, err
    }
    if _, err = tx.ExecContext(ctx, `DELETE FROM rx_history_scope s USING rx_leases l
        WHERE s.account=$1 AND l.id=s.lease AND l.expires<statement_timestamp()-interval '30 days'`, owner); err != nil {
        return out, err
    }
    rows, err := tx.QueryContext(ctx, `SELECT game,
        coalesce(sum(payload) FILTER(WHERE day>=$2::date-6),0)::text, sum(payload)::text
        FROM rx_history_daily WHERE account=$1 AND day BETWEEN $2::date-29 AND $2::date
        GROUP BY game ORDER BY sum(payload) DESC,game COLLATE "C" LIMIT 21`, owner, day)
    if err != nil {
        return out, err
    }
    defer rows.Close()
    for rows.Next() {
        var game gameUsage
        if err = rows.Scan(&game.Game, &game.Week, &game.Month); err != nil {
            return out, err
        }
        if len(out.Games) == 20 {
            out.More = true
            break
        }
        out.Games = append(out.Games, game)
    }
    return out, rows.Err()
}
