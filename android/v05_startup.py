"""Disposable API 35 release startup samples. Never export the signed test copy."""
import os
import re
import secrets
import subprocess
import tempfile
import time
from pathlib import Path

from hosted_adb import ready

APP = "net.routerx.mobile"


def run(*args, **kwargs):
    return subprocess.check_output(args, timeout=60, text=True, **kwargs).strip()


def shell(*args):
    return run("adb", "shell", *args)


def fixture_key(folder):
    key = folder / "fixture.p12"
    env = dict(os.environ, RX_LOCAL_PIN=secrets.token_hex(24))
    run("keytool", "-genkeypair", "-keystore", key, "-storepass:env", "RX_LOCAL_PIN",
        "-keypass:env", "RX_LOCAL_PIN", "-alias", "fixture", "-keyalg", "RSA",
        "-validity", "1", "-dname", "CN=Disposable Emulator", env=env)
    return key, env


def memory():
    summary = shell("dumpsys", "meminfo", "-s", APP)
    fields = re.search(r"TOTAL PSS:\s+(\d+).*?TOTAL RSS:\s+(\d+)", summary, re.S)
    if not fields:
        raise RuntimeError("Missing process memory counters")
    return tuple(map(int, fields.groups()))


def measure():
    samples = []
    for index in range(7):
        shell("am", "force-stop", APP)
        report = shell("am", "start", "-W", "-n", APP + "/.MainActivity")
        match = re.search(r"TotalTime:\s+(\d+)", report)
        if not match or "Status: ok" not in report or "LaunchState: COLD" not in report:
            raise RuntimeError("Incomplete process-cold launch")
        elapsed = int(match[1])
        time.sleep(1)
        pss, rss = memory()
        print(f"V05 cold round={index} warmup={index == 0} ms={elapsed} pss_kib={pss} rss_kib={rss}", flush=True)
        if index:
            samples.append(elapsed)
    # UI-only idle proxy. Never convert render counts to battery or watts.
    run("adb", "shell", "dumpsys", "gfxinfo", APP, "reset")
    time.sleep(15)
    frames = re.search(r"Total frames rendered:\s+(\d+)", shell("dumpsys", "gfxinfo", APP))
    print("V05 15s foreground idle frames", frames[1] if frames else "unavailable", "PSS/RSS KiB", memory())
    shell("input", "keyevent", "KEYCODE_HOME")
    time.sleep(15)
    print("V05 15s background PSS/RSS KiB", memory(), flush=True)
    if len(samples) != 6 or not all(0 < sample < 3000 for sample in samples):
        raise RuntimeError("V05 process-cold startup budget exceeded")


if __name__ == "__main__":
    ready(35)
    if (os.environ.get("RX_RUNNER") != "github-hosted" or shell("getprop", "ro.kernel.qemu") != "1"
            or shell("getprop", "ro.build.version.sdk") != "35" or "package:" + APP in shell("pm", "list", "packages", APP).splitlines()):
        raise RuntimeError("Expected a fresh hosted API 35 emulator")
    signer = Path(os.environ["ANDROID_HOME"]) / "build-tools/35.0.0/apksigner"
    with tempfile.TemporaryDirectory(dir=os.environ["RUNNER_TEMP"]) as folder:
        key, env = fixture_key(Path(folder))
        apk = Path(folder) / "fixture.apk"
        run(signer, "sign", "--ks", key, "--ks-pass", "env:RX_LOCAL_PIN", "--out", apk,
            "android/app/build/outputs/apk/release/app-release-unsigned.apk", env=env)
        run(signer, "verify", apk)
        run("adb", "install", apk)
        try:
            # Drain boot/install broadcasts once, never between launches. Do not
            # prelaunch the app, retry a sample or change the measured interval.
            started = time.monotonic()
            shell("am", "wait-for-broadcast-idle")
            print(f"V05 system broadcast drain_ms={round((time.monotonic()-started)*1000)}", flush=True)
            measure()
        finally:
            if "Success" not in run("adb", "uninstall", APP):
                raise RuntimeError("Disposable release cleanup failed")
