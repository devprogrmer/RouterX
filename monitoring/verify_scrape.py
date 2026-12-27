"""Exercise the dedicated native Prometheus deployment on a disposable VM."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import hashlib
import json
import urllib.request
import os
from pathlib import Path
import shutil
import ssl
import subprocess as sp
import tempfile
import time
from incidents import inspect_source
from threading import Thread, Event

if os.getenv("RUNNER_ENVIRONMENT") != "github-hosted" or os.getenv("GITHUB_ACTIONS")!="true":
    raise RuntimeError("Only supported on a disposable GitHub runner")
if Path("/etc/routerx/prometheus").exists() or Path("/etc/systemd/system/routerx-prometheus.service").exists():
    raise RuntimeError("Expected unconfigured observer")
os.umask(0o077)
stage = Path(os.environ["RUNNER_TEMP"])/"observe"
programs = ("prometheus","promtool")
target = Path("/opt/routerx-observer")
if target.exists() or any(Path("/usr/bin",name).exists() for name in programs):
    raise RuntimeError("Expected unused monitoring VM")
pins = {name:hashlib.sha256((stage/"usr/bin"/name).read_bytes()).hexdigest() for name in programs}
work = Path(tempfile.mkdtemp())
sp.run(["bash","lab/pki.sh",work],check=True,stderr=sp.DEVNULL)
leaf = (work/"client/leaf.der").read_bytes()
context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
context.minimum_version = ssl.TLSVersion.TLSv1_3
context.load_verify_locations(cafile=str(work/"client.crt"))
context.load_cert_chain(work/"server/leaf.pem",work/"server/key.pem")
context.verify_mode = ssl.CERT_REQUIRED
seen = []
withhold_metric = Event()


class Protected(BaseHTTPRequestHandler):
    def log_message(self,*args):
        pass

    def do_GET(self):
        if self.path!="/metrics" or self.connection.getpeercert(binary_form=True)!=leaf:
            self.send_error(403)
            return
        seen.append(self.connection.version())
        data = b"# TYPE routerx_desired_nodes gauge\nrouterx_desired_nodes 3\n"
        data += b'routerx_sessions{player="private-fixture"} 1\n'
        data += b'routerx_transport_decisions_total{result="compatible"} 1\n'
        data += b'routerx_transport_decisions_total{result="private-fixture"} 1\n'
        data += b'routerx_private_fixture 1\n'
        if withhold_metric.is_set():
            data = b"# observer deliberately has no platform reading\n"
        self.send_response(200)
        self.send_header("Content-Type","text/plain; version=0.0.4")
        self.send_header("Content-Length",str(len(data)))
        self.end_headers()
        self.wfile.write(data)


def pid():
    return int(sp.check_output(["systemctl","show","-p","MainPID","--value","routerx-prometheus"]))


def deploy(expect):
    result = sp.run(["/usr/bin/ansible-playbook","-i",work/"hosts","monitoring/scrape.yml",
                     "-e","@"+str(work/"params.json")],stdout=sp.PIPE,stderr=sp.STDOUT,
                    text=True,timeout=170)
    if (result.returncode==0)!=expect:
        # Keep runtime data private even if a future task interpolates it.
        names = [line for line in result.stdout.splitlines() if line.startswith("TASK [")]
        print(names[-5:],flush=True)
        for word in ("promtool","invalid","failed","denied","unknown","timeout","field","error"):
            print(word,result.stdout.lower().count(word))
        raise RuntimeError("Unexpected deployment status")
    return result.stdout


with ThreadingHTTPServer(("127.0.0.1",0),Protected) as server:
    server.socket=context.wrap_socket(server.socket,server_side=True)
    Thread(target=server.serve_forever,daemon=True).start()
    (work/"hosts").write_text("[routerx_monitoring]\nlocalhost ansible_connection=local\n")
    identity=work/"observer"
    identity.mkdir()
    for name,file in (("monitor.pem","client/leaf.pem"),("monitor.key","client/key.pem"),
                      ("platform-ca.pem","server.crt")):
        shutil.copyfile(work/file,identity/name)
    params=dict(rx_observer_install=True,rx_observer_binaries=str(stage/"usr/bin"),
                rx_observer_sha256=pins,rx_scrape=True,rx_scrape_alerts=True,rx_scrape_links=True,rx_scrape_identity=str(identity),rx_scrape_name="relay.routerx.test",
                rx_scrape_host="127.0.0.1",rx_scrape_port=server.server_port)
    (work/"params.json").write_text(json.dumps(params))
    try:
        wrong = params | {"rx_observer_sha256":pins | {"promtool":"0"*64}}
        (work/"params.json").write_text(json.dumps(wrong))
        if "Verify controller binaries" not in deploy(False) or target.exists():
            raise RuntimeError("An incorrect tool pin reached the observer")
        (work/"params.json").write_text(json.dumps(params))
        deploy(True)
        started=pid()
        for name in programs:
            if Path("/usr/bin",name).exists() or hashlib.sha256((target/name).read_bytes()).hexdigest()!=pins[name]:
                raise RuntimeError("Unexpected observer program or installation path")
        if Path(sp.check_output(["sudo","readlink",f"/proc/{started}/exe"],text=True).strip())!=target/"prometheus":
            raise RuntimeError("Wrong service executable")
        print("Verified installed Prometheus and promtool hashes, isolated paths and active service image")
        if not started or not seen or set(seen)!={"TLSv1.3"}:
            raise RuntimeError("Missing authenticated TLS 1.3 scrape")
        client=urllib.request.build_opener(urllib.request.ProxyHandler({}))
        with client.open("http://127.0.0.1:9090/api/v1/rules",timeout=5) as response:
            groups=json.load(response)["data"]["groups"]
        if {g["name"]:len(g["rules"]) for g in groups}!={"routerx-platform":5,"routerx-links":2,"routerx-monitoring-objectives":2}:
            raise RuntimeError("Incorrect loaded monitoring profile")
        print("Native Prometheus loaded five platform rules and two optional link rules")
        with client.open("http://127.0.0.1:9090/api/v1/query?query=%7B__name__%3D~%22routerx_.%2A%22%7D",timeout=5) as response:
            metrics=[x["metric"] for x in json.load(response)["data"]["result"]]
        if (len(metrics)!=3 or "private" in json.dumps(metrics) or
            {m["__name__"] for m in metrics}!={"routerx_sessions","routerx_desired_nodes","routerx_transport_decisions_total"} or
            any(set(m)-{"__name__","result","job","instance"} for m in metrics) or
            [m["result"] for m in metrics if "result" in m]!=["compatible"]):
            raise RuntimeError("Unexpected telemetry dimension or lost approved series")
        limits=sp.check_output(["systemctl","show","routerx-prometheus","-p","MemoryMax","-p","TasksMax","-p","CPUQuotaPerSecUSec"],text=True)
        if not {"MemoryMax=536870912","TasksMax=128","CPUQuotaPerSecUSec=1s"}.issubset(limits.splitlines()):
            raise RuntimeError("Observer resource budget absent")
        print("O02 retained three approved series with bounded labels, CPU, memory and tasks")
        params["rx_scrape_links"]=False
        (work/"params.json").write_text(json.dumps(params))
        if "Reject configuration drift" not in deploy(False) or pid()!=started:
            raise RuntimeError("Unreviewed rule profile change")
        params["rx_scrape_links"]=True
        (work/"params.json").write_text(json.dumps(params))
        before = len(seen)
        if "changed=0 " not in deploy(True) or pid()!=started or len(seen)<=before:
            raise RuntimeError("Reapply replaced the observer")
        # Replacing a file with identical verified bytes still leaves the
        # running process on a different inode. Preserve and restore the original.
        current=target/"prometheus"
        saved=target/"prometheus.previous"
        candidate=target/"prometheus.candidate"
        sp.run(["sudo","cp","-p",current,candidate],check=True)
        sp.run(["sudo","mv",current,saved],check=True)
        try:
            sp.run(["sudo","mv",candidate,current],check=True)
            if "Require the active observer" not in deploy(False) or pid()!=started:
                raise RuntimeError("An unverified running observer was accepted")
        finally:
            sp.run(["sudo","mv",saved,current],check=True)
        print("Service image drift rejected without restarting Prometheus")
        withhold_metric.set()
        try:
            before=len(seen)
            result=deploy(False)
            if ("Wait for an authenticated platform measurement" not in result
                or len(seen)<=before or pid()!=started):
                raise RuntimeError("Missing or stale measurement accepted")
        finally:
            withhold_metric.clear()
        if "changed=0 " not in deploy(True) or pid()!=started:
            raise RuntimeError("Observer did not recover in place")
        print("Observer rejected stale measurements and verified fresh recovery without restart")
        sp.run(["sudo","chmod","0750",target/"promtool"],check=True)
        try:
            if "Refuse implicit observer binary replacement" not in deploy(False) or pid()!=started:
                raise RuntimeError("Unexpected binary drift handling")
        finally:
            sp.run(["sudo","chmod","0755",target/"promtool"],check=True)
        print("Observer rejected changed tool permissions without restarting the healthy service")
        shutil.copyfile(work/"unrelated/leaf.pem",identity/"monitor.pem")
        rejected=deploy(False)
        if "Refuse implicit observer identity rotation" not in rejected or pid()!=started:
            raise RuntimeError("Unexpected replacement or unrelated failure")
        if sp.check_output(["sudo","cat","/etc/routerx/prometheus/monitor.pem"])!=(work/"client/leaf.pem").read_bytes():
            raise RuntimeError("Installed certificate changed")
        print("Native Prometheus verified pinned TLS 1.3 client, no-op reapply and certificate drift refusal")
        reasons, sample = inspect_source(time.time())
        if not sample or "missing" in reasons:
            raise RuntimeError("Incident bridge cannot read installed observer")
        guard = sp.check_output(["systemctl","show","routerx-prometheus","-p","StartLimitBurst",
                                 "-p","StartLimitIntervalUSec","-p","Restart"],text=True)
        if not {"StartLimitBurst=3","StartLimitIntervalUSec=5min","Restart=on-failure"}.issubset(guard.splitlines()):
            raise RuntimeError("Observer restart budget not active")
        # Only the disposable service whose live executable and PID were verified above.
        if pid()!=started or not started:
            raise RuntimeError("Unexpected observer before recovery drill")
        before=len(seen)
        sp.run(["sudo","systemctl","kill","--signal=SIGKILL","routerx-prometheus.service"],check=True)
        deadline=time.monotonic()+60
        while time.monotonic()<deadline:
            replacement=pid()
            if replacement and replacement!=started and len(seen)>before:
                break
            time.sleep(1)
        else:
            raise RuntimeError("No replacement observer with a new authenticated scrape")
        print("O03 observer recovered automatically under the three-start budget")
    finally:
        sp.run(["sudo","systemctl","disable","--now","routerx-prometheus.service"],check=False)
        server.shutdown()
