"""Lossless release overlay for the historical acceptance register."""
from collections import Counter

MARKER = "## Acceptance evidence"
TITLE = "## Versioned acceptance · P02"
MIXED = {"W01", "W02", "W06", "E01", "E02"}
NATIVE = MIXED - {"E01", "E02"}
# Enabled only after the hosted transition rehearsal.
QUALIFIED = ("51920112686", "64171dafc5c50182ed3cbba99f1ba40af7f28d9b")
HEADER = """## Versioned acceptance · P02

The original table is a subtotal. Count each additional ID once. D means deferred and open. N means open. V requires all named hosted suites at one revision and a receipt per success. Owners identify dependencies, never inherited success. See the [map](../../tasks/acceptance-map.md), [queue](../../tasks/todo.md) and [pair and Auto controls](../../tasks/tunnel-preflight.md).

PLAN-DRIVER activates W01 integration, W02 transparent interception and W06 driver packaging in 0.0.1. E01 signing and E02 physical qualification remain mandatory. J03 covers Standard only. Require [P02 evidence](P02_COVERAGE.md) before closing any of these five rows under [the driver plan](../../tasks/windows-driver-001.md).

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
J19 FIX1 V04 inventory 0.0.1
J20 ISP1 R03 transport 0.0.1
J21 ISP2 R04 transport 0.0.1
J22 NET1 U04 transport 0.0.1
J23 NET2 R01 transport 0.0.1
J24 NET3 C04 transport 0.0.1
J25 MODE1 U02 desktop,android 0.0.1
J26 MODE2 M01 transport,android 0.0.1
J27 AI1 I01 transport 0.0.1
J28 AI2 B05 transport 0.0.1
J29 TEAM1 G01 transport 0.0.1
J30 TEAM2 B02 transport 0.0.1
J31 TEAM3 H01 transport 0.0.1
J32 STABLE1 Z03 inventory 0.0.1
J33 PORT1 G01 transport 0.0.1
J34 PORT2 X02 transport 0.0.1
J35 PORT3 H01 transport 0.0.1
J36 MULTI1 G01 windows,android,transport 0.0.1
J37 MULTI2 B02 transport 0.0.1
J38 MULTI3 W02 windows,driver,desktop 0.0.1
J39 MULTI4 D03 android,transport 0.0.1
J40 MULTI5 T04 transport,windows,android 0.0.1
J41 MULTI6 B02 transport 0.0.1
J42 MULTI7 U04 desktop,android,transport 0.0.1
J43 MULTI8 V06 windows,driver,desktop,android,transport,benchmark 0.0.1
J44 SITE01 B01 transport 0.0.1
J45 SITE02 G01 transport 0.0.1
J46 SITE03 H04 transport,inventory 0.0.1
J47 SITE04 B02 transport 0.0.1
J48 SITE05 B01 transport 0.0.1
J49 SITE06 O02 transport,monitoring 0.0.1
J50 SITE07 H01 transport 0.0.1
J51 SITE08 V06 transport 0.0.1
J52 ADM01 H01 transport 0.0.1
J53 ADM02 H01 transport 0.0.1
J54 ADM03 G01 transport,inventory 0.0.1
J55 ADM04 H04 transport,desktop,android 0.0.1
J56 ADM05 B04 transport 0.0.1
J57 ADM06 B02 transport 0.0.1
J58 ADM07 H02 transport,monitoring 0.0.1
J59 ADM08 H03 transport,monitoring 0.0.1
J60 SEC01 X02 transport 0.0.1
J61 SEC02 X02 transport 0.0.1
J62 SEC03 F02 transport 0.0.1
J63 SEC04 H01 transport 0.0.1
J64 SEC05 X05 transport 0.0.1
J65 SEC06 L01 transport 0.0.1
J66 SEC07 L01 transport 0.0.1
J67 SEC08 X03 transport,benchmark 0.0.1
J68 SEC09 X03 transport,benchmark 0.0.1
J69 SEC10 F03 transport 0.0.1
J70 SEC11 B01 transport 0.0.1
J71 SEC12 B01 transport 0.0.1
J72 SEC13 H01 transport 0.0.1
J73 SEC14 B02 transport,android 0.0.1
J74 SEC15 V03 transport 0.0.1
J75 SEC16 B03 transport 0.0.1
J76 SEC17 B02 transport 0.0.1
J77 SEC18 B04 transport 0.0.1
J78 SEC19 D03 android,transport 0.0.1
J79 SEC20 H01 transport 0.0.1
J80 SEC21 T04 transport 0.0.1
J81 SEC22 M01 transport 0.0.1
J82 SEC23 W02 windows,android,transport 0.0.1
J83 SEC24 D04 windows,android,transport 0.0.1
J84 SEC25 V06 windows,android,transport 0.0.1
J85 SEC26 W01 driver,windows 0.0.1
J86 SEC27 W06 windows,desktop 0.0.1
J87 SEC28 U02 desktop 0.0.1
J88 SEC29 D03 android 0.0.1
J89 SEC30 X05 desktop,android,transport 0.0.1
J90 SEC31 L04 transport 0.0.1
J91 SEC32 O02 transport,monitoring 0.0.1
J92 SEC33 I04 transport 0.0.1
J93 SEC34 G01 transport,desktop,android 0.0.1
J94 SEC35 L04 transport 0.0.1
J95 SEC36 V06 work-register,assurance 0.0.1
J96 SEC37 X04 inventory,assurance 0.0.1
J97 SEC38 O03 monitoring,transport 0.0.1
J98 SEC39 H03 transport,monitoring 0.0.1
J99 SEC40 V06 inventory,assurance 0.0.1
K01 SETUP1 W06 desktop,ci-coverage 0.0.1
K02 UPDATE1 H04 desktop,transport,ci-coverage 0.0.1
K03 REMOVE1 W06 desktop,ci-coverage 0.0.1
K04 DIST1 V06 desktop,assurance,ci-coverage 0.0.1
Y01 LINK1 W03 desktop,windows,transport 0.0.1
Y02 LINK2 D03 android,transport 0.0.1
Y03 LINK3 D03 android,transport 0.0.1
Y04 LINK4 B03 transport 0.0.1
Y05 LINK5 B03 transport 0.0.1
Y06 LINK6 B03 transport 0.0.1
Y07 LINK7 B03 transport 0.0.1
Y08 LINK8 B03 transport 0.0.1
Y09 LINK9 B04 transport 0.0.1
Y10 LINK10 U05 desktop,transport 0.0.1
Y11 LINK11 U05 android,transport 0.0.1
Y12 LINK12 B04 desktop,android,transport 0.0.1
Y13 LINK13 B04 desktop,android,transport 0.0.1
Y14 LINK14 B04 desktop,android,transport 0.0.1
Y15 LINK15 B05 desktop,android,transport 0.0.1
Y16 LINK16 B01 desktop,android,transport 0.0.1
Y17 LINK17 H01 transport,assurance 0.0.1
Y18 LINK18 H01 transport 0.0.1
Y19 LINK19 H01 transport 0.0.1
Y20 LINK20 U05 desktop,android,transport 0.0.1
Y21 LINK21 R03 desktop,android,transport 0.0.1
Y22 LINK22 R03 desktop,android,transport 0.0.1
Y23 LINK23 R03 desktop,android,transport 0.0.1
Y24 LINK24 H03 transport 0.0.1
Y25 LINK25 H03 transport 0.0.1
Y26 LINK26 H03 transport 0.0.1
Y27 LINK27 H02 transport 0.0.1
Y28 LINK28 H02 transport 0.0.1
Y29 LINK29 H02 transport 0.0.1
Y30 LINK30 H04 android,transport 0.0.1
Y31 LINK31 D05 android,transport 0.0.1
Y32 LINK32 G02 desktop,android,transport 0.0.1
Q01 MCP1 I04 transport,assurance 0.0.1
Q02 MCP2 H01 transport,assurance 0.0.1
Q03 MCP3 I02 transport,assurance 0.0.1
Q04 MCP4 A02 transport,work-register 0.0.1
Q05 MCP5 I04 transport,assurance 0.0.1
Q06 MCP6 I01 transport,assurance 0.0.1
Q07 MCP7 V06 transport,assurance 0.0.1
Q08 MCP8 V06 transport,work-register,assurance 0.0.1
Q09 MCP9 V06 transport,assurance 0.0.1
Q10 MCP10 H04 transport,inventory,assurance 0.0.1
Q11 MCP11 O02 transport,assurance 0.0.1
Q12 MCP12 I04 transport,assurance,work-register 0.0.1"""
ITEMS = {key: (ref, owner, suites, version)
         for key, ref, owner, suites, version in (line.split() for line in SPEC.splitlines())}


