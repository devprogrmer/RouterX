"""Independent reader. Do not import the generating inventory or run any payload."""
from hashlib import sha256
from http.client import HTTPSConnection
from io import BytesIO
import json
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tomllib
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


def compare_candidate(kit, report, binary):
    doc = json.loads(kit["candidate.json"])
    win = json.loads(kit["windows-inputs.json"])
    expected = {"Installer","App","Service","Uninstaller"}
    check(doc["release_qualified"] is False and doc["revision"]==report["revision"]
          and doc["version"]==report["version"] and doc["operations"]==report["operations"]
          and doc["source_only"]==report["support"], "candidate identity")
    check(set(doc["standard"])==expected and doc["native"]["shared"]==doc["standard"]
          and set(doc["native"]["unsigned_driver"])=={"Inf","Sys","Cat"}
          and (doc["standard"] | doc["native"]["unsigned_driver"]) == win["files"]
          and doc["native"]["driver_version"]==win["driverVersion"]
          and doc["fonts"]==win["fonts"] and doc["lab_only"]==win["fixtures"], "profile substitution")
    check(doc["portal"]==json.loads(kit["portal-inputs.json"])["files"]
          and doc["native_udp"]==report["runs"]["transport"]["udp"]["files"]
          and doc["linux"]==report["runs"]["transport"]["native_sha256"]
          and doc["jni"]==report["runs"]["android"]["jni"], "asset drift")
    check(set(doc["producers"])=={"desktop","windows","android","transport"}, "missing producer")
    for name, producer in doc["producers"].items():
        origin = report["runs"][name]
        check(producer["revision"]==origin["revision"] and producer["workflow"]==origin["workflow_sha256"]
              and producer["files"]=={k:v for k,v in origin["files"].items() if not k.endswith(".json")},
              "candidate source mismatch")
    for name, value in doc["source_only"].items():
        check(name == Path(name).as_posix() and name.startswith(("desktop/","windows/driver/","control/internal/platform/","deploy/"))
              and not Path(name).is_absolute() and ".." not in Path(name).parts
              and Path(name).resolve().is_relative_to(Path.cwd())
              and digest(Path(name).read_bytes())==binary["source/"+name]==value, "helper drift")
    for name in ("candidate.json","redistribution.json","source-inputs.cdx.json","provenance.json"):
        obj = json.loads(kit[name])
        check((json.dumps(obj,sort_keys=True,separators=(",",":"))+"\n").encode()==kit[name],
              "noncanonical evidence")


def maven_coverage(android, packages):
    # A platform dependency may have a POM but no runtime archive.
    expected = {}
    for nodes in android["variants"].values():
        for coordinate, node in nodes.items():
            if coordinate != ":app":
                expected.setdefault(coordinate, set()).update(node["artifacts"].values())
    check(expected.keys() == android["licenses"].keys(), "Maven license coverage mismatch")
    for key, row in packages.items():
        if row["ecosystem"] != "maven":
            continue
        coordinate = row["name"] + ":" + row["version"]
        check(key == "maven:" + row["name"] + "@" + row["version"]
              and coordinate in expected and re.fullmatch("[a-f0-9]{64}", row["integrity"]),
              "Maven provenance mismatch")
        matched = row["matched_archives"]
        check(isinstance(matched, list) and len(matched) == len(set(matched))
              and set(matched) == expected.pop(coordinate), "Maven archive coverage mismatch")
    check(not expected, "missing Maven package")


def check_drafts(review):
    packages = review["packages"]
    check(review["drafts"].keys() == review["targets"].keys(), "missing target draft")
    lengths = {}
    for scope, keys in review["targets"].items():
        draft = review["drafts"][scope]
        check(re.fullmatch("[a-f0-9]{64}",draft["sha256"]) and keys == sorted(set(keys)),
              "invalid draft manifest")
        expected = []
        missing = []
        position = len(("RouterX | "+scope+" | E07 review required\n").encode())
        for key in keys:
            row = packages[key]
            if not row["texts"] and row["ecosystem"] != "nuget":
                missing.append(key)
            position += len(("\n"+key+"\n"+(row["declaration"] or "Review required")+"\n").encode())
            if "covered_source" in row:
                position += len(("Covered source: "+row["covered_source"]+"\n").encode())
            for name, value in sorted(row["texts"].items()):
                position += len(name.encode())+2
                check(len(expected)<len(draft["entries"]), "omitted notice")
                length = draft["entries"][len(expected)][4]
                check(re.fullmatch("[a-f0-9]{64}",value) and type(length) is int
                      and 0 < length <= 2**20 and lengths.setdefault(value,length)==length,
                      "notice body mismatch")
                expected.append([key,name,value,position,length])
                position += length + 1
        check(draft["entries"] == expected and draft["size"] == position
              and draft["missing"] == missing, "draft coverage mismatch")


