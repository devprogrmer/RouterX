"""Bounded readiness for a single disposable hosted emulator."""
import os
import re
import subprocess
import time


def probe(*args):
    return subprocess.check_output(["adb", *args], timeout=3, text=True,
                                   stderr=subprocess.DEVNULL).strip()


def ready(api):
    if os.environ.get("RX_RUNNER") != "github-hosted" or not 29 <= api <= 35:
        raise RuntimeError("Expected hosted Android qualification")
    deadline = time.monotonic() + 40
    reconnect = True
    phase = "transport"
    for attempt in range(8):
        if time.monotonic() >= deadline:
            break
        try:
            phase = "transport"
            rows = probe("devices").splitlines()
            if not rows or rows[0].strip() != "List of devices attached" or len(rows) > 2:
                raise RuntimeError("Ambiguous ADB inventory")
            if len(rows) == 2:
                match = re.fullmatch(r"(emulator-\d+)\s+(device|offline)", rows[1])
                if not match or os.environ.get("ANDROID_SERIAL", match[1]) != match[1]:
                    raise RuntimeError("Unexpected emulator identity or state")
                os.environ["ANDROID_SERIAL"] = match[1]
                if match[2] == "offline":
                    phase = "offline"
                    if reconnect:
                        reconnect = False
                        probe("reconnect", "offline")
                else:
                    phase = "boot"
                    if probe("shell", "getprop", "sys.boot_completed") == "1":
                        if (probe("shell", "getprop", "ro.build.version.sdk") != str(api)
                                or probe("shell", "getprop", "ro.kernel.qemu") != "1"):
                            raise RuntimeError("Unexpected emulator API or platform")
                        phase = "package manager"
                        if probe("shell", "pm", "path", "android").startswith("package:"):
                            print(f"ADB API {api} ready on probe {attempt+1}", flush=True)
                            return
        except (subprocess.CalledProcessError, subprocess.TimeoutExpired):
            pass
        print(f"ADB API {api} waiting for {phase} probe={attempt+1}", flush=True)
        time.sleep(1)
    raise RuntimeError(f"ADB API {api} not ready at {phase}")


def fresh_hierarchy(adb):
    """A null root can leave the previous dump intact even with exit code 0."""
    import uuid
    import xml.etree.ElementTree as ET

    for attempt in range(3):
        if attempt:
            time.sleep(0.5)
        path = f"/sdcard/frame-{uuid.uuid4().hex}.xml"
        try:
            announcement = adb("shell", "uiautomator", "dump", path)
            if path.encode() not in announcement:
                continue
            tree = ET.fromstring(adb("exec-out", "cat", path))
        except (ET.ParseError, subprocess.CalledProcessError) as error:
            print(f"Frame hierarchy attempt {attempt+1}: {type(error).__name__}", flush=True)
            continue
        finally:
            adb("shell", "rm", "-f", path)
        if tree.tag == "hierarchy" and tree.find("node") is not None:
            return tree
    raise RuntimeError("Missing fresh Android UI hierarchy after three attempts")
