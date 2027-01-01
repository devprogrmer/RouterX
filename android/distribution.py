"""Hosted-only release checks. No signing input is accepted from the repository."""
import hashlib
import os
import re
import struct
import subprocess
import sys
import tempfile
import time
import xml.etree.ElementTree as ET
import zipfile
from pathlib import Path

from v05_startup import APP, fixture_key, run, shell
from hosted_adb import ready

TOOLS = Path(os.environ["ANDROID_HOME"]) / "build-tools/35.0.0"
SIGNER = TOOLS / "apksigner"
INPUT = Path("migration")
ABIS = {"arm64-v8a": 183, "x86_64": 62}


def require(condition, reason):
    if not condition:
        raise RuntimeError(reason)


def reject(reason, *command):
    result = subprocess.run(command, capture_output=True, text=True, timeout=90)
    message = result.stdout + result.stderr
    require(result.returncode != 0 and reason in message, "Unexpected rejection result: " + message[:200])


def payload(path, prefix):
    with zipfile.ZipFile(path) as archive:
        names = archive.namelist()
        require(len(set(names)) == len(names) and archive.testzip() is None, "Duplicate or broken archive")
        libs = [n for n in names if n.startswith(prefix+"lib/") and n.endswith(".so")]
        packaged = {n[len(prefix):].split("/")[1] for n in libs}
        require(packaged == set(ABIS), f"ABI set {sorted(packaged)}")
        result = {}
        for abi, machine in ABIS.items():
            name = prefix + "lib/" + abi + "/librouterx_mobile.so"
            elf = archive.read(name)
            require(elf[:6] == b"\x7fELF\x02\x01" and struct.unpack_from("<H", elf, 18)[0] == machine,
                    "Unexpected ELF target")
            offset = struct.unpack_from("<Q", elf, 32)[0]
            size, count = struct.unpack_from("<HH", elf, 54)
            headers = [struct.unpack_from("<IIQQQQQQ", elf, offset+i*size) for i in range(count)]
            loads = [h for h in headers if h[0] == 1]
            require(loads and all(h[7] >= 16384 and (h[2]-h[3]) % 16384 == 0 for h in loads),
                    "Native page alignment " + abi)
            result[abi] = hashlib.sha256(elf).hexdigest()
        return result


def inspect_packages(folder):
    apk, bundle = INPUT/"current.apk", INPUT/"current.aab"
    require(payload(apk, "") == payload(bundle, "base/"), "Release APK and AAB disagree")
    run(TOOLS/"zipalign", "-c", "-P", "16", "4", apk)
    for code, name in enumerate(("prior", "current", "recovery"), 1):
        info = run(TOOLS/"aapt", "dump", "badging", INPUT/(name+".apk"))
        require(f"package: name='{APP}' versionCode='{code}'" in info and "sdkVersion:'29'" in info
                and "targetSdkVersion:'35'" in info and "application-debuggable" not in info, name)
    with zipfile.ZipFile(bundle) as z:
        require({"BundleConfig.pb", "base/manifest/AndroidManifest.xml", "base/dex/classes.dex"}
                <= set(z.namelist()), "Missing base module")
    key, env = fixture_key(folder)
    signed = folder/"signed.aab"
    run("jarsigner", "-keystore", key, "-storepass:env", "RX_LOCAL_PIN", "-signedjar",
        signed, bundle, "fixture", env=env)
    cert = subprocess.check_output(["keytool", "-exportcert", "-keystore", key, "-storepass:env",
                                    "RX_LOCAL_PIN", "-alias", "fixture"], env=env, timeout=30)
    verify = ["java", "android/VerifyBundle.java", signed, hashlib.sha256(cert).hexdigest()]
    run(*verify)
    with zipfile.ZipFile(signed, "a") as z:
        z.writestr("base/assets/unsigned", b"fixture")
    reject("Unsigned entry", *verify)
    print("D05 release APK/AAB, both ELF targets, 16 KiB alignment, signed bundle and tamper rejection")
    for path in (apk, bundle):
        print(path.name, hashlib.sha256(path.read_bytes()).hexdigest())


