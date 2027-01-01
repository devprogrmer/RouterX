-- Shared internal alert API. The topic and opaque event key are never sent
-- to an external delivery channel. External adapters use the neutral template.
CREATE OR REPLACE FUNCTION rx_critical_alert(topic text, event_key text, english text, persian text)
RETURNS void LANGUAGE sql AS $$
 WITH route AS (SELECT * FROM rx_notice_routes ORDER BY revision DESC LIMIT 1),
 recipients AS (
    SELECT id FROM rx_accounts WHERE role='admin' AND NOT blocked
    UNION SELECT account FROM rx_live_refund_finance,route WHERE route.audience='owner_finance'
      AND topic IN ('refund.high','refund.limit','refund.unknown','refund.confirmed')
 ), created AS (
    INSERT INTO rx_notices(account,event,en,fa)
    SELECT id,'critical.'||topic||'.'||event_key,english,persian FROM recipients
    ON CONFLICT(account,event) DO NOTHING RETURNING id
 ) INSERT INTO rx_notice_delivery(notice,route,critical,channel,status)
   SELECT id,revision,true,channel,CASE WHEN channel='inbox' THEN 'inbox' ELSE 'queued' END FROM created,route
$$;
CREATE OR REPLACE FUNCTION rx_finance_access_alert() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' THEN
  IF OLD.scope='billing' THEN
   PERFORM rx_critical_alert('finance.revoked',OLD.grant_id::text,'Finance access ended.','دسترسی مالی پایان یافت.');
  END IF;
  RETURN OLD;
 END IF;
 IF NEW.scope='billing' THEN
  PERFORM rx_critical_alert('finance.granted',NEW.grant_id::text,'Finance access was granted.','دسترسی مالی اعطا شد.');
 END IF;
 RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER rx_finance_access AFTER INSERT OR DELETE ON rx_staff
 FOR EACH ROW EXECUTE FUNCTION rx_finance_access_alert();

CREATE OR REPLACE FUNCTION rx_refund_alert() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='INSERT' AND NEW.sensitive THEN
  PERFORM rx_critical_alert('refund.high',NEW.request_id::text,'A sensitive refund needs review.','یک بازپرداخت حساس به بررسی نیاز دارد.');
 ELSIF NEW.state='finance' THEN
  PERFORM rx_critical_alert('refund.owner',NEW.request_id::text||'.'||NEW.finance_grant::text,
   'A refund needs owner approval.','یک بازپرداخت به تأیید مالک نیاز دارد.');
 ELSIF NEW.state='confirmed' THEN
  PERFORM rx_critical_alert('refund.confirmed',NEW.request_id::text,'Refund confirmed.','بازپرداخت تأیید شد.');
 ELSIF NEW.state='declined' THEN
  PERFORM rx_critical_alert('refund.failed',NEW.request_id::text,'Refund declined.','بازپرداخت رد شد.');
 END IF;
 RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER rx_refund_alert AFTER INSERT OR UPDATE OF state ON rx_refunds
 FOR EACH ROW EXECUTE FUNCTION rx_refund_alert();
CREATE OR REPLACE FUNCTION rx_protect_financial_history() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 RAISE EXCEPTION 'financial history is append-only';
END $$;
CREATE OR REPLACE TRIGGER rx_immutable_refund_events BEFORE UPDATE OR DELETE OR TRUNCATE ON rx_refund_history
 FOR EACH STATEMENT EXECUTE FUNCTION rx_protect_financial_history();
CREATE OR REPLACE TRIGGER rx_immutable_refund_policy BEFORE UPDATE OR DELETE OR TRUNCATE ON rx_refund_policy
 FOR EACH STATEMENT EXECUTE FUNCTION rx_protect_financial_history();
CREATE OR REPLACE TRIGGER rx_immutable_notice_routes BEFORE UPDATE OR DELETE OR TRUNCATE ON rx_notice_routes
 FOR EACH STATEMENT EXECUTE FUNCTION rx_protect_financial_history();
CREATE OR REPLACE TRIGGER rx_immutable_notice_history BEFORE UPDATE OR DELETE OR TRUNCATE ON rx_notice_history
 FOR EACH STATEMENT EXECUTE FUNCTION rx_protect_financial_history();
