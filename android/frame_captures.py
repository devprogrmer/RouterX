"""Capture actual Frame destinations on a disposable standard hosted API 35 device."""
import hashlib
import pathlib
import re
import subprocess
import time
import xml.etree.ElementTree as ET

from hosted_adb import ready

APP = "net.routerx.mobile"
APK = pathlib.Path("android/app/build/outputs/apk/debug/app-debug.apk")
OUT = pathlib.Path("frame-captures")


def adb(*args):
    return subprocess.check_output(["adb", *args], timeout=45)


def locate(text, tap=False):
    for _ in range(5):
        adb("shell", "uiautomator", "dump", "/sdcard/frame.xml")
        tree = ET.fromstring(adb("exec-out", "cat", "/sdcard/frame.xml"))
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
    raise RuntimeError(f"Missing visible Frame control {text}")


def capture(name, label):
    locate(label)
    png = adb("exec-out", "screencap", "-p")
    if not png.startswith(b"\x89PNG\r\n\x1a\n") or len(png) < 10000:
        raise RuntimeError(f"Invalid frame {name}")
    (OUT / f"{name}.png").write_bytes(png)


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
def pick(filename):
    for attempt in range(10):
        adb("shell", "uiautomator", "dump", "/sdcard/frame.xml")
        tree = ET.fromstring(adb("exec-out", "cat", "/sdcard/frame.xml"))
        docs = [n for n in tree.iter("node") if n.get("package") in
                ("com.android.documentsui", "com.google.android.documentsui")]
        def select(node):
            x, y, right, bottom = map(int, re.findall(r"-?\d+", node.get("bounds")))
            if x < right and y < bottom:
                adb("shell", "input", "tap", str((x+right)//2), str((y+bottom)//2))
                time.sleep(.6)
                return True
            return False
        for node in docs:
            if node.get("text") in (filename, filename.split(".")[0]) and select(node):
                return
        if attempt in (2, 6):
            for node in docs:
                if node.get("content-desc") in ("Show roots", "Open navigation drawer") and select(node):
                    break
        if attempt in (3, 7):
            for node in docs:
                if node.get("text") == "Downloads" and select(node):
                    break
        time.sleep(.5)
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
adb("shell", "wm", "size", "800x1200")
fixtures()
locate("Menu", True)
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
locate("Library", True)
capture("local-removed", "89 titles")
if len(list(OUT.glob("*.png"))) != 32:
    raise RuntimeError("Incomplete offline import evidence")
print("Local display import, linked art, restart, unlink and removal verified", flush=True)
