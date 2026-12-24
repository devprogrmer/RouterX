"""Index public Maven declarations from the build cache, without publishing cache paths."""
from hashlib import sha256
import json
import os
from pathlib import Path
import xml.etree.ElementTree as ET
import zipfile


def collect(cache, coordinate, files):
    base = cache.joinpath(*coordinate.split(":"))
    poms = {path.read_bytes() for path in base.glob("*/*.pom")}
    if len(poms) > 1:
        raise ValueError("ambiguous POM for " + coordinate)
    licenses = []
    texts = set()
    for data in poms:
        if b"<!DOCTYPE" in data or len(data) > 2**20:
            raise ValueError("unexpected POM")
        for item in ET.fromstring(data).findall("./{*}licenses/{*}license/{*}name"):
            if item.text:
                licenses.append(item.text.strip())
    for name, digest in files.items():
        for path in base.glob("*/*"):
            if path.name != name or sha256(path.read_bytes()).hexdigest() != digest:
                continue
            if zipfile.is_zipfile(path):
                with zipfile.ZipFile(path) as archive:
                    for entry in archive.infolist():
                        if (Path(entry.filename).name.upper().startswith(("LICENSE", "NOTICE", "COPYING"))
                                and 0 < entry.file_size <= 2**20):
                            texts.add(sha256(archive.read(entry)).hexdigest())
    return dict(declarations=sorted(set(licenses)), notices=sorted(texts),
                pom=sha256(data).hexdigest() if poms else None)


if __name__ == "__main__":
    cache = Path(os.environ.get("GRADLE_USER_HOME", Path.home()/".gradle"))/"caches/modules-2/files-2.1"
    target = Path(os.environ["RUNNER_TEMP"])/"android-inputs.json"
    report = json.loads(target.read_bytes())
    metadata = {}
    for graph in report["variants"].values():
        for key, node in graph.items():
            if key != ":app":
                metadata[key] = collect(cache, key, node["artifacts"])
    report["licenses"] = metadata
    print("Maven coordinates", len(metadata), "with POM", sum(bool(v["pom"]) for v in metadata.values()))
    target.write_text(json.dumps(report, sort_keys=True) + "\n")
