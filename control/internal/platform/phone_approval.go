package platform

import (
    "context"
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/sha256"
    "crypto/x509"
    "database/sql"
    "encoding/base64"
    "encoding/hex"
)

// One outstanding challenge per authenticated player session. Only the
// Keystore public key crosses the device boundary. Never accept a caller's
// statement that it controls a key or that a request has been reviewed.
func phoneProof(ctx context.Context,tx *sql.Tx,a account,raw,op string,p request)(any,error){
    if a.Role!="player" || len(raw)!=64 || len(p.Device)!=124{return nil,denied}
    der,e:=base64.StdEncoding.Strict().DecodeString(p.Device)
    if e!=nil || len(der)!=91{return nil,denied}
    parsed,e:=x509.ParsePKIXPublicKey(der)
    pub,ok:=parsed.(*ecdsa.PublicKey)
    if e!=nil || !ok || pub.Curve!=elliptic.P256(){return nil,denied}
    if op=="phone-challenge"{
        nonce:=token()
        _,e=tx.ExecContext(ctx,`INSERT INTO rx_phone_challenges VALUES($1,$2,$3,clock_timestamp()+interval '90 seconds')
           ON CONFLICT(session_digest) DO UPDATE SET proof=excluded.proof,public_key=excluded.public_key,expires=excluded.expires`,
           digest(raw),digest(nonce),der)
        return map[string]string{"challenge":nonce},e
    }
    if (op!="phone-prove" && op!="trial-android") || len(p.Challenge)!=64 || len(p.Signature)>100{return nil,denied}
    sig,e:=base64.StdEncoding.Strict().DecodeString(p.Signature)
    message:="RouterX managed phone v1\n"+p.Challenge
    if op=="trial-android" {
        if !p.Consent || len(p.RequestKey)!=64{return nil,denied}
        message="RouterX Android trial v1\n"+p.RequestKey+"\n"+p.Challenge
    }
    sum:=sha256.Sum256([]byte(message))
    if e!=nil || !ecdsa.VerifyASN1(pub,sum[:],sig){return nil,denied}
    var consumed int
    if tx.QueryRowContext(ctx,`DELETE FROM rx_phone_challenges WHERE session_digest=$1 AND proof=$2
        AND public_key=$3 AND expires>clock_timestamp() RETURNING 1`,digest(raw),digest(p.Challenge),der).Scan(&consumed)!=nil{return nil,denied}
    if op=="trial-android" {
        var key []byte
        if tx.QueryRowContext(ctx,`SELECT b.device FROM rx_phone_bindings b
            JOIN rx_devices d ON d.account=b.account AND d.fingerprint=b.device
            WHERE b.account=$1 AND b.key_hash=sha256($2::bytea) AND b.expires>clock_timestamp()
            AND NOT d.revoked AND NOT d.suspended ORDER BY b.expires DESC LIMIT 1 FOR SHARE OF b,d`,
            a.ID,der).Scan(&key)!=nil{return nil,denied}
        return claimTrial(ctx,tx,a,p.RequestKey,key)
    }
    var ref string
    // A fresh possession proof recovers a lost reply without another review.
    err:=tx.QueryRowContext(ctx,`SELECT reference::text FROM rx_phone_requests
        WHERE account=$1 AND public_key=$2 AND verified_at IS NOT NULL AND expires>clock_timestamp()
        AND (decision='pending' OR (decision='approved' AND approved_until>clock_timestamp()))
        FOR UPDATE`,a.ID,der).Scan(&ref)
    if err==nil{return ref,nil}
    if err!=sql.ErrNoRows{return nil,denied}
    // An existing portal request may only be upgraded for the exact key.
    if tx.QueryRowContext(ctx,`SELECT reference::text FROM rx_phone_requests WHERE account=$1 AND
       public_key=$2 AND expires>clock_timestamp() AND verified_at IS NULL AND decision='pending' FOR UPDATE`,a.ID,der).Scan(&ref)==sql.ErrNoRows{
        v,err:=phoneRequest(ctx,tx,a,"submit-phone-key",p)
        if err!=nil{return nil,err}
        ref=v.(string)
    }
    if tx.QueryRowContext(ctx,`UPDATE rx_phone_requests SET verified_at=clock_timestamp()
       WHERE reference::text=$1 AND account=$2 AND public_key=$3 AND expires>clock_timestamp()
       AND verified_at IS NULL AND decision='pending' RETURNING reference::text`,ref,a.ID,der).Scan(&ref)!=nil{return nil,denied}
    return ref,audit(ctx,tx,a.ID,a.ID,"phone_possession_verified")
}

