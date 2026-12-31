"""Inventory only. No signing, package execution, artifact extraction or releases."""
import binary_inventory
from artifact_trace import producer, current_asset, inputs, unique, hashes, udp_package
from redistribution import build_records
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import subprocess as sp
import tarfile
import time
import tomllib
import zipfile
from package_evidence import check_route_accessibility, check_tcp_open, UI_FILES, screenshot_headers, windows_declarations, check_windows_tree, check_costs, check_native, check_pe, check_mobile, check_job, check_mobile_pair, check_archive_paths

if os.getenv("RUNNER_ENVIRONMENT") != "github-hosted" or os.getenv("GITHUB_REF") != "refs/heads/main":
    raise SystemExit("Standard hosted main workflow required")
repo = os.environ["GITHUB_REPOSITORY"]
head = os.environ["GITHUB_SHA"]
out = Path("evidence")
out.mkdir()
report = dict(version="0.0.1-rc.1", revision=head, release_qualified=False,
              limitations=["Unsigned engineering bundles", "Field validation incomplete",
                           "Driver compiled without loading", "Independent component builds"],
              runs={})
sums = []
linux_builds = {}
measurements = {}
core = ["Cargo.*", "rust-toolchain.toml", "src"]
targets = {
    "desktop": (core + ["desktop", "windows/service", "windows/driver", "lab/pki.sh", "control", "tools/confirm-frame.ps1"], "desktop-engineering-nsis", {".exe", ".json"}),
    "windows": (core + ["windows/service", "lab/pki.sh"], "windows-service-engineering", {".exe"}),
    "android": (core + ["android","lab/pki.sh","control","web","desktop/package*.json","desktop/tsconfig.json","desktop/public/mark.svg"], "android-engineering", {".apk", ".aab", ".json"}),
    "transport": (core + ["examples/paid_flow.rs","control","lab","web","deploy","ops/stage_native.py","tests","api","transports/dtls",".github/workflows/udp-dependencies.yml","desktop/package*.json",
                           "desktop/tsconfig.json","desktop/public/mark.svg"], "linux-x86_64-engineering-", {".gz"}),
    "driver": (["windows/driver","windows/service/native"], None, None),
    "monitoring": (["monitoring","deploy/alerts.yml","deploy/link-alerts.yml","lab/pki.sh","control/internal/platform/monitor.go"], None, None),
    "benchmark": (core + ["examples/packet_bench.rs","tools/compare_frames.py","tools/test_compare_frames.py",
                          "tools/v05_echo.rs","tools/v05_relay.py","control/cmd/labgrant","control/internal/catalog",
                          "control/go.mod","control/go.sum","lab/pki.sh"], "frame-cost", {".json"}),
    "assurance": (["**/Cargo.lock","Cargo.lock","**/Cargo.toml","Cargo.toml","**/package-lock.json","**/package.json","control/go.*","control","src","desktop","web","android","windows","lab","examples","deploy","tests","api","monitoring"], "source-sbom", {".json"}),
}

def require(condition,reason):
    if not condition:
        raise ValueError(reason)

def api(route):
    return sp.check_output(["gh","api","repos/"+repo+"/actions/"+route],timeout=90,stderr=sp.DEVNULL)

def digest(data):
    return hashlib.sha256(data).hexdigest()