def private_readback(review, directory):
    check_drafts(review)
    for scope, draft in review["drafts"].items():
        body = (directory/"notice-sets"/(digest(scope.encode())+".txt")).read_bytes()
        check(digest(body)==draft["sha256"] and len(body)==draft["size"], "draft digest mismatch")
        for key, name, value, offset, length in draft["entries"]:
            check(digest(body[offset:offset+length])==value, "draft text mismatch")
        if scope.startswith("delivery/"):
            data = (directory/"notice-sets"/(digest(scope.encode())+".zip")).read_bytes()
            check(digest(data)==draft["bundle_sha256"], "private bundle digest mismatch")
            files = {"THIRD-PARTY-NOTICES.txt":draft["sha256"]}
            for key in review["targets"][scope]:
                row = review["packages"][key]
                if "covered_source" in row:
                    files["source/"+row["name"]+"-"+row["version"]+".crate"] = row["integrity"]
            with zipfile.ZipFile(BytesIO(data)) as archive:
                check(sorted(archive.namelist()) == sorted(files) and
                      all(digest(archive.read(k))==v for k,v in files.items()), "private bundle content mismatch")
    for row in review["packages"].values():
        if "covered_source" in row:
            archive = directory/"covered-source"/(row["name"]+"-"+row["version"]+".crate")
            check(digest(archive.read_bytes())==row["integrity"], "MPL archive drift")
    print("Private notice readback passed",len(review["drafts"]),"drafts")


def delivery_coverage(kit, review):
    binary = json.loads(kit["binary.cdx.json"])
    edges = {row["ref"]:row["dependsOn"] for row in binary["dependencies"]}
    scopes = review["targets"]
    expected = {}
    npm = json.loads(Path("desktop/package-lock.json").read_bytes())["packages"]
    ui = {"npm:"+path.split("node_modules/")[-1]+"@"+p["version"] for path,p in npm.items()
          if path and not p.get("dev")}
    rust = {"runtime:rust@1.91.1"}
    expected["portal"] = ui
    expected["windows"] = rust | set(scopes["windows/service#x86_64-pc-windows-msvc"])
    expected["standard"] = expected["windows"] | set(scopes["desktop/src-tauri#x86_64-pc-windows-msvc"]) | ui
    expected["standard"].add("runtime:rust@1.92.0")
    expected["standard"].update({"installer:nsis@3.13","installer:nsis-tauri-utils@0.6.1"})
    expected["native"] = expected["standard"]
    expected["native-udp"] = rust | set(scopes["transports/dtls#x86_64-unknown-linux-gnu"])
    expected["linux/routerx-relay"] = rust | set(scopes[".#x86_64-unknown-linux-gnu"])
    for variant, nodes in json.loads(kit["android-inputs.json"])["variants"].items():
        modules = {"maven:"+"@".join(key.rsplit(":",1)) for key in nodes if key != ":app"}
        expected["android/"+variant] = (modules | rust | set(scopes["android/native#aarch64-linux-android"])
                                       | set(scopes["android/native#x86_64-linux-android"]))
    for role in ("control","install","link","node-agent","platform"):
        ref = "linux/routerx-"+role
        expected[ref] = {"go:"+key[3:] for key in edges[ref] if key.startswith("go/")} | {"runtime:go@1.27.5"}
        if role=="platform":
            expected[ref] |= ui
    actual = {k.removeprefix("delivery/"):set(v) for k,v in scopes.items() if k.startswith("delivery/")}
    check(actual == expected, "delivery scope mismatch")
    seen = set()
    for item in binary["components"]:
        ref = item["bom-ref"]
        props = {p["name"]:p["value"] for p in item.get("properties",[])}
        group = ref.split("/")[0]
        profile = {"payload":"standard","desktop":"standard","fonts":"standard","driver":"native",
                   "native":"native","portal":"portal","windows":"windows","native-udp":"native-udp"}.get(group)
        if group=="android":
            profile = "android/release" if ref.endswith(".aab") else "android/debug"
        if ref.startswith("linux/routerx-"):
            profile = ref
        if profile:
            seen.add(profile)
            scope = "delivery/"+profile
            draft = review["drafts"][scope]
            check(props.get("routerx:notice-scope")==scope and props.get("routerx:notice-sha256")==draft["sha256"]
                  and props.get("routerx:notice-bundle")==draft["bundle_sha256"]
                  and not draft["missing"], "package notice mismatch")
    check(seen==expected.keys(), "missing delivery package")
    print("Delivery bindings passed",len(seen),"profiles")