func phoneDecision(ctx context.Context,tx *sql.Tx,a account,p request)(any,error){
    if a.Role!="admin" || len(p.Pair)!=36 || len(p.Device)!=64 || p.Target<=0 || p.Ends.IsZero(){return nil,denied}
    switch p.Name{case "approved","rejected","cancelled":default:return nil,denied}
    key,e:=hex.DecodeString(p.Device)
    if e!=nil{return nil,denied}
    var owner int64
    if tx.QueryRowContext(ctx,`SELECT id FROM rx_accounts WHERE id=$1 AND role='player' AND NOT blocked FOR UPDATE`,p.Target).Scan(&owner)!=nil{return nil,denied}
    var ref string
    if tx.QueryRowContext(ctx,`UPDATE rx_phone_requests r SET decision=$1,decided_by=$2,decided_at=clock_timestamp(),
        approved_until=CASE WHEN $1='approved' THEN least(r.expires,clock_timestamp()+make_interval(secs=>c.approval_seconds)) END
        FROM rx_phone_policy c WHERE c.singleton AND r.account=$3 AND r.reference::text=$4 AND sha256(r.public_key)=$5
        AND r.expires=$6 AND r.expires>clock_timestamp() AND r.decision='pending'
        AND ($1<>'approved' OR r.verified_at IS NOT NULL) RETURNING r.reference::text`,
        p.Name,a.ID,owner,p.Pair,key,p.Ends).Scan(&ref)!=nil{return nil,denied}
    return true,audit(ctx,tx,a.ID,owner,"phone_request_"+p.Name)
}

// A status read returns no setup bytes. Installation needs fresh proof over
// the exact approval reference and nonce, not the original enrollment proof.
func (s *Store) managedPhone(ctx context.Context,tx *sql.Tx,a account,raw,op string,p request)(any,error){
    if a.Role!="player" || len(p.Pair)!=36 || len(p.Device)!=124{return nil,denied}
    der,e:=base64.StdEncoding.Strict().DecodeString(p.Device)
    if e!=nil || len(der)!=91{return nil,denied}
    var device,state string
    err:=tx.QueryRowContext(ctx,`SELECT encode(b.device,'hex'),CASE
        WHEN d.revoked OR d.suspended THEN 'revoked'
        WHEN b.expires<=clock_timestamp() OR x.expires IS NULL OR x.expires<=clock_timestamp() THEN 'expired'
        ELSE 'approved' END
        FROM rx_phone_bindings b JOIN rx_devices d ON d.fingerprint=b.device AND d.account=b.account
        LEFT JOIN rx_phone_setup x ON x.device=b.device
        WHERE b.account=$1 AND b.reference::text=$2 AND b.key_hash=sha256($3::bytea)
        FOR SHARE OF b,d`,a.ID,p.Pair,der).Scan(&device,&state)
    if err==sql.ErrNoRows && op=="phone-status"{
        err=tx.QueryRowContext(ctx,`SELECT CASE WHEN expires<=clock_timestamp() OR approved_until<=clock_timestamp()
            THEN 'expired' WHEN decision IN ('cancelled','rejected') THEN 'rejected' ELSE 'pending' END
            FROM rx_phone_requests WHERE account=$1 AND reference::text=$2 AND public_key=$3 AND verified_at IS NOT NULL`,
            a.ID,p.Pair,der).Scan(&state)
        if err==sql.ErrNoRows {return "expired",nil}
    }
    if err!=nil{return nil,denied}
    if op=="phone-status"{return state,nil}
    if op!="phone-install" || state!="approved" || len(raw)!=64 || len(p.Challenge)!=64 || len(p.Signature)>100{return nil,denied}
    parsed,e:=x509.ParsePKIXPublicKey(der)
    pub,ok:=parsed.(*ecdsa.PublicKey)
    if e!=nil || !ok || pub.Curve!=elliptic.P256(){return nil,denied}
    sig,e:=base64.StdEncoding.Strict().DecodeString(p.Signature)
    sum:=sha256.Sum256([]byte("RouterX managed install v1\n"+p.Pair+"\n"+p.Challenge))
    if e!=nil || !ecdsa.VerifyASN1(pub,sum[:],sig){return nil,denied}
    var consumed int
    if tx.QueryRowContext(ctx,`DELETE FROM rx_phone_challenges WHERE session_digest=$1 AND proof=$2
        AND public_key=$3 AND expires>clock_timestamp() RETURNING 1`,digest(raw),digest(p.Challenge),der).Scan(&consumed)!=nil{return nil,denied}
    return s.phoneSetup(ctx,tx,a,device)
}
