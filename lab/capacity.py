"""Measure optional-service demand using native RouterX components on hosted Linux."""
import json
import math
import os
from pathlib import Path
import statistics
import subprocess
import sys
import tempfile
import time

DB = "routerx_capacity"
ROOT = Path("control/internal/platform")
SEED = """
INSERT INTO rx_accounts(handle,salt,digest,recovery,role,active_until)
 SELECT 'user'||i, 'x', 'x', sha256(int4send(i)), 'player', now()+interval '1 hour'
 FROM generate_series(1,10000) i;
INSERT INTO rx_sessions SELECT sha256(int4send(i)), i, now()+interval '1 hour'
 FROM generate_series(1,10000) i;
INSERT INTO rx_weights(actor,pair,weight,source,confidence)
 SELECT 1,'route'||(i%1000),50,'fixture',100 FROM generate_series(0,111999) i;
INSERT INTO rx_route_history
 SELECT revision,pair,1,2,(revision-1)/8000,((revision-1)/1000)%8,
 CASE WHEN revision%3=0 THEN -1 ELSE 1 END FROM rx_weights;
ANALYZE;
"""
CASES = {
    "session": r"""
\set user_id random(1,10000)
BEGIN;
SELECT id,handle,role,active_until,seats FROM rx_accounts
 WHERE id=(SELECT account FROM rx_sessions WHERE digest=sha256(int4send(:user_id::int)))
 AND NOT blocked FOR UPDATE;
SELECT EXISTS(SELECT FROM rx_sessions WHERE digest=sha256(int4send(:user_id::int))
 AND account=:user_id AND expires>clock_timestamp());
COMMIT;
""",
    "history": r"""
\set route random(0,999)
\set period random(0,7)
WITH votes AS (
 SELECT day_utc,sum(direction) AS preference FROM rx_route_history
 WHERE pair='route'||:route::text AND primary_transport=1 AND reserve_transport=2
 AND slot=:period AND day_utc>=0 AND day_utc<14 GROUP BY day_utc HAVING sum(direction)<>0
) SELECT count(*),count(*) FILTER(WHERE preference<0) FROM votes;
""",
    "rollup": """
SELECT pair,slot,sum(direction) FROM rx_route_history GROUP BY pair,slot;
""",
}


def report(name, timings, **info):
    timings.sort()
    result = dict(case=name, n=len(timings), median_ms=round(statistics.median(timings), 4),
                  p95_ms=round(timings[math.ceil(.95 * len(timings))-1], 4), **info)
    line = json.dumps(result, sort_keys=True)
    print("capacity:", line, flush=True)
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
        print("- " + line, file=out)


def sql(query):
    return subprocess.check_output(["psql", "-XAtq", "-v", "ON_ERROR_STOP=1", DB],
                                   input=query, text=True).strip()


def database():
    print("capacity: PostgreSQL", sql("SHOW server_version"))
    sql("\n".join((ROOT / f"{i:03}.sql").read_text() for i in (1, 2)) + SEED)
    shape = sql("""SELECT (SELECT count(*) FROM rx_accounts a JOIN rx_sessions s ON a.id=s.account
                   WHERE s.expires>now() AND NOT a.blocked), count(*), min(n), max(n)
                   FROM (SELECT pair,slot,count(*) n FROM rx_route_history GROUP BY pair,slot) t""")
    if shape != "10000|8000|14|14":
        raise ValueError("incomplete fixture")
    print("capacity: database_bytes", sql("SELECT pg_database_size(current_database())"))
    for name, query in CASES.items():
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "workload.sql"
            path.write_text(query)
            clients, count = (1, 30) if name == "rollup" else (4, 1000)
            start = time.perf_counter()
            subprocess.run(["pgbench", "--no-vacuum", "-M", "prepared", "--random-seed=42",
                            "-c", str(clients), "-t", str(count), "-l", "-f", str(path), DB],
                           check=True, cwd=folder, timeout=60)
            elapsed = time.perf_counter() - start
            values = [int(row.split()[2])/1000 for log in Path(folder).glob("pgbench_log.*")
                      for row in log.read_text().splitlines()]
            if len(values) != clients * count:
                raise ValueError("missing transactions")
            report(name, values, clients=clients, tps=round(len(values)/elapsed, 1))


def installer(binary, bundle):
    samples = []
    for _ in range(30):
        start = time.perf_counter()
        subprocess.run(["sudo", "-n", binary, "dry-run", "control", bundle, os.environ["GITHUB_SHA"]],
                       stdout=subprocess.DEVNULL, timeout=10, check=True)
        samples.append((time.perf_counter()-start)*1000)
    report("native-plan", samples, provider_calls=0)


if __name__ == "__main__":
    if os.getenv("RUNNER_ENVIRONMENT") != "github-hosted" or os.getenv("GITHUB_ACTIONS") != "true":
        raise SystemExit("disposable hosted environment required")
    if len(sys.argv) == 1:
        database()
    else:
        installer(*sys.argv[1:])