def payload(name,data,component,entry,sha):
    if name.endswith(".tar.gz"):
        with tarfile.open(fileobj=io.BytesIO(data),mode="r:gz") as archive:
            inner={}
            total=0
            for item in archive:
                if item.isdir() and item.name in (".","./"):
                    continue
                file=item.name.removeprefix("./")
                require(item.isfile() and "/" not in file and file not in inner and
                        0 < item.size <= 128*1024**2,"unsafe native archive")
                total+=item.size
                require(len(inner)<8 and total<=256*1024**2,"oversized native archive")
                inner[file]=archive.extractfile(item).read()
            entry["native_sha256"]=check_native(inner,sha)
            entry["tcp_open_marker"]=True
            linux_builds.update(binary_inventory.read_roles(inner,sha))
            # The next hosted step tests the packaged staging command with
            # this exact verified archive. Keep inputs outside the upload.
            temp=Path(os.environ["RUNNER_TEMP"])
            (temp/"rx-native.tar.gz").write_bytes(data)
            (temp/"rx-native.sums").write_bytes(inner["SHA256SUMS"])
            for k,value in entry["native_sha256"].items():
                sums.append(value+"  linux/"+k)
    elif name.endswith(".exe"):
        entry["pe_machine"]=check_pe(data, component=="desktop")
        if component=="windows":
            check_tcp_open(data)
            entry["tcp_open_marker"]=True
    elif component=="benchmark":
        require(len(data)<1024*1024,"oversized cost report")
        entry["cost_summary"]=check_costs(json.loads(data),sha)
        (out/"frame-cost.json").write_bytes(data)
    elif name=="windows.cdx.json" and component=="assurance":
        require(len(data)<4*1024**2,"oversized desktop dependency report")
        target = "x86_64-pc-windows-msvc"
        tree = sp.check_output(["cargo","tree","--locked","--target",target,"--edges","normal,build",
                                "--prefix","none","--format","{p}"],cwd="desktop/src-tauri",text=True,timeout=120)
        locked = tomllib.loads(Path("desktop/src-tauri/Cargo.lock").read_text())["package"]
        entry["target"] = target
        entry["active_dependencies"] = check_windows_tree(json.loads(data),locked,tree)
        resolved = json.loads(sp.check_output(["cargo","metadata","--format-version","1","--locked",
                                                "--filter-platform",target],cwd="desktop/src-tauri",timeout=120))
        licenses = windows_declarations(json.loads(data),locked,resolved)
        require(len(licenses["packages"])==entry["active_dependencies"],"license coverage mismatch")
        filename = "windows-licenses.json"
        content = (json.dumps(licenses,indent=2)+"\n").encode()
        (out/filename).write_bytes(content)
        entry["license_evidence"] = dict(sha256=digest(content),counts=licenses["counts"],reviewed=False)
        sums.append(digest(content)+"  "+filename)
        report["limitations"].append("Windows Cargo declarations require independent license review")
        print("Windows license declarations",licenses["counts"])
        (out/name).write_bytes(data)
        print(entry["active_dependencies"],"independently resolved Windows dependencies")
    elif name in ("windows-inputs.json", "android-inputs.json"):
        measurements[component] = inputs(name,data,sha,report["version"])
        (out/name).write_bytes(data)
    elif component == "android" and name == "route-accessibility.json":
        entry["route_accessibility"] = check_route_accessibility(data)
        (out/name).write_bytes(data)
    elif name.endswith(".json"):
        require(json.loads(data)["components"],"missing component inventory")
        (out/name).write_bytes(data)
    else:
        extension = name.rsplit(".",1)[-1]
        entry.setdefault("jni",{})[name]=check_mobile(extension,data)
        entry.setdefault("phone_identity",{})[extension] = {
            "keystore_markers": True,
            "personal_setup_markers": True,
            "dex_checksums": True,
            "jni_signing_bridge": True,
            "debug_policy_marker": extension == "apk",
        }