def require(ok, message):
    if not ok:
        raise ValueError(message)


MULTI_PREDECESSORS = {
    "J36": (),
    "J37": ("J36",),
    "J38": ("J37",),
    "J39": ("J37",),
    "J40": ("J37",),
    "J41": ("J37", "J40",),
    "J42": ("J38", "J39", "J40",),
    "J43": ("J41", "J42",),
}


# Each integration task also requires its verified original owner.
LINKS = {f"Y{i:02}" for i in range(1, 33)}
MCP_PREDECESSORS = {
    "Q01": set(),
    "Q02": {"Q01"},
    "Q03": {"Q01", "Q02"},
    "Q04": {"Q01", "Q02"},
    "Q05": {"Q03", "Q04"},
    "Q06": {"Q03", "Q04"},
    "Q07": {"Q05", "Q06"},
    "Q08": {"Q07"},
    "Q09": {"Q08"},
    "Q10": {"Q09"},
    "Q11": {"Q06"},
    "Q12": {"Q10", "Q11"},
}
LINK_PREDECESSORS = {
    "Y05": {"Y04"},
    "Y06": {"Y05"},
    "Y07": {"Y06"},
    "Y08": {"Y06"},
    "Y09": {"Y08"},
    "Y10": {"Y08", "Y01"},
    "Y11": {"Y08", "Y02"},
    "Y22": {"Y21"},
    "Y23": {"Y22"},
    "Y31": {"Y30"},
}


