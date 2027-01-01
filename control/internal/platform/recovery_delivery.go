package platform

import (
    "context"
    "crypto/ed25519"
    "crypto/sha256"
    "database/sql"
    "encoding/json"
)

// Only the trusted delivery adapter supplies the verification key. It is never
// taken from an incoming receipt, an operator session or a recovery request.
type recoveryReceiver struct {
    public ed25519.PublicKey
}

type deliveryConfirmation struct {
    Request, Delivery, Receipt, Outcome string
    Recipient int64
}

func (c deliveryConfirmation) message() []byte {
    data, _ := json.Marshal(c)
    return append([]byte("RouterX/recovery/delivery/v1\x00"), data...)
}

// A receipt is a provider-assigned opaque UUID. Acknowledging submission is
// insufficient. Lock in the same order as objections and quorum transitions.
func (v recoveryReceiver) confirm(ctx context.Context, s *Store, c deliveryConfirmation, signature []byte) error {
    if len(v.public) != ed25519.PublicKeySize || c.Outcome != "delivered" || c.Recipient <= 0 ||
        !checkoutAttempt.MatchString(c.Request) || !checkoutAttempt.MatchString(c.Delivery) ||
        !checkoutAttempt.MatchString(c.Receipt) || !ed25519.Verify(v.public, c.message(), signature) {
        return denied
    }
    fingerprint := sha256.Sum256(v.public)
    return s.transaction(ctx, func(tx *sql.Tx) error {
        owner, err := lockRecovery(ctx, tx)
        if err != nil { return err }
        var roster string
        err = tx.QueryRowContext(ctx, `SELECT roster::text FROM rx_owner_recoveries
            WHERE id=$1 AND owner_id=$2 AND completed IS NULL AND objected IS NULL
            FOR UPDATE`, c.Request, owner).Scan(&roster)
        if err != nil { return err }
        if _, err = rosterMembers(ctx, tx, roster); err != nil { return err }

        var duplicate bool
        err = tx.QueryRowContext(ctx, `SELECT COALESCE(receipt_id=$4 AND receipt_key=$5 AND receipt_signature=$6,false)
            FROM rx_recovery_recipients WHERE request_id=$1 AND delivery_id=$2 AND recipient=$3
            FOR UPDATE`, c.Request,c.Delivery,c.Recipient,c.Receipt,fingerprint[:],signature).Scan(&duplicate)
        if err != nil { return err }
        if duplicate { return nil }
        result, err := tx.ExecContext(ctx, `UPDATE rx_recovery_recipients SET delivered=clock_timestamp(),
            receipt_id=$4,receipt_key=$5,receipt_signature=$6,dispatch_state='delivered'
            WHERE request_id=$1 AND delivery_id=$2 AND recipient=$3 AND delivered IS NULL AND dispatch_key=$5 AND dispatch_attempts>0`,
            c.Request,c.Delivery,c.Recipient,c.Receipt,fingerprint[:],signature)
        if err != nil { return err }
        if n, err := result.RowsAffected(); err != nil || n != 1 { return denied }
        if _, err = refreshRecovery(ctx, tx, c.Request); err != nil { return err }
        _, err = tx.ExecContext(ctx, "INSERT INTO rx_events(subject,kind) VALUES($1,'recovery_delivered')",c.Recipient)
        return err
    })
}

// Only the owner sees per-slot status. Never return case IDs, destinations,
// signing material, provider references or links between trustees and votes.
func recoveryDeliveryStatus(ctx context.Context, tx *sql.Tx, id string) ([4]bool,error) {
    var slots [4]bool
    rows, err := tx.QueryContext(ctx, `SELECT CASE WHEN p.recipient=q.owner_id THEN 0
        WHEN c.case_id=r.first_case THEN 1 WHEN c.case_id=r.second_case THEN 2
        WHEN c.case_id=r.third_case THEN 3 END,
        p.delivered IS NOT NULL AND p.receipt_id IS NOT NULL
        AND octet_length(p.receipt_key)=32 AND octet_length(p.receipt_signature)=64
        FROM rx_recovery_recipients p JOIN rx_owner_recoveries q ON q.id=p.request_id
        JOIN rx_trustee_rosters r ON r.id=q.roster
        LEFT JOIN rx_identity_cases c ON c.account=p.recipient
            AND c.case_id IN(r.first_case,r.second_case,r.third_case)
        WHERE q.id=$1`,id)
    if err != nil { return slots,err }
    defer rows.Close()
    var seen [4]bool
    for rows.Next() {
        var slot int
        var confirmed bool
        if err=rows.Scan(&slot,&confirmed); err!=nil { return slots,err }
        if slot<0 || slot>=len(seen) || seen[slot] { return slots,denied }
        seen[slot],slots[slot]=true,confirmed
    }
    if err=rows.Err(); err!=nil { return slots,err }
    for _,ok:=range seen { if !ok { return slots,denied } }
    return slots,nil
}
