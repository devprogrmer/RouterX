package platform

import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
	"context"
    "bytes"
	"database/sql"
	"encoding/json"

	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/advisor"
 "github.com/devprogrmer/RouterX/control/internal/pairview"
)

const cookie = "__Host-rx"

type limit struct {
	sync.Mutex
	minute int64
	counts map[string]int
}

func (l *limit) allow(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	l.Lock()
	defer l.Unlock()
	if n := time.Now().Unix() / 60; n != l.minute {
		l.minute = n
		l.counts = make(map[string]int)
	}
	if len(l.counts) >= 4096 && l.counts[host] == 0 {
		return false
	}
	l.counts[host]++
	return l.counts[host] <= 15
}

type request struct {
 TrialMinutes,TrialDevices,TrialThreshold,TrialRetention,TrialDaily,TrialMonthly int
 TrialLifetime int64
 TrialVolume int64
 TrialUnit string
 TrialWarnFirst,TrialWarnLast int
 Challenge,PublicKey,Signature string
 Scope,Reason,Code,Channel,Platform string
 Version int64
 Provider, Order string
 ReservationMinutes, ContinuationMinutes int
 RetrySeconds, RetryLimit, FailureThreshold, CooldownSeconds, FeeBps int
 MinToman, MaxToman int64
 SuggestAlternative bool
 RefundReason string
 SingleOwner bool
 CalendarName, ZoneName string
 Fallback, Audience string
 QuietStart, QuietEnd, RepeatMinutes, Reminders, ScheduleMinute int
 DailyReport, WeeklyReport, MonthlyReport, ActivitySummary, AnalyticsReport, NearLimit bool
 StartMinute int
 NormalMinutes, SensitiveMinutes, DailyCount, MonthlyCount int
 HighToman, TransactionToman, DailyToman, MonthlyToman int64
 RequestKey string
 Diagnostic string
 Consent bool
 Incident, MinimumSeconds, Seconds int64
 Months, Inviter, Invited, Monthly int
 Starts, Ends time.Time
 Priority int
 Job pairview.Job
 Capabilities []string
 MinimumTransportVersion uint16
 Reservation string
 deviceStart bool
 Android bool
 SecondCategory string
 English,Persian string
 Game,Region,Category,Transport,Application string
	Name, Password, Recovery, Referral, Device, Plan, Discount, Text, Pair string
	Target, Revision, Toman                                                int64
	Days, Seats, Percent                                                   int
	Blocked, Available                                                     bool
	Window                                                                 advisor.Window
}

