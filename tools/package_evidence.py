"""Bounded, read-only binary header inspection, without executing payloads."""
import hashlib
import json
import io
import zipfile
import zlib

from compare_frames import MODES, SIZES, PAIRS, compare


def check_elf(data, expected):
    if (len(data) < 64 or data[:7] != b"\x7fELF\x02\x01\x01" or
            int.from_bytes(data[16:18], "little") not in (2, 3) or
            int.from_bytes(data[18:20], "little") != expected):
        raise ValueError("unexpected ELF class, byte order, image type or machine")


def check_pe(data, installer):
    if len(data) < 64 or data[:2] != b"MZ":
        raise ValueError("missing DOS header")
    offset = int.from_bytes(data[60:64], "little")
    if offset < 64 or offset+24 > len(data) or data[offset:offset+4] != b"PE\0\0":
        raise ValueError("missing PE header")
    machine = int.from_bytes(data[offset+4:offset+6], "little")
    if machine == 0x8664:
        return "x86_64"
    # NSIS can use an x86 bootstrapper for an x64 application.
    if installer and machine == 0x014c:
        return "x86"
    raise ValueError("unexpected Windows machine type")


def check_tcp_open(image):
    # A packaging consistency check only. CI also proves negotiation on wire.
    if b"routerx/tcp-open/1" not in image:
        raise ValueError("missing TCP open protocol marker")


def check_dex(raw):
    # https://source.android.com/docs/core/runtime/dex-format#header-item
    # Current build targets standalone little-endian DEX v035 to v040.
    # Reject future containers until their offset/length rules are supported.
    if (len(raw) < 112 or raw[:4] != b"dex\n" or raw[7] != 0
            or raw[4:7] not in {b"035", b"037", b"038", b"039", b"040"}
            or int.from_bytes(raw[32:36], "little") != len(raw)
            or int.from_bytes(raw[36:40], "little") != 112
            or int.from_bytes(raw[40:44], "little") != 0x12345678):
        raise ValueError("invalid phone bytecode header")
    # These are format checksums. Authenticity requires release signing.
    view = memoryview(raw)
    if (int.from_bytes(raw[8:12], "little") != zlib.adler32(view[12:])
            or raw[12:32] != hashlib.sha1(view[32:], usedforsecurity=False).digest()):
        raise ValueError("damaged phone bytecode")


def phone_identity(archive, extension):
    # Structural evidence only. The emulator separately exercises KeyStore.
    prefix = "base/dex/" if extension == "aab" else ""
    private_inputs = {"key.der", "key.pem", "leaf.der", "leaf.pem", "platform.addr", "platform.name",
                      "authority.pub", "catalog.pub", "fixture.json", "device.spki", "game.grant",
                      "mobile.signed", "second.grant", "delivery.json", "mobile.json",
                      "routerx-phone.json", "platform-ca.der", "trust.der", "route.signed", "image.signed"}
    for path in archive.namelist():
        leaf = path.replace("\\", "/").rsplit("/", 1)[-1].casefold()
        if leaf in private_inputs or leaf.endswith((".p12", ".pfx", ".jks", ".pk8", ".keystore", ".spki", ".key")):
            raise ValueError("unexpected enrollment or signing input in phone archive")
    files = [f for f in archive.infolist() if f.filename.endswith(".dex")]
    if not 1 <= len(files) <= 64 or sum(f.file_size for f in files) > 96*1024**2:
        raise ValueError("invalid phone bytecode inventory")
    found = set()
    seen = set()
    markers = {b"AndroidKeyStore", b"routerx_device_v1", b"signHandshake"}
    markers.update({b"Phone verification code", b"Verify phone"})
    for entry in files:
        name = entry.filename
        if not name.startswith(prefix+"classes") or "/" in name[len(prefix):] or name in seen:
            raise ValueError("unexpected phone bytecode path")
        seen.add(name)
        raw = archive.read(entry)
        check_dex(raw)
        found.update(mark for mark in markers | {b"fixture.json"} if mark in raw)
    expected_names = {prefix+"classes"+(str(i) if i > 1 else "")+".dex" for i in range(1, len(files)+1)}
    if seen != expected_names:
        raise ValueError("unexpected multidex sequence")
    if found != (markers if extension == "aab" else markers | {b"fixture.json"}):
        raise ValueError("unexpected device identity or policy provider")


