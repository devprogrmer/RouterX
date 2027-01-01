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
	return s.applyPayment(ctx,v,false)
}

func order(ctx context.Context, tx *sql.Tx, a account, code, discount string) (string, int64, error) {
    return placeOrder(ctx,tx,a,code,discount,"")
}

func placeOrder(ctx context.Context,tx *sql.Tx,a account,code,discount,key string)(string,int64,error){
    return confirmedOrder(ctx,tx,a,code,discount,key,0)
}

type quotedPlan struct {
    amount int64
    days,seats,months int
}

// Lock only while reading or confirming. No transaction or reservation is
// held across the user's confirmation dialog.
func quotePlan(ctx context.Context,tx *sql.Tx,a account,code,discount string)(quotedPlan,error){
    var q quotedPlan
    if err:=tx.QueryRowContext(ctx,`SELECT p.toman,p.days,coalesce(b.seats,p.seats),p.months
        FROM rx_plans p LEFT JOIN rx_access_policy b ON b.plan=p.code
        AND (b.expires IS NULL OR b.expires>statement_timestamp())
        WHERE p.code=$1 AND p.available FOR SHARE OF p`,code).
        Scan(&q.amount,&q.days,&q.seats,&q.months);err!=nil{return q,denied}
    if discount!=""{
        var percent int64
        if err:=tx.QueryRowContext(ctx,`SELECT percent FROM rx_discounts
            WHERE code=$1 AND expires>clock_timestamp()
            AND NOT EXISTS(SELECT FROM rx_orders WHERE account=$2 AND discount=$1)
            FOR SHARE`,discount,a.ID).Scan(&percent);err!=nil{return q,denied}
        q.amount-=q.amount*percent/100
    }
    return q,nil
}

func confirmedOrder(ctx context.Context,tx *sql.Tx,a account,code,discount,key string,expected int64)(string,int64,error){
	var amount int64
    if key!=""{
        if !receiptID.MatchString(key){return "",0,denied}
        var prior,plan,promo string
        err:=tx.QueryRowContext(ctx,"SELECT id,toman,plan,coalesce(discount,'') FROM rx_orders WHERE account=$1 AND request_key=$2",a.ID,key).Scan(&prior,&amount,&plan,&promo)
        if err==nil{
            if plan!=code || promo!=discount || (expected!=0 && expected!=amount){return "",0,denied}
            return prior,amount,nil
        }
        if err!=sql.ErrNoRows{return "",0,err}
    }
	q,err:=quotePlan(ctx,tx,a,code,discount)
    if err!=nil || (expected!=0 && expected!=q.amount){return "",0,denied}
    amount=q.amount
    days,seats,months:=q.days,q.seats,q.months
    id := token()
	_, err = tx.ExecContext(ctx, `INSERT INTO rx_orders(id,account,plan,toman,days,seats,months,discount,request_key)
        VALUES($1,$2,$3,$4,$5,$6,$7,nullif($8,''),nullif($9,''))`, id, a.ID, code, amount, days, seats,months,discount,key)
	return id, amount, err
}

func device(ctx context.Context, tx *sql.Tx, a account, fingerprint string, revoke bool) error {
	key, err := hex.DecodeString(fingerprint)
	if err != nil || len(key) != 32 || string(key) == string(make([]byte, 32)) {
		return denied
	}
	if !revoke {
        return registerDevice(ctx,tx,a.ID,a.ID,key,"device_added")
	}
	return revokeDevice(ctx,tx,a.ID,a.ID,fingerprint)
}

// Called only with the subject account locked. Preserve the actual actor
// when enrollment was performed by an operator on behalf of the player.
func registerDevice(ctx context.Context,tx *sql.Tx,actor,subject int64,key []byte,kind string)error{
    return enrollDevice(ctx,tx,actor,subject,key,nil,kind)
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
    if _,err:=tx.ExecContext(ctx,"DELETE FROM rx_phone_setup WHERE device=$1",key);err!=nil{return err}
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
 seats,policyErr:=allowPlay(ctx,tx,a.ID,device[:])
 if policyErr!=nil{return v,policyErr}
 v.ID = token()
		err:=tx.QueryRowContext(ctx, `INSERT INTO rx_leases(id,account,device,expires)
 SELECT $1,$2,$3,least($4::timestamptz,clock_timestamp()+interval '5 minutes')
 WHERE $4::timestamptz>clock_timestamp()
 AND EXISTS(SELECT FROM rx_accounts WHERE id=$2 AND NOT blocked AND active_until>clock_timestamp())
 AND EXISTS(SELECT FROM rx_devices WHERE fingerprint=$3 AND account=$2 AND NOT revoked)
 AND (SELECT count(*) FROM rx_leases WHERE account=$2 AND expires>clock_timestamp())<$5
 RETURNING expires`, v.ID, a.ID, device[:], a.Until, seats).Scan(&v.Until)
 return v,err
}

// A stale browser cannot end a later lease on the same device. Keep usage
// for accounting and show the user only a one-way reservation reference.
func endPlay(ctx context.Context,tx *sql.Tx,a account,p request,admin bool)error{
    if _,err:=deliveryID(p.Reservation);err!=nil || p.Target<=0{return denied}
    kind:="reservation_ended"
    if admin {
        if a.Role!="admin" || a.ID==p.Target{return denied}
        var id int64
        if err:=tx.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE id=$1 AND role='player' FOR UPDATE",p.Target).Scan(&id); err!=nil{return denied}
        kind="operator_ended_reservation"
    }else if p.Target!=a.ID{return denied}
    result,err:=tx.ExecContext(ctx,`UPDATE rx_leases SET expires=clock_timestamp()
        WHERE account=$1 AND expires>clock_timestamp()
        AND encode(sha256(convert_to(id,'UTF8')),'hex')=$2`,p.Target,p.Reservation)
    if err!=nil{return err}
    if n,e:=result.RowsAffected();e!=nil || n!=1{return denied}
    return audit(ctx,tx,a.ID,p.Target,kind)
}