func (s *Store) Handler() http.Handler {
	var attempts, enrollments limit
	mux := http.NewServeMux()
    mux.HandleFunc("POST /v1/privileged/enrollment",s.enrollOwner)
    mux.HandleFunc("POST /v1/privileged/replacement",s.replaceOwner)
    mux.HandleFunc("POST /v1/privileged/assert",s.finishPrivilegedLogin)
    mux.HandleFunc("POST /v1/privileged/security",s.securityManagement)
    returns := new(limit)
    mux.HandleFunc("GET /payment-return/{attempt}", func(w http.ResponseWriter,r *http.Request){
        w.Header().Set("Cache-Control","no-store")
        w.Header().Set("Referrer-Policy","no-referrer")
        attempt:=r.PathValue("attempt")
        if r.TLS==nil || r.URL.RawQuery!="" || !checkoutAttempt.MatchString(attempt){w.WriteHeader(400);return}
        http.Redirect(w,r,"/#"+attempt,http.StatusSeeOther)
    })
    mux.HandleFunc("GET /return/{attempt}", s.checkoutReturn(returns))
    mux.HandleFunc("POST /return/{attempt}", s.checkoutReturn(returns))
 mux.HandleFunc("GET /metrics",s.metrics)
 mux.HandleFunc("GET /v1/mobile-start",observe.Ingress(observe.Android,s.mobileStart))
 mux.HandleFunc("POST /v1/mobile-start",observe.Ingress(observe.Android,s.mobileStart))
 mux.HandleFunc("GET /v1/mobile-profile",s.deliverMobile)
 mux.HandleFunc("POST /v1/mobile-profile",s.renewMobile)
 mux.HandleFunc("DELETE /v1/mobile-profile",s.releaseMobile)
 mux.HandleFunc("GET /v1/relay-grant",s.deliverGrant)
 mux.HandleFunc("POST /v1/relay-usage",s.receiveUsage)
 mux.HandleFunc("POST /v1/windows-booking",observe.Ingress(observe.Windows,s.windowsBooking))
 mux.HandleFunc("POST /v1/link-report",s.receiveLink)
 mux.HandleFunc("POST /v1/admin-catalog",s.uploadCatalog)
 mux.HandleFunc("POST /v1/admin-catalog-preview",s.uploadCatalog)
 mux.HandleFunc("POST /v1/admin-catalog-approve",s.uploadCatalog)
 mux.HandleFunc("POST /v1/admin-catalog-withdraw",s.uploadCatalog)
 mux.HandleFunc("POST /v1/enroll",s.enrollmentHandler())
 mux.HandleFunc("POST /v1/renew",s.renewalHandler())
 mux.HandleFunc("POST /v1/node-capability",s.capabilityHandler())
 mux.HandleFunc("POST /v1/isp/{operation}",s.ispHandler())
 mux.Handle("GET /",portal())
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		var v int
		if err := s.db.QueryRowContext(ctx, "SELECT max(version) FROM rx_schema WHERE to_regclass('rx_releases') IS NOT NULL AND to_regclass('rx_staff') IS NOT NULL AND to_regclass('rx_operator_log') IS NOT NULL AND to_regclass('rx_checkout') IS NOT NULL AND to_regclass('rx_campaign') IS NOT NULL AND to_regclass('rx_notices') IS NOT NULL AND to_regclass('rx_relief_history') IS NOT NULL AND to_regclass('rx_affected') IS NOT NULL AND to_regclass('rx_isp_consent') IS NOT NULL AND to_regclass('rx_isp_votes') IS NOT NULL AND to_regclass('rx_node_capabilities') IS NOT NULL AND to_regclass('rx_phone_setup') IS NOT NULL AND to_regclass('rx_mobile_starts') IS NOT NULL AND to_regclass('rx_mobile_profiles') IS NOT NULL AND to_regclass('rx_grant_delivery') IS NOT NULL AND to_regclass('rx_windows_bookings') IS NOT NULL AND to_regclass('rx_issuer_history') IS NOT NULL AND to_regclass('rx_catalog_changes') IS NOT NULL AND to_regclass('rx_title_decisions') IS NOT NULL AND to_regclass('rx_catalog') IS NOT NULL AND to_regclass('rx_link_reports') IS NOT NULL AND to_regclass('rx_weight_reviews') IS NOT NULL AND to_regclass('rx_incidents') IS NOT NULL AND EXISTS (SELECT FROM pg_attribute WHERE attrelid='rx_orders'::regclass AND attname='reversed' AND NOT attisdropped)").Scan(&v); err != nil || v != 1 {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("POST /v1/{action}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || typ != "application/json" || r.TLS == nil || r.Header.Get("X-RouterX") != "1" ||
			(r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "https://"+r.Host) {
			w.WriteHeader(403)
			return
		}
		var input request
		body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
        dec := json.NewDecoder(bytes.NewReader(body))
		dec.DisallowUnknownFields()
		if readErr != nil || !bytes.HasPrefix(bytes.TrimSpace(body), []byte("{")) || !advisor.UniqueJSON(body) || dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF ||
            (r.PathValue("action")=="admin-weight" && !advisor.Complete(body,input.Window)) {
			w.WriteHeader(400)
			return
		}
		raw := ""
		if c, e := r.Cookie(cookie); e == nil {
			raw = c.Value
		}
		op := r.PathValue("action")
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
        if protectedMutation(op) {
            options,e:=s.operationProof(ctx,r,raw,op,body)
            if e!=nil { w.WriteHeader(403);return }
            if options!=nil { json.NewEncoder(w).Encode(options);return }
        }
		var result any = struct{}{}
		if op == "register" || op == "login" || op == "recover" {
			if !attempts.allow(r.RemoteAddr) {
				w.WriteHeader(429)
				return
			}
		}
		switch op {
		case "windows-challenge", "windows-enroll":
            if !enrollments.allow(r.RemoteAddr) {w.WriteHeader(429);return}
            err=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
                var e error
                result,e=s.personalProof(ctx,tx,a,raw,op,input)
                return e
            })
        case "checkout-ticket", "checkout-open":
            result,err=s.checkoutHandoff(ctx,raw,input,op=="checkout-open")
        case "checkout-status":
            result,err=s.checkoutProgress(ctx,raw,input)
        case "checkout":
            result,err=s.startCheckout(ctx,raw,input)
        case "register", "recover":
			var code string
			if op == "register" {
				code, err = s.register(ctx, input.Name, input.Password, input.Referral, false)
			} else {
				code, err = s.recover(ctx, input.Name, input.Recovery, input.Password)
			}
			result = map[string]string{"recovery": code}
		case "login":
			raw, err = s.login(ctx, input.Name, input.Password)
            if err==nil{result,err=s.beginPrivilegedLogin(ctx,raw)}
		case "lease","device","admission","trial-claim":
			if len(r.TLS.VerifiedChains) == 0 || len(r.TLS.PeerCertificates) == 0 {
				w.WriteHeader(403)
				return
			}
			leaf:=r.TLS.PeerCertificates[0]
 key:=digest(string(leaf.Raw))
 if s.issuer!=nil{if _,relay:=s.issuer.delivery[[32]byte(key)];relay{w.WriteHeader(403);return}}
 if [32]byte(key)==s.observation.fingerprint{w.WriteHeader(403);return}
 switch op{
 case "trial-claim":
    if !input.Consent || input.Device!="" {w.WriteHeader(403);return}
    err=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        var e error
        result,e=claimTrial(ctx,tx,a,input.RequestKey,key)
        return e
    })
 case "admission": result,err=s.admit(ctx,raw,leaf,input)
 case "device":
 if input.Device!=""{w.WriteHeader(403);return}
 err=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{if e:=s.bindClient(ctx,tx,a,leaf);e!=nil{return e}
    _,e:=tx.ExecContext(ctx,"UPDATE rx_sessions SET trial_device=$1 WHERE digest=$2 AND account=$3",key,digest(raw),a.ID)
    return e})
 default:result,err=s.Acquire(ctx,raw,[32]byte(key))
 }
		default:
			err = s.authorized(ctx, raw, false, func(tx *sql.Tx, a account) error {
				var e error
				result, e = s.operate(ctx, tx, a, op, input, raw)
				return e
			})
		}
		if err!=nil && strings.HasPrefix(op,"admin-refund-") && protectedMutation(op){
            // The failed business transaction has rolled back. Only requests
            // that passed the operation proof reach this point.
            if _,e:=s.db.ExecContext(ctx,`SELECT rx_critical_alert('refund.rejected',gen_random_uuid()::text,
                'A refund operation was rejected. Check for duplicates or changed details.',
                'عملیات بازپرداخت رد شد. تکرار درخواست یا تغییر اطلاعات را بررسی کنید.')`);e!=nil{
                w.WriteHeader(503)
                return
            }
        }
        if err != nil {
			w.WriteHeader(403)
			return
		}
		if op=="admin-refund-dispatch"{
            claimed,ok:=result.(checkout)
            if !ok{w.WriteHeader(403);return}
            result=s.sendClaimedRefund(ctx,claimed)
        }
        if op == "login" || op == "logout" {
			age := 28800
			if op == "logout" {
				age = -1
				raw = ""
			}
			http.SetCookie(w, &http.Cookie{Name: cookie, Value: raw, Path: "/", MaxAge: age, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
		json.NewEncoder(w).Encode(result)
	})
	return accountIngress(mux)
}