def validate_evidence(done, evidence):
    for key in done & MCP_PREDECESSORS.keys():
        require(MCP_PREDECESSORS[key] <= done, f"missing MCP prerequisite for {key}")
    for key in done & LINKS:
        require(LINK_PREDECESSORS.get(key, set()) <= done, f"missing integration prerequisite for {key}")
    if "K04" in done:
        require({"K01", "K02", "K03"} <= done, "missing distribution prerequisite")
    for key in done:
        require(set(MULTI_PREDECESSORS.get(key, ())) <= done, f"missing multi prerequisite for {key}")
    for key in done:
        ref, _, suites, version = ITEMS[key]
        require(version == "0.0.1", "future obligation cannot close")
        runs = evidence.get(key, {})
        require(set(runs) == set(suites.split(",")) and len(set(runs.values())) == 1,
                f"incomplete or inconsistent suites for {key}")
        if ref.startswith(("PAIR", "AUTO")) and key != "J04":
            require(f"J{int(key[1:])-1:02}" in done, f"missing predecessor for {key}")


DEPENDS = {
    "J04": {"F02"}, "J05": {"F06"}, "J06": {"T01"}, "J07": {"R01"},
    "J08": {"H02", "H03"}, "J09": {"F03"}, "J10": {"F05", "M02"},
    "J11": {"V01"}, "J12": {"W03", "D01"}, "J13": {"F02", "T04"},
    "J14": {"R01", "T04"}, "J15": {"B02", "W03", "D03"},
    "J16": {"M02", "S01"}, "J17": {"U04", "H02", "H03"},
    "J18": {"V06", "T04"},
    "J36": {"G01"},
    "J37": {"B02"},
    "J38": {"W01", "W02"},
    "J39": {"D03"},
    "J40": {"T04", "M02"},
    "J41": {"B02"},
    "J42": {"U04"},
    "J43": {"V06"},
}


def catalog():
    require(len(SPEC.splitlines()) == len(ITEMS) == len({v[0] for v in ITEMS.values()}) == 147,
            "duplicate or missing child")
    require(set(ITEMS) == {f"J{i:02}" for i in range(1, 100)} | {"K01", "K02", "K03", "K04"} | LINKS | MCP_PREDECESSORS.keys(), "child IDs")
    require(set(MCP_PREDECESSORS) == {f"Q{i:02}" for i in range(1, 13)}, "MCP task IDs")
    for key, parents in MCP_PREDECESSORS.items():
        ref, owner, suites, version = ITEMS[key]
        require(ref == f"MCP{int(key[1:])}" and owner not in ITEMS and version == "0.0.1",
                "invalid MCP task")
        names = suites.split(",")
        require("transport" in names and len(names) == len(set(names))
                and set(names) <= {"transport", "assurance", "work-register", "inventory"},
                "invalid MCP suites")
        require(all(p in MCP_PREDECESSORS and p < key for p in parents), "MCP dependency order")
    require(LINK_PREDECESSORS.keys() <= LINKS, "unknown integration task")
    for key in LINKS:
        ref, owner, suites, version = ITEMS[key]
        names = suites.split(",")
        require(ref == f"LINK{int(key[1:])}" and version == "0.0.1" and owner not in ITEMS,
                "invalid integration owner or version")
        require("transport" in names and len(names) == len(set(names))
                and set(names) <= {"transport", "windows", "desktop", "android", "assurance"},
                "invalid integration suites")
        require(all(p in LINKS and p < key for p in LINK_PREDECESSORS.get(key, set())),
                "integration dependency order")
    for key, definition in {
        "K01": ("SETUP1", "W06", "desktop,ci-coverage"),
        "K02": ("UPDATE1", "H04", "desktop,transport,ci-coverage"),
        "K03": ("REMOVE1", "W06", "desktop,ci-coverage"),
        "K04": ("DIST1", "V06", "desktop,assurance,ci-coverage"),
    }.items():
        require(ITEMS[key] == (*definition, "0.0.1"), "distribution contract")
    for i in range(1, 100):
        key = f"J{i:02}"
        ref, owner, suites, version = ITEMS[key]
        require(version == "0.0.1", "invalid deferral")
        require(len(set(suites.split(","))) == len(suites.split(",")), "duplicate suite")
        if i >= 44:
            family, start = ("SITE", 44) if i < 52 else (("ADM", 52) if i < 60 else ("SEC", 60))
            require(ref == f"{family}{i-start+1:02}" and owner not in ITEMS, "invalid review task")
        if 36 <= i <= 43:
            require(ref == f"MULTI{i-35}" and owner in DEPENDS[key], "multi ownership")
            require(all(p in ITEMS and p < key for p in MULTI_PREDECESSORS[key]), "multi dependency")
        if 4 <= i <= 18:
            require(ref == (f"PAIR{i-3}" if i <= 11 else f"AUTO{i-11}"), "fabric order")
            require(owner in DEPENDS[key] and not DEPENDS[key].intersection(ITEMS),
                    "invalid parent or cycle")


