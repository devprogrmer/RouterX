"""Capture actual Frame destinations on a disposable standard hosted API 35 device."""
import hashlib
import pathlib
import re
import subprocess
import time


from hosted_adb import fresh_hierarchy, ready

APP = "net.routerx.mobile"
APK = pathlib.Path("android/app/build/outputs/apk/debug/app-debug.apk")
OUT = pathlib.Path("frame-captures")


def adb(*args):
    return subprocess.check_output(["adb", *args], timeout=45)


def locate(text, tap=False):
    for _ in range(5):
        tree = fresh_hierarchy(adb)
        for node in tree.iter("node"):
            if node.get("package") != APP or node.get("text") != text:
                continue
            x, y, right, bottom = map(int, re.findall(r"-?\d+", node.get("bounds")))
            if x < right and y < bottom:
                if tap:
                    adb("shell", "input", "tap", str((x+right)//2), str((y+bottom)//2))
                    time.sleep(.4)
                return
        time.sleep(.5)
    # This job only runs on the offline display fixture, never the player dialog.
    (OUT / "diagnostic.png").write_bytes(adb("exec-out", "screencap", "-p"))
    raise RuntimeError(f"Missing visible Frame control {text}")


def check_artwork(expected):
    # Raw API 35 RGBA pixels. Look for solid areas of both original fixture
    # colors rather than comparing dynamic status bars or font rasterization.
    import struct
    for _ in range(5):
        raw = adb("exec-out", "screencap")
        width, height, fmt = struct.unpack_from("<III", raw)
        if fmt not in (1, 2) or (width, height) != (800, 1500) or len(raw) < width*height*4:
            raise RuntimeError("Unexpected disposable display layout")
        pixels = raw[-width*height*4:]
        counts = [pixels.count(bytes((*color, 255))*4) for color in ((255, 193, 91), (40, 62, 89))]
        if (min(counts) >= 25 if expected else max(counts) < 25):
            print("Local artwork pixel groups", expected, counts, flush=True)
            return
        time.sleep(.5)
    raise RuntimeError("Unexpected local artwork rendering")


def capture(name, label):
    locate(label)
    if name.startswith("local-"):
        check_artwork(name in ("local-linked", "local-persisted"))
    # The accessibility tree can precede the first composited frame.
    # Reconfirm the same screen on each retry and require a complete PNG.
    sizes = []
    for attempt in range(4):
        if attempt:
            time.sleep(.5)
            locate(label)
        png = adb("exec-out", "screencap", "-p")
        sizes.append(len(png))
        if (png.startswith(b"\x89PNG\r\n\x1a\n") and len(png) >= 10000
                and png.endswith(b"\x00\x00\x00\x00IEND\xaeB`\x82")):
            (OUT / f"{name}.png").write_bytes(png)
            return
    raise RuntimeError(f"Invalid frame {name}, capture sizes {sizes}")


ready(35)
OUT.mkdir()
print("APK SHA256", hashlib.sha256(APK.read_bytes()).hexdigest(), flush=True)
adb("install", "-t", str(APK))
adb("shell", "am", "start", "-W", "-n", APP + "/.MainActivity")
for theme in ("dark", "light"):
    for lang in ("fa", "en"):
        if lang == "en":
            locate("English", True)
        fa = lang == "fa"
        capture(f"{theme}-{lang}-home", "اتصال بازی" if fa else "Boost game")
        for slug, label, expected in (
            ("library", "کتابخانه" if fa else "Library", "همه" if fa else "All"),
            ("multipath", "چندمسیره" if fa else "Multipath", "مسیرهای بازی" if fa else "Game paths"),
            ("network", "شبکه" if fa else "Network", "اتلاف بسته‌های QUIC" if fa else "QUIC loss"),
            ("menu", "منو" if fa else "Menu", "پشتیبانی" if fa else "Support"),
        ):
            locate(label, True)
            capture(f"{theme}-{lang}-{slug}", expected)
        if lang == "en" and theme == "dark":
            for slug, label, expected in (
                ("account", "Account and subscription", "Add this phone"),
                ("support", "Support", "Prepare local report"),
                ("battery", "Battery and notifications", "Battery and notifications"),
            ):
                locate(label, True)
                capture(slug, expected)
                adb("shell", "input", "keyevent", "KEYCODE_BACK")
                time.sleep(.5)
                locate("Support")
            locate("Settings", True)
            capture("settings", "Light theme")
            locate("Done", True)
            locate("Library", True)
            locate("8 Ball Pool", True)
            capture("detail", "Pin")
            locate("Close", True)
        locate("خانه" if fa else "Home", True)
    if theme == "dark":
        locate("Details", True)
        locate("Light theme", True)
        locate("Done", True)
        locate("فارسی", True)
adb("shell", "settings", "put", "system", "font_scale", "1.5")
time.sleep(1)
capture("large-type", "Game routing")
adb("shell", "settings", "put", "system", "accelerometer_rotation", "0")
adb("shell", "settings", "put", "system", "user_rotation", "1")
time.sleep(1)
locate("Add this phone")
capture("landscape", "RouterX")
adb("shell", "wm", "size", "1600x2200")
time.sleep(1)
capture("expanded", "RouterX")
if len(list(OUT.glob("*.png"))) != 28:
    raise RuntimeError("Incomplete U03 capture set")

# Only on the disposable API 35 device. Drive the real local system picker.
def pick_thumbnail():
    # DocumentsUI and the platform photo picker can show images without a
    # filename. Match the sun above the blue ridges in our disposable PNG.
    # No gallery index, fixed tile position or document grant is assumed.
    import struct
    raw = adb("exec-out", "screencap")
    width, height, fmt = struct.unpack_from("<III", raw)
    if fmt not in (1, 2) or (width, height) != (800, 1500):
        return False
    pixels = raw[-width*height*4:]
    def near(offset, rgb):
        return all(abs(pixels[offset+i]-v) <= 9 for i, v in enumerate(rgb))
    for y in range(0, height-20, 3):
        for x in range(6, width-6, 3):
            start = (y*width+x)*4
            if not near(start, (255, 193, 91)):
                continue
            if not all(near(start+dx*4, (255, 193, 91)) for dx in (-5, 5)):
                continue
            for distance in range(10, min(160, (height-y)//2), 2):
                ridge = start + distance*width*4
                if near(ridge, (40, 62, 89)) and near(ridge + distance*width*4, (15, 33, 54)):
                    adb("shell", "input", "tap", str(x), str(y))
                    time.sleep(.8)
                    return True
    return False


def pick(filename):
    for attempt in range(10):
        tree = fresh_hierarchy(adb)
        docs = [n for n in tree.iter("node") if n.get("package") in
                ("com.android.documentsui", "com.google.android.documentsui",
                 "com.android.providers.media.module", "com.google.android.providers.media.module")]
        def select(node):
            x, y, right, bottom = map(int, re.findall(r"-?\d+", node.get("bounds")))
            if x < right and y < bottom:
                adb("shell", "input", "tap", str((x+right)//2), str((y+bottom)//2))
                time.sleep(.6)
                return True
            return False
        for node in docs:
            label = node.get("content-desc", "")
            if (node.get("text") in (filename, filename.split(".")[0]) or
                    re.search(r"(?<![\w.])" + re.escape(filename) + r"(?![\w.])", label)) and select(node):
                return
        if docs and filename == "rxart.png" and pick_thumbnail():
            print("Selected original fixture thumbnail", flush=True)
            return
        if attempt in (0, 4):
            for node in docs:
                if (node.get("content-desc") in ("List view", "Show as list", "Switch to list view")
                        or node.get("resource-id", "").endswith(":id/menu_list")) and select(node):
                    break
        if attempt in (2, 6):
            for node in docs:
                if node.get("content-desc") in ("Show roots", "Open navigation drawer") and select(node):
                    break
        if attempt in (3, 7):
            for node in docs:
                if node.get("text") == "Downloads" and select(node):
                    break
        time.sleep(.5)
    (OUT / "picker-diagnostic.png").write_bytes(adb("exec-out", "screencap", "-p"))
    raise RuntimeError("Missing disposable local fixture in Android picker: " + filename)


def fixtures():
    import json
    import struct
    import tempfile
    import zlib
    # Original test landscape, no commercial art or private catalog metadata.
    def chunk(tag, body):
        return struct.pack(">I", len(body)) + tag + body + struct.pack(">I", zlib.crc32(tag+body))
    rows = bytearray()
    for y in range(240):
        rows.append(0)
        for x in range(360):
            color = (34+y//2, 55+y//3, 90+y//4)
            if (x-230)**2 + (y-100)**2 < 48**2:
                color = (255, 193, 91)
            if y > 115 + abs(x % 160 - 80)//2:
                color = (40, 62, 89)
            if y > 160 + abs(x % 220 - 110)//3:
                color = (15, 33, 54)
            rows.extend(color)
    png = (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", 360, 240, 8, 2, 0, 0, 0))
           + chunk(b"IDAT", zlib.compress(bytes(rows))) + chunk(b"IEND", b""))
    with tempfile.TemporaryDirectory() as root:
        files = {"rxart.png": png, "rxlist.json": json.dumps([
            dict(id="fixture-orbit", Android=True, name="00 Orbit", approved=True),
            dict(id="not-mobile", Windows=True, name="00 Excluded")]).encode()}
        for name, body in files.items():
            src = pathlib.Path(root)/name
            src.write_bytes(body)
            target = "/sdcard/Download/" + name
            adb("push", str(src), target)
            adb("shell", "am", "broadcast", "-a", "android.intent.action.MEDIA_SCANNER_SCAN_FILE",
                "-d", "file://" + target)


adb("shell", "settings", "put", "system", "font_scale", "1.0")
adb("shell", "settings", "put", "system", "user_rotation", "0")
# Separate the picker journey from rotation and font-scale recreation.
adb("shell", "am", "force-stop", APP)
adb("shell", "wm", "size", "800x1500")
adb("shell", "wm", "density", "160")
fixtures()
adb("shell", "am", "start", "-W", "-n", APP + "/.MainActivity")
locate("Boost game")
locate("Menu", True)
locate("Support")
locate("Import local catalog", True)
pick("rxlist.json")
locate("Remove local catalog · 1")
locate("Library", True)
capture("local-missing", "00 Orbit")
locate("00 Orbit", True)
locate("Link local artwork", True)
pick("rxart.png")
locate("Unlink artwork")
locate("Close", True)
capture("local-linked", "00 Orbit")
adb("shell", "am", "force-stop", APP)
adb("shell", "am", "start", "-W", "-n", APP + "/.MainActivity")
locate("Library", True)
locate("00 Orbit", True)
capture("local-persisted", "Unlink artwork")
locate("Unlink artwork", True)
locate("Link local artwork")
locate("Close", True)
locate("Menu", True)
locate("Remove local catalog · 1", True)
# Wait for the asynchronous storage operation before leaving its composition.
for _ in range(5):
    nodes = fresh_hierarchy(adb)
    if not any(n.get("text") == "Remove local catalog · 1" for n in nodes.iter("node")):
        break
else:
    raise RuntimeError("Local catalog removal did not finish")
locate("Library", True)
capture("local-removed", "89 titles")
if len(list(OUT.glob("*.png"))) != 32:
    raise RuntimeError("Incomplete offline import evidence")
print("Local display import, linked art, restart, unlink and removal verified", flush=True)