func (s *Store) execute(ctx context.Context, tx *sql.Tx, a account, op string, p request, raw string) (any, error) {
	switch op {
	case "logout":
		_, err := tx.ExecContext(ctx, "DELETE FROM rx_sessions WHERE digest=$1", digest(raw))
		return true, err
	case "history-enable", "history-erase":
		if a.Role != "player" || !p.Consent || p.Target != 0 {
			return nil, denied
		}
		query := "INSERT INTO rx_history_consent(account) VALUES($1) ON CONFLICT DO NOTHING"
		if op == "history-erase" {
			query = "DELETE FROM rx_history_consent WHERE account=$1"
		}
		if _, err := tx.ExecContext(ctx, query, a.ID); err != nil {
			return nil, err
		}
		return playerHistory(ctx, tx, a.ID)
	case "player-history":
		if a.Role != "player" || p.Target != 0 {
			return nil, denied
		}
		return playerHistory(ctx, tx, a.ID)
	case "player-draft", "player-save", "player-discard", "player-center", "player-alerts", "player-read", "player-signout", "player-revoke", "player-stop":
		return playerCenter(ctx, tx, a, op, p, raw)
	case "trial-windows":
        if !p.Consent || p.Device!="" || a.Role!="player"{return nil,denied}
        var key []byte
        if err:=tx.QueryRowContext(ctx,`SELECT s.trial_device FROM rx_sessions s
            JOIN rx_personal_keys k ON k.fingerprint=s.trial_device AND k.account=s.account AND k.registered
            WHERE s.account=$1 AND s.digest=$2 AND s.expires>clock_timestamp()`,a.ID,digest(raw)).Scan(&key);err!=nil{return nil,denied}
        return claimTrial(ctx,tx,a,p.RequestKey,key)
    case "trial-status":
        if a.Role!="player"{return nil,denied}
        return trialStatus(ctx,tx,a.ID)
    case "trial-activate-paid":
        return true,activatePurchased(ctx,tx,a,p.Consent)
    case "player-summary":
		if a.Role != "player" {
			return nil, denied
		}
		// Keep device keys, messages, order history and credentials off the
		// renderer. The server clock, not the PC, determines current validity.
		var summary struct {
			Active bool   `json:"active"`
			Until  int64  `json:"until"`
			Seats  int    `json:"seats"`
			Devices int64 `json:"devices"`
			Leases int64  `json:"leases"`
			Open int64    `json:"open"`
			Pending int64 `json:"pending"`
			Undelivered int64 `json:"undelivered"`
			LastPayment string `json:"lastPayment,omitempty"`
			LastToman string `json:"lastToman,omitempty"`
		}
		policy,policyErr:=accessFor(ctx,tx,a.ID)
        if policyErr!=nil{return nil,policyErr}
        summary.Seats, summary.Until = policy.seats, a.Until.Unix()
		err := tx.QueryRowContext(ctx, `SELECT $2::timestamptz > clock_timestamp(),
			(SELECT count(*) FROM rx_devices WHERE account=$1 AND NOT revoked),
			(SELECT count(*) FROM rx_leases WHERE account=$1 AND expires>clock_timestamp()),
			(SELECT count(*) FROM rx_tickets WHERE account=$1 AND resolved IS NULL),
			(SELECT count(*) FROM rx_orders WHERE account=$1 AND paid IS NULL AND reversed IS NULL),
			(SELECT count(*) FROM rx_notices WHERE account=$1 AND delivered IS NULL),
			CASE WHEN recent.reversed IS NOT NULL THEN 'reversed'
			     WHEN recent.paid IS NOT NULL THEN 'paid'
			     WHEN recent.toman IS NOT NULL THEN 'pending' ELSE '' END,
			coalesce(recent.toman::text,'')
			FROM (VALUES (1)) AS anchor(n)
			LEFT JOIN (SELECT toman,paid,reversed FROM rx_orders WHERE account=$1
			           ORDER BY created DESC,id DESC LIMIT 1) recent ON true`,
			a.ID, a.Until).Scan(&summary.Active, &summary.Devices, &summary.Leases, &summary.Open,
				&summary.Pending, &summary.Undelivered, &summary.LastPayment, &summary.LastToman)
		return summary, err
	case "me":
		return a, nil
	case "phone-challenge","phone-prove","trial-android":
        return phoneProof(ctx,tx,a,raw,op,p)
    case "submit-phone-key","cancel-phone-key","download-phone-key":
        return phoneRequest(ctx,tx,a,op,p)
    case "phone-status","phone-install":
        return s.managedPhone(ctx,tx,a,raw,op,p)
    case "phone-setup":
        var managed bool
        if tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT FROM rx_phone_bindings WHERE encode(device,'hex')=lower($1))",p.Device).Scan(&managed)!=nil || managed{return nil,denied}
        return s.phoneSetup(ctx,tx,a,p.Device)
    case "allow-mobile-start","cancel-mobile-start":
        return true,mobilePermission(ctx,tx,a,p.Device,raw,op=="allow-mobile-start")
    case "end-play":
        return true,endPlay(ctx,tx,a,p,false)
    case "revoke":
		return true, device(ctx, tx, a, p.Device, op == "revoke")
	case "order":
		id, price, err := placeOrder(ctx, tx, a, p.Plan, p.Discount,p.RequestKey)
		return map[string]any{"order": id, "toman": price}, err
	case "checkout-status":
        return checkoutStatus(ctx,tx,a,p.Order)
	case "ticket":
        return openTicket(ctx,tx,a,p)
    case "follow-up":
        return ticketAction(ctx,tx,a,op,p)
    case "inbox":
        return inbox(ctx,tx,a)
    case "ack","retry-notice":
        return deliveryAction(ctx,tx,a,p,op=="retry-notice")
	case "dashboard":
        if a.Role=="player"{
            if _,err:=tx.ExecContext(ctx,"INSERT INTO rx_codes VALUES($1,$2) ON CONFLICT(account) DO NOTHING",a.ID,"RX."+token()[:20]);err!=nil{return nil,err}
        }
		return snapshot(ctx, tx, a.ID, false)
	}
	if a.Role != "admin" {
		return nil, denied
	}
	switch op {
	case "admin-refund-policy":
        if a.Role!="admin" || p.Version<=0{return nil,denied}
        if p.SingleOwner && (p.HighToman<=0 || p.TransactionToman<=0 || p.DailyToman<=0 ||
            p.MonthlyToman<=0 || p.DailyCount<=0 || p.MonthlyCount<=0){return nil,denied}
        clock:=financialClock{p.CalendarName,p.ZoneName,p.StartMinute}
        if _,e:=clock.window(time.Now());e!=nil{return nil,denied}
        _,err:=tx.ExecContext(ctx,`INSERT INTO rx_refund_policy
            (revision,normal_minutes,sensitive_minutes,high_toman,transaction_toman,daily_toman,monthly_toman,daily_count,monthly_count,calendar_name,zone_name,start_minute,single_owner)
            VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,p.Version,p.NormalMinutes,p.SensitiveMinutes,
            p.HighToman,p.TransactionToman,p.DailyToman,p.MonthlyToman,p.DailyCount,p.MonthlyCount,p.CalendarName,p.ZoneName,p.StartMinute,p.SingleOwner)
        return true,err
    case "admin-trial-policy":
        return true,changeTrialPolicy(ctx,tx,a,p)
    case "admin-trial-review":
        return true,decideTrial(ctx,tx,a,p)
    case "admin-checkout-policy":
        return true,s.changeCheckoutPolicy(ctx,tx,p)
    case "admin-gateway-reload":
        return true,s.reloadGateway(ctx,tx,p.Provider,true)
    case "admin-gateway":
        if _,ok:=processors[p.Provider];!ok || (p.Available && s.gateways[p.Provider]==nil){return nil,denied}
        _,err:=tx.ExecContext(ctx,`INSERT INTO rx_gateways(provider,enabled,priority) VALUES($1,$2,$3)
            ON CONFLICT(provider) DO UPDATE SET enabled=excluded.enabled,priority=excluded.priority`,p.Provider,p.Available,p.Priority)
        if err!=nil{return nil,err}
        return true,audit(ctx,tx,a.ID,a.ID,"gateway_policy_"+p.Provider)
	case "admin-end-play":
        return true,endPlay(ctx,tx,a,p,true)
    case "admin-stop-renewal":
  if p.Revision<=0 || len(p.Name)>63{return nil,denied}
  var node string
  err:=tx.QueryRowContext(ctx,`UPDATE rx_enrollment SET renew_until=NULL
   WHERE node=$1 AND used IS NOT NULL AND renew_until>clock_timestamp()
   AND (extract(epoch from renew_until)*1000000)::bigint=$2 RETURNING node`,p.Name,p.Revision).Scan(&node)
  if err!=nil{return nil,denied}
  return true,audit(ctx,tx,a.ID,a.ID,"renewal_stopped."+node)
 case "admin-publish":
  return publish(ctx,tx,a,p)
 case "admin-revoke":
  return true,revokePlayer(ctx,tx,a,p)
 case "admin-pair-prepare","admin-pair-check","admin-pair-cancel","admin-pair-retest":
 return s.pairReview(ctx,tx,a,op,p.Job)
 case "admin-overview":
		return s.overview(ctx,tx,a.ID)
	case "admin-quarantine","admin-recover-node":
        return true,s.changeFence(ctx,tx,a,op,p)
    case "admin-weight", "admin-rollback":
		if op=="admin-weight" && !p.Window.Trusted(time.Now()) { return nil,denied }
        return s.adjust(ctx, tx, a, p.Pair, p.Revision, p.Window, op == "admin-rollback")
    case "admin-campaign":
        return true,configureCampaign(ctx,tx,a,p)
    case "admin-expire-discount":
        if err:=tx.QueryRowContext(ctx,"UPDATE rx_discounts SET expires=now() WHERE code=$1 AND expires>now() RETURNING code",p.Discount).Scan(&p.Discount);err!=nil{return nil,denied}
        return true,audit(ctx,tx,a.ID,a.ID,"discount_expired")
	case "admin-plan":
		if !handle.MatchString(p.Plan) {
			return nil, denied
		}
        if p.Months!=0{p.Days=1}
		_, err := tx.ExecContext(ctx, `INSERT INTO rx_plans(code,toman,days,seats,available,months) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT(code) DO UPDATE SET toman=excluded.toman,days=excluded.days,seats=excluded.seats,available=excluded.available,months=excluded.months`, p.Plan, p.Toman, p.Days, p.Seats, p.Available,p.Months)
		if err != nil {
			return nil, err
		}
		return true, audit(ctx, tx, a.ID, a.ID, "plan_changed")
	case "admin-discount":
		if !handle.MatchString(p.Discount) || p.Days < 1 || p.Days > 366 {
			return nil, denied
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO rx_discounts VALUES($1,$2,now()+make_interval(days=>$3))", p.Discount, p.Percent, p.Days)
		if err != nil {
			return nil, err
		}
		return true, audit(ctx, tx, a.ID, a.ID, "discount_created")
    case "admin-reply","admin-resolve":
        return ticketAction(ctx,tx,a,op,p)
    case "admin-relief","admin-preview-relief","admin-approve-relief":
        return relief(ctx,tx,a,op,p)
	case "admin-block":
		var subject int64
		if err := tx.QueryRowContext(ctx, "UPDATE rx_accounts SET blocked=$1 WHERE id=$2 AND role='player' AND blocked<>$1 RETURNING id", p.Blocked, p.Target).Scan(&subject); err != nil {
			return nil, denied
		}
		kind := "unblocked"
		if p.Blocked {
			kind = "blocked"
			if err := invalidate(ctx, tx, subject); err != nil {
				return nil, err
			}
		}
		return true, audit(ctx, tx, a.ID, subject, kind)
	}
	return nil, denied
}

func snapshot(ctx context.Context, tx *sql.Tx, id int64, admin bool) (map[string]json.RawMessage, error) {
	return scopedSnapshot(ctx,tx,id,admin,"")
}
func scopedSnapshot(ctx context.Context,tx *sql.Tx,id int64,admin bool,scope string)(map[string]json.RawMessage,error){
 // Only fixed projections. Never return hashes, raw credentials or session tokens.
	views := map[string]string{
  "reservations":`SELECT l.account, left(encode(l.device,'hex'),12) AS device,
    (SELECT count(*) FROM rx_grant_delivery d WHERE d.lease=l.id) AS assignments,
    l.expires,encode(sha256(convert_to(l.id,'UTF8')),'hex') AS reservation
    FROM rx_leases l WHERE (l.account=$1 OR $2) AND l.expires>clock_timestamp()
    ORDER BY l.expires,l.id LIMIT 100`,
  "incidents": "SELECT id,revision,en,fa,updated FROM (SELECT DISTINCT ON(id) id,revision,en,fa,updated FROM rx_incidents ORDER BY id,revision DESC) latest WHERE revision<3 OR updated>now()-interval '7 days' ORDER BY revision=3, updated DESC LIMIT 50",
		"plans":   "SELECT code,toman,CASE WHEN months=0 THEN days END AS days,nullif(months,0) AS months,seats,available FROM rx_plans WHERE available OR $2 ORDER BY toman LIMIT 50",
        "notices":"SELECT id,en,fa,created,attempts,delivered FROM rx_notices WHERE account=$1 ORDER BY id DESC LIMIT 100",
        "messages":`SELECT m.ticket,m.message,m.created,(m.actor<>t.account) AS staff FROM rx_thread m JOIN rx_tickets t ON t.id=m.ticket WHERE t.account=$1 OR $2 ORDER BY m.id DESC LIMIT 100`,
        "credits":"SELECT split_part(source,':',1) AS kind,seconds,earned,removed FROM rx_credits WHERE account=$1 ORDER BY earned DESC LIMIT 100",
        "referrals":"SELECT code FROM rx_codes WHERE account=$1",
		"phone_requests":`SELECT r.reference,a.handle AS player,encode(sha256(r.public_key),'hex') AS key_hash,r.expires,
            r.account,r.requested_at,r.verified_at IS NOT NULL AS proven,CASE WHEN r.decision='approved' AND r.approved_until<=clock_timestamp() THEN 'expired'
            WHEN r.decision='approved' AND r.attempted_at IS NOT NULL THEN 'retry' ELSE r.decision END AS decision,
            r.approved_until,'Android P-256' AS device_type
            FROM rx_phone_requests r JOIN rx_accounts a ON r.account=a.id
            WHERE (r.account=$1 OR $2) AND NOT a.blocked AND r.expires>clock_timestamp()
            ORDER BY r.expires LIMIT 100`,
        "devices": "SELECT account,encode(fingerprint,'hex') AS fingerprint,revoked,EXISTS(SELECT FROM rx_phone_setup x WHERE x.device=rx_devices.fingerprint AND NOT EXISTS(SELECT FROM rx_phone_bindings b WHERE b.device=x.device) AND NOT revoked AND NOT $2 AND x.expires>clock_timestamp()) AS setup_ready,(SELECT expires FROM rx_mobile_starts m WHERE m.device=rx_devices.fingerprint AND m.expires>clock_timestamp()) AS start_until FROM rx_devices WHERE account=$1 OR $2 ORDER BY account LIMIT 100",
        "gateways": "SELECT provider,priority,enabled,coalesce(healthy_until>now(),false) AS healthy,CASE WHEN $2 THEN probe_ms END AS probe_ms,CASE WHEN $2 THEN failure_streak END AS failure_streak,CASE WHEN $2 THEN blocked_until END AS blocked_until,CASE WHEN $2 THEN failure_threshold END AS failure_threshold,CASE WHEN $2 THEN cooldown_seconds END AS cooldown_seconds,CASE WHEN $2 THEN min_toman END AS min_toman,CASE WHEN $2 THEN max_toman END AS max_toman,CASE WHEN $2 THEN fee_bps END AS fee_bps,CASE WHEN $2 THEN surface END AS surface,CASE WHEN $2 THEN distribution END AS distribution,CASE WHEN $2 THEN d.retry_limit END AS retry_limit,CASE WHEN $2 THEN d.retry_seconds END AS retry_seconds,CASE WHEN $2 THEN d.suggest_alternative END AS suggest_alternative,CASE WHEN $2 THEN stats.attempts END AS dispatched_count,CASE WHEN $2 THEN stats.open_count END AS unresolved,CASE WHEN $2 THEN stats.missing END AS missing_response,CASE WHEN $2 THEN round(100.0*stats.confirmed/nullif(stats.attempts,0),1) END AS success_percent,CASE WHEN $2 THEN credential_ok AND coalesce(credential_until>now(),false) END AS credential_valid,CASE WHEN $2 THEN reloaded_at END AS reloaded_at,CASE WHEN $2 THEN (SELECT reservation_minutes FROM rx_checkout_policy WHERE scope=provider) END AS reservation_minutes,CASE WHEN $2 THEN (SELECT continuation_minutes FROM rx_checkout_policy WHERE scope=provider) END AS continuation_minutes,CASE WHEN $2 THEN (SELECT reservation_minutes FROM rx_checkout_policy WHERE scope='global') END AS default_reservation,CASE WHEN $2 THEN (SELECT continuation_minutes FROM rx_checkout_policy WHERE scope='global') END AS default_continuation FROM rx_gateways g CROSS JOIN (SELECT retry_limit,retry_seconds,suggest_alternative FROM rx_checkout_policy WHERE scope='global') d LEFT JOIN LATERAL (SELECT count(*) attempts,count(*) FILTER(WHERE paid IS NULL AND reversed IS NULL AND provider_outcome IS NULL) open_count,count(*) FILTER(WHERE reference IS NULL AND paid IS NULL AND reversed IS NULL) missing,count(*) FILTER(WHERE paid IS NOT NULL) confirmed FROM rx_checkout c JOIN rx_orders o ON o.id=c.sale WHERE $2 AND c.provider=g.provider AND c.dispatched IS NOT NULL) stats ON true WHERE $2 OR (enabled AND healthy_until>now() AND distribution='direct' AND surface IN ('web','all')) ORDER BY priority,fee_bps,provider",
        "payments": `SELECT sale,provider,dispatched,receipt,attempt::text AS attempt,
            (provider_outcome IS NULL AND reference IS NOT NULL AND continue_until>clock_timestamp() AND paid IS NULL AND reversed IS NULL) AS resumable,
            (dispatched IS NULL AND reserved_until<=clock_timestamp() AND retry_after<=clock_timestamp() AND (SELECT count(*) FROM rx_expired_checkouts h WHERE h.sale=rx_checkout.sale)<retry_limit AND paid IS NULL AND reversed IS NULL) AS retryable,suggest_alternative,
            CASE WHEN provider_outcome IS NULL AND paid IS NULL AND reversed IS NULL AND (dispatched IS NULL OR reference IS NOT NULL)
            THEN CASE WHEN dispatched IS NULL THEN reserved_until ELSE continue_until END END AS expires,
            CASE WHEN reversed IS NOT NULL THEN 'reversed' WHEN paid IS NOT NULL THEN 'paid' WHEN provider_outcome IS NOT NULL THEN provider_outcome WHEN dispatched IS NOT NULL AND reference IS NULL THEN 'Pending verification' WHEN coalesce(continue_until,reserved_until)<=clock_timestamp() THEN 'Expired' ELSE 'Pending' END AS en,
            CASE WHEN reversed IS NOT NULL THEN 'برگشت خورده' WHEN paid IS NOT NULL THEN 'پرداخت شده' WHEN provider_outcome='cancelled' THEN 'لغوشده' WHEN provider_outcome='failed' THEN 'ناموفق' WHEN dispatched IS NOT NULL AND reference IS NULL THEN 'در انتظار تأیید پرداخت' WHEN coalesce(continue_until,reserved_until)<=clock_timestamp() THEN 'مهلت پایان یافت' ELSE 'در انتظار پرداخت' END AS fa
            FROM rx_checkout JOIN rx_orders ON id=sale WHERE account=$1 OR $2 ORDER BY created DESC LIMIT 50`,
		"tickets": "SELECT * FROM rx_tickets WHERE account=$1 OR $2 ORDER BY resolved IS NOT NULL,id DESC LIMIT 50",
		"events":  "SELECT id,kind,at,subject FROM rx_events WHERE subject=$1 OR ($2 AND left(kind,5)<>'pair_') ORDER BY id DESC LIMIT 50",
		"usage":   "SELECT account,count(*) FILTER(WHERE expires>now()) AS active,sum(sent) AS sent,sum(received) AS received FROM rx_leases WHERE account=$1 OR $2 GROUP BY account ORDER BY account LIMIT 100",
		"orders":  "SELECT id AS sale,account,plan,toman,discount,CASE WHEN paid IS NOT NULL THEN substr(id,1,16) END AS receipt,CASE WHEN reversed IS NOT NULL THEN 'reversed' WHEN paid IS NOT NULL THEN 'paid' ELSE 'pending' END AS payment,paid,reversed,created FROM rx_orders WHERE account=$1 OR $2 ORDER BY created DESC LIMIT 50",
	}
	if admin {
        views["campaign"]="SELECT enabled,starts,ends,minimum,plan,inviter,invited,monthly FROM rx_campaign"
        views["relief"]="SELECT incident,enabled,minimum AS minimum_seconds,seconds,version,actor FROM rx_relief ORDER BY incident DESC LIMIT 100"
        views["affected"]=`SELECT a.incident,a.account,a.version,h.seconds,a.approved,a.approved_by FROM rx_affected a JOIN rx_relief r USING(incident)
            JOIN rx_relief_history h ON h.incident=a.incident AND h.version=a.version
            WHERE a.approved IS NOT NULL OR (r.version=a.version AND r.enabled) ORDER BY a.incident DESC,a.account LIMIT 100`
        views["policy_history"]="SELECT * FROM rx_relief_history ORDER BY changed DESC LIMIT 100"
        views["discounts"]="SELECT code,percent,expires FROM rx_discounts ORDER BY expires DESC LIMIT 100"
		views["enrollments"]="SELECT node,used,valid_until,renew_until,CASE WHEN renew_until>now() THEN (extract(epoch from renew_until)*1000000)::bigint END AS renewal_version FROM rx_enrollment WHERE used IS NOT NULL ORDER BY valid_until LIMIT 100"
  views["accounts"] = "SELECT id,handle,blocked,role,seats,active_until FROM rx_accounts ORDER BY id DESC LIMIT 100"
		views["weights"] = "SELECT w.revision,w.pair,r.prior,w.weight,r.affected,r.reason,r.advice,w.source,w.confidence,w.actor,w.at FROM rx_weights w LEFT JOIN rx_weight_reviews r USING(revision) ORDER BY w.revision DESC LIMIT 50"
	}
	if admin {
  views["releases"]="SELECT channel,revision,sequence,version,previous,author,actor,action,state,percent,reason,recorded FROM rx_releases ORDER BY recorded DESC,revision DESC LIMIT 100"
  views["phone_policy"]="SELECT request_seconds,approval_seconds FROM rx_phone_policy WHERE singleton"
  views["refunds"]="SELECT request_id,sale,provider,toman,sensitive,refund_reason,solo,(NOT sensitive AND (SELECT single_owner FROM rx_refund_policy WHERE revision=rx_refunds.policy)) AS single_allowed,state,requested,expires,approved,dispatched,closed FROM rx_refunds ORDER BY (closed IS NULL) DESC,requested DESC LIMIT 100"
  views["journal"]=journalFields+" ORDER BY version DESC LIMIT 100"
  if scope!=""{
   allow:=" "+sections[scope]+" "
   for key:=range views{if !strings.Contains(allow," "+key+" "){delete(views,key)}}
   if scope=="devices"{views["devices"]="SELECT account,encode(sha256(fingerprint),'hex') AS fingerprint,revoked FROM rx_devices ORDER BY account LIMIT 100"}
   if scope=="subscriptions"{views["accounts"]="SELECT id,handle,role,seats,active_until FROM rx_accounts WHERE role='player' AND NOT blocked ORDER BY id DESC LIMIT 100"}
   if scope=="users"{views["accounts"]="SELECT id,handle,role,blocked FROM rx_accounts WHERE role='player' ORDER BY id DESC LIMIT 100"}
   if scope=="billing"{views["orders"]="SELECT account,plan,toman,paid,reversed FROM rx_orders ORDER BY created DESC LIMIT 50"}
  }else{
   views["staff"]="SELECT account,scope,until_at FROM rx_staff JOIN rx_sessions ON digest=session_digest WHERE until_at>now() ORDER BY until_at LIMIT 100"
  }
  // Capture the oldest applicable version before reading any mutable view.
  // A concurrent write then makes this snapshot stale, never newer than its contents.
  var head int64
  if err:=tx.QueryRowContext(ctx,"SELECT version FROM rx_operator_head").Scan(&head);err!=nil{return nil,err}
  views["head"]="SELECT "+decimal(head)+"::bigint AS version"
 }
 out := map[string]json.RawMessage{}
	for k, q := range views {
		var b []byte
		err := tx.QueryRowContext(ctx, "SELECT coalesce(json_agg(s),'[]') FROM ("+q+") s WHERE $1::bigint>0 AND $2::boolean IS NOT NULL", id, admin).Scan(&b)
		if err != nil {
			return nil, err
		}
		out[k] = b
	}
	return out, nil
}
