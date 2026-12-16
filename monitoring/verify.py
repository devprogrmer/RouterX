"""Exercise the provisioned dashboard against isolated native daemons on Actions."""
import base64
import contextlib
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess as sp
from threading import Thread
import time
import urllib.parse
import urllib.request


if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted" or os.environ.get("GITHUB_ACTIONS") != "true":
    raise RuntimeError("Hosted runner required")

work = Path(os.environ["RUNNER_TEMP"])/"observe"
home = work/"usr/share/grafana"
values = dict(desired_nodes=5, fresh_link_reports=3, wire_link_faults=1,
              recent_wire_handshakes=2, node_certificates=6, node_renewals_enabled=4,
              node_certificates_at_risk=1, sessions=17, leases=8, incidents=3,
              topology_expiry_timestamp_seconds=int(time.time())+600)
password = secrets.token_hex(32)
auth = "Basic "+base64.b64encode(("operator:"+password).encode()).decode()


class Metrics(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_GET(self):
        if self.path != "/metrics":
            self.send_error(404)
            return
        output = "".join(f"routerx_{k} {v}\n" for k,v in values.items()).encode()
        self.send_response(200)
        self.send_header("Content-Type","text/plain; version=0.0.4")
        self.send_header("Content-Length",str(len(output)))
        self.end_headers()
        self.wfile.write(output)


class LocalOnly(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        raise RuntimeError("Unexpected redirect")


def fetch(route):
    client = urllib.request.build_opener(urllib.request.ProxyHandler({}), LocalOnly)
    request = urllib.request.Request("http://127.0.0.1:3000/api/"+route, headers={"Authorization":auth})
    with client.open(request,timeout=4) as response:
        return json.load(response)


@contextlib.contextmanager
def process(name, args, extra):
    with (work/(name+".log")).open("wb") as stream:
        child = sp.Popen(args,env=dict(os.environ,**extra),stdout=stream,stderr=sp.STDOUT)
        try:
            yield child
        finally:
            child.terminate()
            try:
                child.wait(timeout=10)
            except sp.TimeoutExpired:
                child.kill()
                child.wait()


def single(expr):
    url = "datasources/proxy/uid/routerx-prom/api/v1/query?"+urllib.parse.urlencode({"query":expr})
    result = fetch(url)["data"]["result"]
    if len(result)!=1 or result[0]["metric"].get("job")!="routerx-platform":
        raise RuntimeError("Expected one series from the RouterX job")
    return float(result[0]["value"][1])


def service_pid():
    return int(sp.check_output(["systemctl","show","-p","MainPID","--value","grafana-server"]))


@contextlib.contextmanager
def provision(args, env):
    # This entire service, including its initial credentials, lives only on the VM.
    if Path("/etc/grafana").exists() or Path("/run/systemd/system/grafana-server.service").exists():
        raise RuntimeError("Expected an unused monitoring host")
    sp.run(["sudo","groupadd","--system","grafana"],check=True)
    sp.run(["sudo","mkdir","-p","/etc/grafana/provisioning/datasources",
            "/etc/grafana/provisioning/dashboards"],check=True)
    os.umask(0o077)
    secret = work/"credentials.env"
    secret.write_text("".join(f"{key}={value}\n" for key,value in env.items()))
    # Fail one service start on demand without editing the actual package.
    fault = work/"fail-once"
    guard = work/"before-start.py"
    guard.write_text("from pathlib import Path\nflag=Path(__file__).with_name('fail-once')\n"
                     "if flag.exists():\n    flag.unlink()\n    raise SystemExit(1)\n")
    unit = work/"grafana-server.service"
    unit.write_text("[Unit]\nDescription=Disposable Grafana\n[Service]\n"
                    f"User={os.getuid()}\nGroup=grafana\nEnvironmentFile={secret}\n"
                    f"ExecStartPre=/usr/bin/python3 {guard}\n"
                    f"ExecStart={' '.join(map(str,args))}\nNoNewPrivileges=true\n")
    sp.run(["sudo","install","-m","0644",unit,"/run/systemd/system/"],check=True)
    sp.run(["sudo","systemctl","daemon-reload"],check=True)
    inventory = work/"hosts.ini"
    inventory.write_text("[routerx_monitoring]\nlocalhost ansible_connection=local\n")
    command = ["/usr/bin/ansible-playbook","-i",inventory,"monitoring/configure.yml",
               "-e",'{"rx_fleet_dashboard":true}']
    try:
        sp.run(["sudo","systemctl","start","grafana-server"],check=True)
        for _ in range(45):
            try:
                if fetch("health")["database"]=="ok":
                    break
            except OSError:
                pass
            time.sleep(1)
        else:
            raise RuntimeError("Native service did not start")
        initial = service_pid()
        sp.run(command,check=True)
        changed = service_pid()
        if not initial or not changed or initial==changed:
            raise RuntimeError("Provisioning did not activate a new service")
        log = sp.check_output(command,text=True)
        if "changed=0 " not in log or changed!=service_pid():
            raise RuntimeError("Repeat deployment changed service state")
        print("Native dashboard provisioning restarted Grafana once and reapplied with zero changes")
        candidate = work/"candidate"
        candidate.mkdir()
        managed = {"routerx.json":"/etc/grafana/routerx/routerx.json",
                   "provider.yaml":"/etc/grafana/provisioning/dashboards/routerx.yaml",
                   "source.yaml":"/etc/grafana/provisioning/datasources/routerx.yaml"}
        for name in [*managed, "configure.yml"]:
            shutil.copyfile(Path("monitoring")/name,candidate/name)
        # Exercise all three restoration paths with harmless text changes.
        for name in managed:
            with (candidate/name).open("a") as draft:
                draft.write("\n")
        upgrade = [str(candidate/"configure.yml") if arg=="monitoring/configure.yml" else arg for arg in command]
        fault.touch()
        failed = sp.run(upgrade,stdout=sp.PIPE,stderr=sp.STDOUT,text=True,timeout=140)
        if (failed.returncode==0 or fault.exists() or changed==service_pid() or not service_pid()
                or "prior files were restored" not in failed.stdout):
            raise RuntimeError("Failed upgrade did not restore Grafana and stop the rollout")
        for name,path in managed.items():
            if sp.check_output(["sudo","cat",path])!=(Path("monitoring")/name).read_bytes():
                raise RuntimeError("Dashboard rollback left changed bytes in "+name)
        recovered = service_pid()
        log = sp.check_output(command,text=True)
        if "changed=0 " not in log or recovered!=service_pid():
            raise RuntimeError("Recovered deployment was not repeatable")
        if list(Path("/run").glob("routerx-monitor-*")):
            raise RuntimeError("Unexpected staging directory after recovery")
        print("Forced restart failure restored three files, recovered native Grafana and stopped rollout")
        yield
    finally:
        sp.run(["sudo","systemctl","stop","grafana-server"],check=True)
        secret.unlink(missing_ok=True)


def verify(prom):
    for _ in range(60):
        if not service_pid() or prom.poll() is not None:
            raise RuntimeError("Native monitoring service exited")
        try:
            data = fetch("dashboards/uid/routerx-fleet")
            if single('up{job="routerx-platform"}')==1:
                break
        except (OSError,RuntimeError) as err:
            reason = str(err)[:110]
        time.sleep(1)
    else:
        raise RuntimeError("Dashboard or data source unavailable: "+locals().get("reason","scrape failed"))
    doc = data["dashboard"]
    if not data["meta"]["provisioned"] or len(doc["panels"])!=8:
        raise RuntimeError("Unexpected provisioned dashboard")
    expected = [[1],[None],[2],[1],[5,3,2],[6,4,1],[17,8],[3]]
    for panel, row in zip(doc["panels"],expected,strict=True):
        if panel["datasource"]["uid"]!="routerx-prom":
            raise RuntimeError("Wrong data source")
        for query,want in zip(panel["targets"],row,strict=True):
            actual = single(query["expr"])
            if want is None:
                want = max(0,values["topology_expiry_timestamp_seconds"]-int(time.time()))
                if abs(actual-want) <= 3:
                    continue
            if actual!=want:
                raise RuntimeError("Measurement mismatch in "+panel["title"])
    print("Verified 8 provisioned panels and 12 PromQL results",flush=True)
    values.update(desired_nodes=0,fresh_link_reports=0,topology_expiry_timestamp_seconds=0)
    for _ in range(10):
        time.sleep(1)
        if all(single(doc["panels"][i]["targets"][0]["expr"])==0 for i in [1,2]):
            print("Unavailable topology produces zero lifetime and no phantom missing reports")
            return
    raise RuntimeError("Dashboard retained old topology readings")


with ThreadingHTTPServer(("127.0.0.1",0),Metrics) as server:
    Thread(target=server.serve_forever,daemon=True).start()
    config = work/"prometheus.json"
    config.write_text(json.dumps({"global":{"scrape_interval":"1s","scrape_timeout":"800ms"},
                                  "scrape_configs":[{"job_name":"routerx-platform",
                                    "static_configs":[{"targets":["127.0.0.1:"+str(server.server_port)]}]}]}))
    cmd = [work/"usr/bin/prometheus","--config.file="+str(config),"--web.listen-address=127.0.0.1:9090",
           "--storage.tsdb.path="+str(work/"prom-data")]
    args = [home/"bin/grafana","server","--homepath",home]
    env = dict(GF_SERVER_HTTP_ADDR="127.0.0.1",GF_SECURITY_ADMIN_USER="operator",
               GF_SECURITY_ADMIN_PASSWORD=password, GF_PATHS_DATA=str(work/"data"),
               GF_PATHS_PROVISIONING="/etc/grafana/provisioning", GF_PATHS_LOGS=str(work/"logs"),
               GF_PATHS_PLUGINS=str(work/"plugins"), GF_ANALYTICS_REPORTING_ENABLED="false",
               GF_ANALYTICS_CHECK_FOR_UPDATES="false", GF_ANALYTICS_CHECK_FOR_PLUGIN_UPDATES="false",
               GF_PLUGINS_PREINSTALL_DISABLED="true", GF_NEWS_NEWS_FEED_ENABLED="false")
    with process("prom",cmd,{}) as prom, provision(args,env):
        verify(prom)
    server.shutdown()
