"""Hosted, read-only dependency evidence. Declarations never authorize shipping."""
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tomllib
from urllib.parse import quote

from artifact_trace import require
import maven_evidence
from notice_inputs import cargo_origin, installer_inputs, npm_supplements, rust_terms, standard_terms, supplement
from notice_policy import assess, materialize

ROOTS = {
    ".": ("x86_64-unknown-linux-gnu",),
    "android/native": ("aarch64-linux-android", "x86_64-linux-android"),
    "windows/service": ("x86_64-pc-windows-msvc",),
    "desktop/src-tauri": ("x86_64-pc-windows-msvc",),
    "transports/dtls": ("x86_64-unknown-linux-gnu",),
}
PORTAL_FONTS = {"@fontsource-variable/space-grotesk", "@fontsource-variable/vazirmatn"}
WINDOWS_FONTS = {"@fontsource-variable/manrope", "@fontsource-variable/vazirmatn"}
FONTS = PORTAL_FONTS | WINDOWS_FONTS
SUPPORT = (
    "desktop/maintenance-common.ps1", "desktop/native-package.ps1", "desktop/pack-native.ps1",
    "desktop/update-policy.ps1", "desktop/upgrade.ps1", "desktop/src-tauri/hooks.nsh",
    "windows/driver/maintenance/game-filters.ps1", "windows/driver/maintenance/journal.ps1",
    "windows/driver/maintenance/native.ps1", "windows/driver/maintenance/windows.ps1",
    "windows/driver/routerx-wfp.inf", "control/internal/platform/001.sql",
    "control/internal/platform/002.sql", "deploy/reconcile.sh",
)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def canonical(value):
    return (json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False)+"\n").encode()


def candidate(report, measurements):
    """Content and source identity only. No volatile retention times or job URLs."""
    windows = measurements["desktop"]
    standard = {role: windows["files"][role] for role in ("Installer","App","Service","Uninstaller")}
    driver = {role: windows["files"][role] for role in ("Inf","Sys","Cat")}
    producers = {}
    for area in ("desktop","windows","android","transport"):
        run = report["runs"][area]
        producers[area] = dict(revision=run["revision"], workflow=run["workflow_sha256"],
                               files={p:v for p,v in run["files"].items() if not p.endswith(".json")})
    return canonical(dict(version=report["version"], revision=report["revision"], producers=producers,
        release_qualified=False, operations=report["operations"], source_only=report["support"],
        standard=standard, native=dict(shared=standard, unsigned_driver=driver,
                                       driver_version=windows["driverVersion"]),
        lab_only=windows["fixtures"], portal=measurements["portal"], fonts=windows["fonts"],
        jni=report["runs"]["android"]["jni"], linux=report["runs"]["transport"]["native_sha256"],
        native_udp=report["runs"]["transport"]["udp"]["files"]))


def run(root, *args):
    return subprocess.check_output(args, cwd=root, timeout=360)


def documents(base, declared=None):
    """Keep verbatim notices on the runner. Publish content hashes, never home paths."""
    base = base.resolve(strict=True)
    names = [p for p in base.iterdir()
             if re.match(r"^(licen[cs]es?|copying|notice|copyright|authors|ofl|patents|third.party.notices)([._ -]|$)", p.name, re.I)]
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


def package_url(row):
    family = {"go":"golang","runtime":"generic","installer":"generic"}.get(row["ecosystem"], row["ecosystem"])
    name = row["name"].replace(":", "/") if family=="maven" else row["name"]
    if family in ("cargo","npm"):
        name = name.lower()
    return f"pkg:{family}/{quote(name,safe='/')}@{quote(row['version'],safe='')}"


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
    origins = {}
    def add(family, name, version, evidence, declaration, base, license_file=None):
        key = f"{family}:{name}@{version}"
        if key in packages:
            require(packages[key]["integrity"] == evidence, "conflicting package integrity")
            return
        files = documents(base, license_file) if base and base.is_dir() else {}
        if family == "cargo" and base:
            if not files:
                origin = cargo_origin(base)
                if origin:
                    origins[key] = origin
            if declaration == "MPL-2.0":
                archive = base.parents[2]/"cache"/base.parent.name/(base.name+".crate")
                require(digest(archive.read_bytes()) == evidence, "covered source differs from Cargo lock")
                source_dir = temp/"covered-source"
                source_dir.mkdir(exist_ok=True)
                (source_dir/archive.name).write_bytes(archive.read_bytes())
            if name in ("ring", "aws-lc-rs", "aws-lc-sys"):
                for path in base.rglob("*"):
                    if (path.is_file() and not path.is_symlink() and path.resolve().is_relative_to(base)
                            and re.match(r"^(LICENSE|COPYING|NOTICE|PATENTS)([._-]|$)",path.name,re.I)
                            and 0 < path.stat().st_size <= 2**20):
                        files[path.relative_to(base).as_posix()] = path.read_bytes()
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
    supplement(packages, texts, origins, temp, os.environ.get("CARGO_NET_OFFLINE") == "true")
    store = temp/"notice-bodies"
    store.mkdir(mode=0o700, exist_ok=True)
    for value, data in texts.items():
        (store/value).write_bytes(data)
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


