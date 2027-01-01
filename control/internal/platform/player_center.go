package platform

import (
    "context"
    "database/sql"
    "strings"
    "encoding/json"
)

// Called under the authenticated account lock. Never serialize session digests,
// device certificates, gateway references or the broader dashboard snapshot.
func playerCenter(ctx context.Context, tx *sql.Tx, a account, op string, p request, raw string) (any,error) {
    if a.Role!="player" {return nil,denied}
    switch op {
    case "player-draft":
        var draft json.RawMessage
        err:=tx.QueryRowContext(ctx,`SELECT coalesce((SELECT json_build_object('target',coalesce(target,0),'text',body,'version',version)
            FROM rx_support_drafts WHERE account=$1),'{}'::json)`,a.ID).Scan(&draft)
        return draft,err
    case "player-save":
        if !p.Consent || p.Target<0 || p.Version<0 || strings.TrimSpace(p.Text)=="" || len(p.Text)>3000 {return nil,denied}
        var version int64
        err:=tx.QueryRowContext(ctx,`INSERT INTO rx_support_drafts(account,target,body,version)
            SELECT $1,nullif($2::bigint,0),$3,nextval('rx_draft_version')
            WHERE ($2=0 OR EXISTS(SELECT FROM rx_tickets WHERE account=$1 AND id=$2 AND resolved IS NULL))
            AND ($4::bigint=0 OR EXISTS(SELECT FROM rx_support_drafts WHERE account=$1 AND version=$4))
            ON CONFLICT(account) DO UPDATE SET target=excluded.target,body=excluded.body,version=excluded.version,updated=now()
            WHERE rx_support_drafts.version=$4 RETURNING version`,a.ID,p.Target,p.Text,p.Version).Scan(&version)
        return version,err
    case "player-discard":
        if !p.Consent || p.Version<=0 {return nil,denied}
        var id int64
        err:=tx.QueryRowContext(ctx,"DELETE FROM rx_support_drafts WHERE account=$1 AND version=$2 RETURNING account",a.ID,p.Version).Scan(&id)
        return true,err
    case "player-alerts":
        if p.Scope!="off" && (p.Scope!="on" || !p.Consent) {return nil,denied}
        if _,err:=tx.ExecContext(ctx,"UPDATE rx_accounts SET native_alerts=$2 WHERE id=$1",a.ID,p.Scope=="on");err!=nil{return nil,err}
        return true,audit(ctx,tx,a.ID,a.ID,"native_alerts_"+p.Scope)
    case "player-read":
        var id int64
        err:=tx.QueryRowContext(ctx,`UPDATE rx_notices SET delivered=coalesce(delivered,clock_timestamp())
            WHERE account=$1 AND id=$2 RETURNING id`,a.ID,p.Target).Scan(&id)
        return true,err
    case "player-signout","player-revoke","player-stop":
        if _,err:=deliveryID(p.Reservation);err!=nil || !p.Consent {return nil,denied}
        if op=="player-stop" {
            p.Target=a.ID
            return true,endPlay(ctx,tx,a,p,false)
        }
        if op=="player-signout" {
            var id int64
            err:=tx.QueryRowContext(ctx,`DELETE FROM rx_sessions WHERE account=$1 AND digest<>$2
                AND expires>clock_timestamp() AND encode(sha256(digest),'hex')=$3 RETURNING account`,
                a.ID,digest(raw),p.Reservation).Scan(&id)
            if err!=nil{return nil,err}
            return true,audit(ctx,tx,a.ID,a.ID,"player_session_revoked")
        }
        var key string
        err:=tx.QueryRowContext(ctx,`SELECT encode(fingerprint,'hex') FROM rx_devices
            WHERE account=$1 AND NOT revoked AND encode(sha256(fingerprint),'hex')=$2 FOR UPDATE`,a.ID,p.Reservation).Scan(&key)
        if err!=nil{return nil,err}
        return true,revokeDevice(ctx,tx,a.ID,a.ID,key)
    case "player-center":
        // Older native players deny unknown response fields. Add the
        // private ledger only when this version is explicitly requested.
        if p.Scope=="credits" {
            if _,err:=tx.ExecContext(ctx,"INSERT INTO rx_codes VALUES($1,$2) ON CONFLICT(account) DO NOTHING",a.ID,"RX."+token()[:20]);err!=nil{return nil,err}
        }
        policy,policyErr:=accessFor(ctx,tx,a.ID)
        if policyErr!=nil{return nil,policyErr}
        var data json.RawMessage
        err:=tx.QueryRowContext(ctx,`SELECT json_build_object(
            'alerts',native_alerts,
            'active',active_until>clock_timestamp(),'until',extract(epoch from active_until)::bigint,'seats',$3::int,
            'devices',coalesce((SELECT json_agg(d) FROM (
                SELECT encode(sha256(fingerprint),'hex') AS ref FROM rx_devices
                WHERE account=$1 AND NOT revoked ORDER BY ref LIMIT 5) d),'[]'),
            'sessions',coalesce((SELECT json_agg(s) FROM (
                SELECT encode(sha256(digest),'hex') AS ref,digest=$2 AS "current",extract(epoch from expires)::bigint AS expires
                FROM rx_sessions WHERE account=$1 AND expires>clock_timestamp() ORDER BY "current" DESC,expires DESC LIMIT 50) s),'[]'),
            'leases',coalesce((SELECT json_agg(l) FROM (
                SELECT encode(sha256(convert_to(id,'UTF8')),'hex') AS ref,encode(sha256(device),'hex') AS device,
                extract(epoch from expires)::bigint AS expires FROM rx_leases WHERE account=$1 AND expires>clock_timestamp()
                ORDER BY expires DESC LIMIT 10) l),'[]'),
            'plans',coalesce((SELECT json_agg(p) FROM (
                SELECT code,toman::text,days,months,seats FROM rx_plans WHERE available ORDER BY code LIMIT 50) p),'[]'),
            'orders',coalesce((SELECT json_agg(o) FROM (
                SELECT id,plan,toman::text,extract(epoch from created)::bigint AS created,
                CASE WHEN reversed IS NOT NULL THEN 'reversed' WHEN paid IS NOT NULL THEN 'paid'
                WHEN c.sale IS NOT NULL THEN 'reserved' ELSE 'pending' END AS state
                FROM rx_orders LEFT JOIN rx_checkout c ON c.sale=id WHERE account=$1 ORDER BY created DESC,id DESC LIMIT 20) o),'[]'),
            'notices',coalesce((SELECT json_agg(n) FROM (
                SELECT id,en,fa,delivered IS NOT NULL AS seen FROM rx_notices WHERE account=$1 ORDER BY id DESC LIMIT 50) n),'[]'),
            'tickets',coalesce((SELECT json_agg(t) FROM (
                SELECT id,question,reply,resolved IS NOT NULL AS closed,extract(epoch from opened)::bigint AS opened
                FROM rx_tickets WHERE account=$1 ORDER BY id DESC LIMIT 50) t),'[]'),
            'messages',coalesce((SELECT json_agg(m) FROM (
                SELECT m.ticket,m.message,m.actor<>$1 AS staff,extract(epoch from m.created)::bigint AS created
                FROM rx_thread m JOIN rx_tickets t ON m.ticket=t.id WHERE t.account=$1 ORDER BY m.id DESC LIMIT 100) m),'[]')
            )::jsonb || CASE WHEN $4::boolean THEN jsonb_build_object(
                'referral',(SELECT code FROM rx_codes WHERE account=$1),
                'credits',coalesce((SELECT jsonb_agg(c) FROM (
                    SELECT seconds,extract(epoch FROM earned)::bigint AS earned,
                        removed IS NOT NULL AS reversed,source LIKE 'referral:%' AS referral
                    FROM rx_credits WHERE account=$1 ORDER BY earned DESC,source LIMIT 100
                ) c),'[]'::jsonb)) ELSE '{}'::jsonb END
            FROM rx_accounts WHERE id=$1`,a.ID,digest(raw),policy.seats,p.Scope=="credits").Scan(&data)
        return data,err
    }
    return nil,denied
}
