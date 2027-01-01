ALTER TABLE rx_tickets ADD COLUMN IF NOT EXISTS resolved timestamptz;
ALTER TABLE rx_tickets ADD COLUMN IF NOT EXISTS diagnostic text;
CREATE TABLE IF NOT EXISTS rx_thread (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 ticket bigint NOT NULL REFERENCES rx_tickets, actor bigint NOT NULL REFERENCES rx_accounts,
 message text NOT NULL CHECK(length(message) BETWEEN 1 AND 3000),
 created timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS rx_thread_history ON rx_thread(ticket,id);
ALTER TABLE rx_notices ADD COLUMN IF NOT EXISTS delivered timestamptz;
ALTER TABLE rx_notices ADD COLUMN IF NOT EXISTS attempts integer NOT NULL DEFAULT 0;
ALTER TABLE rx_notices ADD COLUMN IF NOT EXISTS retry_at timestamptz NOT NULL DEFAULT now();
CREATE TABLE IF NOT EXISTS rx_relief (
 incident bigint PRIMARY KEY, revision integer NOT NULL DEFAULT 3 CHECK(revision=3),
 FOREIGN KEY(incident,revision) REFERENCES rx_incidents(id,revision),
 enabled boolean NOT NULL DEFAULT false, minimum bigint NOT NULL CHECK(minimum>=0),
 seconds bigint NOT NULL CHECK(seconds>0), version bigint NOT NULL DEFAULT 1,
 actor bigint NOT NULL REFERENCES rx_accounts
);
CREATE TABLE IF NOT EXISTS rx_relief_history (
 incident bigint NOT NULL REFERENCES rx_relief, version bigint NOT NULL,
 actor bigint NOT NULL REFERENCES rx_accounts, enabled boolean NOT NULL,
 minimum bigint NOT NULL, seconds bigint NOT NULL, changed timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(incident,version)
);
CREATE TABLE IF NOT EXISTS rx_affected (
 incident bigint NOT NULL REFERENCES rx_relief, account bigint NOT NULL REFERENCES rx_accounts,
 version bigint NOT NULL, previewed_by bigint NOT NULL REFERENCES rx_accounts,
 approved_by bigint REFERENCES rx_accounts, approved timestamptz,
 PRIMARY KEY(incident,account)
);
ALTER TABLE rx_accounts ADD COLUMN IF NOT EXISTS native_alerts boolean NOT NULL DEFAULT false;

-- Only explicitly saved support text is synchronized. No credentials or diagnostics.
CREATE TABLE IF NOT EXISTS rx_support_drafts (
 account bigint PRIMARY KEY REFERENCES rx_accounts ON DELETE CASCADE,
 target bigint REFERENCES rx_tickets ON DELETE CASCADE,
 body text NOT NULL CHECK(octet_length(body) BETWEEN 1 AND 3000),
 version bigint NOT NULL CHECK(version>0),
 updated timestamptz NOT NULL DEFAULT now()
);
CREATE SEQUENCE IF NOT EXISTS rx_draft_version;

-- The inbox is mandatory for critical events. Delivery workers see no
-- payment payload, credentials, provider references or financial command.
CREATE TABLE IF NOT EXISTS rx_notice_routes (
 revision bigint PRIMARY KEY CHECK(revision>=0),
 channel text NOT NULL CHECK(channel IN ('inbox','email','sms','push')),
 fallback text NOT NULL CHECK(fallback IN ('inbox','email','sms','push')),
 audience text NOT NULL CHECK(audience IN ('owner','owner_finance')),
 quiet_start integer NOT NULL CHECK(quiet_start BETWEEN 0 AND 1439),
 quiet_end integer NOT NULL CHECK(quiet_end BETWEEN 0 AND 1439),
 repeat_minutes integer NOT NULL CHECK(repeat_minutes BETWEEN 1 AND 43200),
 reminders integer NOT NULL CHECK(reminders BETWEEN 0 AND 20),
 en text NOT NULL CHECK(length(en) BETWEEN 1 AND 240),
 fa text NOT NULL CHECK(length(fa) BETWEEN 1 AND 240),
 created timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(channel='inbox' OR channel<>fallback)
);
INSERT INTO rx_notice_routes(revision,channel,fallback,audience,quiet_start,quiet_end,repeat_minutes,reminders,en,fa)
 VALUES(0,'inbox','inbox','owner',0,0,60,0,'Review the secure inbox.','صندوق پیام امن را بررسی کنید.') ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS rx_notice_delivery (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 notice bigint NOT NULL UNIQUE REFERENCES rx_notices,
 route bigint NOT NULL REFERENCES rx_notice_routes,
 critical boolean NOT NULL,
 channel text NOT NULL CHECK(channel IN ('inbox','email','sms','push')),
 status text NOT NULL CHECK(status IN ('queued','sending','submitted','delivered','failed','unknown','inbox')),
 updated timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS rx_delivery_pending ON rx_notice_delivery(updated) WHERE status IN ('queued','sending','submitted');
CREATE TABLE IF NOT EXISTS rx_notice_history (
 sequence bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 delivery uuid NOT NULL REFERENCES rx_notice_delivery,
 channel text NOT NULL, status text NOT NULL, recorded timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE OR REPLACE FUNCTION rx_record_delivery() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO rx_notice_history(delivery,channel,status) VALUES(NEW.id,NEW.channel,NEW.status);
 RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER rx_record_delivery AFTER INSERT OR UPDATE OF status,channel ON rx_notice_delivery
 FOR EACH ROW EXECUTE FUNCTION rx_record_delivery();
ALTER TABLE rx_notice_routes ADD COLUMN IF NOT EXISTS schedule_minute integer NOT NULL DEFAULT 540 CHECK(schedule_minute BETWEEN 0 AND 1439);
ALTER TABLE rx_notice_routes ADD COLUMN IF NOT EXISTS daily boolean NOT NULL DEFAULT false;
ALTER TABLE rx_notice_routes ADD COLUMN IF NOT EXISTS weekly boolean NOT NULL DEFAULT false;
ALTER TABLE rx_notice_routes ADD COLUMN IF NOT EXISTS monthly boolean NOT NULL DEFAULT false;
ALTER TABLE rx_notice_routes ADD COLUMN IF NOT EXISTS summary boolean NOT NULL DEFAULT false;
ALTER TABLE rx_notice_routes ADD COLUMN IF NOT EXISTS analytics boolean NOT NULL DEFAULT false;
ALTER TABLE rx_notice_routes ADD COLUMN IF NOT EXISTS near_limit boolean NOT NULL DEFAULT false;
