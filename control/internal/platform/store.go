// Package platform implements accounts, billing and route administration.
// PostgreSQL is the authority for access and concurrency across replicas.
package platform

import (
 "crypto/tls"
 "github.com/devprogrmer/RouterX/control/internal/transport"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"errors"
	"regexp"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/advisor"
	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/argon2"
)

//go:embed 001.sql
var initial string

//go:embed 002.sql
var incidents string
//go:embed billing.sql
var billing string
//go:embed alerts.sql
var alertsSchema string

//go:embed support.sql
var support string
var denied = errors.New("request denied")
var handle = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{2,31}$")

type Store struct {
 alertChannels map[string]alertTransport
 privileged *privilegedService
 personal *tls.Certificate
 personalNow func()time.Time
 releases *releasePolicy
 telemetry telemetryBudget
 gatewayConfig gatewayRuntime
 gateways map[string]exchange
 controllerTarget string
 transportDecisions transport.Counters
 enroller *enrollmentAuthority
 observation observation
 issuer *issuer
	db    *sql.DB
	model advisor.Provider
	slots chan struct{}
}

func Open(ctx context.Context, dsn string, model advisor.Provider) (*Store, error) {
	if dsn == "" {
		return nil, denied
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(4)
	db.SetConnMaxIdleTime(2 * time.Minute)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db:db, model:model, slots:make(chan struct{}, 3)}, nil
}
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) transaction(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Explicit bootstrap operation under a separate migration identity.
func (s *Store) Migrate(ctx context.Context) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(7358421)"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS rx_schema (version int PRIMARY KEY)"); err != nil {
			return err
		}
		var v int
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(max(version),0) FROM rx_schema").Scan(&v); err != nil {
			return err
		}
		if v == 1 {
   _,err:=tx.ExecContext(ctx,incidents+"\n"+billing+"\n"+support+"\n"+operatorSchema+"\n"+alertsSchema+"\n"+releaseSchema)
   if err!=nil{return err}
   return backfillPeriods(ctx,tx)
  }

		if v != 0 {
			return denied
		}
		if _, err := tx.ExecContext(ctx, initial); err != nil {
			return err
		}
		if _,err:=tx.ExecContext(ctx,incidents+"\n"+billing+"\n"+support+"\n"+operatorSchema+"\n"+alertsSchema+"\n"+releaseSchema);err!=nil{return err}
  _, err := tx.ExecContext(ctx, "INSERT INTO rx_schema VALUES(1)")
		return err
	})
}
func digest(raw string) []byte { sum := sha256.Sum256([]byte(raw)); return sum[:] }
func token() string            { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func (s *Store) hash(password string, salt []byte) ([]byte, error) {
	if len(password) < 12 || len(password) > 256 || len(salt) != 32 {
		return nil, denied
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		return nil, denied
	}
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32), nil
}
func audit(ctx context.Context, tx *sql.Tx, actor, subject int64, kind string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO rx_events(actor,subject,kind) VALUES($1,$2,$3)", actor, subject, kind)
	return err
}

func (s *Store) register(ctx context.Context, name, password, referrer string, admin bool) (string, error) {
	if !handle.MatchString(name) {
		return "", denied
	}
	salt, recovery := digest(token()), token()
	hash, err := s.hash(password, salt)
	if err != nil {
		return "", err
	}
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		role := "player"
		var sponsor *int64
		if admin {
			role = "admin"
			if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(7358422)"); err != nil {
				return err
			}
			var exists bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM rx_accounts WHERE role='admin')").Scan(&exists); err != nil || exists {
				return denied
			}
		} else if referrer != "" {
			if err := tx.QueryRowContext(ctx, `SELECT id FROM rx_accounts WHERE
                (handle=$1 OR id=(SELECT account FROM rx_codes WHERE code=$1))
                AND role='player' AND NOT blocked AND handle<>$2`, referrer,name).Scan(&sponsor); err != nil {
				return denied
			}
		}
		var id int64
		if err := tx.QueryRowContext(ctx, "INSERT INTO rx_accounts(handle,salt,digest,recovery,role,invited_by) VALUES($1,$2,$3,$4,$5,$6) RETURNING id", name, salt, hash, digest(recovery), role, sponsor).Scan(&id); err != nil {
			return err
		}
		if admin {
            if _,err:=tx.ExecContext(ctx,"INSERT INTO rx_initial_owner(account) VALUES($1)",id);err!=nil{return err}
        }
        return audit(ctx, tx, id, id, "registered")
	})
	if err != nil {
		return "", err
	}
	return recovery, nil
}
func (s *Store) Bootstrap(ctx context.Context, name, password string) (string, error) {
	return s.register(ctx, name, password, "", true)
}

