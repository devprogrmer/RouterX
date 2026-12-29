"""Report every changed pixel. A successful measurement still requires review."""
import hashlib
import io
import json
import os
import re
import subprocess
import zipfile
from pathlib import Path

from PIL import Image, ImageChops
from package_evidence import UX1_FILES, screenshot_headers, v04_reference_headers

# Owner-approved temporary engineering references. Replace only after review.
REFERENCES = {
    "desktop": ("desktop", 52152825457, 17993143974),
    "android": ("android", 52149548485, 17993061588),
    "portal": ("transport", 52149548448, 17992601213),
}
ARCHIVES = Path(__file__).resolve().parents[1] / "docs/engineering/visual-references/2026-12-27"
PINS = {
    "desktop": ("b5269ecfbe595fb72b4c83e1a5b5adbf2b60fbab", "6f5523ec2a88a4cc719fcc9702ea14471dc55cd9d3d6d8c78a2f6a7a4f0edfb2"),
    "android": ("a1b87eafe0c36b041789407752b03a12a7794321", "d5dca03a056bb8e59ffbfe040ba524aebac8dcd25858be5ee9e089c408972375"),
    "portal": ("a1b87eafe0c36b041789407752b03a12a7794321", "0618165eab52272cd8a693361410ea07e3d8e885ab79e481212f12e82c37c49b"),
}
OUT = Path("v04-review")


def require(ok, message):
    if not ok:
        raise ValueError(message)


def api(path):
    route = f"repos/{os.environ['GITHUB_REPOSITORY']}/actions/{path}"
    return subprocess.check_output(["gh", "api", route], timeout=60)


def reference(surface):
    # Provenance and archive identity were checked against GitHub at intake.
    # Do not silently rotate to a newer capture when a retained input fails.
    suite, run, artifact = REFERENCES[surface]
    record = json.loads((ARCHIVES / "sources.json").read_bytes())[surface]
    source = record["source"]
    revision, digest = PINS[surface]
    require(source == dict(run=run,artifact=artifact,sha=revision,digest="sha256:"+digest),
            "wrong retained reference")
    subprocess.run(["git","merge-base","--is-ancestor",source["sha"],os.environ["CANDIDATE"]],check=True)
    path = ARCHIVES / (surface + ".zip")
    require(not path.is_symlink() and 0 < path.stat().st_size <= 32 * 1024**2, "reference size")
    data = path.read_bytes()
    files = unpack(data, source["digest"])
    require(v04_reference_headers(suite, data) == record["files"], "changed reference manifest")
    return files, source


def captures(surface, run):
    suite = REFERENCES[surface][0]
    meta = json.loads(api(f"runs/{run}"))
    require(meta["path"] == f".github/workflows/{suite}.yml"
            and meta["head_branch"] == "main" and meta["event"] in ("push", "workflow_dispatch")
            and meta["head_repository"]["full_name"] == os.environ["GITHUB_REPOSITORY"]
            and meta["conclusion"] == "success", "ineligible capture run")
    require(run != REFERENCES[surface][1], "self comparison")
    revision = os.environ["CANDIDATE"]
    actual = meta["head_sha"]
    if actual != revision:
        # A lab-only fix can require a newer Transport run. Reuse earlier
        # clients only when every product, build and capture input agrees.
        require(surface in ("desktop", "android"), "wrong Transport revision")
        subprocess.run(["git", "merge-base", "--is-ancestor", actual, revision], check=True)
        subprocess.run(["git", "diff", "--exit-code", "--quiet", actual, revision, "--",
                        ".", ":(exclude)docs/engineering/**", ":(exclude)lab/v04_peer.py",
                        ":(exclude)tools/v04_visual.py", ":(exclude).github/workflows/visual.yml"],
                       check=True)
    artifacts = json.loads(api(f"runs/{run}/artifacts?per_page=100"))
    items = [a for a in artifacts["artifacts"] if a["name"] == surface + "-ui"]
    require(len(items) == 1, "missing or ambiguous screenshots")
    item = items[0]
    require(not item["expired"] and 0 < item["size_in_bytes"] <= 32 * 1024**2, "wrong or expired artifact")
    data = api(f"artifacts/{item['id']}/zip")
    files = unpack(data, item["digest"])
    screenshot_headers(suite, data)
    return files, dict(run=run, sha=meta["head_sha"], artifact=item["id"], digest=item["digest"])