def check_mobile(extension, data):
    prefix = "base/" if extension == "aab" else ""
    expected = {prefix+"lib/"+abi+"/librouterx_mobile.so": machine
                for abi, machine in (("arm64-v8a", 183), ("x86_64", 62))}
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        phone_identity(archive, extension)
        names = [name for name in archive.namelist() if name.endswith("/librouterx_mobile.so")]
        if sorted(names) != sorted(expected):
            raise ValueError("missing, unexpected or duplicate JNI library")
        hashes = {}
        for path, machine in expected.items():
            entry = archive.getinfo(path)
            if not 64 <= entry.file_size <= 64*1024**2:
                raise ValueError("invalid native library size")
            raw = archive.read(entry)
            check_elf(raw, machine)
            if b"Java_net_routerx_mobile_Signed_bindKey" not in raw:
                raise ValueError("missing phone signing bridge")
            hashes[path] = hashlib.sha256(raw).hexdigest()
        return hashes


def check_mobile_pair(libraries):
    # Each archive already passed check_mobile. Match the contents for each ABI.
    apk, = [v for k, v in libraries.items() if k.endswith(".apk")]
    aab, = [v for k, v in libraries.items() if k.endswith(".aab")]
    if len(apk) != 2 or {"base/"+k: v for k, v in apk.items()} != aab:
        raise ValueError("native adapter differs between APK and AAB")


# The workflow may succeed with conditionally skipped steps. Require the exact
# exercise that justifies each claim in the qualification report.
REQUIRED = {
    "desktop": ("Build the earlier client and service in their own checkout",
                "Build Native driver payload from the same revision without loading it",
                "Run npx playwright test", "Create temporary relay identity for installed client acceptance",
                "Run ./qualify.ps1"),
    "windows": ("Run cargo clippy --locked --all-targets -- -D warnings", "Run ./qualify.ps1"),
    "android": ("Native QUIC adapter", "Compose APK and AAB", "Record Android runtime inputs", "Check packaged native libraries",
                "Host relay", "Native paid mobile admission", "Run ReactiveCircus/android-emulator-runner@a421e43855164a8197daf9d8d40fe71c6996bb0d"),
    "transport": ("Control, Fabric, catalog and issuer", "Browser against native TLS platform",
                  "Provision kernel networking tools", "Run bash lab/verify.sh", "Assemble unsigned Linux engineering builds"),
    "driver": ("Compile driver and exercise redirect policy without loading the driver",
               "Validate isolated INF and create unsigned catalog without installation"),
    "monitoring-incidents": ("Run python3 -m unittest discover -s monitoring -p 'test_incidents.py' -v",
                             "Run python3 monitoring/verify_incidents.py"),
    "monitoring": ("Fetch signed native monitoring packages", "Check native dashboard provisioning",
                   "Validate provisioned panels through native Grafana and Prometheus",
                   "Verify native authenticated Prometheus service"),
    "benchmark": ("Locked optimized harness", "Measure fixed loss matrix",
                  "Compare paired framing costs against verified revision"),
    "benchmark-relay": ("Build both revisions with the same driver", "Compare V05 decoder costs",
                        "Compare one-core authenticated QUIC sessions"),
    "assurance": ("Verify scanner distributions", "Check revision history without printing matched content",
                  "Source component and license inventory", "Windows target dependency inventory and advisory gate"),
}


def check_attempt(run, job, artifact=None):
    if (run["run_attempt"] < 1 or job["run_attempt"] != run["run_attempt"]
            or job["run_id"] != run["id"] or job["head_sha"] != run["head_sha"]):
        raise ValueError("unexpected job attempt")
    if artifact is None:
        return
    source = artifact["workflow_run"]
    if (source["id"] != run["id"] or source["head_sha"] != run["head_sha"]
            or not job["started_at"] <= artifact["created_at"] <= job["completed_at"]):
        raise ValueError("artifact outside current job attempt")


def check_job(component, job, result):
    label = "windows-2025" if component in ("desktop", "windows", "driver") else "ubuntu-24.04"
    if (job["labels"] != [label] or job["status"] != "completed" or
            job["conclusion"] != result or
            (result != "success" and (component != "assurance" or result != "failure"))):
        raise ValueError(f"{component} job label or conclusion mismatch")
    expected = dict.fromkeys(REQUIRED[component], "success")
    record = dict(runner_label=label, checked_steps=list(expected))
    if component == "assurance":
        expected["Dependency advisory gate"] = result
        record["full_advisory_scan"] = result
    for name, state in expected.items():
        matches = [step["conclusion"] for step in job["steps"] if step["name"] == name]
        if matches != [state]:
            raise ValueError(f"{component} requires exactly one {name} with result {state}")
    return record