def record(evidence, key, result, suite, sha, detail):
    if result != "success":
        evidence.pop(key, None)
        return
    if key in NATIVE:
        profile = "Native+Standard" if (key, suite) == ("W06", "desktop") else "Native"
        require(detail.startswith(profile + " "), "wrong Windows profile")
    runs = evidence.setdefault(key, {})
    require(suite not in runs, f"duplicate suite for {key}")
    runs[suite] = sha


def validate_review_batch(done, verified):
    for key in done:
        if key.startswith("J") and int(key[1:]) >= 44:
            require(ITEMS[key][1] in verified, f"missing owner for {key}")
    if "J99" in done:
        require(all(f"J{i}" in done for i in range(44, 99)), "incomplete security qualification")


def transition(rows, evidence, reviews):
    """Validate a proposed snapshot without mutating the previous register."""
    catalog()
    done = ITEMS.keys() & evidence.keys()
    validate_evidence(done, evidence)
    verified = {k for k, row in rows.items() if row[-1] == "V"}
    validate_review_batch(done, verified)
    for key in done & {f"J{i}" for i in range(19, 36)}:
        require(ITEMS[key][1] in verified, f"missing feature owner for {key}")
    for key in done & MCP_PREDECESSORS.keys():
        require(ITEMS[key][1] in verified, f"missing MCP owner for {key}")
    for key in done & LINKS:
        require(ITEMS[key][1] in verified, f"missing integration owner for {key}")
    for key in done & DEPENDS.keys():
        require(DEPENDS[key] <= verified, f"missing dependency for {key}")
    require(reviews.keys() == verified & {"E01", "E02"}, "missing owner evidence")
    if "E02" in reviews:
        require(reviews.get("E01") == reviews["E02"], "physical candidate differs from signing")
    for key in (NATIVE | {"T04"}) & verified:
        suites = evidence.get(key, {})
        expected = ({"transport", "windows", "android", "benchmark"} if key == "T04"
                    else {"windows", "desktop", "driver"})
        require(suites.keys() == expected and len(set(suites.values())) == 1,
                f"incomplete or inconsistent suites for {key}")
        if key in NATIVE:
            require(reviews.get("E02") == suites["driver"], "unapproved Native candidate")
            require({"W03", "W04", "W05"} <= verified and "J03" in done,
                    "missing Windows prerequisites")
    return verified & MIXED


def render(rows, done, approved=frozenset()):
    catalog()
    require(MIXED <= rows.keys() and {k for k in MIXED if rows[k][-1] == "V"} == approved,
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
    for line in ledger.splitlines():
        fields = [part.strip() for part in line.strip("| ").split("|")]
        require(fields[0] not in ITEMS and
                (fields[0] not in MIXED or (len(fields) == 8 and fields[2] in ("partial", "failure"))),
                "child or mixed acceptance exists")
    prior = dict(state)
    for field in ("active_engineering", "future_engineering", "register_version"):
        prior.pop(field, None)
    prior["engineering_remaining"] -= len(ITEMS)
    restored = legacy + MARKER + ledger
    require(migrate(restored, prior) == (body, state), "lossy rollback")
    return restored, prior
