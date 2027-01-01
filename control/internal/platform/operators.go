package platform

import (
 "context"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "strings"
)

// A grant belongs to one session. Cascading deletion covers logout, account
// recovery and blocking. The short verification code is not a bearer token.
const operatorSchema = `
CREATE TABLE IF NOT EXISTS rx_staff(
 session_digest bytea PRIMARY KEY REFERENCES rx_sessions(digest) ON DELETE CASCADE,
 scope text NOT NULL, until_at timestamptz NOT NULL);
ALTER TABLE rx_staff ADD COLUMN IF NOT EXISTS grant_id bigint GENERATED ALWAYS AS IDENTITY;
CREATE UNIQUE INDEX IF NOT EXISTS rx_staff_grant ON rx_staff(grant_id);
CREATE OR REPLACE VIEW rx_live_refund_finance AS
 SELECT g.grant_id,s.account FROM rx_staff g JOIN rx_sessions s ON s.digest=g.session_digest
 JOIN rx_accounts a ON a.id=s.account JOIN rx_privileged_keys k ON k.account=a.id AND k.credential_id=s.verified_key
 WHERE g.scope='billing' AND a.enrolled_scope='billing' AND a.role='player' AND NOT a.blocked
 AND a.privileged_enrolled_at IS NOT NULL AND g.until_at>clock_timestamp() AND s.expires>clock_timestamp()
 AND s.verified_at IS NOT NULL AND s.privileged_challenge IS NULL AND k.revoked IS NULL;
CREATE TABLE IF NOT EXISTS rx_operator_head(singleton boolean PRIMARY KEY CHECK(singleton), version bigint NOT NULL);
INSERT INTO rx_operator_head VALUES(true,1) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS rx_operator_log(
 version bigint PRIMARY KEY, actor bigint NOT NULL REFERENCES rx_accounts,
 action text NOT NULL, target bigint NOT NULL, reason text NOT NULL,
 detail text NOT NULL, recorded timestamptz NOT NULL DEFAULT clock_timestamp());`

var permissions=map[string]string{
 "admin-notice-policy":"owner","admin-notice-test":"owner","admin-refund-own":"owner","admin-refund-single":"owner","admin-refund-dispatch":"owner","admin-refund-approve":"owner","admin-refund-submit":"support","admin-refund-initiate":"billing","admin-refund-finance":"billing",
 "admin-block":"users","admin-subscription":"subscriptions","admin-revoke":"devices",
 "admin-plan":"billing","admin-discount":"billing","admin-expire-discount":"billing",
 "admin-campaign":"referrals","admin-reply":"support","admin-resolve":"support",
 "admin-grant":"owner","admin-gateway":"owner","admin-gateway-reload":"owner","admin-refund-policy":"owner","admin-checkout-policy":"owner","admin-trial-policy":"owner","admin-trial-review":"owner","admin-phone":"owner","admin-phone-policy":"owner",
}
var sections=map[string]string{
 "catalog-review":"catalog",
 "publisher":"releases","users":"accounts","subscriptions":"accounts","devices":"devices",
 "billing":"plans discounts orders refunds","referrals":"campaign","support":"tickets messages","audit":"journal",
}
func deskCode(raw string)string{return hex.EncodeToString(digest("desk/"+string(digest(raw))))[:24]}
func deskScope(ctx context.Context,tx *sql.Tx,a account,raw string)(string,error){
 if a.Role=="admin"{return "owner",nil}
 var role string
 err:=tx.QueryRowContext(ctx,`SELECT scope FROM rx_staff JOIN rx_sessions ON digest=session_digest
 WHERE account=$1 AND digest=$2 AND until_at>clock_timestamp() AND expires>clock_timestamp()
 AND verified_at IS NOT NULL AND privileged_challenge IS NULL
 AND EXISTS(SELECT FROM rx_accounts a JOIN rx_privileged_keys k ON k.account=a.id
   WHERE a.id=$1 AND a.enrolled_scope=rx_staff.scope AND a.privileged_enrolled_at IS NOT NULL
   AND k.credential_id=rx_sessions.verified_key AND k.revoked IS NULL) FOR SHARE OF rx_staff`,a.ID,digest(raw)).Scan(&role)
 if err==sql.ErrNoRows{return "",nil}
 if err!=nil||sections[role]==""{return "",denied}
 return role,nil
}