# A component scan can start on the same push. Wait for its actual terminal
# state, never select an older successful run as a fallback. Bound the total
# wait across all components so the workflow can still produce diagnostics.
deadline = time.monotonic() + 27*60
for component,(paths,artifact,extensions) in targets.items():
    wf=component+".yml"
    runs=json.loads(api("workflows/"+wf+"/runs?branch=main&per_page=30"))["workflow_runs"]
    run=next(r for r in runs if r["event"] in ("push","workflow_dispatch") and r["head_repository"]["full_name"]==repo)
    while run["status"] in {"queued","in_progress","waiting","pending","requested"} and time.monotonic()<deadline:
        print("Awaiting",component,run["id"],run["status"],flush=True)
        time.sleep(10)
        run=json.loads(api("runs/"+str(run["id"])))
    sha=run["head_sha"]
    require(run["status"]=="completed" and (run["conclusion"]=="success" or
            component=="assurance" and run["conclusion"]=="failure"),"unqualified latest run "+component)
    sp.run(["git","merge-base","--is-ancestor",sha,head],check=True)
    sp.run(["git","diff","--quiet",sha,head,"--",".github/workflows/"+wf,*paths],check=True)
    entry=dict(url=run["html_url"],revision=sha,result=run["conclusion"],attempt=run["run_attempt"])
    report["runs"][component]=entry
    jobs=json.loads(api(f'runs/{run["id"]}/attempts/{entry["attempt"]}/jobs'))
    job=producer(component,run,jobs)
    entry.update(run_id=run["id"],job_id=job["id"],workflow=run["path"],
                 workflow_sha256=digest(Path(".github/workflows",wf).read_bytes()))
    require(run["path"]==".github/workflows/"+wf, "workflow mismatch")
    entry.update(check_job(component,job,entry["result"]))
    if component=="assurance" and entry["result"]!="success":
        report["limitations"].append("Full source dependency advisory gate failed")
    print(component,run["id"],entry["result"],flush=True)
    if artifact is None:
        continue
    if component=="transport":
        artifact+=sha
    page=json.loads(api("runs/"+str(run["id"])+"/artifacts?per_page=100"))
    assets=page["artifacts"]
    require(len(assets)==page["total_count"],"truncated artifact listing")
    if component=="transport":
        portal=current_asset(run,job,assets,"portal-inputs")
        require(0<portal["size_in_bytes"]<=1024**2,"oversized portal metadata")
        raw=api(f'artifacts/{portal["id"]}/zip')
        require("sha256:"+digest(raw)==portal["digest"],"portal digest mismatch")
        with zipfile.ZipFile(io.BytesIO(raw)) as z:
            require(z.namelist()==["portal-inputs.json"] and z.infolist()[0].file_size<=1024**2,
                    "wrong portal record")
            data=z.read("portal-inputs.json")
        doc=json.loads(data,object_pairs_hook=unique)
        require(set(doc)=={"revision","files"} and doc["revision"]==sha and "index.html" in doc["files"],
                "wrong portal source")
        for path,value in doc["files"].items():
            require(str(PurePosixPath(path))==path and not path.startswith("/"),"unexpected portal path")
            for segment in PurePosixPath(path).parts:
                hashes({segment:value})
        measurements["portal"]=doc["files"]
        (out/"portal-inputs.json").write_bytes(data)
        entry["portal"]=dict(artifact=portal["id"],digest=portal["digest"],sha256=digest(data))
        udp, = [j for j in jobs["jobs"] if j["name"]=="native-udp / resolve"]
        for step in ("Check proposed dependency graph without exemptions",
                     "Check native datagrams with short-lived runner identities"):
            require([s["conclusion"] for s in udp["steps"] if s["name"]==step]==["success"],
                    "native UDP qualification missing")
        artifact_udp=current_asset(run,udp,assets,"native-udp-linux-x86_64-engineering-"+sha)
        require(0<artifact_udp["size_in_bytes"]<=128*1024**2,"oversized UDP archive")
        raw=api(f'artifacts/{artifact_udp["id"]}/zip')
        require("sha256:"+digest(raw)==artifact_udp["digest"],"UDP digest mismatch")
        with zipfile.ZipFile(io.BytesIO(raw)) as z:
            require(len(z.namelist())==3 and sum(i.file_size for i in z.infolist())<=128*1024**2,
                    "unexpected UDP package")
            files=udp_package({name:z.read(name) for name in z.namelist()},sha)
        entry["udp"]=dict(artifact=artifact_udp["id"],digest=artifact_udp["digest"],job_id=udp["id"],
                          workflow_sha256=digest(Path(".github/workflows/udp-dependencies.yml").read_bytes()),
                          files=files)
        sums.extend(value+"  native-udp/"+key for key,value in files.items())
    if component in UI_FILES:
        screen_name=UI_FILES[component][0]
        screen_job=(next(j for j in jobs["jobs"] if j["name"]=="screens")
                    if component=="android" else job)
        screen=current_asset(run,screen_job,assets,screen_name)
        require(0<screen["size_in_bytes"]<=64*1024**2,"oversized UI archive")
        capture=api("artifacts/"+str(screen["id"])+"/zip")
        require("sha256:"+digest(capture)==screen["digest"],"UI artifact hash mismatch")
        headers=screenshot_headers(component,capture)
        entry["screenshots"]=dict(artifact=screen["id"],digest=screen["digest"],
                                  expires_at=screen["expires_at"],headers=headers)
        print(component,len(headers),"verified screenshot headers")
    asset=current_asset(run,job,assets,artifact)
    require(asset["size_in_bytes"]<=256*1024**2,"oversized artifact")
    blob=api("artifacts/"+str(asset["id"])+"/zip")
    require("sha256:"+digest(blob)==asset["digest"],"artifact hash mismatch")
    entry.update(artifact=asset["id"],digest=asset["digest"],expires_at=asset["expires_at"],files={})
    with zipfile.ZipFile(io.BytesIO(blob)) as z:
        check_archive_paths(component,report["version"],z.namelist())
        # check_archive_paths enforces the exact multiset, including both SBOMs.
        for item in z.infolist():
            file=PurePosixPath(item.filename)
            require(not file.is_absolute() and ".." not in file.parts and file.suffix in extensions
                    and item.file_size<256*1024**2 and item.filename.isprintable() and "\\" not in item.filename and ":" not in item.filename,"invalid artifact entry")
            data=z.read(item)
            payload(file.name,data,component,entry,sha)
            entry["files"][item.filename]=digest(data)
            sums.append(digest(data)+"  "+component+"/"+file.name)
            if component=="assurance" and file.name=="windows.cdx.json":
                sums.append(digest(data)+"  windows.cdx.json")
        require({PurePosixPath(i).suffix for i in entry["files"]}==extensions,"missing package")
    if component=="android":
        check_mobile_pair(entry["jni"])
        entry["matching_native_libraries"]=True
    if component=="desktop":
        exe, = [value for key,value in entry["files"].items() if key.endswith(".exe")]
        require(exe==measurements["desktop"]["files"]["Installer"],"unrelated NSIS payload")