func (s *Store) login(ctx context.Context, name, password string) (string, error) {
	var id int64
	salt, hash := make([]byte, 32), make([]byte, 32)
	lookup := s.db.QueryRowContext(ctx, "SELECT id,salt,digest FROM rx_accounts WHERE handle=$1 AND NOT blocked", name).Scan(&id, &salt, &hash)
	supplied, err := s.hash(password, salt)
	if err != nil || subtle.ConstantTimeCompare(hash, supplied) != 1 || lookup != nil {
		return "", denied
	}
	raw := token()
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, "SELECT id FROM rx_accounts WHERE id=$1 AND digest=$2 AND NOT blocked FOR UPDATE", id, hash).Scan(&id); err != nil {
			return denied
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM rx_sessions WHERE account=$1 AND expires<=now()", id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO rx_sessions(digest,account,expires) VALUES($1,$2,now()+interval '8 hours')", digest(raw), id); err != nil {
			return err
		}
		return audit(ctx, tx, id, id, "login")
	})
	if err != nil {
		return "", err
	}
	return raw, nil
}
func invalidate(ctx context.Context, tx *sql.Tx, id int64) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM rx_sessions WHERE account=$1", id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE rx_leases SET expires=now() WHERE account=$1 AND expires>now()", id)
	return err
}

func (s *Store) recover(ctx context.Context, name, code, password string) (string, error) {
	if len(code) != 64 {
		return "", denied
	}
	salt, next := digest(token()), token()
	hash, err := s.hash(password, salt)
	if err != nil {
		return "", err
	}
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		var id int64
		if err := tx.QueryRowContext(ctx, "UPDATE rx_accounts SET salt=$1,digest=$2,recovery=$3 WHERE handle=$4 AND recovery=$5 AND NOT blocked AND role='player' AND privileged_enrolled_at IS NULL RETURNING id", salt, hash, digest(next), name, digest(code)).Scan(&id); err != nil {
			return denied
		}
		if err := invalidate(ctx, tx, id); err != nil {
			return err
		}
		if _,err:=tx.ExecContext(ctx,"DELETE FROM rx_phone_requests WHERE account=$1",id);err!=nil{return err}
        if _, err := tx.ExecContext(ctx, "UPDATE rx_devices SET revoked=true WHERE account=$1", id); err != nil {
			return err
		}
        if _,err:=tx.ExecContext(ctx,`DELETE FROM rx_phone_setup WHERE device IN
            (SELECT fingerprint FROM rx_devices WHERE account=$1)`,id);err!=nil{return err}
		return audit(ctx, tx, id, id, "recovered")
	})
	if err != nil {
		return "", err
	}
	return next, nil
}

type account struct {
	ID         int64
	Name, Role string
	Until      time.Time
	Seats      int
}

func (s *Store) authorized(ctx context.Context, raw string, admin bool, fn func(*sql.Tx, account) error) error {
	if len(raw) != 64 {
		return denied
	}
	var refused bool
    err:=s.transaction(ctx, func(tx *sql.Tx) error {
		var a account
		// Lock the account first, then recheck the session after any competing revocation.
		if err := tx.QueryRowContext(ctx, "SELECT id,handle,role,active_until,seats FROM rx_accounts WHERE id=(SELECT account FROM rx_sessions WHERE digest=$1) AND NOT blocked FOR UPDATE", digest(raw)).Scan(&a.ID, &a.Name, &a.Role, &a.Until, &a.Seats); err != nil || (admin && a.Role != "admin") {
			return denied
		}
		var live bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM rx_sessions WHERE digest=$1 AND account=$2 AND expires>clock_timestamp())", digest(raw), a.ID).Scan(&live); err != nil || !live {
			return denied
		}
		        var requires,verified bool
        if err:=tx.QueryRowContext(ctx,`SELECT a.role='admin' OR a.privileged_enrolled_at IS NOT NULL,
            EXISTS(SELECT FROM rx_privileged_keys k WHERE k.account=a.id AND k.credential_id=s.verified_key
                AND k.revoked IS NULL AND s.verified_at IS NOT NULL AND s.privileged_challenge IS NULL)
            FROM rx_accounts a JOIN rx_sessions s ON a.id=s.account WHERE a.id=$1 AND s.digest=$2`,
            a.ID,digest(raw)).Scan(&requires,&verified);err!=nil{return denied}
        if requires && !verified{
            // Commit the denial alone. Never call the requested operation,
            // including if the audit write or its commit fails.
            refused=true
            return audit(ctx,tx,a.ID,a.ID,"privileged_session_denied")
        }
        return fn(tx, a)
	})
    if refused{return denied}
    return err
}