def language(label, tap=False):
    # A long install sequence can leave the hosted display asleep. Never
    # accept a dump left by an earlier version or replay a language tap.
    deadline = time.monotonic() + 45
    app_seen = alternate_seen = False
    while time.monotonic() < deadline:
        shell("rm", "-f", "/sdcard/d05.xml")
        result = shell("uiautomator", "dump", "/sdcard/d05.xml")
        if "dumped to" not in result:
            time.sleep(.4)
            continue
        for item in ET.fromstring(shell("cat", "/sdcard/d05.xml")).iter("node"):
            if item.get("package") == APP:
                app_seen = True
                alternate_seen |= item.get("text") in ("English", "فارسی")
            if item.get("package") == APP and item.get("text") == label:
                if tap:
                    l, t, r, b = map(int, re.findall(r"\d+", item.get("bounds")))
                    shell("input", "tap", str((l+r)//2), str((t+b)//2))
                return
        time.sleep(.4)
    raise RuntimeError(f"Missing release preference app_seen={app_seen} alternate_seen={alternate_seen}")


def installed(code, label="فارسی"):
    require(re.search(rf"\bversionCode={code}\b", shell("dumpsys", "package", APP)), "Version changed")
    shell("input", "keyevent", "KEYCODE_WAKEUP")
    shell("am", "force-stop", APP)
    require("Status: ok" in shell("am", "start", "-W", "-n", APP+"/.MainActivity"), "Launch failed")
    # ActivityManager can report launch success while System UI still owns focus.
    deadline = time.monotonic() + 30
    while time.monotonic() < deadline:
        windows = shell("dumpsys", "window")
        if any("mCurrentFocus=" in line and APP + "/" in line for line in windows.splitlines()):
            break
        time.sleep(.5)
    else:
        raise RuntimeError(f"Migration version {code} did not acquire window focus")
    language(label)
    require("10.90.0.1/" not in shell("ip", "addr") and "fd00:90::1/" not in shell("ip", "addr"),
            "Unexpected tunnel after migration")


def migrate(folder):
    api = int(os.environ["RX_API"])
    ready(api)
    require(os.environ.get("RX_RUNNER") == "github-hosted" and 29 <= api <= 35
            and shell("getprop", "ro.build.version.sdk") == str(api)
            and shell("getprop", "ro.kernel.qemu") == "1"
            and shell("getprop", "ro.product.cpu.abi") == "x86_64"
            and APP not in shell("pm", "list", "packages", APP), "Expected fresh hosted emulator")
    # Keep the disposable emulator awake across signing and package transitions.
    shell("svc", "power", "stayon", "true")
    shell("input", "keyevent", "KEYCODE_WAKEUP")
    key, env = fixture_key(folder)
    wrong = folder/"other"
    wrong.mkdir()
    other, other_env = fixture_key(wrong)

    def sign(name, dest, store, settings):
        run(SIGNER, "sign", "--ks", store, "--ks-pass", "env:RX_LOCAL_PIN",
            "--out", dest, INPUT/(name+".apk"), env=settings)
        report = run(SIGNER, "verify", "--print-certs", "--min-sdk-version", "29", dest)
        return re.findall(r"certificate SHA-256 digest: ([0-9a-f]{64})", report)

    old, new, recovery, rogue = (folder/(name+".apk") for name in ("old", "new", "recovery", "rogue"))
    pin = sign("prior", old, key, env)
    require(len(pin) == 1 and sign("current", new, key, env) == pin
            and sign("recovery", recovery, key, env) == pin
            and sign("recovery", rogue, other, other_env) != pin, "Signing fixture")
    damaged = folder/"damaged.apk"
    damaged.write_bytes(new.read_bytes())
    with zipfile.ZipFile(damaged, "a") as z:
        z.writestr("assets/extra", b"fixture")
    reject("", SIGNER, "verify", damaged)

    def install(path):
        # Separate the transfer from the package service's install call.
        # Never replay a mutation with an unknown commit outcome.
        ready(api)
        print(f"Migration API {api} installing {path.stem}", flush=True)
        # A cold API 29 package manager can exceed the shared 60s command
        # timeout after transfer. Bound this one call without replaying it.
        result = subprocess.check_output(
            ["adb", "install", "--no-streaming", "--no-incremental", "-r", path],
            timeout=120, text=True)
        require("Success" in result,
                "Install failed")

    def uninstall():
        require("Success" in run("adb", "uninstall", APP)
                and APP not in shell("pm", "list", "packages", APP), "Uninstall failed")

    try:
        install(old)
        installed(1, "English")
        language("English", True)
        language("فارسی")
        size = str(new.stat().st_size)
        session = re.search(r"\[(\d+)\]", shell("pm", "install-create", "-r", "-S", size))[1]
        try:
            run("adb", "push", new, "/data/local/tmp/d05.apk")
            require("Success" in shell("pm", "install-write", "-S", size, session, "base.apk",
                                       "/data/local/tmp/d05.apk"), "Staging failed")
        finally:
            require("Success" in shell("pm", "install-abandon", session), "Session cleanup")
            shell("rm", "-f", "/data/local/tmp/d05.apk")
        installed(1)
        install(new)
        installed(2)
        reject("INSTALL_FAILED_UPDATE_INCOMPATIBLE", "adb", "install", "--no-incremental", "-r", rogue)
        reject("INSTALL_FAILED_VERSION_DOWNGRADE", "adb", "install", "--no-incremental", "-r", old)
        installed(2)
        if api >= 33:
            permission = "android.permission.POST_NOTIFICATIONS"
            shell("pm", "grant", APP, permission)
            shell("pm", "revoke", APP, permission)
            require(permission+": granted=false" in shell("dumpsys", "package", APP), "Notification revoke")
        shell("cmd", "appops", "set", APP, "ACTIVATE_VPN", "ignore")
        require("ignore" in shell("cmd", "appops", "get", APP, "ACTIVATE_VPN"), "VPN policy")
        install(recovery)
        installed(3)
        require("ignore" in shell("cmd", "appops", "get", APP, "ACTIVATE_VPN"), "Revocation lost")
        uninstall()
        install(new)
        installed(2, "English")
        uninstall()
        print(f"D05 API {api} x86_64 release 1, interrupted install, 2, wrong signer, downgrade,"
              " revocation, recovery 3, uninstall and clean install passed")
    finally:
        failed = sys.exc_info()[0] is not None
        try:
            ready(api)
            if APP in shell("pm", "list", "packages", APP):
                uninstall()
        except (RuntimeError, subprocess.SubprocessError) as error:
            if not failed:
                raise
            print(f"Migration cleanup also failed: {type(error).__name__}", flush=True)


if __name__ == "__main__":
    require(os.environ.get("RUNNER_ENVIRONMENT") == "github-hosted", "Hosted workflow only")
    with tempfile.TemporaryDirectory(dir=os.environ["RUNNER_TEMP"]) as temp:
        {"inspect": inspect_packages, "migrate": migrate}[sys.argv[1]](Path(temp))
