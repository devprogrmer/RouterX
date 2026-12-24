"""Version-bound notice supplements. Raw content is confined to the hosted temp directory."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import json
import re
import tomllib

from maven_evidence import fetch
from notice_policy import hash_bytes, identify, proposal


def cargo_origin(base):
    info = base / ".cargo_vcs_info.json"
    if not info.is_file():
        return None
    git = json.loads(info.read_bytes()).get("git", {})
    revision = git.get("sha1", "")
    repo = tomllib.loads((base/"Cargo.toml").read_text())["package"].get("repository", "")
    match = re.fullmatch(r"https://github\.com/([\w.-]+/[\w.-]+)(?:/.*)?", repo)
    if not match or ".." in repo or git.get("dirty") or not re.fullmatch("[a-f0-9]{40}", revision):
        return None
    return "/"+match[1].removesuffix(".git")+"/"+revision+"/"


def supplement(packages, texts, origins, temp, offline):
    cache = temp/"notice-supplements.json"
    if offline:
        resolved = json.loads(cache.read_bytes())
    else:
        def retrieve(prefix):
            found = {}
            for name in ("LICENSE", "LICENSE-MIT", "LICENSE.md", "LICENSE.txt", "LICENSE-APACHE",
                         "LICENSE-BSD", "COPYING"):
                body = fetch("raw.githubusercontent.com", prefix+name, 2**20)
                if body and b"\0" not in body and len(body)>100:
                    value = hash_bytes(body)
                    (temp/value).write_bytes(body)
                    found[name] = value
                    if name in ("LICENSE", "LICENSE.md", "LICENSE.txt"):
                        break
            return prefix, found
        with ThreadPoolExecutor(max_workers=4) as pool:
            resolved = dict(pool.map(retrieve, sorted(set(origins.values()))))
        cache.write_text(json.dumps(resolved,sort_keys=True))
    for key, prefix in origins.items():
        row = packages[key]
        for name, value in resolved[prefix].items():
            data = (temp/value).read_bytes()
            if hash_bytes(data) != value:
                raise ValueError("changed supplemental text")
            texts[value] = data
            row["texts"]["repository/"+name] = value
            row["repository_revision"] = prefix.split("/")[-2]
    for row in packages.values():
        if row["ecosystem"] == "go":
            license_body = texts.get(row["texts"].get("LICENSE"), b"")
            row["declaration"] = identify(license_body)
            row["declaration_basis"] = "license text family, review exact wording"
        if row["ecosystem"] == "cargo" and row["declaration"] == "MPL-2.0":
            name, version = row["name"], row["version"]
            row["covered_source"] = f"https://static.crates.io/crates/{name}/{name}-{version}.crate"


def standard_terms(packages, texts):
    # Reuse canonical terms only for declarations that explicitly cover that license.
    # This never reconstructs an upstream copyright, attribution or NOTICE file.
    candidates = {}
    for value, data in sorted(texts.items()):
        if not 9000 <= len(data) <= 18000:
            continue
        compact = b" ".join(data.lower().split())
        if compact.startswith(b"apache license version 2.0") and b"end of terms and conditions" in compact:
            candidates.setdefault("Apache-2.0", value)
        if compact.startswith(b"mozilla public license version 2.0") and b"exhibit b" in compact:
            candidates.setdefault("MPL-2.0", value)
    for row in packages.values():
        if row["texts"] and row["ecosystem"] != "maven":
            continue
        for term in proposal(row["declaration"], row["ecosystem"]):
            if term in candidates and candidates[term] not in row["texts"].values():
                row["texts"]["standard-terms/"+term] = candidates[term]
                row["standard_terms"] = term