def delivery_targets(source, builds, texts):
    packages, targets = source["packages"], source["targets"]
    # Keep compiler notices separate from dependency declarations. A text hash
    # is not an archive checksum or proof of linkage.
    runtimes = {}
    go = Path(run("control", "go", "env", "GOROOT").decode().strip())
    for language, version, root, declaration, required in (
        ("rust","1.91.1",".","MIT OR Apache-2.0",{"LICENSE-MIT","LICENSE-APACHE"}),
        ("rust","1.92.0","desktop/src-tauri","MIT OR Apache-2.0",{"LICENSE-MIT","LICENSE-APACHE"}),
        ("go","1.27.5","control","BSD-3-Clause",{"LICENSE"}),
    ):
        base = go
        if language == "rust":
            base = Path(run(root, "rustc", "--print", "sysroot").decode().strip())/"share/doc/rust"
        docs = documents(base)
        if language == "rust":
            commit = rust_terms(docs,version,run(root, "rustc", "-vV").decode())
        else:
            require(run("control","go","env","GOVERSION").decode().strip()=="go"+version, "Go version drift")
        require(required <= docs.keys(), "missing runtime terms for "+language)
        key = f"runtime:{language}@{version}"
        runtimes[root] = key
        texts.update({digest(body):body for body in docs.values()})
        packages[key] = dict(name=language,version=version,ecosystem="runtime",
                             declaration=declaration,integrity=None,
                             texts={name:digest(data) for name,data in docs.items()})
        if language == "rust":
            packages[key]["repository_revision"] = commit

    def rust_set(target):
        root = target.split("#",1)[0]
        return set(targets[target]) | {runtimes.get(root, runtimes["."])}

    lock = json.loads(Path("desktop/package-lock.json").read_bytes())["packages"]
    ui = {"npm:"+path.split("node_modules/")[-1]+"@"+row["version"]
          for path,row in lock.items() if path and not row.get("dev")}
    require(ui and ui <= set(targets["web+desktop#npm-lock"]), "web production package gap")
    service = rust_set("windows/service#x86_64-pc-windows-msvc")
    standard = service | ui | rust_set("desktop/src-tauri#x86_64-pc-windows-msvc")
    standard.update(installer_inputs(packages,texts))
    jni = rust_set("android/native#aarch64-linux-android") | rust_set("android/native#x86_64-linux-android")
    profiles = {"windows":service, "standard":standard, "native":standard, "portal":ui,
                "linux/routerx-relay":rust_set(".#x86_64-unknown-linux-gnu"),
                "native-udp":rust_set("transports/dtls#x86_64-unknown-linux-gnu")}
    for variant in ("debug","release"):
        profiles["android/"+variant] = jni | set(targets["android#"+variant])
    for role, build in builds.items():
        modules = {"go:"+item["Path"]+"@"+item["Version"] for item in build["Dependencies"]}
        require(modules <= set(targets["control#modules"]), "Go delivery module gap")
        profiles["linux/"+role] = modules | {runtimes["control"]} | (ui if role=="routerx-platform" else set())
    for name, keys in profiles.items():
        targets["delivery/"+name] = sorted(keys)


