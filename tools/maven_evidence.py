"""Supplement Gradle metadata with public, version-specific Maven records."""
from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
from http.client import HTTPSConnection, HTTPException
from io import BytesIO
import re
import xml.etree.ElementTree as ET
import zipfile


def location(key):
    group, module, version = key.split(":")
    if not all(re.fullmatch(r"[a-zA-Z0-9_][a-zA-Z0-9_.+-]*", part)
               and ".." not in part for part in (group,module,version)):
        raise ValueError("invalid Maven coordinate")
    if group.startswith("androidx."):
        host, base = "dl.google.com", "/dl/android/maven2"
    else:
        host, base = "repo.maven.apache.org", "/maven2"
    return host, f"{base}/{group.replace('.', '/')}/{module}/{version}/{module}-{version}"


def fetch(host, path, limit):
    # No redirects, project credentials, repository definitions or mirror URLs
    # from dependency metadata. Never import or execute the downloaded inputs.
    for attempt in range(2):
        client = HTTPSConnection(host, timeout=12)
        try:
            client.request("GET",path)
            response = client.getresponse()
            if response.status == 200:
                data = response.read(limit+1)
                if not 0 < len(data) <= limit:
                    raise ValueError("invalid Maven input size")
                return data
            if response.status == 404:
                return None
        except (HTTPException,OSError):
            if attempt:
                return None
        finally:
            client.close()
    return None


def declaration(key, data):
    if b"<!DOCTYPE" in data or b"\0" in data:
        raise ValueError("unsupported POM")
    root = ET.fromstring(data)
    def field(name):
        return root.findtext("./{*}"+name) or root.findtext("./{*}parent/{*}"+name)
    if [field("groupId"),root.findtext("./{*}artifactId"),field("version")] != key.split(":"):
        raise ValueError("wrong Maven project for "+key)
    values = {item.text.strip() for item in root.findall("./{*}licenses/{*}license/{*}name") if item.text}
    if not all(v.isprintable() and len(v)<=512 for v in values):
        raise ValueError("invalid Maven license")
    return sorted(values)


def notices(data, nested=True):
    values = set()
    with zipfile.ZipFile(BytesIO(data)) as archive:
        for entry in archive.infolist():
            if nested and entry.filename=="classes.jar" and 0<entry.file_size<=32*1024**2:
                values.update(notices(archive.read(entry),False))
            elif (re.match(r"^(NOTICE|LICEN[CS]E|COPYING)([._-]|$)",entry.filename.split("/")[-1],re.I)
                  and 0<entry.file_size<=2**20):
                values.add(sha256(archive.read(entry)).hexdigest())
    return values


def resolve(android):
    def measure(key):
        row = android["licenses"][key]
        host, prefix = location(key)
        result = dict(row, origin="build-cache" if row["pom"] else "unresolved", matched=[])
        if not row["pom"]:
            data = fetch(host,prefix+".pom",2**20)
            if data:
                result.update(origin="https://"+host+prefix+".pom",pom=sha256(data).hexdigest(),
                              declarations=declaration(key,data))
        expected = {(name.rsplit(".",1)[-1],digest) for nodes in android["variants"].values()
                    if key in nodes for name,digest in nodes[key]["artifacts"].items()}
        texts = set(row["notices"])
        for extension, digest in sorted(expected):
            if extension not in ("jar","aar"):
                raise ValueError("unsupported runtime archive for "+key)
            artifact = fetch(host,prefix+"."+extension,32*1024**2)
            if artifact is None:
                raise ValueError("missing Maven runtime archive for "+key)
            if sha256(artifact).hexdigest()!=digest:
                raise ValueError("Maven bytes differ from Gradle input for "+key)
            texts.update(notices(artifact))
            result["matched"].append(digest)
        result["notices"] = sorted(texts)
        return key,result

    with ThreadPoolExecutor(max_workers=4) as pool:
        rows = dict(pool.map(measure,sorted(android["licenses"])))
    poms = sum(bool(v["pom"]) for v in rows.values())
    print("Maven POMs",poms,"of",len(rows),"matched runtime archives",
          sum(len(v["matched"]) for v in rows.values()))
    if poms != len(rows):
        raise ValueError("incomplete Maven metadata: "+", ".join(k for k,v in rows.items() if not v["pom"]))
    return rows