def check_windows_tree(document, packages, tree):
    if (document.get("bomFormat") != "CycloneDX" or document.get("specVersion") != "1.5"
            or document.get("version") != 1):
        raise ValueError("unexpected Windows component document")
    versions = set()
    for line in tree.splitlines():
        if line.strip():
            name, version, *_ = line.split()
            if not version.startswith("v"):
                raise ValueError("missing Cargo version")
            versions.add((name, version[1:]))
    locked = {(p["name"], p["version"]) for p in packages}
    third_party = {(p["name"], p["version"]) for p in packages if "source" in p}
    need = versions & third_party
    if not versions <= locked or not any(name == "tauri" for name, _ in need):
        raise ValueError("Windows graph did not resolve")
    found = set()
    for row in document["components"]:
        name, version = row["name"], row["version"]
        if (row != dict(name=name, version=version, type="library", purl=f"pkg:cargo/{name}@{version}")
                or (name,version) in found):
            raise ValueError("invalid Windows component")
        found.add((name,version))
    if found != need:
        raise ValueError("scanned component set differs from Windows target")
    return len(found)


def check_route_accessibility(data):
    expected = ["compactPersian", "enlargedDestinationsStayReadable", "largeEnglish", "largePersian"]
    if len(data) > 1024 or json.loads(data.decode("utf-8")) != expected:
        raise ValueError("unexpected Android route accessibility results")
    return expected


def check_archive_paths(component, version, names):
    # Compare exact paths before reading any entry. Avoid ambiguous duplicate
    # names, alternate build variants and publishing a predecessor by mistake.
    expected = {
        "desktop": [f"RouterX_{version}_x64-setup.exe", "windows-inputs.json"],
        "windows": ["routerx-service.exe"],
        "android": ["apk/debug/app-debug.apk", "bundle/release/app-release.aab", "android-inputs.json", "route-accessibility.json"],
        "transport": ["routerx-linux-x86_64.tar.gz"],
        "assurance": ["routerx.cdx.json", "windows.cdx.json"],
        "benchmark": ["frame-cost.json"],
    }
    if component not in expected or sorted(names) != sorted(expected[component]):
        raise ValueError(f"{component} archive paths do not match the engineering profile")


REFERENCE = "a90c485e90965ddbb4f9bf596159abf205fb5b63"


def check_costs(report, sha):
    if report["reference"] != REFERENCE or report["revision"] != sha:
        raise ValueError("benchmark revision mismatch")
    expected = {f"{m}-{n}" for m in MODES for n in SIZES} | {"process"}
    samples = report["samples"]
    for side in ("baseline", "candidate"):
        if len(samples[side]) != PAIRS:
            raise ValueError("incomplete sampling")
        for matrix in samples[side]:
            if set(matrix) != expected:
                raise ValueError("incorrect matrix")
            for name, row in matrix.items():
                fields = {"cpu_ms","rss_kib"} if name == "process" else {"p50_ns","p95_ns","p99_ns"}
                if set(row) != fields or any(type(v) is not int or v <= 0 or v >= 2**53 for v in row.values()):
                    raise ValueError("invalid cost sample")
                if name != "process" and not row["p50_ns"] <= row["p95_ns"] <= row["p99_ns"]:
                    raise ValueError("invalid percentile order")
    checks = compare(samples["baseline"], samples["candidate"])
    if checks != report["checks"] or not all(v["passed"] for v in checks):
        raise ValueError("incorrect or failed regression evidence")
    return dict(reference=REFERENCE, pairs=PAIRS, checks=len(checks),
                process={v["metric"]:v["current"] for v in checks if v["case"]=="process"})


NATIVE_ROLES = tuple(sorted("routerx-"+role for role in (
    "control", "node-agent", "platform", "install", "link", "relay"
)))


def check_native(files, revision):
    """Match the exact LF manifest and revision that the native installer consumes."""
    required = (*NATIVE_ROLES, "revision")
    if set(files) != set(required) | {"SHA256SUMS"}:
        raise ValueError("unexpected native roles")
    if files["revision"] != (revision+"\n").encode("ascii"):
        raise ValueError("wrong native revision")
    for role in NATIVE_ROLES:
        check_elf(files[role], 62)
    check_tcp_open(files["routerx-relay"])
    digests = {name: hashlib.sha256(files[name]).hexdigest() for name in required}
    lines = files["SHA256SUMS"].split(b"\n")
    expected = {(digest+"  "+name).encode("ascii") for name, digest in digests.items()}
    if len(lines) != len(required)+1 or lines[-1] != b"" or set(lines[:-1]) != expected:
        raise ValueError("invalid native checksum manifest")
    digests["SHA256SUMS"] = hashlib.sha256(files["SHA256SUMS"]).hexdigest()
    return digests
