"""Isolated test checkout against the installed HTTPS platform and PostgreSQL."""
import base64
import hashlib
import http.client
import json
import os
from pathlib import Path
import secrets
import socket
import ssl
import subprocess
import sys
import time

if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted" or os.environ.get("GITHUB_ACTIONS") != "true":
    raise SystemExit("disposable hosted VM required")
os.umask(0o077)
work = Path(sys.argv[1])
checkout = work / "checkout"
operator = work / "platform"
relay = checkout / "relay"
platform = Path("out/routerx-platform").resolve()
app = hashlib.sha256(b"disposable").hexdigest()
selector = dict(Application=app, Game="match", Region="ci", Category="gameplay", Transport="udp")


def fingerprint(role):
    return hashlib.sha256((work / role / "leaf.der").read_bytes()).hexdigest()


def setup():
    binding = dict(Relay=fingerprint("unrelated"), Device=fingerprint("client"), **selector)
    (checkout / "server/delivery.json").write_text(json.dumps([binding], separators=(",", ":")))
    route=dict(Relay=binding["Relay"],Package="net.routerx.probe",Endpoint="192.0.2.3:39501",Name="relay.routerx.test")
    (checkout/"server/mobile.json").write_text(json.dumps([route],separators=(",",":")))
    private=checkout/"mobile-key.pem"
    subprocess.run(["openssl","genpkey","-algorithm","ED25519","-out",private],check=True)
    for ext,options in [("pub",["-pubout"]),("seed",[])]:
        key=subprocess.check_output(["openssl","pkey","-in",private,"-outform","DER"]+options)
        (checkout/("server/mobile."+ext)).write_bytes(key[-32:])
    relay.mkdir()
    for name, content in {"delivery.addr": "127.0.0.1:39502", "delivery.name": "relay.routerx.test",
                          "delivery.peer": binding["Device"], "delivery.transport": "udp",
                          "bind": "127.0.0.1:39501"}.items():
        (relay / name).write_text(content)
    for name, source in {"delivery-ca.der": "client/trust.der", "delivery.pem": "unrelated/leaf.pem",
                         "delivery.key": "unrelated/key.pem", "authority.pub": "checkout/issuer.pub"}.items():
        (relay / name).write_bytes((work / source).read_bytes())
    subprocess.run(["openssl", "genpkey", "-algorithm", "ED25519", "-out", checkout/"settlement.pem"], check=True)
    public = subprocess.check_output(["openssl", "pkey", "-in", checkout/"settlement.pem", "-pubout", "-outform", "DER"])
    (operator/"payment.pub").write_bytes(public[-32:])
    (operator/"payment.merchant").write_text(secrets.token_hex(32))


def staff_assertion(options):
    # Independent, disposable systemd fixture. Never log proof material.
    origin = "https://relay.routerx.test:39502"
    key = json.loads((work/"operator.fixture").read_text())
    def encode(data):
        return base64.urlsafe_b64encode(data).decode().rstrip("=")
    client = json.dumps(dict(type="webauthn.get",origin=origin,challenge=options["publicKey"]["challenge"],
                             crossOrigin=False),separators=(",",":")).encode()
    counter = work/"staff-counter"
    count = int(counter.read_text())+1 if counter.exists() else 10
    counter.write_text(str(count))
    auth = hashlib.sha256(b"relay.routerx.test").digest()+bytes([5])+count.to_bytes(4,"big")
    import tempfile
    with tempfile.NamedTemporaryFile(dir=work) as signer:
        signer.write(base64.b64decode(key["privateKey"]))
        signer.flush()
        signature = subprocess.check_output(["openssl","dgst","-sha256","-keyform","DER","-sign",signer.name],
                                            input=auth+hashlib.sha256(client).digest())
    key_id = encode(base64.b64decode(key["credentialId"]))
    return dict(id=key_id,rawId=key_id,type="public-key",clientExtensionResults={},
                response=dict(authenticatorData=encode(auth),clientDataJSON=encode(client),signature=encode(signature)))


