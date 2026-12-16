"""Read-only evidence for the packaged applications and embedded Go modules."""
from hashlib import sha256
from pathlib import Path
import json
import os
import subprocess as sp


MODULE = "github.com/devprogrmer/RouterX/control"
GO_ROLES = tuple("routerx-"+name for name in ("control","install","link","node-agent","platform"))


def verify_identity(data, role, revision, locked):
    if (role not in GO_ROLES or data["Command"] != MODULE+"/cmd/"+role or data["Module"] != MODULE
            or data["OS"] != "linux" or data["Arch"] != "amd64" or data["Compiler"] != "go1.27.5"
            or data["Revision"] not in ("", revision) or data["Modified"] not in ("", "true", "false")):
        raise ValueError("unexpected Go binary identity")
    seen = set()
    for module in data["Dependencies"]:
        name, version, checksum = module["Path"], module["Version"], module["Sum"]
        if (name in seen or not version or not name or (name,version) not in locked
                or (checksum and checksum != locked[name,version])):
            raise ValueError("embedded module differs from dependency records")
        seen.add(name)
    if role=="routerx-platform" and "github.com/jackc/pgx/v5" not in seen:
        raise ValueError("platform database dependency missing")


def read_roles(files, revision):
    locked = {}
    requirements = {tuple(line.split()[:2]) for line in Path("control/go.mod").read_text().splitlines()
                    if len(line.split()) >= 2 and line.split()[1].startswith("v")}
    for line in Path("control/go.sum").read_text().splitlines():
        name,version,checksum = line.split()
        if (name,version) in requirements:
            locked[name,version] = checksum
    results = {}
    for role in GO_ROLES:
        raw = sp.check_output([Path(os.environ["RUNNER_TEMP"])/"rx-buildinfo"],
                              input=files[role], timeout=30, stderr=sp.DEVNULL)
        info = json.loads(raw)
        verify_identity(info,role,revision,locked)
        results[role] = info
        print(role,info["Compiler"],len(info["Dependencies"]),"linked Go modules")
    return results


def generate(report, builds):
    if set(builds) != set(GO_ROLES):
        raise ValueError("incomplete Linux metadata")
    components = {}
    edges = {}
    runs = report["runs"]
    version = report["version"]
    def add(ref,kind,name,version,digest=None,properties=None):
        value = {"type":kind, "bom-ref":ref, "name":name, "version":version}
        if digest:
            value["hashes"] = [{"alg":"SHA-256","content":digest}]
        if properties:
            value["properties"] = [{"name":"routerx:"+k,"value":v} for k,v in sorted(properties.items()) if v]
        if components.setdefault(ref,value) != value:
            raise ValueError("inconsistent component evidence")
        return ref

    parent = add("routerx","application","RouterX",version,properties={"inventory":report["revision"]})
    edges[parent] = []
    for area in ("windows","desktop","android","transport"):
        run = runs[area]
        for path,digest in sorted(run["files"].items()):
            ref = add(area+"/"+path,"file",path,version,digest,{"revision":run["revision"]})
            edges[parent].append(ref)
            if area=="android":
                libs = run["jni"][Path(path).name]
                edges[ref] = [add("jni/"+name.removeprefix("base/"),"library",name.removeprefix("base/"),
                                  version,checksum) for name,checksum in sorted(libs.items())]
            if area=="transport":
                edges[ref] = []
                for role in (*GO_ROLES, "routerx-relay"):
                    props = {"revision":run["revision"]}
                    info = builds.get(role)
                    if info:
                        props.update(compiler=info["Compiler"], embeddedRevision=info["Revision"],
                                     modified=info["Modified"])
                    binary = add("linux/"+role,"application",role,version,run["native_sha256"][role],props)
                    edges[ref].append(binary)
                    if info:
                        edges[binary] = []
                        for mod in info["Dependencies"]:
                            name,ver = mod["Path"],mod["Version"]
                            dep = add("go/"+name+"@"+ver,"library",name,ver,
                                      properties={"goSum":mod["Sum"]})
                            edges[binary].append(dep)
    return {
        "bomFormat":"CycloneDX","specVersion":"1.5","version":1,
        "metadata":{"component":components.pop(parent)},
        "components":list(components.values()),
        "dependencies":[{"ref":key,"dependsOn":sorted(values)} for key,values in edges.items()],
        "compositions":[{"aggregate":"incomplete","assemblies":[parent]}],
    }


def save(report, builds, out):
    document = generate(report,builds)
    content = (json.dumps(document,indent=2)+"\n").encode()
    file = "binary.cdx.json"
    (out/file).write_bytes(content)
    report["binary_inventory"] = dict(path=file, sha256=sha256(content).hexdigest(),
                                      components=len(document["components"]),
                                      scope="Packaged applications, JNI libraries and embedded Go modules",
                                      complete=False)
    return report["binary_inventory"]["sha256"]+"  "+file
