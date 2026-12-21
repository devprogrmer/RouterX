"""Lossless release overlay for the historical acceptance register."""
from collections import Counter

MARKER = "## Acceptance evidence"
TITLE = "## Versioned acceptance · P02"
MIXED = {"W01", "W02", "W06", "E01", "E02"}
HEADER = """## Versioned acceptance · P02

The original table is a subtotal. Count each additional ID once. D means deferred and open. N means open. V requires all named hosted suites at one revision and a receipt per success. Owners identify dependencies, never inherited success. See the [map](../../tasks/acceptance-map.md), [queue](../../tasks/todo.md) and [pair and Auto controls](../../tasks/tunnel-preflight.md).

W01, W02 and W06 retain configured isolation, teardown and package trust. E01 and E02 retain app signing and physical checks. Only custom driver integration, transparent interception dependent on that driver, driver packaging, signing and hardware checks are future clauses of these five mixed rows. They cannot close in this profile.

| Child | State | Version | Requirement | Owner | Suites |
|---|---|---|---|---|---|"""
# Stable IDs are explicit so inserting a requirement cannot renumber receipts.
SPEC = """J01 P03 A02 work-register 0.0.1
J02 P04 V06 work-register 0.0.1
J03 WIN3 W06 desktop 0.0.1
J04 PAIR1 F02 transport 0.0.1
J05 PAIR2 F06 transport 0.0.1
J06 PAIR3 T01 transport,wireguard 0.0.1
J07 PAIR4 R01 transport 0.0.1
J08 PAIR5 H02 transport 0.0.1
J09 PAIR6 F03 transport 0.0.1
J10 PAIR7 F05 transport 0.0.1
J11 PAIR8 V01 transport,wireguard 0.0.1
J12 AUTO1 W03 windows,android 0.0.1
J13 AUTO2 F02 transport 0.0.1
J14 AUTO3 T04 transport 0.0.1
J15 AUTO4 B02 windows,android,transport 0.0.1
J16 AUTO5 M02 transport 0.0.1
J17 AUTO6 U04 desktop,android,transport 0.0.1
J18 AUTO7 V06 windows,desktop,android,transport 0.0.1
J19 FIX1 V04 inventory 0.0.2
J20 ISP1 R03 transport 0.1.0
J21 ISP2 R04 transport 0.1.0
J22 NET1 U04 transport 0.2.0
J23 NET2 R01 transport 0.2.0
J24 NET3 C04 transport 0.2.0
J25 MODE1 U02 desktop,android 0.3.0
J26 MODE2 M01 transport,android 0.3.0
J27 AI1 I01 transport 0.4.0
J28 AI2 B05 transport 0.4.0
J29 TEAM1 G01 transport 0.5.0
J30 TEAM2 B02 transport 0.5.0
J31 TEAM3 H01 transport 0.5.0
J32 STABLE1 Z03 inventory 1.0.0
J33 PORT1 G01 transport 2.0.0
J34 PORT2 X02 transport 2.0.0
J35 PORT3 H01 transport 2.0.0"""
ITEMS = {key: (ref, owner, suites, version)
         for key, ref, owner, suites, version in (line.split() for line in SPEC.splitlines())}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def validate_evidence(done, evidence):
    for key in done:
        ref, _, suites, version = ITEMS[key]
        require(version == "0.0.1", "future obligation cannot close")
        runs = evidence.get(key, {})
        require(set(runs) == set(suites.split(",")) and len(set(runs.values())) == 1,
                f"incomplete or inconsistent suites for {key}")
        if ref.startswith(("PAIR", "AUTO")) and key != "J04":
            require(f"J{int(key[1:])-1:02}" in done, f"missing predecessor for {key}")


def render(rows, done):
    require(MIXED <= rows.keys() and all(rows[k][-1] != "V" for k in MIXED),
            "mixed obligations cannot close")
    counts = Counter(row[-1] for row in rows.values())
    active = counts["N"] + counts["P"]
    future = 0
    lines = [HEADER]
    for key, (ref, owner, suites, version) in ITEMS.items():
        require(owner in rows, f"unknown owner {owner}")
        if version != "0.0.1":
            future += 1
            status = "D"
        elif key in done:
            status = "V"
        else:
            active += 1
            status = "N"
        lines.append(f"| {key} | {status} | {version} | {ref} | {owner} | {suites} |")
    summary = (f"{active + future} engineering tasks and {counts['E']} external gates. "
               f"{active} active, {future} future.")
    state = dict(engineering_remaining=active + future, active_engineering=active,
                 future_engineering=future, external_remaining=counts["E"], register_version=2)
    return "\n".join(lines) + "\n\n" + summary + "\n\n", state, summary


def migrate(body, state):
    from work_register import criteria
    current, ledger = body.split(MARKER)
    require(TITLE not in current and "register_version" not in state, "already migrated")
    rows = criteria(current)
    block, updates, _ = render(rows, set())
    require(len(rows) == 99 and state["engineering_remaining"] + len(ITEMS) == updates["engineering_remaining"]
            and state["external_remaining"] == updates["external_remaining"], "legacy totals")
    return current + block + MARKER + ledger, state | updates


def rollback(body, state):
    """For rehearsal before child evidence only. Never erase later decisions."""
    current, ledger = body.split(MARKER)
    legacy, _ = current.split(TITLE)
    require(not any(line.strip("| ").split("|")[0].strip() in ITEMS
                    for line in ledger.splitlines()), "child evidence exists")
    prior = dict(state)
    for field in ("active_engineering", "future_engineering", "register_version"):
        prior.pop(field, None)
    prior["engineering_remaining"] -= len(ITEMS)
    restored = legacy + MARKER + ledger
    require(migrate(restored, prior) == (body, state), "lossy rollback")
    return restored, prior
