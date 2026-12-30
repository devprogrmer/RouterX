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