def request(action, payload=None, session=None, expected=200, identity="client", change=None, conditions=None):
    portal = sys.argv[2]=="portal-game"
    port = 39509 if portal else 39502
    context = ssl.create_default_context(cafile=str(work/("web.crt" if portal else "server.crt")))
    context.minimum_version = ssl.TLSVersion.TLSv1_3
    context.load_cert_chain(work/identity/"leaf.pem", work/identity/"key.pem")
    conn = http.client.HTTPSConnection("relay.routerx.test", port, context=context, timeout=5)
    with socket.create_connection(("127.0.0.1",port), timeout=5) as local:
        conn.sock = context.wrap_socket(local, server_hostname="relay.routerx.test")
        headers = {"Content-Type": "application/json", "X-RouterX": "1"}
        if session:
            headers["Cookie"] = session
        method = change or ("GET" if action in ("relay-grant","mobile-profile","mobile-start") else "POST")
        headers.update(conditions or {})
        try:
            conn.request(method, "/v1/"+action, None if change or method=="GET" else json.dumps(payload or {}), headers)
            resp = conn.getresponse()
            raw = resp.read()
            if resp.status != expected:
                raise RuntimeError(f"{action} returned {resp.status}, expected {expected}")
            if expected != 200:
                return None
            if action=="mobile-profile":
                if resp.getheader("Content-Type")!="application/octet-stream" or resp.getheader("Cache-Control")!="no-store":
                    raise RuntimeError("unsafe profile delivery")
                return raw,resp.getheader("ETag")
            if action=="login" and payload.get("Name")=="operator":
                raw_session=resp.getheader("Set-Cookie").split(";",1)[0]
                return request("privileged/assert",dict(Response=staff_assertion(json.loads(raw))),raw_session,
                               conditions={"Origin":"https://relay.routerx.test:39502"})
            if action in ("login","privileged/assert"):
                return resp.getheader("Set-Cookie").split(";",1)[0]
            return json.loads(raw)
        finally:
            conn.close()


def settle(state):
    order = (checkout/"order").read_text()
    merchant = (operator/"payment.merchant").read_text()
    body = f"routerx/payment/1 {merchant} {state} {order} test-receipt 175000".encode("ascii")
    (checkout/"statement").write_bytes(body)
    sig = subprocess.check_output(["openssl", "pkeyutl", "-sign", "-rawin", "-inkey", checkout/"settlement.pem",
                                   "-in", checkout/"statement"])
    subprocess.run([platform,"payment",operator],input=body+sig,check=True,timeout=10)


def purchase():
    request("mobile-profile",expected=204)
    request("mobile-profile",identity="unrelated",expected=403)
    admin = request("login",dict(Name="operator",Password=(work/"checkout-pass").read_text().strip()))
    request("admin-plan",dict(Reason="policy",Plan="standard",Days=30,Toman=175000,Seats=1,Available=True),admin)
    account = dict(Name="hosted-player",Password=secrets.token_hex(32))
    request("register",account)
    (checkout/"player-pass").write_text(account["Password"])
    session = request("login",account)
    request("device",{},session,403,"unrelated")
    request("device",{},session)
    request("admission",selector,session,403)
    result = request("order",dict(Plan="standard"),session)
    if result["toman"]!=175000:
        raise RuntimeError("incorrect checkout price")
    (checkout/"order").write_text(result["order"])
    settle("paid")
    request("admission",dict(selector,Region="other"),session,403)
    request("admission",dict(selector,Android=True,SecondCategory="voice"),session,403)
    response = request("admission",dict(selector,Android=True),session)
    profile=base64.b64decode(response["Mobile"],validate=True)
    grant=base64.b64decode(response["Grant"],validate=True)
    expected=b"RXM1"+len(profile).to_bytes(2,"big")+len(grant).to_bytes(2,"big")+bytes(2)+profile+grant
    if request("mobile-profile")[0]!=expected:
        raise RuntimeError("mobile proof did not match admission")
    request("mobile-profile",identity="unrelated",expected=403)
    print("Certificate-bound Android profile retrieved with no extra reservation")
    body=profile[:-64]
    fields=base64.b64decode(response["Grant"],validate=True)[32:-64].decode().split()
    if body!=f"routerx/android/1 net.routerx.probe {app} 192.0.2.1:49100 192.0.2.3:39501 relay.routerx.test {fields[3]}".encode():
        raise RuntimeError("incorrect Android profile binding")
    (checkout/"profile").write_bytes(body)
    (checkout/"profile.sig").write_bytes(profile[-64:])
    subprocess.run(["openssl","pkeyutl","-verify","-rawin","-inkey",checkout/"mobile-key.pem",
                    "-in",checkout/"profile","-sigfile",checkout/"profile.sig"],check=True)
    print("Signed Android gameplay assignment matched subscription, device proof and relay profile")
    if response["Revision"]!=41:
        raise RuntimeError("incorrect signed revision")
    (checkout/"expected").write_bytes(base64.b64decode(response["Grant"],validate=True))
    request("admission",selector,session,403)
    request("relay-grant",expected=403)
    request("allow-mobile-start",dict(Device=fingerprint("client")),session)


