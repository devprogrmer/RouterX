"""Hosted, read-only dependency evidence. Declarations never authorize shipping."""
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tomllib

from artifact_trace import require

ROOTS = {
    ".": ("x86_64-unknown-linux-gnu",),
    "android/native": ("aarch64-linux-android", "x86_64-linux-android"),
    "windows/service": ("x86_64-pc-windows-msvc",),
    "desktop/src-tauri": ("x86_64-pc-windows-msvc",),
    "transports/dtls": ("x86_64-unknown-linux-gnu",),
}
FONTS = {"@fontsource-variable/space-grotesk", "@fontsource-variable/vazirmatn"}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def canonical(value):
    return (json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False)+"\n").encode()


def run(root, *args):
    return subprocess.check_output(args, cwd=root, timeout=360)


def documents(base, declared=None):
    """Keep verbatim notices on the runner. Publish content hashes, never home paths."""
    base = base.resolve(strict=True)
    names = [p for p in base.iterdir()
             if re.match(r"^(licen[cs]e|copying|notice|copyright|authors|ofl|patents)([._ -]|$)", p.name, re.I)]
    if declared:
        names.append(base / declared)
    files = {}
    for path in names:
        if path.is_dir() and not path.is_symlink() and path.resolve().is_relative_to(base):
            names.extend(path.iterdir())
            continue
        if not path.is_file() or path.is_symlink() or not path.resolve().is_relative_to(base):
            continue
        if 0 < path.stat().st_size <= 2**20:
            data = path.read_bytes()
            if b"\x00" not in data:
                files[path.relative_to(base).as_posix()] = data
    return files


def review(declaration, texts):
    actions = {"review attribution and distribution scope"}
    if not texts:
        actions.add("obtain exact license and notice text")
    if not declaration:
        actions.add("identify license terms")
    if re.search(r"GPL|MPL|EPL|CDDL|CPL|SSPL|BUSL|LicenseRef", declaration or "", re.I):
        actions.add("review source, linking, modification and commercial restrictions")
    if re.search(r"Apache", declaration or "", re.I):
        actions.add("check NOTICE, changes and patent terms")
    if re.search(r"OFL|Open Font", declaration or "", re.I):
        actions.add("retain font copyright, license and reserved-name conditions")
    if re.search(r"\b(OR|AND|WITH)\b|/", declaration or ""):
        actions.add("resolve alternatives, combined terms and exceptions")
    return sorted(actions)


def npm_integrity(packages, path):
    item = packages[path]
    if item.get("inBundle") is True:
        parent, name = path.rsplit("/node_modules/", 1)
        owner = packages[parent]
        require(name in owner["bundleDependencies"] and name in owner["dependencies"],
                "undeclared bundled member")
        return "bundled in "+parent+" "+owner["integrity"]
    require(bool(item.get("integrity")), "unverified npm archive")
    return item["integrity"]


def collect(temp):
    packages, texts, font_map, targets = {}, {}, {}, {}
    def add(family, name, version, evidence, declaration, base, license_file=None):
        key = f"{family}:{name}@{version}"
        if key in packages:
            require(packages[key]["integrity"] == evidence, "conflicting package integrity")
            return
        files = documents(base, license_file) if base and base.is_dir() else {}
        refs = {path: digest(data) for path, data in files.items()}
        texts.update({digest(data): data for data in files.values()})
        packages[key] = dict(name=name, version=version, ecosystem=family,
                             integrity=evidence, declaration=declaration, texts=refs)

    for folder, platforms in ROOTS.items():
        root = Path(folder)
        locked = tomllib.loads((root/"Cargo.lock").read_text())["package"]
        sums = {(p["name"], p["version"]): p["checksum"] for p in locked if "source" in p}
        targets[folder+"#cargo-lock"] = sorted("cargo:"+name+"@"+ver for name,ver in sums)
        metadata = json.loads(run(root, "cargo", "metadata", "--locked", "--format-version", "1"))
        for p in metadata["packages"]:
            if not p["source"]:
                continue
            add("cargo", p["name"], p["version"], sums[p["name"], p["version"]],
                p["license"], Path(p["manifest_path"]).parent, p["license_file"])
        for platform in platforms:
            tree = run(root, "cargo", "tree", "--locked", "--target", platform,
                       "--edges", "normal,build", "--prefix", "none", "--format", "{p}")
            active = set()
            for line in tree.decode().splitlines():
                name, version = line.split()[:2]
                key = "cargo:" + name + "@" + version.removeprefix("v")
                if key in packages:
                    active.add(key)
                else:
                    require(any(not p["source"] and p["name"] == name and "v"+p["version"] == version
                                for p in metadata["packages"]), "unresolved Cargo input")
            require(active, "no Cargo inputs")
            targets[folder+"#"+platform] = sorted(active)
        for (name, version), checksum in sums.items():
            add("cargo", name, version, checksum, None, None)

    npm = json.loads(Path("desktop/package-lock.json").read_bytes())["packages"]
    for path, p in npm.items():
        if not path:
            continue
        name = path.split("node_modules/")[-1]
        base = Path("desktop")/path
        require(base.resolve().is_relative_to(Path("desktop/node_modules").resolve()), "npm path")
        add("npm", name, p["version"], npm_integrity(npm,path), p.get("license"), base)
        if name in FONTS:
            for file in base.glob("files/*.woff2"):
                font_map[digest(file.read_bytes())] = name
    require(set(font_map.values()) == FONTS, "missing locked font families")
    targets["web+desktop#npm-lock"] = sorted({f"npm:{path.split('node_modules/')[-1]}@{p['version']}"
                                             for path, p in npm.items() if path})
    # go mod download verifies module zip sums. Do not execute module code.
    sums = Path("control/go.sum").read_text().splitlines()
    stream = run("control", "go", "mod", "download", "-json").decode().strip()
    while stream:
        m, end = json.JSONDecoder().raw_decode(stream)
        stream = stream[end:].lstrip()
        require(f"{m['Path']} {m['Version']} {m['Sum']}" in sums, "module checksum mismatch")
        add("go", m["Path"], m["Version"], m["Sum"], None, Path(m["Dir"]))
    targets["control#modules"] = sorted(k for k in packages if k.startswith("go:"))
    require(targets["control#modules"], "empty Go inventory")
    run("control", "go", "mod", "verify")
    run(".", "git", "diff", "--exit-code", "--", "control/go.*", "*Cargo.lock", "desktop/package-lock.json")
    # Full license texts can contain personal contact data. Materialize privately
    # and carry their exact content digests into the review kit.
    draft = temp/"NOTICE-DRAFT.txt"
    with draft.open("wb") as file:
        for key, row in sorted(packages.items()):
            file.write(("\n\n"+key+"\n"+(row["declaration"] or "REVIEW REQUIRED")+"\n").encode())
            for name, value in sorted(row["texts"].items()):
                file.write(("\n"+name+"\n").encode()+texts[value]+b"\n")
    record = dict(packages=packages, targets=targets, fonts=font_map,
                  draft_sha256=digest(draft.read_bytes()))
    (temp/"dependencies.json").write_bytes(canonical(record))
    print("Locked packages", len(packages), "unique verbatim notice files", len(texts))


