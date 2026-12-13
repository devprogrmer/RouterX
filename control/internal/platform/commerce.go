package platform

import (
	"context"
	"database/sql"
	"encoding/hex"
	"time"
)

// A payment adapter must independently verify a settlement with the gateway.
// No player-controlled callback can set paid status or choose an amount.
type Settlement struct {
	Order, Receipt string
	Toman          int64
}
type Gateway interface {
	Verify(context.Context, string) (Settlement, error)
}

func (s *Store) Settle(ctx context.Context, g Gateway, reference string) error {
	if g == nil || reference == "" {
		return denied
	}
	v, err := g.Verify(ctx, reference)
	if err != nil || v.Receipt == "" || len(v.Receipt) > 128 || len(v.Order) != 64 {
		return denied
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		var account, amount int64
		var days, seats int
		var receipt sql.NullString
		if err := tx.QueryRowContext(ctx, "SELECT account,toman,days,seats,receipt FROM rx_orders WHERE id=$1 FOR UPDATE", v.Order).Scan(&account, &amount, &days, &seats, &receipt); err != nil || amount != v.Toman {
			return denied
		}
		if receipt.Valid {
			if receipt.String == v.Receipt {
				return nil
			}
			return denied
		}
		if _, err := tx.ExecContext(ctx, "UPDATE rx_orders SET paid=now(),receipt=$1 WHERE id=$2", v.Receipt, v.Order); err != nil {
			return err
		}
		var sponsor *int64
		if err := tx.QueryRowContext(ctx, "UPDATE rx_accounts SET active_until=greatest(now(),active_until)+make_interval(days=>$1),seats=$2 WHERE id=$3 RETURNING invited_by", days, seats, account).Scan(&sponsor); err != nil {
			return err
		}
		if sponsor != nil {
			if err := audit(ctx, tx, account, *sponsor, "referral_purchase"); err != nil {
				return err
			}
		}
		return audit(ctx, tx, account, account, "subscription_paid")
	})
}

func order(ctx context.Context, tx *sql.Tx, a account, code, discount string) (string, int64, error) {
	var amount int64
	var days, seats int
	if err := tx.QueryRowContext(ctx, "SELECT toman,days,seats FROM rx_plans WHERE code=$1 AND available", code).Scan(&amount, &days, &seats); err != nil {
		return "", 0, denied
	}
	if discount != "" {
		var percent int64
		if err := tx.QueryRowContext(ctx, "SELECT percent FROM rx_discounts WHERE code=$1 AND expires>now()", discount).Scan(&percent); err != nil {
			return "", 0, denied
		}
		amount -= amount * percent / 100
	}
	id := token()
	_, err := tx.ExecContext(ctx, "INSERT INTO rx_orders(id,account,plan,toman,days,seats) VALUES($1,$2,$3,$4,$5,$6)", id, a.ID, code, amount, days, seats)
	return id, amount, err
}

func device(ctx context.Context, tx *sql.Tx, a account, fingerprint string, revoke bool) error {
	key, err := hex.DecodeString(fingerprint)
	if err != nil || len(key) != 32 || string(key) == string(make([]byte, 32)) {
		return denied
	}
	if !revoke {
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM rx_devices WHERE account=$1 AND NOT revoked", a.ID).Scan(&n); err != nil || n >= 5 {
			return denied
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO rx_devices(fingerprint,account) VALUES($1,$2)", key, a.ID); err != nil {
			return err
		}
		return audit(ctx, tx, a.ID, a.ID, "device_added")
	}
	return revokeDevice(ctx,tx,a.ID,a.ID,fingerprint)
}

func revokeDevice(ctx context.Context,tx *sql.Tx,actor,subject int64,fingerprint string)error{
 key,err:=hex.DecodeString(fingerprint)
 if err!=nil || len(key)!=32{return denied}
 if err := tx.QueryRowContext(ctx, "UPDATE rx_devices SET revoked=true WHERE account=$1 AND fingerprint=$2 AND NOT revoked RETURNING account", subject, key).Scan(&subject); err != nil {
		return denied
	}
	if _, err := tx.ExecContext(ctx, "UPDATE rx_leases SET expires=now() WHERE device=$1 AND expires>now()", key); err != nil {
		return err
	}
	return audit(ctx, tx, actor, subject, "device_revoked")
}

type Lease struct {
	ID    string
	Until time.Time
}

// The caller must pass the fingerprint of the authenticated device certificate.
func (s *Store) Acquire(ctx context.Context, session string, device [32]byte) (Lease, error) {
	var v Lease
	err := s.authorized(ctx, session, false, func(tx *sql.Tx, a account) error {
		var e error
 v,e=reserve(ctx,tx,a,device)
 return e
	})
	if err != nil {
		return Lease{}, denied
	}
	return v, nil
}

// Only trusted relay accounting may report absolute counters. Retries do not
// double bill and older reports cannot lower either total.
func (s *Store) Usage(ctx context.Context, id string, received, sent int64) error {
	if received < 0 || sent < 0 {
		return denied
	}
	var ack string
	return s.db.QueryRowContext(ctx, `UPDATE rx_leases SET received=greatest(received,$1),sent=greatest(sent,$2)
 WHERE id=$3 RETURNING id`, received, sent, id).Scan(&ack)
}

func reserve(ctx context.Context,tx *sql.Tx,a account,device [32]byte)(Lease,error){
 var v Lease
 v.ID = token()
		err:=tx.QueryRowContext(ctx, `INSERT INTO rx_leases(id,account,device,expires)
 SELECT $1,$2,$3,least($4::timestamptz,clock_timestamp()+interval '5 minutes')
 WHERE $4::timestamptz>clock_timestamp()
 AND EXISTS(SELECT FROM rx_devices WHERE fingerprint=$3 AND account=$2 AND NOT revoked)
 AND (SELECT count(*) FROM rx_leases WHERE account=$2 AND expires>clock_timestamp())<$5
 RETURNING expires`, v.ID, a.ID, device[:], a.Until, a.Seats).Scan(&v.Until)
 return v,err
}

