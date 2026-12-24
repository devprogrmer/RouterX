"""Version-bound notice supplements. Raw content is confined to the hosted temp directory."""
from concurrent.futures import ThreadPoolExecutor
from base64 import b64encode
from hashlib import sha512
from io import BytesIO
import json
import re
import tarfile
import tomllib

from maven_evidence import fetch
from notice_policy import hash_bytes, identify, proposal


def rust_terms(docs, version, compiler):
    fields = dict(line.split(": ",1) for line in compiler.splitlines() if ": " in line)
    commit = fields.get("commit-hash","")
    if fields.get("release") != version or not re.fullmatch("[0-9a-f]{40}",commit):
        raise ValueError("unexpected Rust runtime release")
    for name in ("LICENSE-MIT","LICENSE-APACHE"):
        if name not in docs:
            data = fetch("raw.githubusercontent.com","/rust-lang/rust/"+commit+"/"+name,2**20)
            if not data or identify(data) != name.removeprefix("LICENSE-").replace("APACHE","Apache-2.0"):
                raise ValueError("missing Rust release text "+name)
            docs[name] = data
    return commit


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


def npm_supplements(packages, texts, lock):
    # Optional platform binaries are build inputs. Require an exact parent edge and version.
    for parent in ("esbuild", "rollup", "@tailwindcss/oxide", "@tauri-apps/cli", "lightningcss"):
        manifest = lock["node_modules/"+parent]
        version = manifest["version"]
        owner = "npm:"+parent+"@"+version
        for name, requested in manifest.get("optionalDependencies", {}).items():
            row = packages.get("npm:"+name+"@"+version)
            if (not row or requested != version or row["texts"] or
                    row["declaration"] != packages[owner]["declaration"]):
                continue
            row["project_terms"] = owner
            row["texts"] = {"project/"+path:value for path,value in packages[owner]["texts"].items()}
    # The lock also contains foreign-host modules bundled in a WASI package.
    # For each missing text, fetch the same published version, never execute it.
    for row in packages.values():
        if row["ecosystem"] != "npm" or row["texts"]:
            continue
        name, version = row["name"], row["version"]
        if name not in ("@tybys/wasm-util","@napi-rs/wasm-runtime","fsevents"):
            continue
        host = "registry.npmjs.org"
        info = json.loads(fetch(host, "/"+name.replace("/", "%2f")+"/"+version, 2**20) or b"{}")
        if (info.get("name"), info.get("version"), info.get("license")) != (name, version, row["declaration"]):
            raise ValueError("different optional package declaration")
        archive = fetch(host, "/"+name+"/-/"+name.split("/")[-1]+"-"+version+".tgz", 8*2**20)
        integrity = "sha512-"+b64encode(sha512(archive or b"").digest()).decode()
        if (not archive or integrity != info["dist"]["integrity"] or
                (not row["integrity"].startswith("bundled in ") and row["integrity"] != integrity)):
            raise ValueError("optional package integrity mismatch")
        with tarfile.open(fileobj=BytesIO(archive),mode="r:gz") as tar:
            for entry in tar:
                if (entry.isfile() and 0 < entry.size <= 2**20 and
                        re.fullmatch(r"package/(LICENSE|NOTICE|COPYING)([.-][\w.-]+)?",entry.name,re.I)):
                    body = tar.extractfile(entry).read()
                    texts[hash_bytes(body)] = body
                    row["texts"][entry.name] = hash_bytes(body)
        row["supplement_integrity"] = integrity


def standard_terms(packages, texts):
    # Never borrow another component's copyright or attribution.
    candidates = {}
    for term, host, path, marker in (
        ("Apache-2.0","www.apache.org","/licenses/LICENSE-2.0.txt",b"END OF TERMS AND CONDITIONS"),
        ("MPL-2.0","www.mozilla.org","/media/MPL/2.0/index.815ca599c9df.txt",b"Exhibit B"),
    ):
        data = fetch(host,path,32768)
        if not data or marker not in data or b"<html" in data.lower():
            raise ValueError("unavailable license body "+term)
        texts[hash_bytes(data)] = data
        candidates[term] = hash_bytes(data)
    for row in packages.values():
        chosen = proposal(row["declaration"], row["ecosystem"])
        if row["ecosystem"] == "cargo" and chosen == ["MIT"] and not (set(row["texts"])-{"AUTHORS"}):
            if row["declaration"] in ("MIT OR Apache-2.0 OR LGPL-2.1-or-later","MIT/Apache-2.0","Apache-2.0 OR MIT"):
                row["alternative"] = "Apache-2.0"
                chosen = [row["alternative"]]
        for term in chosen:
            if term in candidates and candidates[term] not in row["texts"].values():
                row["texts"]["standard-terms/"+term] = candidates[term]
                row["standard_terms"] = term