def build_records(report, measurements, out):
    source = json.loads((Path(os.environ["RUNNER_TEMP"])/"dependencies.json").read_bytes())
    packages = source["packages"]
    android = measurements["android"]
    for key, row in android["licenses"].items():
        name, version = key.rsplit(":", 1)
        packages["maven:"+name+"@"+version] = dict(
            name=name, version=version, ecosystem="maven", integrity=row["pom"],
            declaration="; ".join(row["declarations"]) or None,
            texts={str(i): value for i, value in enumerate(row["notices"])})
    for variant, nodes in android["variants"].items():
        source["targets"]["android#"+variant] = sorted(
            "maven:"+key.rsplit(":", 1)[0]+"@"+key.rsplit(":", 1)[1] for key in nodes if key != ":app")
    win = measurements["desktop"]
    families = {name: source["fonts"][value] for name, value in win["fonts"].items()}
    require(set(families.values()) == FONTS, "unmapped packaged fonts")
    source["bundled_fonts"] = families
    portal_fonts = {name:source["fonts"][value] for name,value in measurements["portal"].items()
                    if name.endswith(".woff2")}
    require(set(portal_fonts.values()) == FONTS, "unmapped portal fonts")
    source["portal_fonts"] = portal_fonts
    lines = ["RouterX engineering notice index — redistribution on hold",
             "Review the exact upstream texts and package scope before use.", ""]
    counts = Counter()
    components = []
    for key, row in sorted(packages.items()):
        row["actions"] = review(row["declaration"], row["texts"])
        counts.update(row["actions"])
        lines.extend([key, row["declaration"] or "Undeclared", *row["actions"]])
        lines.extend(f"{sha}  {name}" for name, sha in sorted(row["texts"].items()))
        lines.append("")
        component = {"type":"library", "name":row["name"], "version":row["version"], "bom-ref":key}
        if row["declaration"]:
            component["licenses"] = [{"license":{"name":row["declaration"]}}]
        if row["integrity"]:
            component["properties"] = [{"name":"routerx:input-integrity","value":row["integrity"]}]
        components.append(component)
    root = {"type":"application","name":"RouterX inputs","version":report["version"],"bom-ref":"root"}
    links = [{"ref":"root","dependsOn":sorted(source["targets"])}]
    for name, keys in sorted(source["targets"].items()):
        require(set(keys) <= packages.keys(), "unresolved dependency")
        components.append({"type":"application","name":name,"bom-ref":name})
        links.append({"ref":name,"dependsOn":keys})
    sbom = dict(bomFormat="CycloneDX",specVersion="1.5",version=1,metadata=dict(component=root),
                components=components,dependencies=links,
                compositions=[dict(aggregate="incomplete",assemblies=["root"])])
    source.update(approved=False, counts=dict(counts))
    provenance = dict(revision=report["revision"], repository=os.environ["GITHUB_REPOSITORY"],
                      inputs={key: value for key, value in report["runs"].items()},
                      operations=report["operations"], release_qualified=False)
    files = {"source-inputs.cdx.json":canonical(sbom), "redistribution.json":canonical(source),
             "THIRD-PARTY-NOTICES.txt":("\n".join(lines)+"\n").encode(),
             "provenance.json":canonical(provenance)}
    for name, data in files.items():
        (out/name).write_bytes(data)
    report["redistribution"] = dict(approved=False, total=len(packages),
        by_ecosystem=dict(Counter(p["ecosystem"] for p in packages.values())),
        notices=sum(bool(p["texts"]) for p in packages.values()),
        declarations=sum(bool(p["declaration"]) for p in packages.values()), actions=dict(counts))
    report["limitations"].extend(["Review index only. License choices, complete notices and redistribution rights pending.",
                                  "Resolved inputs include build dependencies. Exact static linkage not established.",
                                  "Unsigned driver and test fixtures measured on producer only."])
    print("Redistribution review", report["redistribution"])
    return sorted([*files,"windows-inputs.json","android-inputs.json","portal-inputs.json","routerx.cdx.json"])


if __name__ == "__main__":
    require(os.environ.get("RUNNER_ENVIRONMENT") == "github-hosted", "hosted only")
    collect(Path(os.environ["RUNNER_TEMP"]))
