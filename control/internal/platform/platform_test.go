package platform

import (
	"context"
	"database/sql"
	"encoding/hex"
	"os"
	"sync"
	"testing"
)

func database(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("RX_TEST_DB")
	if dsn == "" {
		t.Fatal("requires disposable Actions PostgreSQL")
	}
	s, err := Open(t.Context(), dsn, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	must(t, s.Migrate(t.Context()))
	must(t, s.Migrate(t.Context()))
	return s
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type gateway struct{ v Settlement }

func (g gateway) Verify(_ context.Context, _ string) (Settlement, error) { return g.v, nil }

func TestAccounts(t *testing.T) {
	ctx := t.Context()
	s := database(t)
	pass := token()
	code, err := s.register(ctx, "player", pass, "", false)
	must(t, err)
	if _, err = s.login(ctx, "player", token()); err == nil {
		t.Fatal("wrong password accepted")
	}
	raw, err := s.login(ctx, "player", pass)
	must(t, err)
	var placed string
	peer := sha256Device()
	fp := hex.EncodeToString(peer[:])
	if s.authorized(ctx, raw, true, func(*sql.Tx, account) error { return nil }) == nil {
		t.Fatal("player is admin")
	}
	must(t, s.authorized(ctx, raw, false, func(tx *sql.Tx, a account) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO rx_plans VALUES('month',100000,30,1,true)"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO rx_discounts VALUES('game',15,now()+interval '1 day')"); err != nil {
			return err
		}
		if err := device(ctx, tx, a, fp, false); err != nil {
			return err
		}
		var price int64
		placed, price, err = order(ctx, tx, a, "month", "game")
		if price != 85000 {
			return denied
		}
		return err
	}))
	if _, err := s.Acquire(ctx, raw, peer); err == nil {
		t.Fatal("unpaid account")
	}
	g := gateway{Settlement{placed, "test-sale", 84999}}
	if s.Settle(ctx, g, "test") == nil {
		t.Fatal("short payment")
	}
	g.v.Toman++
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := s.Settle(ctx, g, "test"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	var single bool
	must(t, s.db.QueryRowContext(ctx, "SELECT active_until BETWEEN now()+interval '29 days' AND now()+interval '31 days' FROM rx_accounts WHERE handle='player'").Scan(&single))
	if !single {
		t.Fatal("billing applied more than once")
	}
	if _, err := s.Acquire(ctx, raw, sha256Device()); err == nil {
		t.Fatal("unapproved device")
	}
	leases := make(chan Lease, 12)
	for range 12 {
		wg.Go(func() {
			if v, err := s.Acquire(ctx, raw, peer); err == nil {
				leases <- v
			}
		})
	}
	wg.Wait()
	if len(leases) != 1 {
		t.Fatalf("expected one seat, got %d", len(leases))
	}
	id := (<-leases).ID
	must(t, s.Usage(ctx, id, 4, 8))
	must(t, s.Usage(ctx, id, 4, 8))
	must(t, s.Usage(ctx, id, 1, 6))
	var total int
	must(t, s.db.QueryRowContext(ctx, "SELECT received+sent FROM rx_leases WHERE id=$1", id).Scan(&total))
	if total != 12 {
		t.Fatal(total)
	}
	_, err = s.recover(ctx, "player", code, token())
	must(t, err)
	if _, err := s.recover(ctx, "player", code, token()); err == nil {
		t.Fatal("replayed recovery")
	}
	if s.authorized(ctx, raw, false, func(*sql.Tx, account) error { return nil }) == nil {
		t.Fatal("stale session")
	}
	must(t, s.db.QueryRowContext(ctx, "SELECT expires<=now() FROM rx_leases WHERE id=$1", id).Scan(&single))
	if !single {
		t.Fatal("lease survived recovery")
	}
}
func sha256Device() [32]byte { return [32]byte(digest(token())) }