def check_choices(row, terms):
    decision = row["commercial"]
    selected = decision["proposed"]
    check(len(selected)==len(set(selected)) and all(term in terms for term in selected)
          and decision["obligations"]==[terms[term] for term in selected], "license obligation mismatch")
    if not selected:
        check(decision["status"]=="hold" and not any(s.startswith("delivery/") for s in row["scopes"]),
              "unknown terms in delivery")
        return
    declaration = row["declaration"]
    if declaration in ("The Apache Software License, Version 2.0", "The Apache License, Version 2.0"):
        declaration = "Apache-2.0"
    if row["ecosystem"] == "cargo":
        declaration = re.sub(r"\s*/\s*", " OR ", declaration)
    # Independent check for each mandatory conjunct of the observed declarations.
    # No arbitrary expression evaluation or general SPDX parser.
    options = []
    for clause in declaration.split(" AND "):
        if clause.startswith("(") and clause.endswith(")"):
            clause = clause[1:-1]
        check("(" not in clause and ")" not in clause, "unsupported license nesting")
        options.append(set(clause.split(" OR ")))
    check(all(group.intersection(selected) for group in options)
          and set(selected) <= set.union(*options), "license selection mismatch")


def check_locks(review):
    packages, targets = review["packages"], review["targets"]
    for root in (".","desktop/src-tauri","android/native","windows/service","transports/dtls"):
        lock = tomllib.loads((Path(root)/"Cargo.lock").read_text())
        sums = {"cargo:"+item["name"]+"@"+item["version"]:item["checksum"]
                for item in lock["package"] if "source" in item}
        check(sorted(sums)==targets[root+"#cargo-lock"] and
              all(packages[k]["integrity"]==v for k,v in sums.items()), "Cargo evidence drift")
    npm = json.loads(Path("desktop/package-lock.json").read_bytes())["packages"]
    keys = set()
    for path, item in npm.items():
        if not path:
            continue
        key = "npm:"+path.split("node_modules/")[-1]+"@"+item["version"]
        keys.add(key)
        expected = item.get("integrity")
        if item.get("inBundle"):
            parent = path.rsplit("/node_modules/",1)[0]
            expected = "bundled in "+parent+" "+npm[parent]["integrity"]
        check(packages[key]["integrity"]==expected and packages[key]["declaration"]==item.get("license"),
              "npm input drift")
    check(sorted(keys)==targets["web+desktop#npm-lock"], "npm closure mismatch")


def check_identical_archives(row, source):
    # A published metadata-only JAR may be byte-identical across classifiers.
    # Never infer a runtime match from a sources URL. Read both origins again.
    check((row["name"],row["version"],source["sha256"]) ==
          ("androidx.lifecycle:lifecycle-common-java8","2.8.7",
           "c6deada2fac53b8ea6523dbda77597b128006674616f140f04df23264c6d1aa3"),
          "wrong Maven source archive")
    prefix = "/dl/android/maven2/androidx/lifecycle/lifecycle-common-java8/2.8.7/lifecycle-common-java8-2.8.7"
    bodies = []
    for suffix in (".jar","-sources.jar"):
        client = HTTPSConnection("dl.google.com",timeout=20)
        try:
            client.request("GET",prefix+suffix)
            response = client.getresponse()
            body = response.read(2**20)
            check(response.status==200 and digest(body)==source["sha256"], "classifier readback mismatch")
            bodies.append(body)
        finally:
            client.close()
    check(bodies[0]==bodies[1], "different classifier bytes")
    with zipfile.ZipFile(BytesIO(bodies[0])) as archive:
        check(all(name.startswith("META-INF/") and not name.lower().endswith(
            (".class",".java",".kt",".dex",".so",".jar")) for name in archive.namelist()),
            "unexpected content in identical JARs")
        print("Identical Maven classifiers independently confirmed",row["name"],len(archive.namelist()),"entries")


def check_attribution(row, original):
    source = row["source_archive"]
    embedded = set(row["embedded"])
    check(set(original["notices"]) <= embedded, "lost Gradle notice")
    expected = set(embedded)
    if source is not None:
        group, artifact = row["name"].split(":")
        version = row["version"]
        base = ("https://dl.google.com/dl/android/maven2/" if group.startswith("androidx.")
                else "https://repo.maven.apache.org/maven2/")
        check(source["url"] == base+group.replace(".","/")+f"/{artifact}/{version}/{artifact}-{version}-sources.jar"
              and re.fullmatch("[a-f0-9]{64}", source["sha256"]), "wrong Maven source archive")
        if source["sha256"] in row["matched_archives"]:
            check_identical_archives(row, source)
        expected.update(source["notices"])
    check({v for k,v in row["texts"].items() if k.isdigit()} == expected,
          "Maven attribution coverage mismatch")


