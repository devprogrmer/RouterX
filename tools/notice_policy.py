"""X04 engineering proposals. No license election or release approval is implied."""
from hashlib import sha256
from pathlib import Path
import json
import re
from zipfile import ZipFile, ZipInfo

TERMS = json.loads(Path(__file__).with_name("notice_terms.json").read_bytes())
APACHE = {"The Apache Software License, Version 2.0", "The Apache License, Version 2.0"}
# Explicit proposals for observed compound declarations. Unknown syntax stays on hold.
COMBINED = {
    "ISC AND (Apache-2.0 OR ISC)": ["ISC"],
    "ISC AND (Apache-2.0 OR ISC) AND Apache-2.0 AND MIT AND BSD-3-Clause AND (Apache-2.0 OR ISC OR MIT) AND (Apache-2.0 OR ISC OR MIT-0)":
        ["ISC", "Apache-2.0", "MIT", "BSD-3-Clause"],
    "(MIT OR Apache-2.0) AND Unicode-3.0": ["MIT", "Unicode-3.0"],
    "BSD-3-Clause AND MIT": ["BSD-3-Clause", "MIT"],
    "Apache-2.0 AND MIT": ["Apache-2.0", "MIT"],
    "Apache-2.0 AND ISC": ["Apache-2.0", "ISC"],
}
ALTERNATIVES = {"MIT", "Apache-2.0", "Apache-2.0 WITH LLVM-exception", "BSD-3-Clause",
                "ISC", "MIT-0", "0BSD", "Zlib", "Unlicense", "LGPL-2.1-or-later", "CC0-1.0"}


def proposal(declaration, ecosystem):
    if declaration in TERMS:
        return [declaration]
    if declaration in APACHE:
        return ["Apache-2.0"]
    if declaration in COMBINED:
        return COMBINED[declaration]
    if not declaration:
        return []
    expression = re.sub(r"\s*/\s*", " OR ", declaration) if ecosystem == "cargo" else declaration
    choices = expression.split(" OR ")
    if len(choices) > 1 and set(choices) <= ALTERNATIVES:
        for preferred in ("MIT", "Apache-2.0", "ISC", "BSD-3-Clause"):
            if preferred in choices:
                return [preferred]
    return []


def identify(data):
    """Recognize common full-text families for Go without claiming a legal determination."""
    text = b" ".join(data.lower().split())
    if all(s in text for s in (b"permission is hereby granted, free of charge",
                               b"substantial portions", b"without warranty", b"copyright")):
        return "MIT"
    if all(s in text for s in (b"redistribution and use in source and binary forms",
                               b"neither the name", b"disclaimer", b"copyright")):
        return "BSD-3-Clause"
    if b"apache license" in text and b"version 2.0" in text and b"end of terms and conditions" in text:
        return "Apache-2.0"
    return None


def assess(row):
    selected = proposal(row["declaration"], row["ecosystem"])
    if "alternative" in row:
        if row["alternative"] != "Apache-2.0" or "Apache-2.0" not in row["declaration"].replace("/", " OR ").split(" OR "):
            raise ValueError("invalid license alternative")
        selected = [row["alternative"]]
    holds = []
    if row["ecosystem"] == "nuget":
        holds.append("WDK build input only. Exclude kit files. Confirm applicable hosted use and redistributable rights with E07.")
    else:
        if not selected:
            holds.append("Unresolved declaration or license combination")
        if not row["texts"]:
            holds.append("Missing upstream text")
        if row.get("project_terms") or row.get("supplement_integrity"):
            holds.append("Build input. Verify any redistribution against the exact platform package")
        if row.get("later_reference"):
            holds.append("Later upstream license is reference only. Exclude bundled WASI build tools from delivery.")
        if row["ecosystem"] == "installer":
            holds.append("Check installer stub, plugins and compression sources against the final signed installer")
        if row["ecosystem"] == "runtime":
            holds.append("Review runtime subcomponents and applicable exceptions against final linkage")
        if row.get("standard_terms") and all(k.startswith("standard-terms/") for k in row["texts"]):
            holds.append("Standard terms only. Confirm applicable attribution and upstream NOTICE")
        if "MPL-2.0" in selected:
            holds.append("Confirm shipped files, source delivery and downstream terms")
        if "OFL-1.1" in selected:
            holds.append("Confirm font credit, reserved names and package readback")
        if row["name"] in ("aws-lc-rs", "aws-lc-sys", "ring", "webview2-com-sys"):
            holds.append("Reconcile bundled code and upstream exceptions with linked files")
    return dict(proposed=selected, obligations=[TERMS[t] for t in selected], holds=holds,
                status="hold" if holds else "conditional", authorized=False)


def hash_bytes(data):
    return sha256(data).hexdigest()


def materialize(root, packages, targets, texts):
    """Generate private, byte-preserving per-target files. No third-party data enters logs."""
    root = Path(root)
    root.mkdir(exist_ok=True, mode=0o700)
    result = {}
    for scope, keys in sorted(targets.items()):
        destination = root / (hash_bytes(scope.encode()) + ".txt")
        entries, gaps = [], []
        with destination.open("wb") as stream:
            stream.write(("RouterX | "+scope+" | E07 review required\n").encode())
            for key in sorted(keys):
                row = packages[key]
                if not row["texts"] and row["ecosystem"] != "nuget":
                    gaps.append(key)
                stream.write(("\n"+key+"\n"+(row["declaration"] or "Review required")+"\n").encode())
                if row.get("covered_source"):
                    stream.write(("Covered source: "+row["covered_source"]+"\n").encode())
                for name, value in sorted(row["texts"].items()):
                    data = texts.get(value)
                    if not data or hash_bytes(data) != value:
                        raise ValueError("notice body missing or changed for "+key)
                    stream.write(("\n"+name+"\n").encode())
                    entries.append([key, name, value, stream.tell(), len(data)])
                    stream.write(data+b"\n")
        body = destination.read_bytes()
        for key, name, value, offset, length in entries:
            if hash_bytes(body[offset:offset+length]) != value:
                raise ValueError("notice readback failed for "+key)
        result[scope] = dict(sha256=hash_bytes(body), size=len(body), entries=entries, missing=gaps)
        if scope.startswith("delivery/"):
            archive = destination.with_suffix(".zip")
            with ZipFile(archive, "w") as bundle:
                bundle.writestr(ZipInfo("THIRD-PARTY-NOTICES.txt"),body)
                for key in sorted(keys):
                    row = packages[key]
                    if "covered_source" in row:
                        filename = row["name"]+"-"+row["version"]+".crate"
                        data = (root.parent/"covered-source"/filename).read_bytes()
                        if hash_bytes(data) != row["integrity"]:
                            raise ValueError("covered source substitution")
                        bundle.writestr(ZipInfo("source/"+filename), data)
            result[scope]["bundle_sha256"] = hash_bytes(archive.read_bytes())
    return result
