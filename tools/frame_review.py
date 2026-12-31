"""Compare hosted Frame captures to the immutable U06 engineering review inputs."""
import hashlib
import json
import os
from pathlib import Path
import re
import sys
from zipfile import ZipFile

from PIL import Image, ImageChops

# U06 main 34c935d, Desktop 52864168674 and Android 52864168587.
REFERENCES = {
    "desktop-frame": (18288781295, "2629ea0a6e0baa14e5c77a7efa589e8157a804ce67025b050e0705ecc7c30207"),
    "desktop-webview": (18289130659, "cd5d377c3cdb3fde3629d41c24b91fd12af6fa0298d69946bacdb545e36f5407"),
    "desktop-installed-frame": (18287543938, "a6bf675c942011ef419188809034634372470c718ec4f2d4974424989eda7d73"),
    "frame-android-review": (18288273768, "98b15163c4aa797c91df66ff54d02ffe1c4590bd91826517e6804343cec2d753"),
}
OUT = Path("frame-review")


def compare(surface):
    artifact, digest = REFERENCES[surface]
    archive = Path(f"docs/engineering/visual-references/u06/{artifact}.zip")
    if hashlib.sha256(archive.read_bytes()).hexdigest() != digest:
        raise ValueError(f"Changed U06 reference {surface}")
    current = Path("captures") / surface
    with ZipFile(archive) as baseline:
        names = baseline.namelist()
        if not names or sorted(names) != sorted(p.name for p in current.iterdir()):
            raise ValueError(f"Capture inventory differs for {surface}")
        for name in sorted(names):
            if not re.fullmatch(r"[A-Za-z0-9_-]+\.png", name):
                raise ValueError("Invalid reference filename")
            with baseline.open(name) as stream, Image.open(stream) as old, Image.open(current / name) as new:
                if new.format != "PNG" or old.size != new.size:
                    raise ValueError(f"Unexpected geometry or format for {name}")
                before, after = old.convert("RGBA"), new.convert("RGBA")
                channels = ImageChops.difference(before, after).split()
                delta = channels[0]
                for channel in channels[1:]:
                    delta = ImageChops.lighter(delta, channel)
                pixels = old.width * old.height
                changed = pixels - delta.histogram()[0]
                key = f"{surface}/{name}"
                for label, frame in (("before", before), ("after", after), ("difference", delta)):
                    target = OUT / label / key
                    target.parent.mkdir(parents=True, exist_ok=True)
                    frame.save(target)
                yield dict(key=key, size=old.size, changed=changed, pixels=pixels,
                           bounds=delta.getbbox(), reference=artifact)


def main():
    OUT.mkdir(exist_ok=True)
    rows = [row for surface in sys.argv[1:] for row in compare(surface)]
    if not rows:
        raise ValueError("No native comparisons")
    rows.sort(key=lambda row: -row["changed"] / row["pixels"])
    report = dict(revision=os.environ["GITHUB_SHA"], pairs=rows)
    (OUT / "report.json").write_text(json.dumps(report, indent=2))
    template = Path("tools/frame_review.html").read_text(encoding="utf-8")
    (OUT / "index.html").write_text(template.replace("/*REPORT*/", json.dumps(report)), encoding="utf-8")
    count = sum(bool(row["changed"]) for row in rows)
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as summary:
        print(f"Frame comparison: {count} of {len(rows)} pairs changed. Review required before acceptance.", file=summary)


if __name__ == "__main__":
    main()