def windows_declarations(document, packages, metadata):
    """Match declared licenses to the exact active Cargo sources. No author or path data."""
    import re
    from pathlib import Path
    from collections import Counter

    active = {(row["name"], row["version"]) for row in document["components"]}
    def index(rows):
        result = {}
        for row in rows:
            key = row["name"], row["version"]
            if key not in active:
                continue
            if key in result or not row.get("source"):
                raise ValueError("ambiguous dependency identity")
            result[key] = row
        if result.keys() != active:
            raise ValueError("missing active dependency")
        return result

    locked, resolved = index(packages), index(metadata["packages"])
    entries = []
    for key in sorted(active):
        source, package = locked[key], resolved[key]
        checksum = source.get("checksum","")
        if source["source"] != package["source"] or not re.fullmatch("[a-f0-9]{64}",checksum):
            raise ValueError("package source or checksum mismatch")
        row = dict(name=key[0], version=key[1], crate_sha256=checksum)
        license_id = package.get("license")
        if license_id:
            if len(license_id)>512 or not re.fullmatch(r"[a-zA-Z0-9_.+:() /-]+",license_id):
                raise ValueError("invalid license declaration")
            row.update(status="declared", declaration=license_id)
        elif package.get("license_file"):
            base = Path(package["manifest_path"]).resolve(strict=True).parent
            path = (base / package["license_file"]).resolve(strict=True)
            if not path.is_relative_to(base) or not path.is_file() or not 0 < path.stat().st_size <= 2**20:
                raise ValueError("invalid license file")
            row.update(status="file", license_sha256=hashlib.sha256(path.read_bytes()).hexdigest())
        else:
            row.update(status="missing")
        entries.append(row)
    return dict(scope="Windows desktop active Cargo runtime and build dependencies",
                reviewed=False, counts=dict(Counter(row["status"] for row in entries)), packages=entries)


# Supplemental views have no owner-approved pixel references yet.
UX1_FILES = {
    "desktop": {f"ux1-{lang}-{theme}-{state}.png" for lang in ("fa", "en")
                for theme in ("light", "dark") for state in ("selected", "mismatch", "unavailable")},
    "android": {f"ipv6/ux1-{lang}-{theme}.png" for lang in ("fa", "en")
                for theme in ("light", "dark-large")},
    "transport": set(),
}
UI_FILES = {
    "desktop": ("desktop-ui", UX1_FILES["desktop"] | {v+".png" for v in ("fa","en","dual","report","report-fa","relay-fa",
                                               "booking-fa","booking-denied-en","library-fa","library-en")}),
    "android": ("android-ui", UX1_FILES["android"] | {"dual/unassigned.png","dual/reserve.png"} | {
        mode+"/"+v+".png" for mode in ("ipv4","ipv6","dual","transit")
        for v in ("available-fa","forwarding-en","details","light","light-fa")}),
    "transport": ("portal-ui", {v+".png" for v in ("fa","route-review","catalog-preview","catalog-preview-fa",
        "catalog","link-reports","renewal","path-fa","topology","incident","game-session-fa",
        "order-reversed","admin","player","pair-en","recovery-fa")}),
}


def screenshot_headers(component, data):
    """Require the full current producer inventory, including every UX1 view."""
    return _screenshot_headers(UI_FILES[component][1], data)


def v04_reference_headers(component, data):
    """For the digest-pinned 2026-12-27 archives only."""
    return _screenshot_headers(UI_FILES[component][1] - UX1_FILES[component], data)


def _screenshot_headers(expected, data):
    from zlib import crc32
    output = {}
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        if sorted(archive.namelist()) != sorted(expected):
            raise ValueError("unexpected UI evidence set")
        for item in archive.infolist():
            if not 45 <= item.file_size <= 16*1024**2:
                raise ValueError("invalid screenshot length")
            image = archive.read(item)
            if (image[:16] != b"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR" or
                    crc32(image[12:29]) != int.from_bytes(image[29:33],"big") or
                    image[-12:] != b"\x00\x00\x00\x00IEND\xaeB\x60\x82"):
                raise ValueError("invalid screenshot header or trailer")
            width,height = (int.from_bytes(image[i:i+4],"big") for i in (16,20))
            if not 1 <= width <= 8192 or not 1 <= height <= 32768:
                raise ValueError("invalid screenshot dimensions")
            output[item.filename] = dict(width=width,height=height,sha256=hashlib.sha256(image).hexdigest())
    return output
