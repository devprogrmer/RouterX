"""Exercise the dedicated native Prometheus deployment on a disposable VM."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import urllib.request
import os
from pathlib import Path
import shutil
import ssl
import subprocess as sp
import tempfile
from threading import Thread

if os.getenv("RUNNER_ENVIRONMENT") != "github-hosted" or os.getenv("GITHUB_ACTIONS")!="true":
    raise RuntimeError("Only supported on a disposable GitHub runner")
if Path("/etc/routerx/prometheus").exists() or Path("/etc/systemd/system/routerx-prometheus.service").exists():
    raise RuntimeError("Expected unconfigured observer")
os.umask(0o077)
stage = Path(os.environ["RUNNER_TEMP"])/"observe"
for tool in ("prometheus","promtool"):
    source = stage/"usr/bin"/tool
    if Path("/usr/bin",tool).exists():
        raise RuntimeError("Expected unused monitoring VM")
    sp.run(["sudo","install","-m","0755",source,"/usr/bin/"+tool],check=True)
work = Path(tempfile.mkdtemp())
sp.run(["bash","lab/pki.sh",work],check=True,stderr=sp.DEVNULL)
leaf = (work/"client/leaf.der").read_bytes()
context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
context.minimum_version = ssl.TLSVersion.TLSv1_3
context.load_verify_locations(cafile=str(work/"client.crt"))
context.load_cert_chain(work/"server/leaf.pem",work/"server/key.pem")
context.verify_mode = ssl.CERT_REQUIRED
seen = []


class Protected(BaseHTTPRequestHandler):
    def log_message(self,*args):
        pass

    def do_GET(self):
        if self.path!="/metrics" or self.connection.getpeercert(binary_form=True)!=leaf:
            self.send_error(403)
            return
        seen.append(self.connection.version())
        data = b"# TYPE routerx_desired_nodes gauge\nrouterx_desired_nodes 3\n"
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
    params=dict(rx_scrape=True,rx_scrape_alerts=True,rx_scrape_links=True,rx_scrape_identity=str(identity),rx_scrape_name="relay.routerx.test",
                rx_scrape_host="127.0.0.1",rx_scrape_port=server.server_port)
    (work/"params.json").write_text(json.dumps(params))
    try:
        deploy(True)
        started=pid()
        if not started or not seen or set(seen)!={"TLSv1.3"}:
            raise RuntimeError("Missing authenticated TLS 1.3 scrape")
        client=urllib.request.build_opener(urllib.request.ProxyHandler({}))
        with client.open("http://127.0.0.1:9090/api/v1/rules",timeout=5) as response:
            groups=json.load(response)["data"]["groups"]
        if {g["name"]:len(g["rules"]) for g in groups}!={"routerx-platform":5,"routerx-links":2}:
            raise RuntimeError("Incorrect loaded monitoring profile")
        print("Native Prometheus loaded five platform rules and two optional link rules")
        params["rx_scrape_links"]=False
        (work/"params.json").write_text(json.dumps(params))
        if "Reject configuration drift" not in deploy(False) or pid()!=started:
            raise RuntimeError("Unreviewed rule profile change")
        params["rx_scrape_links"]=True
        (work/"params.json").write_text(json.dumps(params))
        if "changed=0 " not in deploy(True) or pid()!=started:
            raise RuntimeError("Reapply replaced the observer")
        shutil.copyfile(work/"unrelated/leaf.pem",identity/"monitor.pem")
        rejected=deploy(False)
        if "Refuse implicit observer identity rotation" not in rejected or pid()!=started:
            raise RuntimeError("Unexpected replacement or unrelated failure")
        if sp.check_output(["sudo","cat","/etc/routerx/prometheus/monitor.pem"])!=(work/"client/leaf.pem").read_bytes():
            raise RuntimeError("Installed certificate changed")
        print("Native Prometheus verified pinned TLS 1.3 client, no-op reapply and certificate drift refusal")
    finally:
        sp.run(["sudo","systemctl","disable","--now","routerx-prometheus.service"],check=False)
        server.shutdown()