def build_records(report, measurements, out, builds):
    source = json.loads((Path(os.environ["RUNNER_TEMP"])/"dependencies.json").read_bytes())
    packages = source["packages"]
    report["support"] = {name:digest(Path(name).read_bytes()) for name in SUPPORT}
    # Tool metadata is a review input, never a grant to redistribute SDK files.
    for name in ("driver", "desktop"):
        workflow = Path(".github/workflows/"+name+".yml").read_text()
        versions = re.findall(r"nuget install Microsoft\.Windows\.WDK\.x64 -Version ([0-9.]+)", workflow)
        require(versions == ["10.0.26100.6584"], "different WDK inputs")
    wdk = "nuget:Microsoft.Windows.WDK.x64@10.0.26100.6584"
    packages[wdk] = dict(name="Microsoft.Windows.WDK.x64",version="10.0.26100.6584",
                         ecosystem="nuget",integrity=None,declaration=None,texts={})
    source["targets"]["driver#build-tool"] = [wdk]
    android = measurements["android"]
    temp = Path(os.environ["RUNNER_TEMP"])
    texts = {value:(temp/"notice-bodies"/value).read_bytes()
             for row in packages.values() for value in row["texts"].values()}
    maven = maven_evidence.resolve(android, texts)
    for key, row in maven.items():
        name, version = key.rsplit(":", 1)
        packages["maven:"+name+"@"+version] = dict(
            name=name, version=version, ecosystem="maven", integrity=row["pom"],
            pom_source=row["origin"], matched_archives=row["matched"],
            parent=row.get("parent"),
            embedded=row["embedded"], source_archive=row["source_archive"],
            declaration="; ".join(row["declarations"]) or None,
            texts={str(i): value for i, value in enumerate(row["notices"])})
    for variant, nodes in android["variants"].items():
        source["targets"]["android#"+variant] = sorted(
            "maven:"+key.rsplit(":", 1)[0]+"@"+key.rsplit(":", 1)[1] for key in nodes if key != ":app")
    npm_supplements(packages, texts, json.loads(Path("desktop/package-lock.json").read_bytes())["packages"])
    delivery_targets(source, builds, texts)
    standard_terms(packages, texts)
    win = measurements["desktop"]
    families = {name: source["fonts"][value] for name, value in win["fonts"].items()}
    require(set(families.values()) == WINDOWS_FONTS, "unmapped packaged fonts")
    source["bundled_fonts"] = families
    portal_fonts = {name:source["fonts"][value] for name,value in measurements["portal"].items()
                    if name.endswith(".woff2")}
    require(set(portal_fonts.values()) == PORTAL_FONTS, "unmapped portal fonts")
    source["portal_fonts"] = portal_fonts
    lines = ["RouterX engineering notice index — redistribution on hold",
             "Review the exact upstream texts and package scope before use.",
             "Resolved and optional build inputs do not establish inclusion in a shipped binary.", ""]
    scopes = {key:[] for key in packages}
    for target, keys in sorted(source["targets"].items()):
        for key in keys:
            scopes[key].append(target)
    counts = Counter()
    components = []
    for key, row in sorted(packages.items()):
        row["commercial"] = assess(row)
        row["actions"] = review(row["declaration"], row["texts"])
        counts.update(row["actions"])
        row["purl"] = package_url(row)
        row["scopes"] = scopes[key]
        require(scopes[key], "unscoped package")
        lines.extend([row["purl"], ", ".join(scopes[key]), row["declaration"] or "Undeclared", *row["actions"]])
        lines.extend([*row["commercial"]["obligations"], *row["commercial"]["holds"]])
        lines.extend(f"{sha}  {name}" for name, sha in sorted(row["texts"].items()))
        lines.append("")
        component = {"type":"library", "name":row["name"], "version":row["version"],
                     "bom-ref":key, "purl":row["purl"]}
        if row["declaration"]:
            component["licenses"] = [{"license":{"name":row["declaration"]}}]
        if row["integrity"]:
            if row["ecosystem"] == "cargo":
                component["hashes"] = [{"alg":"SHA-256","content":row["integrity"]}]
            else:
                # The POM digest is not the package digest.
                field = "pom-sha256" if row["ecosystem"] == "maven" else "input-integrity"
                component["properties"] = [{"name":"routerx:"+field,"value":row["integrity"]}]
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
    source["drafts"] = materialize(temp/"notice-sets", packages, source["targets"], texts)
    for scope, draft in source["drafts"].items():
        if scope.startswith("delivery/"):
            require(not draft["missing"] and all(packages[k]["commercial"]["proposed"]
                    for k in source["targets"][scope]), "delivery notice gap: "+scope)
    for family in sorted({p["ecosystem"] for p in packages.values()}):
        group = [p for p in packages.values() if p["ecosystem"] == family]
        print("Review",family,len(group),"missing texts",sum(not p["texts"] for p in group),
              "unknown terms",sum(not p["commercial"]["proposed"] for p in group))
        for p in group:
            if not p["texts"] or not p["commercial"]["proposed"]:
                print("Review gap",p["purl"])
    provenance = dict(revision=report["revision"], repository=os.environ["GITHUB_REPOSITORY"],
                      inputs={key: value for key, value in report["runs"].items()},
                      operations=report["operations"], release_qualified=False)
    files = {"source-inputs.cdx.json":canonical(sbom), "redistribution.json":canonical(source),
             "candidate.json":candidate(report, measurements),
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
