"""Hosted-only installed incident worker, fake Prometheus and two real mTLS receivers."""
import hashlib
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import ssl
import subprocess as sp
import tempfile
from threading import Thread
import time
from urllib.parse import parse_qs, urlsplit

if os.getenv("RUNNER_ENVIRONMENT") != "github-hosted" or os.getenv("GITHUB_ACTIONS") != "true":
    raise RuntimeError("Requires disposable hosted Ubuntu")
unit = "routerx-incidents.service"
timer = "routerx-incidents.timer"
root = Path("/etc/routerx/oncall")
installed = Path("/opt/routerx-observer")
for path in (root.parent, installed, Path("/var/lib/routerx-incidents"),
             Path("/etc/systemd/system")/unit, Path("/etc/systemd/system")/timer):
    if path.exists():
        raise RuntimeError("Expected unused incident host")

os.umask(0o077)
work = Path(tempfile.mkdtemp())
sp.run(["bash","lab/pki.sh",work],check=True)
(work/"san").write_text("extendedKeyUsage=serverAuth\nsubjectAltName=DNS:localhost\n")
sp.run(["openssl","x509","-req","-in",work/"server/leaf.csr","-CA",work/"server.crt",
        "-CAkey",work/"server.key","-CAcreateserial","-days","1","-extfile",work/"san",
        "-out",work/"local.pem"],check=True,stderr=sp.DEVNULL)
sp.run(["openssl","x509","-req","-in",work/"client/leaf.csr","-CA",work/"client.crt",
        "-CAkey",work/"client.key","-CAcreateserial","-days","0","-extfile",work/"client/ext",
        "-out",work/"expired.pem"],check=True,stderr=sp.DEVNULL)
ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
ctx.minimum_version = ssl.TLSVersion.TLSv1_3
ctx.load_cert_chain(work/"local.pem", work/"server/key.pem")
ctx.load_verify_locations(cafile=str(work/"client.crt"))
ctx.verify_mode = ssl.CERT_REQUIRED
trusted = hashlib.sha256((work/"client/leaf.der").read_bytes()).digest()
calls = []
healthy = False
refuse = False


class Fixture(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        expr = parse_qs(urlsplit(self.path).query)["query"][0]
        rows = []
        if expr.startswith("ALERTS"):
            if not healthy:
                rows = [{"metric":{"alertname":"RouterXWireLinkDrift","node":"private-node"},
                         "value":[time.time(),"1"]}]
        else:
            value = time.time() if expr.startswith("timestamp") else 1
            rows = [{"metric":{}, "value":[time.time(),str(value)]}]
        self.send_response(200)
        self.end_headers()
        self.wfile.write(json.dumps({"status":"success","data":{"resultType":"vector","result":rows}}).encode())

    def do_POST(self):
        if self.path != "/v1/incidents" or self.connection.version() != "TLSv1.3":
            self.send_error(403)
            return
        leaf = self.connection.getpeercert(binary_form=True)
        if hashlib.sha256(leaf).digest() != trusted:
            self.send_error(403)
            return
        body = self.rfile.read(min(1025, int(self.headers["Content-Length"])))
        payload = json.loads(body)
        key = self.headers["Idempotency-Key"]
        if len(body)>1024 or b"private" in body or payload["key"]!=key:
            self.send_error(400)
            return
        channel = self.server.server_port - 9443
        calls.append((channel, payload))
        self.send_response(503 if refuse and channel == 0 else 204)
        self.send_header("Idempotency-Key", key)
        self.end_headers()


def sudo(*args):
    sp.run(["sudo", *args], check=True, timeout=25)


def execute():
    sudo("systemctl", "start", unit)


def identity(name):
    for suffix in ("pem","key"):
        src = "leaf.pem" if suffix=="pem" else "key.pem"
        sudo("install","-m","0600",work/name/src,root/f"client0.{suffix}")


servers = []
try:
    for port in (9090,9443,9444):
        server = ThreadingHTTPServer(("127.0.0.1",port),Fixture)
        if port != 9090:
            server.socket = ctx.wrap_socket(server.socket,server_side=True)
        Thread(target=server.serve_forever,daemon=True).start()
        servers.append(server)
    sudo("install","-d","-m","0755",installed)
    sudo("install","-d","-m","0700",root,root.parent/"prometheus")
    sudo("install","-m","0644","monitoring/incidents.py",installed/"incidents.py")
    for item in (unit,timer):
        sudo("install","-m","0644","monitoring/"+item,Path("/etc/systemd/system")/item)
    for src,dst in (("client/leaf.pem",root.parent/"prometheus/monitor.pem"),
                    ("server.crt",root/"ca.pem"),("client/leaf.pem",root/"client1.pem"),
                    ("client/key.pem",root/"client1.key")):
        sudo("install","-m","0600",work/src,dst)
    identity("client")
    sudo("install","-m","0600",work/"expired.pem",root/"client0.pem")
    sudo("systemctl","daemon-reload")
    sudo("systemd-analyze","verify",Path("/etc/systemd/system")/unit,Path("/etc/systemd/system")/timer)
    execute()
    if [channel for channel,_ in calls]!=[1] or calls[0][1]["phase"]!="escalated":
        raise RuntimeError("Expired primary was trusted or escalation was missed")
    if calls[0][1]["causes"]!=["RouterXWireLinkDrift","credential"]:
        raise RuntimeError("Credential fault not correlated")
    incident = calls[0][1]["incident"]
    execute()
    if len(calls)!=1:
        raise RuntimeError("Restart duplicated escalation")
    identity("client")
    refuse = True
    time.sleep(16)
    execute()
    if [channel for channel,_ in calls]!=[1,0]:
        raise RuntimeError("Rotated identity did not retry")
    refuse = False
    time.sleep(31)
    execute()
    if len(calls)!=3 or calls[1]!=calls[2]:
        raise RuntimeError("Failed delivery lost the original key")
    healthy = True
    execute()
    if len(calls)!=3:
        raise RuntimeError("Premature recovery")
    time.sleep(16)
    execute()
    if (len(calls)!=5 or any(p["incident"]!=incident for _,p in calls) or
        [c for c,p in calls if p["phase"]=="resolved"]!=[0,1]):
        raise RuntimeError("Recovery did not close both channels")
    execute()
    if len(calls)!=5:
        raise RuntimeError("Duplicate resolution")
    sudo("mv",root/"client0.key",root/"held.key")
    execute()
    if len(calls)!=6 or calls[-1][0]!=1 or calls[-1][1]["causes"]!=["credential"]:
        raise RuntimeError("Missing primary key blocked fallback delivery")
    if calls[-1][1]["incident"] == incident:
        raise RuntimeError("New fault reused a closed incident")
    sudo("mv",root/"held.key",root/"client0.key")
    limits = sp.check_output(["systemctl","show",unit,"-p","MemoryMax","-p","TasksMax",
                              "-p","CPUQuotaPerSecUSec","-p","TimeoutStartUSec"],text=True)
    if not {"MemoryMax=67108864","TasksMax=8","CPUQuotaPerSecUSec=500ms",
            "TimeoutStartUSec=12s"} <= set(limits.splitlines()):
        raise RuntimeError("Worker limits missing")
    print("O03 missing key isolated, 64 MiB, 8 tasks, 50% CPU and 12s timeout verified")
    sudo("systemctl","start",timer)
    sudo("systemctl","is-active","--quiet",timer)
    print("O03 installed mTLS escalation, rejected identity, 503 retry, deduplication and two-channel recovery passed")
finally:
    sp.run(["sudo","systemctl","stop",timer,unit],check=False)
    for server in servers:
        server.shutdown()
        server.server_close()