# Package an explicit public file list. Never glob private controller inputs.
kit = {"ops/preflight.yml": "preflight.yml", "ops/compare_sessions.py": "compare_sessions.py",
       "ops/stage_native.py": "ops/stage_native.py",
       "ops/inventory.example.yml": "inventory.example.yml",
       "ops/OPERATIONS.md": "OPERATIONS.md",
       "control/internal/platform/002.sql": "deploy/002.sql"}
for path in ("monitoring/source.yaml", "monitoring/provider.yaml", "monitoring/routerx.json",
             "monitoring/stage-packages.sh", "deploy/bootstrap.sh", "deploy/administrator.sh",
             "deploy/reconcile.sh", "deploy/vault.sh", "deploy/reverse-indexes.sql",
             "monitoring/configure.yml", "monitoring/scrape.yml", "monitoring/scrape.json.j2",
             "monitoring/routerx-prometheus.service.j2", "deploy/native.yml", "deploy/enroll.yml", "deploy/alerts.yml",
             "deploy/link-alerts.yml", "deploy/README.md", "docs/PLATFORM.md",
             "docs/PROTOCOL.md", "docs/WINDOWS.md", "docs/ANDROID.md", "RELEASE_GATES.md"):
    kit[path] = path
report["operations"] = {}
for src, name in kit.items():
    path = Path(src)
    require(path.is_file() and not path.is_symlink(), "invalid operations input")
    content = path.read_bytes()
    target = out/"operations"/name
    target.parent.mkdir(exist_ok=True, parents=True)
    target.write_bytes(content)
    report["operations"][name] = digest(content)
    sums.append(digest(content)+"  operations/"+name)

extras=build_records(report,measurements,out,linux_builds)
sums.extend(digest((out/name).read_bytes())+"  "+name for name in extras)
sums.append(binary_inventory.save(report,linux_builds,out,measurements))
(out/"manifest.json").write_text(json.dumps(report,indent=2)+"\n")
(out/"SHA256SUMS").write_text("\n".join(sorted(sums))+"\n")
# Keep the kit verifiable by itself. SHA256SUMS also lists binaries and
# archives from the independent jobs that are not copied into this kit.
members = ["route-accessibility.json", "manifest.json", "SHA256SUMS", "binary.cdx.json", "windows.cdx.json", "windows-licenses.json", "frame-cost.json"]
members.extend("operations/"+name for name in kit.values())
members.extend(extras)
local = [digest((out/name).read_bytes())+"  "+name for name in sorted(members)]
(out/"KIT.SHA256").write_text("\n".join(local)+"\n")
with open(os.environ["GITHUB_STEP_SUMMARY"],"a") as summary:
    print("### Engineering evidence only\n\nRelease qualification remains blocked.\n",file=summary)
    print("| Component | Source | Job | Engineering download | Expiry (UTC) |",file=summary)
    print("|---|---|---|---|---|",file=summary)
    for name,item in report["runs"].items():
        download="—"
        if "artifact" in item:
            download=f"[{item['artifact']}]({item['url']}/artifacts/{item['artifact']})"
        print(f"| [{name}]({item['url']}) | {item['revision'][:10]} | {item['result']} | {download} | {item.get('expires_at','—')} |",file=summary)
    print("\nArchive hashes identify this build only. Use separate trusted release signatures.\n",file=summary)
    for warning in report["limitations"]:
        print(f"- {warning}",file=summary)

# Retain a directly reviewable record after the short-lived packages expire.
# These reports contain only public component identities and digests, never
# archive contents, application configurations or device certificates.
for filename in ("manifest.json", "SHA256SUMS", "KIT.SHA256"):
    print("Inventory record", filename, digest((out/filename).read_bytes()))
    for line in (out/filename).read_text().splitlines():
        print("Evidence", filename, line)
