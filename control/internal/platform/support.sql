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
