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
            or data["Revision"] != revision or data["Modified"] != "false"):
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


def generate(report, builds, measurements=None):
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
            if path in ("android-inputs.json", "windows-inputs.json", "route-accessibility.json"):
                continue
            ref = add(area+"/"+path,"file",path,version,digest,{"revision":run["revision"]})
            edges[parent].append(ref)
            if area=="android":
                libs = run["jni"][Path(path).name]
                edges[ref] = [add("jni/"+name.removeprefix("base/"),"library",name.removeprefix("base/"),
                                  version,checksum) for name,checksum in sorted(libs.items())]
                if measurements:
                    variant = "debug" if path.endswith(".apk") else "release"
                    prefix = "gradle/" + variant + "/"
                    nodes = measurements["android"]["variants"][variant]
                    for key, node in sorted(nodes.items()):
                        target = ref
                        if key != ":app":
                            module, ver = key.rsplit(":", 1)
                            target = add(prefix+key, "library", module, ver,
                                         properties={"scope":"resolved runtime input"})
                        links = edges.setdefault(target, [])
                        links.extend(prefix+dep for dep in node["dependencies"] if dep != ":app")
                        for file, value in sorted(node["artifacts"].items()):
                            links.append(add(prefix+key+"/"+file, "file", file, version, value))
            if area=="desktop" and measurements:
                win = measurements["desktop"]
                files = win["files"]
                edges[ref] = [add("payload/"+role, "file", role, version, files[role])
                              for role in ("App","Service","Uninstaller")]
                edges["payload/App"] = [add("fonts/"+name,"file",name,version,value)
                                        for name,value in sorted(win["fonts"].items())]
                # The driver is a separate Native payload. Never attach it to Standard.
                native = add("native", "application", "RouterX Native", version,
                             properties={"status":"unsigned engineering inputs"})
                edges[parent].append(native)
                edges[native] = [ref] + [
                    add("driver/"+ext,"file","routerx-wfp."+ext.lower(),win["driverVersion"],files[ext])
                    for ext in ("Sys","Inf","Cat")]
                for name, value in sorted(win["fixtures"].items()):
                    fixture = add("fixture/"+name,"file",name,"lab",value,
                                  {"scope":"test fixture only"})
                    edges[parent].append(fixture)
                    edges[fixture] = ["payload/App","payload/Service"]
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
                    if measurements and role == "routerx-platform":
                        for asset, value in sorted(measurements["portal"].items()):
                            edges[binary].append(add("portal/"+asset, "file", asset, version, value))
    if measurements:
        udp = runs["transport"]["udp"]["files"]["routerx-dtls-relay"]
        edges[parent].append(add("native-udp/routerx-dtls-relay","application","routerx-dtls-relay",
                                 version,udp,{"revision":runs["transport"]["revision"]}))
        for area, files in (("native-udp",runs["transport"]["udp"]["files"]),
                            ("linux",runs["transport"]["native_sha256"])):
            for name in ("SHA256SUMS","revision"):
                edges[parent].append(add(area+"/"+name,"file",name,version,files[name]))
        for name, value in sorted(report["operations"].items()):
            edges[parent].append(add("operations/"+name, "file", name, version, value))
        for name, value in sorted(report["support"].items()):
            edges[parent].append(add("source/"+name,"file",name,version,value,
                                     {"scope":"source input only"}))
    return {
        "bomFormat":"CycloneDX","specVersion":"1.5","version":1,
        "metadata":{"component":components.pop(parent)},
        "components":[components[key] for key in sorted(components)],
        "dependencies":[{"ref":key,"dependsOn":sorted(values)} for key,values in sorted(edges.items())],
        "compositions":[{"aggregate":"incomplete","assemblies":[parent]}],
    }


def save(report, builds, out, measurements=None):
    document = generate(report,builds,measurements)
    if document != generate(report,builds,measurements):
        raise ValueError("unstable binary inventory")
    drafts = json.loads((out/"redistribution.json").read_bytes())["drafts"]
    for item in document["components"]:
        ref = item["bom-ref"]
        area = ref.split("/")[0]
        profile = None
        if area == "android":
            profile = "android/debug" if ref.endswith(".apk") else "android/release"
        elif area in ("desktop","payload","fonts"):
            profile = "standard"
        elif area in ("driver","native"):
            profile = "native"
        elif area in ("native-udp","portal","windows"):
            profile = area
        elif ref.startswith("linux/routerx-"):
            profile = ref
        if profile:
            scope = "delivery/"+profile
            item.setdefault("properties",[]).extend([
                {"name":"routerx:notice-scope","value":scope},
                {"name":"routerx:notice-bundle","value":drafts[scope]["bundle_sha256"]},
                {"name":"routerx:notice-sha256","value":drafts[scope]["sha256"]}])
    content = (json.dumps(document,indent=2)+"\n").encode()
    file = "binary.cdx.json"
    (out/file).write_bytes(content)
    report["binary_inventory"] = dict(path=file, sha256=sha256(content).hexdigest(),
                                      components=len(document["components"]),
                                      scope="Applications, operations, Native inputs, fonts, fixtures, JNI, Gradle runtime and linked Go modules",
                                      complete=False)
    return report["binary_inventory"]["sha256"]+"  "+file
