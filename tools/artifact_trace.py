"""Bind public build measurements to a single successful Actions job attempt."""
from collections import Counter
import json
import re

from hashlib import sha256

from package_evidence import check_attempt, check_job, check_elf
import android_jobs
import qualification


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def producer(component, run, page):
    jobs = page["jobs"]
    require(page["total_count"] == len(jobs), "truncated job list")
    if component == "android":
        require(Counter(j["name"] for j in jobs) == Counter(android_jobs.JOBS.keys()),
                "unexpected Android job set")
        for job in jobs:
            check_attempt(run, job)
            require(job["labels"] == ["ubuntu-24.04"] and job["runner_group_name"] == "GitHub Actions"
                    and job["status"] == "completed" and job["conclusion"] == "success",
                    "unqualified Android job")
            for step in android_jobs.STEPS.get(job["name"], ()):
                require([s["conclusion"] for s in job["steps"] if s["name"] == step] == ["success"],
                        "missing Android evidence step")
        job = next(j for j in jobs if j["name"] == "mobile-build")
    elif component == "desktop":
        # Inventory checks the selected assets below against the package job's
        # time window. The installed player consumes that package independently.
        contract = dict.fromkeys(qualification.JOBS[component], ())
        qualification.validate_jobs(component, run["head_sha"], run, jobs, [], contract, qualification.STEPS)
        job = next(j for j in jobs if j["name"] == "package")
    elif component == "monitoring":
        require(Counter(j["name"] for j in jobs) == Counter(["verify", "incidents"]),
                "unexpected monitoring job set")
        incidents = next(j for j in jobs if j["name"] == "incidents")
        check_attempt(run, incidents)
        check_job("monitoring-incidents", incidents, "success")
        job = next(j for j in jobs if j["name"] == "verify")
    elif component == "benchmark":
        require(Counter(j["name"] for j in jobs) == Counter(["benchmark", "relay"]),
                "unexpected benchmark job set")
        relay = next(j for j in jobs if j["name"] == "relay")
        check_attempt(run, relay)
        check_job("benchmark-relay", relay, "success")
        job = next(j for j in jobs if j["name"] == "benchmark")
    elif component == "transport":
        names = ["verify", "native-udp / resolve", "fabric-comparison"]
        require(Counter(j["name"] for j in jobs) == Counter(names), "unexpected Transport job set")
        for job in jobs:
            check_attempt(run, job)
            require(job["labels"] == ["ubuntu-24.04"] and job["conclusion"] == "success"
                    and job["status"] == "completed", "unqualified Transport job")
        job = next(j for j in jobs if j["name"] == "verify")
    else:
        require(len(jobs) == 1, "unexpected component job count")
        job = jobs[0]
    check_attempt(run, job)
    check_job(component, job, run["conclusion"])
    return job


def current_asset(run, job, assets, name):
    matches = [a for a in assets if a["name"] == name and not a["expired"]
               and job["started_at"] <= a["created_at"] <= job["completed_at"]]
    require(len(matches) == 1, "missing or ambiguous current artifact: " + name)
    check_attempt(run, job, matches[0])
    return matches[0]


def unique(pairs):
    require(len(pairs) == len(dict(pairs)), "duplicate metadata field")
    return dict(pairs)


def udp_package(files, revision):
    name = "routerx-dtls-relay"
    require(set(files)=={name,"revision","SHA256SUMS"} and files["revision"]==(revision+"\n").encode(),
            "unexpected native UDP package")
    check_elf(files[name],62)
    values = {key:sha256(data).hexdigest() for key,data in files.items()}
    require(files["SHA256SUMS"] == "".join(values[key]+"  "+key+"\n" for key in (name,"revision")).encode(),
            "native UDP digest mismatch")
    return values


def hashes(files):
    require(isinstance(files, dict) and files, "empty file map")
    for name, value in files.items():
        require(re.fullmatch(r"[a-zA-Z0-9_.+-]+", name) and name not in {".", ".."}
                and re.fullmatch("[a-f0-9]{64}", value) and value != "0"*64, "invalid file measurement")


def inputs(name, data, revision, version):
    require(len(data) <= 8*1024**2, "oversized build metadata")
    doc = json.loads(data, object_pairs_hook=unique)
    require(doc["revision"] == revision, "unrelated build inputs")
    if name == "windows-inputs.json":
        require(set(doc) == {"revision", "version", "driverVersion", "files", "fixtures", "fonts"}
                and doc["version"] == version and doc["driverVersion"] == "0.0.1.1", "wrong Windows profile")
        require(set(doc["files"]) == {"Installer", "App", "Service", "Uninstaller", "Inf", "Cat", "Sys"}
                and set(doc["fixtures"]) == {"candidate.msi", "service.msix"}, "missing package roles")
        for group in ("files", "fixtures", "fonts"):
            hashes(doc[group])
        require(all(f.endswith(".woff2") for f in doc["fonts"]), "unexpected font extension")
    else:
        require(name == "android-inputs.json" and set(doc) == {"revision", "variants", "licenses"}
                and set(doc["variants"]) == {"debug", "release"}, "missing runtime variant")
        for nodes in doc["variants"].values():
            require(":app" in nodes and nodes[":app"]["dependencies"], "missing app graph")
            reached = set()
            pending = [":app"]
            while pending:
                node = pending.pop()
                if node in reached:
                    continue
                require(node in nodes and (node == ":app" or re.fullmatch(
                    r"[\w.-]+:[\w.-]+:[\w.+-]+", node)), "invalid runtime reference")
                reached.add(node)
                row = nodes[node]
                require(set(row) == {"dependencies", "artifacts"}
                        and row["dependencies"] == sorted(set(row["dependencies"])), "invalid edges")
                pending.extend(row["dependencies"])
                if row["artifacts"]:
                    hashes(row["artifacts"])
            require(reached == nodes.keys() and any(r["artifacts"] for r in nodes.values()),
                    "incomplete runtime closure")
        require(set(doc["licenses"]) == set().union(*doc["variants"].values()) - {":app"},
                "incomplete Maven license inventory")
        for item in doc["licenses"].values():
            require(set(item) == {"pom", "notices", "declarations"}
                    and all(re.fullmatch("[a-f0-9]{64}", digest) for digest in
                            item["notices"] + ([item["pom"]] if item["pom"] else []))
                    and all(value.isprintable() and len(value) <= 512 for value in item["declarations"]),
                    "invalid Maven evidence")
    return doc