def mobile():
    data,tag = request("mobile-profile")
    start = 10 + int.from_bytes(data[4:6],"big")
    if data[:4]!=b"RXM1" or not tag or start+int.from_bytes(data[6:8],"big")!=len(data):
        raise RuntimeError("Unexpected mobile envelope")
    return tag,data[start:]


def replace():
    tag,_ = mobile()
    request("mobile-profile",expected=204,change="DELETE",conditions={"If-Match":tag})
    choices = request("mobile-start")
    if len(choices)!=1 or choices[0]["Voice"]:
        raise RuntimeError("Expected one gameplay assignment")
    request("mobile-start",expected=204,change="POST",conditions={"If-Match":json.dumps(choices[0]["ID"])})
    fresh,grant = mobile()
    if tag==fresh:
        raise RuntimeError("Seat reference reused")
    (checkout/"expected").write_bytes(grant)


def renew():
    tag,grant = mobile()
    scope,end = grant[:-64].rsplit(b" ",1)
    pause = int(end)-time.time()-92
    if pause>30:
        raise RuntimeError("Unexpected start duration")
    time.sleep(max(pause,0))
    match = {"If-Match":tag,"X-RouterX-Expiry":end.decode()}
    request("mobile-profile",expected=204,change="POST",conditions=match)
    request("mobile-profile",expected=412,change="POST",conditions=match)
    current,proof = mobile()
    same,deadline = proof[:-64].rsplit(b" ",1)
    if current!=tag or scope!=same or int(deadline)<=int(end):
        raise RuntimeError("Invalid gameplay renewal")
    (checkout/"expected").write_bytes(proof)


if sys.argv[2]=="portal-game":
    session = request("login",dict(Name="player_01",Password=sys.stdin.read().strip()),identity="unrelated")
    request("device",{},session,identity="unrelated")
    request("admission",selector,session,identity="unrelated")
    request("logout",{},session,identity="unrelated")
elif sys.argv[2]=="setup":
    setup()
elif sys.argv[2]=="provider-outage":
    from concurrent.futures import ThreadPoolExecutor

    admin = request("login", dict(Name="operator", Password=(work/"checkout-pass").read_text().strip()))
    now = int(time.time())
    path = dict(MedianMS=40, TailMS=50, JitterMS=1, LossPermille=0, LoadPct=10,
                Samples=60, RecentFailures=0, Incidents=0, Transport=1, Drift=False)
    evidence = dict(RouteAt=now, HealthAt=now, IncidentAt=now, ConfigAt=now, ISPAt=now,
                    Participants=10, Days=3, Recent=7, PrimaryVotes=10, ReserveVotes=0,
                    PrimaryUp=True, ReserveUp=True)
    pair = dict(Pair="outage-review", Window=dict(End=now, Evidence=evidence, Primary=path,
                Reserve=dict(path, MedianMS=110, TailMS=130)))
    with socket.socket() as server, ThreadPoolExecutor(max_workers=1) as worker:
        server.bind(("127.0.0.1", 39548))
        server.listen(1)
        server.settimeout(5)
        pending = worker.submit(request, "admin-weight", pair, admin)
        conn, _ = server.accept()
        with conn:
            conn.settimeout(2)
            if not conn.recv(4096).startswith(b"POST "):
                raise RuntimeError("no provider request")
            started = time.monotonic()
            subprocess.run(["target/debug/examples/paid_flow", work], check=True, timeout=8)
            elapsed = time.monotonic() - started
            if pending.done():
                raise RuntimeError("relay flow did not finish inside provider stall")
            result = pending.result(timeout=5)
            if result["Source"] != "deterministic" or result["Primary"] != 53:
                raise RuntimeError("wrong fallback")
            print(f"I04 installed 32/32 during provider stall in {elapsed:.3f}s, deterministic weight 53")
elif sys.argv[2]=="purchase":
    purchase()
elif sys.argv[2]=="replace":
    replace()
elif sys.argv[2]=="renew":
    renew()
elif sys.argv[2]=="recover-issuer":
    request("mobile-profile",expected=204)
    request("relay-grant",expected=403,identity="unrelated")
    password = (checkout/"player-pass").read_text()
    (checkout/"player-pass").unlink()
    session = request("login",dict(Name="hosted-player",Password=password))
    response = request("admission",dict(selector,Android=True),session)
    if response["Revision"] != 41:
        raise RuntimeError("issuer cutover changed catalog revision")
    (checkout/"expected").write_bytes(base64.b64decode(response["Grant"],validate=True))
elif sys.argv[2]=="reverse":
    settle("reversed")
    request("mobile-profile",expected=204)
    request("relay-grant",expected=403,identity="unrelated")
else:
    raise SystemExit("unknown checkout operation")
