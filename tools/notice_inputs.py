"""Version-bound notice supplements. Raw content is confined to the hosted temp directory."""
from concurrent.futures import ThreadPoolExecutor
from base64 import b64encode
from hashlib import sha512
from io import BytesIO
from urllib.parse import urlsplit
from urllib.request import build_opener, HTTPRedirectHandler
from zipfile import ZipFile
import json
import re
import tarfile
import tomllib

from maven_evidence import fetch
from notice_policy import hash_bytes, identify, proposal

INSTALLER = {
    "nsis": ("3.13", "binary-releases/releases/download/nsis-3.13/nsis-3.13.zip",
             "ba63dffc4410ee89193e1cb5a41989991bd77c61068da17e3156d136b7b0b3d8"),
    "nsis-tauri-utils": ("0.6.1", "nsis-tauri-utils/releases/download/nsis_tauri_utils-v0.6.1/nsis_tauri_utils.zip",
                         "83aede92017ac290a7f2bd606b01950cab2c0e88093d5f2dc9d2ae83bd94db96"),
}


class ReleaseRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        target = urlsplit(newurl)
        if target.scheme != "https" or target.netloc != "release-assets.githubusercontent.com":
            raise ValueError("unexpected installer asset origin")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def installer_inputs(packages, texts):
    keys = set()
    for name, (version, path, checksum) in INSTALLER.items():
        url = "https://github.com/tauri-apps/"+path
        with build_opener(ReleaseRedirect()).open(url, timeout=40) as response:
            data = response.read(4*2**20)
        if hash_bytes(data) != checksum:
            raise ValueError("installer archive drift")
        docs = {}
        with ZipFile(BytesIO(data)) as archive:
            for entry in archive.infolist():
                if (re.fullmatch(r"(?:nsis-3.13/)?(?:COPYING|LICENSE)[\w.-]*",entry.filename,re.I)
                        and 0 < entry.file_size <= 2**20):
                    docs[entry.filename] = archive.read(entry)
        if name == "nsis":
            declaration = "LicenseRef-NSIS-3.13"
            if not any(b"lzma" in doc.lower() and b"common public license" in doc.lower() for doc in docs.values()):
                raise ValueError("missing NSIS compressor terms")
        else:
            declaration = "MIT OR Apache-2.0"
            for filename in ("LICENSE_MIT","LICENSE_APACHE-2.0"):
                if filename not in docs:
                    doc = fetch("raw.githubusercontent.com",
                                "/tauri-apps/nsis-tauri-utils/0e7fc3e4bb8abef88a58c2f8a0644c75bf4334ab/"+filename,2**20)
                    if not doc:
                        raise ValueError("missing Tauri plugin terms")
                    docs[filename] = doc
        key = "installer:"+name+"@"+version
        keys.add(key)
        texts.update({hash_bytes(doc):doc for doc in docs.values()})
        packages[key] = dict(name=name,version=version,ecosystem="installer",integrity=checksum,
                             declaration=declaration,release_asset=url,
                             texts={path:hash_bytes(doc) for path,doc in docs.items()})
    return keys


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
            # Only the reviewed, locked xxhash release uses this alternate
            # filename. Never substitute a different text for an unknown one.
            filename = "LICENSE"
            if (row["name"], row["version"]) == ("github.com/cespare/xxhash/v2", "v2.3.0"):
                filename = "LICENSE.txt"
                if ("LICENSE" in row["texts"] or row["texts"].get(filename) !=
                        "f566a9f97bacdaf00d9f21dd991e81dc11201c4e016c86b470799429a1c9a79c"):
                    raise ValueError("unexpected xxhash attribution")
            license_body = texts.get(row["texts"].get(filename), b"")
            if license_body and hash_bytes(license_body) != row["texts"][filename]:
                raise ValueError("changed Go attribution")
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
        if not row["texts"]:
            sources = {
                ("@napi-rs/wasm-runtime","1.2.2"): ("napi-rs/napi-rs","5b344c367eeed81d1917f7c4d8e65b1adc16de12"),
                ("@tybys/wasm-util","0.10.3"): ("toyobayashi/wasm-util","a16b188d44ae43cc91edb71996ba2b43ff0996d9"),
            }
            repo, revision = sources[name,version]
            path = f"/{repo}/{revision}/LICENSE"
            body = fetch("raw.githubusercontent.com",path,2**20)
            if body is None:
                # Retry only unavailable inputs at the exact pinned revision.
                body = fetch("raw.githubusercontent.com",path,2**20)
            if not body or b"permission is hereby granted" not in body.lower():
                raise ValueError(f"unavailable or unrecognized optional license for {name}@{version}")
            texts[hash_bytes(body)] = body
            row["repository_revision"] = revision
            if name == "@tybys/wasm-util":
                # The 0.10.3 tag did not include this later file. Never count it as a shipped notice.
                row["later_reference"] = hash_bytes(body)
            else:
                row["texts"]["repository/LICENSE"] = hash_bytes(body)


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