def notice_coverage(kit, report):
    review = json.loads(kit["redistribution.json"])
    android = json.loads(kit["android-inputs.json"])
    packages = review["packages"]
    maven_coverage(android, packages)
    check_drafts(review)
    delivery_coverage(kit, review)
    check_locks(review)
    terms = json.loads(Path("tools/notice_terms.json").read_bytes())
    check(review["approved"] is False and report["redistribution"]["approved"] is False
          and len(packages)==report["redistribution"]["total"], "unapproved clearance or incomplete index")
    source = json.loads(kit["source-inputs.cdx.json"])
    components = {item["bom-ref"]:item for item in source["components"]}
    check(components.keys()==packages.keys() | review["targets"].keys(), "SBOM coverage mismatch")
    index = set(kit["THIRD-PARTY-NOTICES.txt"].decode().splitlines())
    for key, row in packages.items():
        decision = row["commercial"]
        if row["ecosystem"] == "maven":
            check_attribution(row,android["licenses"][row["name"]+":"+row["version"]])
        check_choices(row, terms)
        check(components[key].get("licenses",[])==([{"license":{"name":row["declaration"]}}]
              if row["declaration"] else []), "source declaration mismatch")
        check(decision["authorized"] is False
              and decision["status"] == ("hold" if decision["holds"] else "conditional")
              and (decision["holds"] or (decision["proposed"] and row["texts"]))
              and len(decision["proposed"]) == len(decision["obligations"])
              and all(item in index for item in decision["obligations"]+decision["holds"]),
              "commercial disposition mismatch")
        if row["ecosystem"]=="cargo" and row["declaration"]=="MPL-2.0":
            name, version = row["name"], row["version"]
            check(row["covered_source"]==f"https://static.crates.io/crates/{name}/{name}-{version}.crate"
                  and decision["status"]=="hold", "covered source missing")
        if row.get("project_terms"):
            owner = packages[row["project_terms"]]
            check(owner["version"]==row["version"] and owner["declaration"]==row["declaration"]
                  and set(owner["texts"].values()) <= set(row["texts"].values())
                  and decision["status"]=="hold", "project attribution mismatch")
        check(row["purl"]==components[key]["purl"] and row["purl"] in index and row["actions"]
              and all(value+"  "+name in index for name,value in row["texts"].items()), "notice mismatch")
        check(row["scopes"]==sorted(name for name,keys in review["targets"].items() if key in keys),
              "scope mismatch")
    for name in ("windows-inputs.json","portal-inputs.json"):
        measured = json.loads(kit[name])
        fonts = measured["fonts"] if "fonts" in measured else {
            k:v for k,v in measured["files"].items() if k.endswith(".woff2")}
        latin = "manrope" if name == "windows-inputs.json" else "space-grotesk"
        check({review["fonts"][v] for v in fonts.values()} ==
              {f"@fontsource-variable/{latin}","@fontsource-variable/vazirmatn"}, "font attribution gap")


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
    notice_coverage(kit,report)
    graph(kit["source-inputs.cdx.json"])
    binary = graph(kit["binary.cdx.json"])
    compare_candidate(kit,report,binary)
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
                description = subprocess.check_output(["7z","l","-slt",str(target)],timeout=45)
                check(b"Type = Nsis" in description and b"Method = LZMA" in description,
                      "unreviewed installer compression")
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
                udp = record["udp"]
                check(udp["workflow_sha256"]==digest(Path(".github/workflows/udp-dependencies.yml").read_bytes()),
                      "UDP workflow mismatch")
                extra = download(udp["artifact"],run_id,run["head_sha"],udp["digest"])
                same_files(extra,udp["files"])
                for member in ("revision","SHA256SUMS"):
                    check(binary["native-udp/"+member]==digest(extra[member]), "UDP metadata mismatch")
                check(extra["revision"]==(run["head_sha"]+"\n").encode()
                      and checksums(extra["SHA256SUMS"])=={k:digest(extra[k]) for k in ("revision","routerx-dtls-relay")}
                      and binary["native-udp/routerx-dtls-relay"]==digest(extra["routerx-dtls-relay"]),
                      "UDP payload mismatch")
                counts += 1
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
                            check(binary["linux/"+member]==sums["linux/"+member], "Linux component mismatch")
            counts += 1
    for name,value in report["operations"].items():
        check(digest(kit["operations/"+name])==value==binary["operations/"+name], "operations mismatch")
    print("Independent verification passed", len(listing), "kit files and", counts, "packages", revision)


if __name__ == "__main__":
    verify()
