ALTER TABLE rx_plans ADD COLUMN IF NOT EXISTS months integer NOT NULL DEFAULT 0 CHECK(months IN (0,1,3,6,12));
ALTER TABLE rx_orders ADD COLUMN IF NOT EXISTS months integer NOT NULL DEFAULT 0 CHECK(months IN (0,1,3,6,12));
ALTER TABLE rx_orders ADD COLUMN IF NOT EXISTS discount text REFERENCES rx_discounts;
ALTER TABLE rx_orders ADD COLUMN IF NOT EXISTS request_key text;
CREATE UNIQUE INDEX IF NOT EXISTS rx_order_retry ON rx_orders(account,request_key);
CREATE UNIQUE INDEX IF NOT EXISTS rx_discount_once ON rx_orders(account,discount) WHERE discount IS NOT NULL;
CREATE TABLE IF NOT EXISTS rx_codes (
 account bigint PRIMARY KEY REFERENCES rx_accounts, code text UNIQUE NOT NULL
);
CREATE TABLE IF NOT EXISTS rx_campaign (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton), enabled boolean NOT NULL DEFAULT false,
 starts timestamptz NOT NULL, ends timestamptz NOT NULL CHECK(ends>starts),
 minimum bigint NOT NULL CHECK(minimum>0), plan text REFERENCES rx_plans,
 inviter integer NOT NULL CHECK(inviter>=0), invited integer NOT NULL CHECK(invited>=0),
 monthly integer NOT NULL CHECK(monthly>0), CHECK(inviter+invited>0)
);
CREATE TABLE IF NOT EXISTS rx_rewards (
 invited bigint PRIMARY KEY REFERENCES rx_accounts, inviter bigint NOT NULL REFERENCES rx_accounts,
 sale text UNIQUE NOT NULL REFERENCES rx_orders, earned timestamptz NOT NULL DEFAULT now(),
 CHECK(inviter<>invited)
);
CREATE INDEX IF NOT EXISTS rx_reward_cap ON rx_rewards(inviter,earned);
CREATE TABLE IF NOT EXISTS rx_credits (
 account bigint NOT NULL REFERENCES rx_accounts, source text NOT NULL,
 seconds bigint NOT NULL CHECK(seconds>0), earned timestamptz NOT NULL DEFAULT now(),
 removed timestamptz, PRIMARY KEY(account,source)
);
CREATE TABLE IF NOT EXISTS rx_notices (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, account bigint NOT NULL REFERENCES rx_accounts,
 event text NOT NULL, en text NOT NULL, fa text NOT NULL, created timestamptz NOT NULL DEFAULT now(),
 UNIQUE(account,event)
);