def unpack(data, digest):
    require("sha256:" + hashlib.sha256(data).hexdigest() == digest, "archive digest")
    files = {}
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        require(sum(x.file_size for x in archive.infolist()) <= 96 * 1024**2, "oversize captures")
        for entry in archive.infolist():
            if entry.is_dir():
                continue
            name = entry.filename
            require(re.fullmatch(r"(?:[\w-]+/)*[\w-]+\.png", name) and name not in files,
                    "invalid screenshot name")
            files[name] = archive.read(entry)
    require(0 < len(files) <= 80, "invalid screen count")
    return files


def decode(data):
    with Image.open(io.BytesIO(data), formats=["PNG"]) as image:
        require(image.width * image.height <= 20_000_000 and image.n_frames == 1, "image bounds")
        return image.convert("RGBA")


def changes(before, after):
    require(before.size == after.size, "screen dimensions changed")
    bands = ImageChops.difference(before, after).split()
    peak = ImageChops.lighter(ImageChops.lighter(*bands[:2]), ImageChops.lighter(*bands[2:]))
    return peak.point([0] + [255] * 255)


def compare(surface, candidate):
    suite, run, _ = REFERENCES[surface]
    require(candidate != run, "self comparison")
    old, source = reference(surface)
    new, target = captures(surface, candidate)
    extra = UX1_FILES[suite]
    require(extra.isdisjoint(old) and new.keys() == old.keys() | extra, "wrong UX1 inventory")
    unbaselined = {}
    for name in sorted(extra):
        data = new.pop(name)
        with decode(data) as image:
            unbaselined[name] = dict(size=image.size, sha256=hashlib.sha256(data).hexdigest())
            print(surface, name, image.size, "supplemental, no approved reference")
    require(old.keys() == new.keys(), "screen inventory changed")
    rows = {}
    for name in sorted(old):
        a, b = decode(old[name]), decode(new[name])
        mask = changes(a, b)
        count = mask.histogram()[255]
        rows[name] = dict(size=a.size, changed=count, bounds=mask.getbbox(),
                          before=hashlib.sha256(old[name]).hexdigest(),
                          after=hashlib.sha256(new[name]).hexdigest())
        print(surface, name, a.size, count, mask.getbbox())
        if count:
            # Only the review sheet is resized. Metrics use every original channel.
            crop = mask.getbbox()
            panels = [image.crop(crop) for image in (a, b, mask)]
            for panel in panels:
                panel.thumbnail((480, 720))
            width, height = panels[0].size
            sheet = Image.new("RGB", (width * 3 + 4, height), "grey")
            for i, panel in enumerate(panels):
                sheet.paste(panel, ((width + 2) * i, 0))
            sheet.save(OUT / (surface + "-" + name.replace("/", "-")))
    return dict(reference=source, candidate=target, screens=rows, unbaselined=unbaselined)


if __name__ == "__main__":
    require(re.fullmatch("[0-9a-f]{40}", os.environ["CANDIDATE"]), "invalid revision")
    sample = Image.new("RGBA", (3, 2))
    other = sample.copy()
    other.putpixel((1, 0), (0, 0, 0, 1))
    other.putpixel((2, 1), (1, 0, 0, 0))
    require(changes(sample, sample).getbbox() is None
            and changes(sample, other).histogram()[255] == 2, "comparison control failed")
    OUT.mkdir()
    report = {s: compare(s, int(os.environ[s.upper()])) for s in REFERENCES}
    (OUT / "pixels.json").write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    print("Review all nonzero deltas before recording visual acceptance.")
