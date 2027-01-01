"""Drive the payment boundary from outside the disposable emulator process."""
import subprocess
import time
import uuid

app = "net.routerx.mobile"
marker = "payment-" + uuid.uuid4().hex
runner = ["adb", "shell", "am", "instrument", "-w", "-e", "class",
          app + ".PaymentRecoveryTest#processBoundary", "-e", "marker", marker,
          "-e", "paymentPhase"]
component = app + ".test/androidx.test.runner.AndroidJUnitRunner"


def pid():
    return subprocess.run(["adb", "shell", "pidof", app], capture_output=True,
                          text=True, timeout=10).stdout.strip()


with subprocess.Popen(runner + ["handoff", component], stdout=subprocess.PIPE) as first:
    try:
        for _ in range(60):
            if first.poll() is not None:
                raise RuntimeError("payment handoff terminated early")
            if subprocess.run(["adb", "shell", "run-as", app, "ls", "files/" + marker],
                              capture_output=True, timeout=10).returncode == 0:
                break
            time.sleep(0.5)
        else:
            raise RuntimeError("payment handoff never became ready")
        if not pid():
            raise RuntimeError("no payment process")
        subprocess.run(["adb", "shell", "am", "force-stop", app], check=True, timeout=10)
        first.wait(timeout=20)
        if pid():
            raise RuntimeError("payment process survived")
    finally:
        if first.poll() is None:
            first.kill()
result = subprocess.check_output(runner + ["restart", component], text=True, timeout=90)
if "OK (1 test)" not in result:
    raise RuntimeError("post-death order recovery failed: " + result[-1500:])
print("Payment process terminated and signed-in order recovered")
