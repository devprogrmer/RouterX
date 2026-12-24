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
    values = {}
    with zipfile.ZipFile(BytesIO(data)) as archive:
        for entry in archive.infolist():
            if nested and (entry.filename=="classes.jar" or re.fullmatch(r"libs/[^/]+\.jar", entry.filename)) and 0<entry.file_size<=32*1024**2:
                values.update(notices(archive.read(entry),False))
            elif (re.match(r"^(NOTICE|LICEN[CS]E|COPYING|COPYRIGHT|PATENTS)([._-]|$)",entry.filename.split("/")[-1],re.I)
                  and 0<entry.file_size<=2**20):
                body = archive.read(entry)
                values[sha256(body).hexdigest()] = body
    return values


def source_notices(data):
    found = notices(data, nested=False)
    with zipfile.ZipFile(BytesIO(data)) as archive:
        if sum(item.file_size for item in archive.infolist()) > 128*1024**2:
            raise ValueError("oversized source archive")
        for item in archive.infolist():
            if not item.filename.lower().endswith((".java",".kt",".kts",".xml")):
                continue
            with archive.open(item) as stream:
                prefix = stream.read(16384).removeprefix(b"\xef\xbb\xbf").lstrip()
            match = re.match(rb"(/\*.*?\*/|<!--.*?-->|(?://[^\n]*\n)+)",prefix,re.S)
            if match and b"copyright" in match[0].lower():
                found[sha256(match[0]).hexdigest()] = match[0]
    return found


def resolve(android, bodies=None):
    def measure(key):
        row = android["licenses"][key]
        host, prefix = location(key)
        result = dict(row, origin="build-cache" if row["pom"] else "unresolved", matched=[])
        if not row["pom"]:
            data = fetch(host,prefix+".pom",2**20)
            if data:
                result.update(origin="https://"+host+prefix+".pom",pom=sha256(data).hexdigest(),
                              declarations=declaration(key,data))
                if key == "com.google.guava:listenablefuture:1.0" and not result["declarations"]:
                    parent = ET.fromstring(data).find("./{*}parent")
                    if parent is not None:
                        coord = ":".join(parent.findtext("./{*}"+field) or ""
                                         for field in ("groupId","artifactId","version"))
                        if coord.startswith("com.google.guava:guava-parent:"):
                            repo, path = location(coord)
                            inherited = fetch(repo,path+".pom",2**20)
                            if inherited:
                                result.update(parent=dict(coordinate=coord,sha256=sha256(inherited).hexdigest()),
                                              declarations=declaration(coord,inherited))
        expected = {(name.rsplit(".",1)[-1],digest) for nodes in android["variants"].values()
                    if key in nodes for name,digest in nodes[key]["artifacts"].items()}
        texts = {}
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
        if not set(row["notices"]) <= texts.keys():
            raise ValueError("unrecovered embedded notices for "+key)
        # Source JARs are supplemental evidence. Never count them as matched Gradle inputs.
        result["embedded"] = sorted(texts)
        source = fetch(host,prefix+"-sources.jar",32*1024**2)
        result["source_archive"] = None
        if source:
            extra = source_notices(source)
            result["source_archive"] = dict(sha256=sha256(source).hexdigest(),
                                            url="https://"+host+prefix+"-sources.jar",
                                            notices=sorted(extra))
            texts.update(extra)
        result["notices"] = sorted(texts)
        return key,result,texts

    with ThreadPoolExecutor(max_workers=4) as pool:
        rows = {}
        for key, result, texts in pool.map(measure,sorted(android["licenses"])):
            rows[key] = result
            if bodies is not None:
                bodies.update(texts)
    poms = sum(bool(v["pom"]) for v in rows.values())
    print("Maven source archives",sum(v["source_archive"] is not None for v in rows.values()),
          "with attribution",sum(bool((v["source_archive"] or {}).get("notices")) for v in rows.values()))
    print("Maven POMs",poms,"of",len(rows),"matched runtime archives",
          sum(len(v["matched"]) for v in rows.values()))
    if poms != len(rows):
        raise ValueError("incomplete Maven metadata: "+", ".join(k for k,v in rows.items() if not v["pom"]))
    return rows
