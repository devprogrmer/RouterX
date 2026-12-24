"""Independent reader. Do not import the generating inventory or run any payload."""
from hashlib import sha256
from io import BytesIO
import json
import os
from pathlib import Path
import re
import subprocess
import tarfile
import zipfile


def check(ok, reason):
    if not ok:
        raise ValueError(reason)


def digest(data):
    return sha256(data).hexdigest()


def api(path):
    return subprocess.check_output(["gh", "api", "repos/"+os.environ["GITHUB_REPOSITORY"]+
                                    "/actions/"+path], timeout=120)


def download(asset_id, run_id, revision, expected=None):
    info = json.loads(api(f"artifacts/{asset_id}"))
    check(info["workflow_run"]["id"] == run_id and info["workflow_run"]["head_sha"] == revision
          and not info["expired"] and 0 < info["size_in_bytes"] <= 256*1024**2, "wrong origin")
    raw = api(f"artifacts/{asset_id}/zip")
    check(info["digest"] == "sha256:"+digest(raw) and expected in (None, info["digest"]), "archive hash")
    with zipfile.ZipFile(BytesIO(raw)) as archive:
        check(len(archive.namelist()) == len(set(archive.namelist()))
              and sum(member.file_size for member in archive.infolist()) <= 512*1024**2, "archive membership")
        return {name:archive.read(name) for name in archive.namelist()}


def same_files(files, expected):
    check({key:digest(value) for key,value in files.items()} == expected, "content mismatch")


def checksums(data):
    rows = {}
    for line in data.decode().splitlines():
        value, name = line.split("  ", 1)
        check(name not in rows and re.fullmatch("[0-9a-f]{64}",value), "invalid checksum entry")
        rows[name] = value
    return rows


def graph(data):
    doc = json.loads(data)
    root = doc["metadata"]["component"]["bom-ref"]
    refs = {row["bom-ref"] for row in doc["components"]}
    check(root not in refs and len(refs)==len(doc["components"]), "duplicate component")
    edges = {row["ref"]:row["dependsOn"] for row in doc["dependencies"]}
    check(len(edges)==len(doc["dependencies"]) and edges.keys() <= refs | {root}, "invalid edge source")
    seen, pending = set(), [root]
    while pending:
        key = pending.pop()
        if key not in seen:
            seen.add(key)
            pending.extend(edges.get(key, []))
    check(seen == refs | {root}, "orphan or missing component")
    return {row["bom-ref"]:row["hashes"][0]["content"] for row in doc["components"] if "hashes" in row}


def verify():
    check(os.environ["RUNNER_ENVIRONMENT"]=="github-hosted", "hosted only")
    revision = os.environ["GITHUB_SHA"]
    kit = download(int(os.environ["KIT_ID"]), int(os.environ["GITHUB_RUN_ID"]), revision)
    listing = checksums(kit.pop("KIT.SHA256"))
    same_files(kit, listing)
    sums = checksums(kit["SHA256SUMS"])
    report = json.loads(kit["manifest.json"])
    proof = json.loads(kit["provenance.json"])
    check(proof["revision"] == report["revision"] == revision and report["release_qualified"] is False
          and proof["release_qualified"] is False and proof["inputs"] == report["runs"]
          and proof["repository"] == os.environ["GITHUB_REPOSITORY"], "manifest binding")
    check(set(proof["inputs"]) == {"windows","desktop","android","transport","driver",
                                    "benchmark","monitoring","assurance"}, "missing producer")
    check(json.loads(kit["redistribution.json"])["approved"] is False, "unapproved clearance")
    graph(kit["source-inputs.cdx.json"])
    binary = graph(kit["binary.cdx.json"])
    counts = 0
    for area, record in proof["inputs"].items():
        run_id = record["run_id"]
        run = json.loads(api(f"runs/{run_id}"))
        workflow = ".github/workflows/"+area+".yml"
        check(run["head_sha"] == record["revision"] and run["head_branch"]=="main"
              and run["head_repository"]["full_name"]==proof["repository"]
              and run["run_attempt"]==record["attempt"] and run["path"]==record["workflow"]==workflow
              and run["conclusion"]==record["result"] and run["event"] in ("push","workflow_dispatch")
              and (record["result"]=="success" or (area=="assurance" and record["result"]=="failure"))
              and digest(Path(workflow).read_bytes())==record["workflow_sha256"], "producer drift")
        if "artifact" not in record:
            check(area in ("driver","monitoring"), "missing package")
            continue
        files = download(record["artifact"],run_id,run["head_sha"],record["digest"])
        same_files(files, record["files"])
        for path, data in files.items():
            name = Path(path).name
            check(sums[area+"/"+name]==digest(data), "wrong member digest")
            if name.endswith(".json"):
                check(kit[name]==data, "copied report differs")
                continue
            check(binary[area+"/"+path] == digest(data), "binary component mismatch")
            if area=="desktop":
                # Stream just the two expected PE members. No installer execution.
                target = Path(os.environ["RUNNER_TEMP"])/"verified-installer.exe"
                target.write_bytes(data)
                win = json.loads(kit["windows-inputs.json"])
                check(win["files"]["Installer"]==digest(data), "mismatched setup")
                for role, exe in (("App","routerx.exe"),("Service","routerx-service.exe")):
                    body = subprocess.check_output(["7z","e","-so","-r",str(target),exe],timeout=45)
                    check(body.startswith(b"MZ") and digest(body)==win["files"][role]==binary["payload/"+role],
                          "independent NSIS payload mismatch")
                inf = Path("windows/driver/routerx-wfp.inf").read_text().replace("\n","\r\n")
                check(digest(b"\xff\xfe"+inf.encode("utf-16le"))==binary["driver/Inf"]==win["files"]["Inf"],
                      "driver INF mismatch")
                for role in ("Sys","Cat"):
                    check(binary["driver/"+role]==win["files"][role], "driver measurement drift")
            elif area=="android":
                with zipfile.ZipFile(BytesIO(data)) as archive:
                    for part, value in record["jni"][name].items():
                        check(digest(archive.read(part))==value==binary["jni/"+part.removeprefix("base/")],
                              "JNI measurement drift")
            elif area=="transport":
                portal = record["portal"]
                separate = download(portal["artifact"],run_id,run["head_sha"],portal["digest"])
                check(separate=={"portal-inputs.json":kit["portal-inputs.json"]}, "portal inputs mismatch")
                for asset, checksum in json.loads(kit["portal-inputs.json"])["files"].items():
                    check(binary["portal/"+asset] == checksum, "portal asset mismatch")
                with tarfile.open(fileobj=BytesIO(data), mode="r:gz") as archive:
                    for item in archive:
                        if item.isfile():
                            member = item.name.removeprefix("./")
                            check(digest(archive.extractfile(item).read())==sums["linux/"+member],
                                  "Linux payload mismatch")
            counts += 1
    for name,value in report["operations"].items():
        check(digest(kit["operations/"+name])==value==binary["operations/"+name], "operations mismatch")
    print("Independent verification passed", len(listing), "kit files and", counts, "packages", revision)


if __name__ == "__main__":
    verify()
