package platform

import (
    "bytes"
    "strings"
    "testing"
    "time"
)

func TestTrialEligibility(t *testing.T) {
    now := time.Unix(1735689600, 0).UTC()
    p := trialPolicy{enabled:true, starts:now, ends:now.Add(time.Hour), duration:time.Hour,
        daily:2, monthly:10, lifetime:20, reviewThreshold:1, retentionDays:90}
    if (trialPolicy{}).eligibility(now, trialHistory{}) != "unavailable" ||
        p.eligibility(now.Add(-time.Second), trialHistory{}) != "unavailable" ||
        p.eligibility(p.ends, trialHistory{}) != "unavailable" {
        t.Fatal("disabled or out-of-window trial")
    }
    for _, tc := range []struct{ history trialHistory; want string }{
        {trialHistory{}, "eligible"},
        {trialHistory{priorGrant:true}, "ineligible"},
        {trialHistory{purchased:true}, "ineligible"},
        {trialHistory{daily:2}, "limit"},
        {trialHistory{monthly:10}, "limit"},
        {trialHistory{lifetime:20}, "limit"},
        {trialHistory{matches:1}, "review"},
    } {
        if got := p.eligibility(now, tc.history); got != tc.want {
            t.Fatalf("got %s want %s", got, tc.want)
        }
    }
}

func TestTrialSignals(t *testing.T) {
    ctx := t.Context()
    s := database(t)
    name := "trial-"+token()[:12]
    _, err := s.register(ctx, name, token(), "", false)
    must(t, err)
    tx, err := s.db.BeginTx(ctx, nil)
    must(t, err)
    defer tx.Rollback()
    var id int64
    must(t, tx.QueryRowContext(ctx, "SELECT id FROM rx_accounts WHERE handle=$1", name).Scan(&id))
    installation, key := token(), digest(token())
    if _, err := trialEvidence(ctx, tx, id, installation, key); err != denied {
        t.Fatal("unregistered key accepted")
    }
    _, err = tx.ExecContext(ctx, "INSERT INTO rx_devices(fingerprint,account) VALUES($1,$2)", key, id)
    must(t, err)
    signals, err := trialEvidence(ctx, tx, id, installation, key)
    must(t, err)
    if bytes.Equal(signals.registeredKey, key) { t.Fatal("raw key retained") }
    for _, days := range []int{29,181} {
        if signals.retain(ctx, tx, id, days) != denied { t.Fatal("retention outside policy") }
    }
    must(t, signals.retain(ctx, tx, id, 90))
    check := func(probe trialSignals, account, want int64) {
        t.Helper()
        got, err := probe.matches(ctx, tx, account)
        must(t, err)
        if got != want { t.Fatalf("matches %d want %d", got, want) }
    }
    check(signals, id, 0)
    check(signals, id+1, 1)
    check(trialSignals{signals.installation, digest(token())}, id+1, 1)
    check(trialSignals{digest(token()), signals.registeredKey}, id+1, 1)
    check(trialSignals{digest(token()), digest(token())}, id+1, 0)
    same, err := trialEvidence(ctx, tx, id, strings.ToUpper(installation), key)
    must(t, err)
    check(same, id+1, 1)
    _, err = tx.ExecContext(ctx, "UPDATE rx_trial_signals SET expires=clock_timestamp() WHERE account=$1", id)
    must(t, err)
    check(signals, id+1, 0)
    _, err = tx.ExecContext(ctx, "UPDATE rx_devices SET revoked=true WHERE account=$1", id)
    must(t, err)
    if _, err := trialEvidence(ctx, tx, id, installation, key); err != denied {
        t.Fatal("revoked key accepted")
    }
}