func assignScope(ctx context.Context,tx *sql.Tx,p request)error{
 if p.Target<=0|| (sections[p.Scope]==""&&p.Scope!="revoke"){return denied}
 var id int64
 if tx.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE id=$1 AND role='player' AND NOT blocked FOR UPDATE",p.Target).Scan(&id)!=nil{return denied}
 res,err:=tx.ExecContext(ctx,"DELETE FROM rx_staff WHERE session_digest IN (SELECT digest FROM rx_sessions WHERE account=$1)",id)
 if err!=nil{return err}
 if p.Scope=="revoke"{
  if n,e:=res.RowsAffected();e!=nil||n==0{return denied}
  return nil
 }
 if len(p.Code)!=24{return denied}
 // Compare only a domain-separated digest derived from the session digest.
 res,err=tx.ExecContext(ctx,`INSERT INTO rx_staff(session_digest,scope,until_at) SELECT digest,$1,least(expires,clock_timestamp()+interval '1 hour')
 FROM rx_sessions s WHERE account=$2 AND expires>clock_timestamp()
 AND s.verified_at IS NOT NULL AND s.privileged_challenge IS NULL
 AND EXISTS(SELECT FROM rx_accounts a JOIN rx_privileged_keys k ON k.account=a.id
     WHERE a.id=$2 AND a.enrolled_scope=$1 AND a.privileged_enrolled_at IS NOT NULL
     AND k.credential_id=s.verified_key AND k.revoked IS NULL)
 AND left(encode(sha256(convert_to('desk/','UTF8')||digest),'hex'),24)=$3`,p.Scope,id,p.Code)
 if err!=nil{return err}
 if n,e:=res.RowsAffected();e!=nil||n!=1{return denied}
 return nil
}

func logOperation(ctx context.Context,tx *sql.Tx,actor int64,op string,p request,detail string)error{
 var version int64
 if err:=tx.QueryRowContext(ctx,`UPDATE rx_operator_head SET version=version+1
 WHERE version=$1 OR $1=0 RETURNING version`,p.Version).Scan(&version);err!=nil{return denied}
 _,err:=tx.ExecContext(ctx,`INSERT INTO rx_operator_log(version,actor,action,target,reason,detail)
 VALUES($1,$2,$3,$4,$5,$6)`,version,actor,op,p.Target,p.Reason,detail)
 return err
}

