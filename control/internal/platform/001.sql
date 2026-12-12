CREATE TABLE rx_accounts (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 handle text UNIQUE NOT NULL, salt bytea NOT NULL, digest bytea NOT NULL,
 recovery bytea UNIQUE NOT NULL, role text NOT NULL CHECK(role IN ('player','admin')),
 blocked boolean NOT NULL DEFAULT false,
 invited_by bigint REFERENCES rx_accounts,
 active_until timestamptz NOT NULL DEFAULT 'epoch',
 seats int NOT NULL DEFAULT 1 CHECK(seats BETWEEN 1 AND 10)
);
CREATE TABLE rx_sessions (
 digest bytea PRIMARY KEY, account bigint NOT NULL REFERENCES rx_accounts,
 expires timestamptz NOT NULL
);
CREATE INDEX ON rx_sessions(account);
CREATE INDEX ON rx_sessions(expires);
CREATE TABLE rx_devices (
 fingerprint bytea PRIMARY KEY CHECK(octet_length(fingerprint)=32),
 account bigint NOT NULL REFERENCES rx_accounts,
 revoked boolean NOT NULL DEFAULT false
);
CREATE INDEX ON rx_devices(account);
CREATE TABLE rx_leases (
 id text PRIMARY KEY, account bigint NOT NULL REFERENCES rx_accounts,
 device bytea NOT NULL REFERENCES rx_devices, expires timestamptz NOT NULL,
 received bigint NOT NULL DEFAULT 0 CHECK(received>=0),
 sent bigint NOT NULL DEFAULT 0 CHECK(sent>=0)
);
CREATE INDEX ON rx_leases(account,expires);
CREATE TABLE rx_plans (
 code text PRIMARY KEY, toman bigint NOT NULL CHECK(toman BETWEEN 1 AND 1000000000),
 days int NOT NULL CHECK(days BETWEEN 1 AND 366),
 seats int NOT NULL CHECK(seats BETWEEN 1 AND 10), available boolean NOT NULL DEFAULT true
);
CREATE TABLE rx_discounts (
 code text PRIMARY KEY, percent int NOT NULL CHECK(percent BETWEEN 1 AND 95),
 expires timestamptz NOT NULL
);
CREATE TABLE rx_orders (
 id text PRIMARY KEY, account bigint NOT NULL REFERENCES rx_accounts,
 plan text NOT NULL REFERENCES rx_plans, toman bigint NOT NULL CHECK(toman>0),
 days int NOT NULL, seats int NOT NULL,
 created timestamptz NOT NULL DEFAULT now(), paid timestamptz, receipt text UNIQUE
);
CREATE INDEX ON rx_orders(account,created);
CREATE TABLE rx_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 actor bigint REFERENCES rx_accounts, subject bigint REFERENCES rx_accounts,
 kind text NOT NULL, at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON rx_events(subject,id);
CREATE TABLE rx_tickets (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 account bigint NOT NULL REFERENCES rx_accounts, question text NOT NULL,
 reply text, opened timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON rx_tickets(account,id);
CREATE TABLE rx_weights (
 revision bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, actor bigint NOT NULL REFERENCES rx_accounts,
 pair text NOT NULL, weight int NOT NULL CHECK(weight BETWEEN 20 AND 80),
 source text NOT NULL, confidence int NOT NULL, at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX ON rx_weights(pair,revision);
