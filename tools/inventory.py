"""Inventory only. No signing, package execution, artifact extraction or releases."""
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import subprocess as sp
import tarfile
import zipfile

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
core = ["Cargo.*", "rust-toolchain.toml", "src"]
targets = {
    "desktop": (core + ["desktop", "windows/service"], "desktop-engineering-nsis", {".exe"}),
    "windows": (core + ["windows/service", "lab/pki.sh"], "windows-service-engineering", {".exe"}),
    "android": (core + ["android", "lab/pki.sh"], "android-engineering", {".apk", ".aab"}),
    "transport": (core + ["control","lab","web","deploy","tests","api","desktop/package*.json",
                           "desktop/tsconfig.json","desktop/public/mark.svg"], "linux-x86_64-engineering-", {".gz"}),
    "driver": (["windows/driver","windows/service/native/wfp.cpp"], None, None),
    "benchmark": (core + ["examples/packet_bench.rs"], None, None),
    "assurance": (["**/Cargo.lock","Cargo.lock","**/package-lock.json","control/go.*"], "source-sbom", {".json"}),
}

def require(condition,reason):
    if not condition:
        raise ValueError(reason)

def api(route):
    return sp.check_output(["gh","api","repos/"+repo+"/actions/"+route],timeout=90,stderr=sp.DEVNULL)

def digest(data):
    return hashlib.sha256(data).hexdigest()

def payload(name,data):
    if name.endswith(".tar.gz"):
        with tarfile.open(fileobj=io.BytesIO(data),mode="r:gz") as archive:
            inner={}
            for item in archive:
                if item.isdir() and item.name in (".","./"):
                    continue
                file=item.name.removeprefix("./")
                require(item.isfile() and "/" not in file and file not in inner and
                        0 < item.size <= 128*1024**2,"unsafe native archive")
                inner[file]=archive.extractfile(item).read()
            roles={"routerx-"+r for r in ("control","node-agent","platform","install","link","relay")}
            require(set(inner)==roles|{"revision","SHA256SUMS"},"unexpected Linux contents")
            listed=set(inner["SHA256SUMS"].decode().splitlines())
            require(listed=={digest(inner[k])+"  "+k for k in roles|{"revision"}},"Linux manifest mismatch")
            require(inner["revision"].decode().strip()==sha,"Linux revision mismatch")
            for k in sorted(roles):
                require(inner[k][:4]==b"\x7fELF","invalid ELF header")
                sums.append(digest(inner[k])+"  linux/"+k)
    elif name.endswith(".exe"):
        require(data.startswith(b"MZ"),"invalid Windows image")
    elif name.endswith(".json"):
        require(json.loads(data)["components"],"missing component inventory")
    else:
        with zipfile.ZipFile(io.BytesIO(data)) as archive:
            for abi in ("arm64-v8a","x86_64"):
                prefix="base/" if name.endswith(".aab") else ""
                require(prefix+"lib/"+abi+"/librouterx_mobile.so" in archive.namelist(),"missing JNI library")

for component,(paths,artifact,extensions) in targets.items():
    wf=component+".yml"
    runs=json.loads(api("workflows/"+wf+"/runs?branch=main&per_page=30"))["workflow_runs"]
    run=next(r for r in runs if r["event"] in ("push","workflow_dispatch") and r["head_repository"]["full_name"]==repo)
    sha=run["head_sha"]
    require(run["status"]=="completed" and (run["conclusion"]=="success" or
            component=="assurance" and run["conclusion"]=="failure"),"unqualified latest run "+component)
    sp.run(["git","merge-base","--is-ancestor",sha,head],check=True)
    sp.run(["git","diff","--quiet",sha,head,"--",".github/workflows/"+wf,*paths],check=True)
    entry=dict(url=run["html_url"],revision=sha,result=run["conclusion"])
    report["runs"][component]=entry
    print(component,run["id"],entry["result"],flush=True)
    if artifact is None:
        continue
    if component=="transport":
        artifact+=sha
    assets=json.loads(api("runs/"+str(run["id"])+"/artifacts"))["artifacts"]
    asset,=[a for a in assets if not a["expired"] and a["name"]==artifact]
    require(asset["size_in_bytes"]<=256*1024**2,"oversized artifact")
    blob=api("artifacts/"+str(asset["id"])+"/zip")
    require("sha256:"+digest(blob)==asset["digest"],"artifact hash mismatch")
    entry.update(artifact=asset["id"],digest=asset["digest"],files={})
    with zipfile.ZipFile(io.BytesIO(blob)) as z:
        require(len(z.infolist())==len(extensions),"unexpected file count")
        for item in z.infolist():
            file=PurePosixPath(item.filename)
            require(not file.is_absolute() and ".." not in file.parts and file.suffix in extensions
                    and item.file_size<256*1024**2 and file.name.isprintable(),"invalid artifact entry")
            data=z.read(item)
            payload(file.name,data)
            entry["files"][item.filename]=digest(data)
            sums.append(digest(data)+"  "+component+"/"+file.name)
        require({PurePosixPath(i).suffix for i in entry["files"]}==extensions,"missing package")

(out/"manifest.json").write_text(json.dumps(report,indent=2)+"\n")
(out/"SHA256SUMS").write_text("\n".join(sorted(sums))+"\n")
with open(os.environ["GITHUB_STEP_SUMMARY"],"a") as summary:
    print("### Engineering evidence only\n\nRelease qualification remains blocked.\n",file=summary)
    for name,item in report["runs"].items():
        print(f"- [{name}]({item['url']}) {item['revision'][:10]} {item['result']}",file=summary)