const journalFields="SELECT version,actor,action,target,reason,detail,recorded FROM rx_operator_log"
func (s *Store) operate(ctx context.Context,tx *sql.Tx,a account,op string,p request,raw string)(any,error){
 role,err:=deskScope(ctx,tx,a,raw)
 if err!=nil{return nil,err}
 if op=="me"{
  if role==""||role=="owner"{return a,nil}
  return struct{account; Scope string}{a,role},nil
 }
 if op=="release-decision"{return s.releaseDecision(ctx,tx,a.ID,p)}
 if op=="admin-release"{return s.releaseAction(ctx,tx,a,role,p)}
 if op=="desk-code"{return deskCode(raw),nil}
 if !strings.HasPrefix(op,"admin-"){return s.execute(ctx,tx,a,op,p,raw)}
 if role==""{return nil,denied}
 if op=="admin-overview"{
  var views map[string]json.RawMessage
  if role=="owner"{views,err=s.overview(ctx,tx,a.ID)}else{views,err=scopedSnapshot(ctx,tx,a.ID,true,role)}
  if err==nil && role=="owner"{
   if err=trialOverview(ctx,tx,views);err!=nil{return nil,err}
   var policy json.RawMessage
   err=tx.QueryRowContext(ctx,`SELECT json_agg(p) FROM (SELECT * FROM rx_refund_policy ORDER BY revision DESC LIMIT 1) p`).Scan(&policy)
   if err==nil{
    views["refund_policy"]=policy
    var current []struct{Revision int64}
    if json.Unmarshal(policy,&current)!=nil || len(current)!=1{return nil,denied}
    limits,e:=capacity(ctx,tx,current[0].Revision,false)
    if e!=nil{return nil,e}
    views["refund_capacity"],err=json.Marshal([]refundCapacity{limits})
    if err==nil{
     var route,history json.RawMessage
     err=tx.QueryRowContext(ctx,`SELECT (SELECT json_agg(p) FROM (SELECT * FROM rx_notice_routes ORDER BY revision DESC LIMIT 1) p),
         (SELECT coalesce(json_agg(h),'[]') FROM (SELECT sequence,channel,status,recorded FROM rx_notice_history ORDER BY sequence DESC LIMIT 100) h)`).Scan(&route,&history)
     if err==nil{views["notice_route"]=route;views["notice_history"]=history}
    }
   }
  }
  if err==nil && role=="catalog-review" && s.issuer==nil {
   // Keep the scoped view stable without exposing another authority.
   views["catalog"]=json.RawMessage("[]")
  }
  if err==nil && role=="catalog-review" && s.issuer!=nil {
   var info []byte
   err=tx.QueryRowContext(ctx,`SELECT json_build_array(json_build_object('revision',revision::text,
     'games',games,'rules',rules,'expires',expires)) FROM rx_catalog WHERE authority=$1`,[]byte(s.issuer.root)).Scan(&info)
   if err==nil {views["catalog"]=info}
  }
  if err==nil&&s.releases!=nil&&(role=="owner"||role=="publisher"){
   policy:=map[string]string{"channel":s.releases.channel,"platform":"windows-x64"}
   serving,e:=currentCampaign(ctx,tx,s.releases.channel,true)
   if e!=nil{return nil,e}
   if serving.state=="active"{policy["live"]=serving.pair.Next.Version}
   views["release_policy"],err=json.Marshal([]map[string]string{policy})
  }
  return views,err
 }
 if op=="admin-history"{
  if (role!="audit"&&role!="owner")||p.Version<0{return nil,denied}
  var data json.RawMessage
  err=tx.QueryRowContext(ctx,"SELECT coalesce(json_agg(j),'[]') FROM ("+journalFields+" WHERE version<$1 OR $1=0 ORDER BY version DESC LIMIT 500) j",p.Version).Scan(&data)
  return data,err
 }
 required,managed:=permissions[op]
 if !managed{
  if role!="owner"{return nil,denied}
  return s.execute(ctx,tx,a,op,p,raw)
 }
 if role!="owner"&&role!=required{return nil,denied}
 if p.Version<=0{
  // Bootstrapping fixtures can create a new plan without reading the console.
  // Never allow an unversioned replacement, including a concurrent insert.
  if role!="owner"||op!="admin-plan"||p.Version!=0{return nil,denied}
  if err=tx.QueryRowContext(ctx,"SELECT version FROM rx_operator_head").Scan(&p.Version);err!=nil{return nil,err}
  var exists bool
  if tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT FROM rx_plans WHERE code=$1)",p.Plan).Scan(&exists)!=nil||exists{return nil,denied}
 }
 switch p.Reason{case "review","correction","support","abuse","policy":default:return nil,denied}
 if p.Target<0||p.Target==a.ID&&(op=="admin-block"||op=="admin-revoke"||op=="admin-subscription"){return nil,denied}
 if op=="admin-revoke"&&role=="devices"{
  if tx.QueryRowContext(ctx,`SELECT encode(fingerprint,'hex') FROM rx_devices WHERE account=$1
   AND encode(sha256(fingerprint),'hex')=$2 AND NOT revoked`,p.Target,p.Device).Scan(&p.Device)!=nil{return nil,denied}
 }
 if (op=="admin-resolve"||op=="admin-reply")&&role=="support"{
  var own bool
  if tx.QueryRowContext(ctx,"SELECT account=$1 FROM rx_tickets WHERE id=$2",a.ID,p.Target).Scan(&own)!=nil||own{return nil,denied}
 }
 detail:=required
 var result any=true
 switch op{
 case "admin-refund-single":
  err=authorizeRefundMode(ctx,tx,a,p,raw,true)
  detail=p.RequestKey
 case "admin-refund-own","admin-refund-submit","admin-refund-initiate":
  if role!=required{return nil,denied}
  detail,err=submitRefund(ctx,tx,a,p)
  result=detail
 case "admin-notice-policy":
  if strings.TrimSpace(p.English)=="" || strings.TrimSpace(p.Persian)==""{return nil,denied}
  _,err=tx.ExecContext(ctx,`INSERT INTO rx_notice_routes(revision,channel,fallback,audience,quiet_start,quiet_end,repeat_minutes,reminders,en,fa,
      schedule_minute,daily,weekly,monthly,summary,analytics,near_limit)
      VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,p.Version,p.Channel,p.Fallback,p.Audience,p.QuietStart,p.QuietEnd,p.RepeatMinutes,p.Reminders,p.English,p.Persian,
      p.ScheduleMinute,p.DailyReport,p.WeeklyReport,p.MonthlyReport,p.ActivitySummary,p.AnalyticsReport,p.NearLimit)
  detail="notice policy revision "+decimal(p.Version)
 case "admin-notice-test":
  _,err=tx.ExecContext(ctx,`SELECT rx_critical_alert('test',$1,'Test notification.','پیام آزمایشی.')`,decimal(p.Version))
  detail="test notice"
 case "admin-refund-dispatch":
  result,err=s.claimRefund(ctx,tx,a,p,raw)
  detail=p.RequestKey
 case "admin-refund-approve":
  err=authorizeRefund(ctx,tx,a,p,raw)
  detail=p.RequestKey
 case "admin-refund-finance":
  if role!="billing"{return nil,denied}
  err=financeRefund(ctx,tx,a,p,raw)
  detail=p.RequestKey
 case "admin-phone-policy":
  if a.Role!="admin" || p.Seconds<300 || p.Seconds>86400 || p.MinimumSeconds<60 || p.MinimumSeconds>3600{return nil,denied}
  var prior,priorApproval int64
  if tx.QueryRowContext(ctx,"SELECT request_seconds,approval_seconds FROM rx_phone_policy WHERE singleton FOR UPDATE").Scan(&prior,&priorApproval)!=nil{return nil,denied}
  _,err=tx.ExecContext(ctx,"UPDATE rx_phone_policy SET request_seconds=$1,approval_seconds=$2 WHERE singleton",p.Seconds,p.MinimumSeconds)
  detail=decimal(prior)+"/"+decimal(priorApproval)+" -> "+decimal(p.Seconds)+"/"+decimal(p.MinimumSeconds)
 case "admin-phone":
  result,err=phoneDecision(ctx,tx,a,p)
  detail=p.Name+" / "+p.Pair+" / "+p.Device
 case "admin-grant":
  detail=p.Scope
  err=assignScope(ctx,tx,p)
 case "admin-subscription":
  if p.Days<1||p.Days>31{return nil,denied}
  var until string
  err=tx.QueryRowContext(ctx,`UPDATE rx_accounts SET active_until=greatest(active_until,now())+make_interval(days=>$1)
   WHERE id=$2 AND role='player' AND NOT blocked RETURNING active_until::text`,p.Days,p.Target).Scan(&until)
  detail=decimal(int64(p.Days))+" days"
 default:
  // Only the exact operations in permissions can reach existing staff handlers.
  a.Role="admin"
  result,err=s.execute(ctx,tx,a,op,p,raw)
  if op=="admin-plan"{detail=p.Plan+" / "+decimal(p.Toman)+" / "+decimal(int64(p.Seats))+" / "+decimal(int64(p.Days))+"d / "+decimal(int64(p.Months))+"m"}
  if op=="admin-discount"{detail=decimal(int64(p.Percent))+"% / "+decimal(int64(p.Days))+"d"}
  if op=="admin-campaign"{detail=decimal(int64(p.Inviter))+" / "+decimal(int64(p.Invited))+" / "+decimal(int64(p.Monthly))}
  if op=="admin-refund-policy"{detail="refund policy revision "+decimal(p.Version)}
  if op=="admin-trial-policy"{detail="trial policy "+decimal(p.Version)}
  if op=="admin-trial-review"{detail="trial declined";if p.Available{detail="trial exception"}}
  if op=="admin-checkout-policy"{detail=p.Provider+" / reservation "+decimal(int64(p.ReservationMinutes))+" / continuation "+decimal(int64(p.ContinuationMinutes))
    if p.RetrySeconds!=0 || p.FailureThreshold!=0{
      policy,err:=json.Marshal([]any{p.RetryLimit,p.RetrySeconds,p.SuggestAlternative,p.FailureThreshold,p.CooldownSeconds,p.MinToman,p.MaxToman,p.FeeBps,p.Platform,p.Channel})
      if err==nil{detail+=" / policy "+string(policy)}
    }
  }
  if op=="admin-gateway-reload"{detail=p.Provider}
  if op=="admin-gateway"{detail=p.Provider+" / "+decimal(int64(p.Priority))}
  if op=="admin-block"&& !p.Blocked{detail="unblock"}
  if op=="admin-campaign"&&!p.Available{detail="disable"}
 }
 if err!=nil{return nil,err}
 if op=="admin-refund-policy" || op=="admin-notice-policy" || op=="admin-trial-policy"{
  if _,err=tx.ExecContext(ctx,`SELECT rx_critical_alert('policy',$1,'A protected policy changed. Review the audit log.','سیاست محافظت‌شده تغییر کرد. سابقه تغییرات را بررسی کنید.')`,decimal(p.Version));err!=nil{return nil,err}
 }
 if err=logOperation(ctx,tx,a.ID,op,p,detail);err!=nil{return nil,err}
 return result,nil
}
