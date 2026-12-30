"""Hosted emulator only. Generate fresh trust material outside the package."""
import hashlib
import base64
import json
from concurrent.futures import ThreadPoolExecutor
from contextlib import ExitStack
import os
import pathlib
import re
import shutil
import socket
import subprocess as sp
import tempfile
import sys
import time
import xml.etree.ElementTree as ET
from apk_set import application
from hosted_adb import ready

app = 'net.routerx.mobile'
probe = 'net.routerx.probe'
root = pathlib.Path(tempfile.mkdtemp())
server = root / 'server'
client = root / 'client'
personal = sys.argv[1:] == ['personal']
tcp = sys.argv[1:] == ['tcp']
dual = sys.argv[1:] == ['dual']
transit = sys.argv[1:] == ['transit']
exit_home = root / 'exit'
servers = [server,root/'secondary'] if dual else [exit_home/'server' if transit else server]
v6 = sys.argv[1:] == ['v6']
compare = not (v6 or dual or personal or transit or tcp)
target = '2001:db8:90::2' if v6 else '192.0.2.1'
endpoint = f'[{target}]' if v6 else target
prefix = '/128' if v6 else '/32'
family = '-6' if v6 else '-4'
local = 'fd00:90::1/' if v6 else '10.90.0.1/'
port = 49100

def run(*args, data=None):
    return sp.check_output(args, input=data, timeout=45)

def adb(*args, data=None):
    return run('adb', *args, data=data).decode(errors='replace').strip()

def idle_and_resume(deadline=None):
    # Only the disposable API 35 emulator used by this workflow.
    if adb('shell','getprop','ro.kernel.qemu') != '1':
        raise RuntimeError('Expected Android emulator for the Doze case')

    def deep_state():
        state = adb('shell', 'cmd', 'deviceidle', 'get', 'deep')
        if not re.fullmatch(r'[A-Z_]{1,32}', state):
            raise RuntimeError('Unrecognized device idle state')
        return state

    def await_state(expected):
        for _ in range(24):
            state = deep_state()
            if state == expected:
                print(f'Observed Android deep state {state}', flush=True)
                return
            time.sleep(.25)
        raise RuntimeError(f'Expected Android deep state {expected}, observed {state}')

    enabled = adb('shell', 'cmd', 'deviceidle', 'enabled', 'deep')
    if enabled not in ('0', '1'):
        raise RuntimeError('Could not establish initial Doze configuration')
    print(f'Android deep idle initially enabled={enabled}', flush=True)
    await_state('ACTIVE')
    try:
        if enabled == '0':
            adb('shell', 'cmd', 'deviceidle', 'enable', 'deep')
        if adb('shell', 'cmd', 'deviceidle', 'enabled', 'deep') != '1':
            raise RuntimeError('Deep idle unavailable on the emulator')
        adb('shell', 'dumpsys', 'battery', 'unplug')
        adb('shell', 'dumpsys', 'deviceidle', 'force-idle', 'deep')
        await_state('IDLE')
        if deadline is None:
            time.sleep(5)
        else:
            remaining = deadline - int(adb('shell', 'date', '+%s'))
            if not 5 <= remaining <= 25 or local not in adb('shell','ip',family,'addr','show'):
                raise RuntimeError('No live tunnel before the Doze deadline')
            time.sleep(remaining + 1)
            if int(adb('shell', 'date', '+%s')) < deadline:
                raise RuntimeError('Emulator did not reach the signed deadline')
        if deep_state() != 'IDLE':
            raise RuntimeError('Emulator left Doze during the idle interval')
    finally:
        try:
            adb('shell', 'dumpsys', 'deviceidle', 'unforce')
        finally:
            try:
                adb('shell', 'dumpsys', 'battery', 'reset')
            finally:
                if enabled == '0':
                    adb('shell', 'cmd', 'deviceidle', 'disable', 'deep')
    if adb('shell', 'cmd', 'deviceidle', 'enabled', 'deep') != enabled:
        raise RuntimeError('Doze configuration not restored')
    await_state('ACTIVE')

def screen(label, package, click=False):
    nodes=[]
    for _ in range(10):
        doc = adb('shell', 'uiautomator', 'dump', '/sdcard/routerx-view.xml')
        doc=adb('exec-out','cat','/sdcard/routerx-view.xml')
        if '</hierarchy>' not in doc:
            time.sleep(.5)
            continue
        tree = ET.fromstring(doc[:doc.index('</hierarchy>')+12])
        nodes = [el.attrib for el in tree.iter('node')]
        for item in nodes:
            if item.get('package') not in package:
                continue
            if label not in [item.get('text'),item.get('resource-id')]:
                continue
            if click:
                l,t,r,b = map(int,re.findall(r'\d+',item['bounds']))
                adb('shell','input','tap',str((l+r)//2),str((t+b)//2))
            return tree
        time.sleep(.3)
    if personal:
        raise RuntimeError(f"Missing {label}, activity packages: {sorted({n.get('package','') for n in nodes})}")
    raise RuntimeError(f"Missing {label}, screen entries: {[(n.get('package'),n.get('text'),n.get('resource-id')) for n in nodes if n.get('text')][:16]}")

def sign(name,body):
    key = root / (name+'.pem')
    if not key.exists():
        run('openssl','genpkey','-algorithm','ED25519','-out',key)
    public = run('openssl','pkey','-in',key,'-pubout','-outform','DER')[-32:]
    (client / (name+'.pub')).write_bytes(public)
    (root/'payload').write_bytes(body)
    return body+run('openssl','pkeyutl','-sign','-inkey',key,'-rawin','-in',root/'payload')

def issue_transit(player, expiry):
    # A separate trust domain for the node link. The phone receives only
    # the original per-game proof and its own entry trust anchor.
    exit_home.mkdir()
    run('bash','lab/pki.sh',exit_home)
    hop = server/'hop'
    hop.mkdir()
    for item in ('trust.der','leaf.der','key.der'):
        shutil.copyfile(exit_home/'client'/item,hop/item)
    (hop/'server-name').write_text('relay.routerx.test')
    node = hashlib.sha256((hop/'leaf.der').read_bytes()).digest()
    if node == player or (hop/'trust.der').read_bytes() == (client/'trust.der').read_bytes():
        raise RuntimeError('Expected independent client and transit trust')
    for directory, identity, scope, key in [
        (server,player,'transit-udp 10.123.191.6:49101','entry-issuer'),
        (exit_home/'server',node,f'exit-udp {endpoint}:{port}','exit-issuer'),
    ]:
        body = identity + f'routerx/game/1 {scope} {expiry}'.encode()
        (directory/'game.grant').write_bytes(sign(key,body))
        shutil.copyfile(client/(key+'.pub'),directory/'authority.pub')

def start(package,activity):
    adb('shell','am','start','-W','-n',package+'/'+activity,'--ez','ipv6',str(v6).lower(),'--ez','dual',str(dual).lower())

def same_endpoint(active):
    # This TEST-NET address already exists on the relay namespace's lo.
    # Give the emulator's ordinary network a distinct local endpoint with
    # the identical tuple. The host blackhole stays in place as a fallback.
    if v6 or dual or personal or target!='192.0.2.1' or port!=49100:
        raise RuntimeError('Invalid direct fixture scope')
    package=probe+'.other' if active else probe
    run('sudo','ip','addr','add',target+prefix,'dev','lo')
    try:
        with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as direct:
            direct.bind((target,port))
            direct.settimeout(8)
            adb('shell','am','force-stop',package)
            adb('shell','am','start','-W','-n',package+'/'+probe+'.Probe','--ez','direct','true')
            request,peer=direct.recvfrom(1024)
            if request!=('direct-'+package).encode('ascii'):
                raise RuntimeError('Unexpected packet at direct origin')
            for phase in (b'active',b'complete'):
                if phase==b'complete' and active:
                    # The excluded app's socket remains open while the
                    # authorized game establishes four relay mappings.
                    def baseline():
                        tags=set()
                        for _ in range(8):
                            try:
                                packet,source=direct.recvfrom(1024)
                            except TimeoutError as error:
                                raise TimeoutError(f'Received {len(tags)}/8 direct probes') from error
                            if source==peer or len(packet)!=20 or not packet.startswith(b'RXG1') or packet in tags:
                                raise RuntimeError('Invalid direct game comparison')
                            tags.add(packet)
                            # Deterministic direct-path impairment in this fixture only.
                            time.sleep(.075)
                            direct.sendto(packet,source)
                        print('Eight matched direct game probes on the protected comparison socket',flush=True)
                    with ThreadPoolExecutor(max_workers=1) as pool:
                        task=pool.submit(baseline) if compare else None
                        start(probe,'.Probe')
                        screen('Four flows at five echoes each',[probe])
                        if task:
                            task.result(timeout=10)
                direct.sendto(phase,peer)
                if direct.recvfrom(1024)!=(b'confirmed-'+phase,peer):
                    raise RuntimeError('Same-endpoint route isolation failed')
            direct.settimeout(.35)
            try:
                direct.recvfrom(1024)
            except socket.timeout:
                pass
            else:
                raise RuntimeError('Traffic leaked to direct origin')
    finally:
        run('sudo','ip','addr','del',target+prefix,'dev','lo')
    print('Direct IPv4 exchange confirmed '+('during four authorized relay flows' if active else 'after game disconnect'),flush=True)

def sign_probe(source, destination):
    tool = pathlib.Path(os.environ['ANDROID_HOME'])/'build-tools'/'35.0.0'/'apksigner'
    run(tool,'sign','--ks',root/'probe.p12','--ks-pass','env:RX_PROBE_PIN',
        '--ks-key-alias','probe','--out',destination,source)
    report = run(tool,'verify','--print-certs',destination).decode()
    pins = re.findall(r'certificate SHA-256 digest: ([0-9a-f]{64})',report)
    if len(pins)!=1:
        raise RuntimeError('Expected exactly one probe signer')
    return pins[0]

def config_split(lang, signer):
    sdk = pathlib.Path(os.environ['ANDROID_HOME'])
    tools = sdk/'build-tools'/'35.0.0'
    manifest = root/'AndroidManifest.xml'
    manifest.write_text(f'''<manifest xmlns:android="http://schemas.android.com/apk/res/android"
        package="{probe}" split="config.{lang}" android:versionCode="1">
        <uses-sdk android:minSdkVersion="29" android:targetSdkVersion="35"/>
        <application android:hasCode="false"/>
    </manifest>''')
    split = root/f'{lang}.apk'
    run(tools/'aapt2','link','-I',sdk/'platforms/android-35/android.jar',
        '--manifest',manifest,'-o',root/'unsigned.apk')
    if sign_probe(root/'unsigned.apk',split)!=signer:
        raise RuntimeError('Split signer differs from probe')
    return split

def install_set(splits, *, restart=True):
    if restart:
        adb('shell','am','force-stop',app)
    adb('install-multiple','-r',base_apk,*splits)
    paths = adb('shell','pm','path',probe).splitlines()
    if len(paths)!=1+len(splits) or not all(p.startswith('package:') for p in paths):
        raise RuntimeError('Unexpected installed split count')
    if restart:
        start(app,'.MainActivity')

def split_fixture(allowed, excluded):
    # Never depend on Gradle's private signing directory. Only disposable
    # probe copies use this key. Keep the excluded sibling on the same cert.
    import secrets
    os.environ['RX_PROBE_PIN'] = secrets.token_hex(24)
    try:
        run('keytool','-genkeypair','-keystore',root/'probe.p12','-storetype','PKCS12',
            '-storepass:env','RX_PROBE_PIN','-alias','probe','-keyalg','RSA',
            '-keysize','2048','-dname','CN=RouterX Hosted Probe','-validity','2')
        signer = sign_probe(allowed,root/'base.apk')
        if sign_probe(excluded,root/'other.apk')!=signer:
            raise RuntimeError('Excluded probe must share the same signer')
        return signer, [config_split(lang,signer) for lang in ('fr','en','de')]
    finally:
        del os.environ['RX_PROBE_PIN']
        (root/'probe.p12').unlink(missing_ok=True)

def provision():
    global base_apk, splits
    run('bash','lab/pki.sh',root)
    base_apk=pathlib.Path('android/probe/build/outputs/apk/allowed/debug/probe-allowed-debug.apk')
    excluded=pathlib.Path(str(base_apk).replace('allowed','excluded'))
    tool = pathlib.Path(os.environ['ANDROID_HOME'])/'build-tools'/'35.0.0'/'apksigner'
    if dual:
        signer, splits=split_fixture(base_apk,excluded)
        base_apk, excluded=root/'base.apk',root/'other.apk'
    else:
        splits=[]
        info=run(tool,'verify','--print-certs',base_apk).decode()
        signer=re.search(r'certificate SHA-256 digest: ([0-9a-f]{64})',info).group(1)
    for path in [base_apk,excluded,'android/app/build/outputs/apk/debug/app-debug.apk']:
        adb('install','-r',path)
    global platform
    inputs=['leaf.der','trust.der','authority.pub','catalog.pub']
    # Device enrollment starts with only an Android-generated public key.
    start(app,'.MainActivity')
    screen('English',[app])
    for _ in range(60):
        files = adb('shell','run-as',app,'ls','files').splitlines()
        if 'device.spki' in files:
            break
        time.sleep(.25)
    else:
        raise TimeoutError('Android Keystore identity missing')
    adb('shell','am','force-stop',app)
    public = run('adb','exec-out','run-as',app,'cat','files/device.spki')
    run('openssl','pkey','-pubin','-inform','DER','-out',client/'device.pem',data=public)
    run('openssl','x509','-new','-force_pubkey',client/'device.pem','-subj','/CN=phone',
        '-CA',root/'client.crt','-CAkey',root/'client.key','-CAcreateserial','-days','1',
        '-extfile',client/'ext','-outform','DER','-out',client/'leaf.der')
    if dual:
        (client/'leaf.der').rename(client/'previous.der')
        run('openssl','x509','-new','-force_pubkey',client/'device.pem','-subj','/CN=phone',
            '-CA',root/'client.crt','-CAkey',root/'client.key','-CAcreateserial','-days','2',
            '-extfile',client/'ext','-outform','DER','-out',client/'leaf.der')
    print('Issued a test certificate for a phone-generated Keystore public key',flush=True)
    if dual or personal:
        from paid import Platform
        platform=Platform(root,signer,public,application(base_apk,splits[:2]),personal)
        inputs=[] if personal else ['fixture.json']
    else:
        expiry=int(time.time())+270
        peer=hashlib.sha256((client/'leaf.der').read_bytes()).digest()
        protocol='tcp' if tcp else 'udp'
        grant=sign('authority',peer+f'routerx/game/1 {protocol} {endpoint}:{port} {expiry}'.encode())
        (client/'game.grant').write_bytes(grant)
        if transit:
            issue_transit(peer,expiry)
        else:
            (server/'game.grant').write_bytes(grant)
            (server/'authority.pub').write_bytes((client/'authority.pub').read_bytes())
        version='tcp1' if tcp else '1'
        if tcp:
            signer += ':1:'+application(base_apk,[])
        profile=f'routerx/android/{version} {probe} {signer} {endpoint}:{port} 10.123.191.2:49101 relay.routerx.test {expiry}'
        (client/'mobile.signed').write_bytes(sign('catalog',profile.encode()))
        inputs+=['game.grant','mobile.signed']
        if compare:
            scope=hashlib.sha256(profile.encode()).digest()
            (client/'probe.signed').write_bytes(sign('authority',b'routerx/echo/1'+scope))
            inputs.append('probe.signed')
    for name in inputs:
        adb('shell','-T',f"run-as {app} sh -c 'mkdir -p files && cat > files/{name}'", data=(client/name).read_bytes())

def verify_managed_replacement():
    def policy(raw):
        adb('shell','am','force-stop',app)
        if raw is None:
            adb('shell','run-as',app,'rm','files/fixture.json')
        else:
            adb('shell','-T',f"run-as {app} sh -c 'cat > files/fixture.json'",data=raw)
        start(app,'.MainActivity')

    def check_leaf(name):
        leaf=run('adb','exec-out','run-as',app,'cat','files/managed/leaf.der')
        if leaf!=(client/name).read_bytes() or local in adb('shell','ip',family,'addr','show'):
            raise RuntimeError('Unexpected activation or tunnel during policy change')

    # Cold restarts must not depend on an asynchronous locale preference write.
    invalid='دریافت پروفایل تأییدشده ممکن نشد.'
    empty='برای این دستگاه اتصال فعالی ثبت نشده است.'
    policy(platform.previous_policy)
    screen('English',[app])
    check_leaf('previous.der')
    record=bytearray(base64.b64decode(json.loads(platform.replacement)['Replacement']))
    record[-1]^=1
    bad=json.dumps(dict(Replacement=base64.b64encode(record).decode()),separators=(',',':')).encode()
    for raw in (bad,None):
        policy(raw)
        screen(invalid,[app])
        check_leaf('previous.der')
    # Interrupt the directory swap after the old profile has been parked.
    adb('shell','am','force-stop',app)
    adb('shell','run-as',app,'mv','files/managed','files/retiring')
    policy(platform.replacement)
    screen(empty,[app])
    check_leaf('leaf.der')
    policy(platform.previous_policy)
    screen(invalid,[app])
    check_leaf('leaf.der')
    policy(platform.replacement)
    screen(empty,[app])
    check_leaf('leaf.der')
    screen('English',[app])
    adb('shell','am','force-stop',app)
    print('D03 signed renewal, interrupted swap recovery, tamper, removal and rollback denial passed',flush=True)

def quiet_window(label):
    # Existing gameplay checks remain authoritative. No device energy estimate.
    pid = adb('shell', 'pidof', app)
    if not pid.isdigit():
        raise RuntimeError('Expected a single active client')
    def counters():
        fields = adb('shell', 'run-as', app, 'cat', f'/proc/{pid}/stat').rsplit(')', 1)[1].split()
        # Fields 14, 15, 20, 22 and 24, starting at field 3.
        return int(fields[11]) + int(fields[12]), int(fields[17]), int(fields[19]), int(fields[21])
    first = counters()
    start_time = time.monotonic()
    time.sleep(35)
    last = counters()
    if first[2] != last[2] or last[0] < first[0] or last[3] <= 0:
        raise RuntimeError('Invalid quiet-window process counters')
    print(f'V05 {label} idle_s={time.monotonic()-start_time:.3f} cpu_ticks={last[0]-first[0]} '
          f'threads={first[1]}/{last[1]} rss_pages={first[3]}/{last[3]}', flush=True)


def boost_action(tree, fa, enabled):
    """Match the action owner, including Compose's separate role and text children."""
    nodes = [n for n in tree.iter('node') if n.get('package') == app]
    labels = [n for n in nodes if n.get('text') == ('اتصال بازی' if fa else 'Boost game')]
    if len(labels) != 1:
        raise RuntimeError(f'Expected one Boost label, found {len(labels)}')
    parents = {child: parent for parent in nodes for child in parent}
    control = labels[0]
    while control is not None and control.get('clickable') != 'true':
        control = parents.get(control)
    if control is None:
        raise RuntimeError('No action owner for Boost')
    # A merging Material Button can expose a synthetic android.widget.Button
    # child next to the Text. Only the node owning OnClick owns Disabled.
    roles = [n for n in (control, *control) if n.get('package') == app
             and n.get('class') == 'android.widget.Button']
    print('UX1 Boost owner', control.get('class'), 'enabled', control.get('enabled'),
          'label enabled', labels[0].get('enabled'), 'button roles', len(roles),
          'role on owner', control in roles, flush=True)
    if len(roles) != 1 or any(n is not control and n.get('clickable') == 'true'
                              for n in control.iter('node')):
        raise RuntimeError('Missing or ambiguous Boost button role')
    if control.get('enabled') != str(enabled).lower():
        raise RuntimeError(f'Expected Boost enabled={enabled}')
    left, top, right, bottom = map(int, re.findall(r'-?\d+', control.get('bounds', '')))
    if right <= left or bottom <= top:
        raise RuntimeError('Boost action has no touch area')
    return str((left+right)//2), str((top+bottom)//2)


def ux1_withdrawn(captures):
    """Use the withdrawn IPv6 fixture after its final tunnel closes."""
    def capture(lang, theme):
        fa = lang == 'fa'
        message = ('برای بازی‌های نصب‌شده پروفایل معتبر پیدا نشد.' if fa else
                   'No valid profile for an installed game.')
        tree = screen(message, [app])
        nodes = [n for n in tree.iter('node') if n.get('package') == app]
        if any(n.get('text') in ('Disconnect', 'قطع اتصال') for n in nodes):
            raise RuntimeError('Withdrawn route still displayed as connected')
        point = boost_action(tree, fa, False)
        if lang == 'en' and theme == 'light':
            # Exercise the same physical target that opened the authorized tunnel.
            # Reject an attempted connection even if the service immediately fails.
            adb('shell', 'input', 'tap', *point)
            tree = screen(message, [app])
            nodes = [n for n in tree.iter('node') if n.get('package') == app]
            if not any(n.get('text') == 'Inactive' for n in nodes) or any(
                    n.get('text') in ('Connecting', 'Disconnect', 'Connection failed') for n in nodes):
                raise RuntimeError('Withdrawn Boost changed session state')
            boost_action(tree, fa, False)
            if local in adb('shell','ip',family,'addr','show'):
                raise RuntimeError('Withdrawn Boost restored the TUN')
            wait_released(9)
            print('UX1 tap denied after withdrawal, inactive without TUN, nine slots closed', flush=True)
        header = next(n for n in nodes if n.get('text') == ('مسیر بازی' if fa else 'Game routing'))
        switch = next(n for n in nodes if n.get('text') == ('English' if fa else 'فارسی'))
        def rect(n):
            return list(map(int, re.findall(r'-?\d+', n.get('bounds'))))
        left, top, right, bottom = rect(header)
        x, y, end, base = rect(switch)
        if min(right-left, bottom-top, end-x, base-y) <= 0 or (x+end < left+right) != fa:
            raise RuntimeError('Missing or incorrectly directed language control')
        (captures/f'ux1-{lang}-{theme}.png').write_bytes(run('adb','exec-out','screencap','-p'))
        return bottom-top

    initial = adb('shell','settings','get','system','font_scale')
    try:
        regular = capture('en','light')
        screen('فارسی',[app],True)
        capture('fa','light')
        screen('English',[app],True)
        screen('Details',[app],True)
        screen('Light theme',[app],True)
        screen('Done',[app],True)
        adb('shell','settings','put','system','font_scale','1.3')
        adb('shell','am','force-stop',app)
        start(app,'.MainActivity')
        if capture('en','dark-large') <= regular:
            raise RuntimeError('Display font scaling did not enlarge the heading')
        screen('فارسی',[app],True)
        capture('fa','dark-large')
    finally:
        if initial == 'null':
            adb('shell','settings','delete','system','font_scale')
        else:
            adb('shell','settings','put','system','font_scale',initial)
        if adb('shell','settings','get','system','font_scale') != initial:
            raise RuntimeError('Emulator font scale was not restored')


def verify():
    start(app,'.MainActivity')
    screen('English',[app])
    captures=pathlib.Path('android/screens') / ('transit' if transit else 'dual' if dual else 'ipv6' if v6 else 'ipv4')
    captures.mkdir(parents=True,exist_ok=True)
    (captures/'available-fa.png').write_bytes(run('adb','exec-out','screencap','-p'))
    screen('English',[app],True)
    screen(probe,[app])
    if compare:
        screen('Compare with direct if supported',[app],True)
        screen('Cancel direct comparison',[app])
    if v6:
        screen('Details',[app],True)
        screen('Data saver',[app],True)
        screen('Done',[app],True)
        print("Opening up to four game slots on demand",flush=True)
        boost_action(screen('Boost game', [app]), False, True)
    screen('Boost game',[app],True)
    if not dual:  # Paired qualification already obtained VpnService consent.
        screen('android:id/button1',['com.android.vpndialogs','com.android.systemui','android'],True)
    screen('Waiting for game traffic',[app])
    files = adb('shell','run-as',app,'ls','files').splitlines()
    if 'device.spki' not in files or {'key.der','key.pem'}.intersection(files):
        raise RuntimeError('Keystore handoff incomplete')
    print('Confirmed authenticated QUIC without a private key file',flush=True)
    if dual:
        # Keep the assignment, app process, base, publisher and version intact.
        # Swap one split and require the running client to release both paths.
        pid = adb('shell','pidof',app)
        if not pid or local not in adb('shell','ip',family,'addr','show'):
            raise RuntimeError('No live managed client before split replacement')
        install_set(splits[1:], restart=False)
        wait_closed()
        wait_released(4)
        screen('No valid profile for an installed game.',[app])
        screen('Release seat',[app])
        install_set(splits[:2], restart=False)
        screen('Check again',[app],True)
        screen(probe,[app])
        if adb('shell','pidof',app)!=pid or local in adb('shell','ip',family,'addr','show'):
            raise RuntimeError('Client restarted or resumed without consent')
        screen('Boost game',[app],True)
        screen('Waiting for game traffic',[app])
        print('Live split replacement closed four slots. Exact set restored in same client, explicit reconnect passed',flush=True)
    # The relay idle timeout is 30 s. No application packet should be
    # synthesized to keep the protected QUIC connections available.
    quiet_window('lobby')
    screen('Waiting for game traffic',[app])
    screen('0 / 0',[app])
    print("No game packets during 35-second lobby wait",flush=True)
    if dual:
        platform.extend_relays()
    start(probe+'.other',probe+'.Probe')
    screen('No relay response',[probe+'.other'])
    if not v6 and not dual and not personal:
        same_endpoint(True)
    else:
        start(probe,'.Probe')
        screen('Four flows at five echoes each',[probe])
    start(app,'.MainActivity')
    if compare:
        screen('Next match · Current relay',[app])
        doc=adb('exec-out','cat','/sdcard/routerx-view.xml')
        for label in ('Direct game RTT','Routed game RTT','Session response'):
            if not re.search(label+r' (?:&lt;1|[1-9][0-9]*) ms',doc):
                raise RuntimeError(f'Missing measured {label}')
        print('Measured relay recommendation on impaired direct path, separate from relay RTT',flush=True)
    screen('Traffic confirmed',[app])
    screen('20 / 20',[app])
    screen('Relay RTT',[app])
    (captures/'forwarding-en.png').write_bytes(run('adb','exec-out','screencap','-p'))
    if local not in adb('shell','ip',family,'addr','show'):
        raise RuntimeError('Missing active TUN')
    quiet_window('pause')
    screen('Traffic confirmed',[app])
    screen('20 / 20',[app])
    print("Game counters unchanged through 35-second pause before migration",flush=True)
    if not dual and not v6 and not personal:
        idle_and_resume()
        screen('Traffic confirmed',[app])
        screen('20 / 20',[app])
        if local not in adb('shell','ip',family,'addr','show'):
            raise RuntimeError('TUN missing after Doze')
        print('Doze and wake retained the approved TUN without synthetic game traffic',flush=True)
    if dual:
        platform.verify_renewal()
    screen('Refresh path',[app],True)
    screen('Waiting for game traffic',[app])
    start(probe,'.Probe')
    screen('Four flows at ten echoes each',[probe])
    start(app,'.MainActivity')
    screen('Traffic confirmed',[app])
    screen('40 / 40',[app])
    screen('Details',[app],True)
    screen('QUIC loss',[app])
    if dual:
        screen('Destination 1',[app])
        screen('Destination 2',[app])
    snapshot=adb('exec-out','cat','/sdcard/routerx-view.xml')
    if dual and snapshot.count('text="20 / 20"')!=2:
        raise RuntimeError("Incorrect per-destination counters")
    if not re.search(r'text="[0-9]+\.[0-9]{2}%"',snapshot):
        raise RuntimeError("Missing measured QUIC loss")
    (captures/'details.png').write_bytes(run('adb','exec-out','screencap','-p'))
    if not v6:
        screen('Data saver',[app],True)
    screen('Light theme',[app],True)
    screen('Done',[app],True)
    screen('Traffic confirmed',[app])
    if dual:
        # Inspect the real second destination after the four-flow counter assertions.
        # Keep review pixels out of the fixed packaging inventory.
        screen('Multipath',[app],True)
        screen('Destination 2',[app],True)
        screen('Destination 2 · Sent / received 20 / 20',[app])
        review=pathlib.Path('android/route-review')
        review.mkdir(exist_ok=True)
        (review/'destinations.png').write_bytes(run('adb','exec-out','screencap','-p'))
        screen('Home',[app],True)
        screen('Traffic confirmed',[app])
    time.sleep(.5)
    (captures/'light.png').write_bytes(run('adb','exec-out','screencap','-p'))
    screen('فارسی',[app],True)
    screen('قطع اتصال',[app])
    (captures/'light-fa.png').write_bytes(run('adb','exec-out','screencap','-p'))
    screen('English',[app],True)
    screen('Disconnect',[app],True)
    wait_closed()
    wait_released(8 if dual else 4)
    if not v6 and not dual and not personal:
        same_endpoint(False)
        start(app,'.MainActivity')
        screen('Inactive',[app])
    screen('Boost game',[app],True)
    screen('Waiting for game traffic',[app])
    if local not in adb('shell','ip',family,'addr','show'):
        raise RuntimeError('Second session did not restore tunnel')
    screen('0 / 0',[app])
    screen('Details',[app],True)
    screen('Data saver',[app],True)
    screen('Done',[app],True)
    screen('Disconnect',[app],True)
    wait_closed()
    wait_released(10 if dual else 5)
    print("Data saver reserved one authenticated connection per destination without game traffic",flush=True)
    screen('Boost game',[app],True)
    screen('Waiting for game traffic',[app])
    if dual:
        if any(name in adb('shell','run-as',app,'ls','files').splitlines() for name in ['second.grant','game.grant','mobile.signed']):
            raise RuntimeError("Managed profile written to disk")
        staged=adb('shell','run-as',app,'ls','files/managed').splitlines()
        if set(staged)!={'leaf.der','trust.der','authority.pub','catalog.pub','platform.addr','platform.name','platform-ca.der'}:
            raise RuntimeError('Managed trust folder contains unexpected data')
        platform.settle('reversed')
        print("Signed reversal submitted, waiting for device withdrawal",flush=True)
    else:
        adb('shell','run-as',app,'mv','files/mobile.signed','files/withdrawn')
    wait_closed()
    wait_released(14 if dual else 9)
    screen('No valid profile for an installed game.',[app])
    if dual:
        screen('No game session is assigned to this device.',[app])
    print("Consent retained, tunnel reopened, profile withdrawal closed tunnel and cleared telemetry",flush=True)
    if v6:
        ux1_withdrawn(captures)
    if compare:
        verify_build_identity()
    if not dual and not v6 and not personal:
        verify_idle_expiry()

def verify_build_identity():
    original = (client/'mobile.signed').read_bytes()[:-64].decode().split(' ')
    artifact = hashlib.sha256(pathlib.Path('android/probe/build/outputs/apk/allowed/debug/probe-allowed-debug.apk').read_bytes()).hexdigest()
    signer = original[2]
    for version, cert, digest, valid in [('2',signer,artifact,False), ('1','0'*64,artifact,False),
                                         ('1',signer,'0'*64,False), ('1',signer,artifact,True)]:
        adb('shell','am','force-stop',app)
        original[2] = f'{cert}:{version}:{digest}'
        data = sign('catalog',' '.join(original).encode())
        adb('shell','-T',f"run-as {app} sh -c 'cat > files/mobile.signed'",data=data)
        start(app,'.MainActivity')
        screen(probe if valid else 'No valid profile for an installed game.',[app])
    print("Signed installed APK matched only the approved version, publisher and artifact",flush=True)

def verify_idle_expiry():
    # Keep the original relay lease alive. Only the mobile proofs expire,
    # so a server timeout cannot be mistaken for client enforcement.
    adb('shell','am','force-stop',app)
    expiry = int(adb('shell','date','+%s')) + 25
    grants = [('game.grant','authority'), ('mobile.signed','catalog')]
    for name, key in grants:
        scope, previous = (client/name).read_bytes()[:-64].rsplit(b' ', 1)
        if int(previous) <= expiry + 5:
            raise RuntimeError('Insufficient independent relay lifetime')
        data = sign(key, scope + b' ' + str(expiry).encode())
        adb('shell','-T',f"run-as {app} sh -c 'cat > files/{name}'", data=data)
    (servers[0]/'expiry').touch()
    start(app,'.MainActivity')
    screen(probe,[app])
    screen('Boost game',[app],True)
    screen('Waiting for game traffic',[app])
    screen('0 / 0',[app])
    idle_and_resume(expiry)
    wait_closed()
    wait_released(13)
    screen('No valid profile for an installed game.',[app])
    print('Mobile grant expired across Doze with TUN removal and four authenticated closes',flush=True)

def wait_released(expected):
    if compare:
        expected+=1  # Dedicated authenticated echo connection, never a game slot.
    for _ in range(25):
        lines=[line for role in servers for line in (role/'relay-status').read_bytes().splitlines()]
        count=lines.count(b'authenticated UDP disconnect')
        if b'flow ended with error' in lines or count>expected:
            raise RuntimeError('Unexpected relay close result')
        if transit:
            entry = (server/'relay-status').read_bytes().splitlines()
            released = entry.count(b'authenticated transit disconnect')
            if b'flow ended with error' in entry or released>expected:
                raise RuntimeError('Unexpected entry close result')
            if released != expected:
                time.sleep(.2)
                continue
        if count==expected:
            print(f'Confirmed {count} released UDP sockets at authenticated relay',flush=True)
            return
        time.sleep(.2)
    raise RuntimeError(f'Relay released {count} of {expected} expected slots')

def wait_closed():
    screen('Inactive',[app])
    screen('—',[app])
    for _ in range(20):
        if local not in adb('shell','ip',family,'addr','show'):
            return
        time.sleep(.25)
    raise RuntimeError('TUN survived disconnect')

ready(35)
if os.environ.get('RX_RUNNER')!='github-hosted' or not adb('get-serialno').startswith('emulator-'):
    raise SystemExit('Isolated emulator required')
if os.environ.get('RX_FRESH_EMULATOR') == '1':
    installed = adb('shell','pm','list','packages').splitlines()
    if not installed or any('package:'+p in installed for p in (probe,probe+'.other',app)):
        raise RuntimeError('Expected a clean emulator before qualification')
elif v6 or dual or personal or transit or tcp:
    for package in [probe,probe+'.other',app]:
        adb('uninstall',package)
print("Qualifying per-app","TCP" if tcp else "UDP",family,len(servers),flush=True)
provision()
if dual:
    verify_managed_replacement()
if personal:
    path='/sdcard/Download/routerx-phone.json'
    run('adb','push',root/'routerx-phone.json',path)
    adb('shell','am','broadcast','-a','android.intent.action.MEDIA_SCANNER_SCAN_FILE','-d','file://'+path)
    start(app,'.MainActivity')
    screen('English',[app],True)
    screen('Add this phone',[app],True)
    screen('Select file',[app],True)
    picker=['com.google.android.documentsui','com.android.documentsui']
    try:
        screen('routerx-phone.json',picker,True)
    except RuntimeError:
        adb('shell','input','keyevent','KEYCODE_MENU')
        screen('Downloads',picker,True)
        screen('routerx-phone.json',picker,True)
    screen('Change file',[app])
    def submit(code):
        for _ in range(10):
            adb('shell','uiautomator','dump','/sdcard/routerx-view.xml')
            nodes=ET.fromstring(adb('exec-out','cat','/sdcard/routerx-view.xml')).iter('node')
            fields=[n.attrib for n in nodes if n.get('class')=='android.widget.EditText' and n.get('package')==app]
            if len(fields)==1:
                break
        else:
            raise RuntimeError('Missing phone code field')
        l,t,r,b=map(int,re.findall(r'\d+',fields[0]['bounds']))
        adb('shell','input','tap',str((l+r)//2),str((t+b)//2))
        adb('shell','-T',data=('input text '+code+'\n').encode())
        time.sleep(.5)
        if 'mInputShown=true' in adb('shell','dumpsys','input_method'):
            adb('shell','input','keyevent','KEYCODE_BACK')
        screen('Verify phone',[app],True)
    submit(('0' if platform.code[0]!='0' else '1')+platform.code[1:])
    screen('Check the file, verification code and expiry.',[app])
    if 'personal' in adb('shell','run-as',app,'ls','files').splitlines():
        raise RuntimeError('Wrong code installed profile')
    submit(platform.code)
    screen('Choose game',[app])
    adb('shell','am','force-stop',app)
    pin='files/personal/authority.pub'
    original=run('adb','exec-out','run-as',app,'cat',pin)
    for data in (bytes([original[0]^1])+original[1:],original):
        adb('shell','-T',f"run-as {app} sh -c 'cat > {pin}'",data=data)
        if data!=original:
            start(app,'.MainActivity')
            screen('Could not verify the current game profile.',[app])
            adb('shell','am','force-stop',app)
    print('D03 altered personal authority pin rejected before reservation',flush=True)
    start(app,'.MainActivity')
    screen('Choose game',[app],True)
    screen('match · ci',[app],True)
    screen('Reserve seat',[app],True)
    screen(probe,[app])
    if 'personal' not in adb('shell','run-as',app,'ls','files').splitlines():
        raise RuntimeError('No personal profile after restart')
    try:
        platform.request('phone-setup',dict(Device=platform.device),platform.approval)
    except RuntimeError as err:
        if str(err)!='phone-setup returned 403':
            raise
    else:
        raise RuntimeError('Setup retained after booking')
    platform.collect()
    screen('Release seat',[app],True)
    screen('Confirm release',[app],True)
    screen('No game session is assigned to this device.',[app])
    platform.approve()
    platform.request('revoke',dict(Device=platform.device),platform.approval)
    platform.request('allow-mobile-start',dict(Device=platform.device),platform.approval,expected=403)
    screen('Check again',[app],True)
    screen('Approve this phone under Devices, then tap Check again.',[app])
    print('D03 removed device refused fresh approval and game selection',flush=True)
    print('Personal phone picker, wrong code rejection, Keystore restart, booking, retirement and release verified',flush=True)
    sys.exit(0)
def check_downloads(package, phase, launch):
    # Only the emulator's ordinary network can reach these host sockets.
    # Relay origins run in rxmobile without a default route.
    with ExitStack() as stack:
        def listen(suffix, kind, port):
            address=f'192.0.2.{suffix}'
            run('sudo','ip','addr','add',address+'/32','dev','lo')
            stack.callback(run,'sudo','ip','addr','del',address+'/32','dev','lo')
            sock=stack.enter_context(socket.socket(socket.AF_INET,kind))
            sock.settimeout(12)
            if kind==socket.SOCK_STREAM:
                sock.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
            sock.bind((address,port))
            if kind==socket.SOCK_STREAM:
                sock.listen(1)
            return sock
        update=listen(5,socket.SOCK_DGRAM,49100)
        dns=listen(53,socket.SOCK_DGRAM,49053)
        assets={i:listen(i,socket.SOCK_STREAM,49100) for i in (6,7)}
        launch()
        request,peer=update.recvfrom(128)
        if request!=('update-'+package).encode('ascii'):
            raise RuntimeError('Unexpected update source')
        update.sendto(b'update-direct',peer)
        for last,listener in assets.items():
            query,client_addr=dns.recvfrom(128)
            expected=bytes([42,last,1,0,0,1,0,0,0,0,0,0])+b'\x06assets\x07routerx\x04test\0\0\1\0\1'
            if query!=expected:
                raise RuntimeError('Unexpected asset lookup')
            record=bytes([192,12,0,1,0,1,0,0,0,0,0,4,192,0,2,last])
            dns.sendto(query[:2]+bytes([0x85,0,0,1,0,1,0,0,0,0])+query[12:]+record,client_addr)
            conn,_=listener.accept()
            with conn:
                conn.settimeout(5)
                if conn.recv(1)!=bytes([last]):
                    raise RuntimeError('Stale download destination')
                conn.sendall(bytes([last])*65536)
        screen('authentication pair confirmed' if phase=='paired' else 'Downloads direct',[package])
        print(f'{phase} {package} direct update and two 64 KiB downloads across DNS rotation',flush=True)

def standalone_downloads(package,phase):
    adb('shell','am','force-stop',package)
    check_downloads(package,phase,lambda: adb('shell','am','start','-W','-n',package+'/'+probe+'.Probe',
                                            '--ez','dual','true','--ez','downloads','true'))
    adb('shell','am','force-stop',package)

def verify_pair(version, user):
    category={2:'authentication',3:'matchmaking'}[version]
    # AUTO1 starts immediately. Publish the grants as soon as the platform
    # accepts the seat, without waiting for another UI action.
    for attempt in range(40):
        try:
            platform.check_assignment(version)
            break
        except RuntimeError as err:
            if str(err) not in ('relay-grant returned 403','relay-grant returned 404') or attempt==39:
                raise
            time.sleep(.1)
    workers=[]
    for role,home in zip(('gameplay',category),servers):
        workers.append(sp.Popen(['sudo','ip','netns','exec','rxmobile','runuser','-u',user,'--',
                                 sys.executable,'android/origin.py',home,role,'paired']))
    for _ in range(50):
        if all((home/'pair-ready').exists() for home in servers):
            break
        time.sleep(.1)
    else:
        raise RuntimeError('Companion relay setup failed')
    screen('Waiting for game traffic',[app])
    print(f'AUTO1 revision {version} reached waiting with one action and native consent',flush=True)
    def launch_pair():
        adb('shell','am','start','-W','-n',probe+'/.Probe','--ez','dual','true',
            '--ez','paired','true','--ez','authentication',str(version==2).lower())
    if version==2:
        standalone_downloads(probe+'.other','excluded')
        check_downloads(probe,'paired',launch_pair)
    else:
        launch_pair()
        screen(category+' pair confirmed',[probe])
    start(app,'.MainActivity')
    screen('Traffic confirmed',[app])
    screen('2 / 2',[app])
    screen('Disconnect',[app],True)
    wait_closed()
    wait_released(4)
    for home in servers:
        (home/'pair-done').touch()
    for worker in workers:
        if worker.wait(timeout=12)!=0:
            raise RuntimeError('Unexpected companion origin result')
    for home in servers:
        for marker in ('pair-ready','pair-done','relay-status'):
            (home/marker).unlink()
    adb('shell','am','force-stop',probe)
    if version==2:
        standalone_downloads(probe,'disconnected')
        start(app,'.MainActivity')
        screen('Inactive',[app])
    print(f'Gameplay and {category} replies confirmed, four relay slots released',flush=True)

def verify_catalog(user):
    # Observe device-owned release before switching the signed catalog.
    # A new admission on the same single-seat plan must succeed.
    start(app,'.MainActivity')
    screen('English',[app],True)
    empty='Approve this phone under Devices, then tap Check again.'
    screen(empty,[app])
    for wrong in [splits[:1],splits[1:],splits]:
        install_set(wrong)
        screen(empty,[app])
    install_set([splits[1],splits[0]])
    screen('Choose game',[app],True)
    screen('match · ci',[app],True)
    print('Split APK selection rejected base-only, missing, substituted and extra splits, accepted exact reordered pair',flush=True)
    # Keep a confirmation open over publication. It cannot consume the seat.
    platform.publish(2, 'authentication')
    screen('Reserve seat',[app],True)
    screen('Reservation unconfirmed. Check approval and available seats.',[app])
    for version, label, successor in [(2,'Gameplay and authentication','matchmaking'),
                                       (3,'Gameplay and matchmaking','voice')]:
        screen('Choose game',[app],True)
        screen('match · ci',[app],True)
        screen(label,[app])
        system=['com.android.vpndialogs','com.android.systemui','android']
        if version==2:
            screen('Auto connect',[app],True)
            screen('android:id/button2',system,True)
            screen('Connection cancelled',[app])
            screen('Choose game',[app],True)
            screen('match · ci',[app],True)
            print('AUTO1 declined native permission without consuming approval',flush=True)
        else:
            # Withdraw server authorization while the chosen row is visible.
            # A fresh approval is required even with persisted OS consent.
            platform.request('logout',{},platform.approval)
            screen('Auto connect',[app],True)
            screen('Connection failed',[app])
            screen(empty,[app])
            platform.approve()
            screen('Check again',[app],True)
            screen('Choose game',[app],True)
            screen('match · ci',[app],True)
            screen(label,[app])
            print('AUTO1 expired approval failed before forwarding, fresh choice required',flush=True)
        screen('Auto connect',[app],True)
        if version==2:
            screen('android:id/button1',system,True)
        verify_pair(version,user)
        screen('Release seat',[app],True)
        screen('Confirm release',[app],True)
        screen('No game session is assigned to this device.',[app])
        platform.publish(version+1, successor)
        platform.approve()
        screen('Check again',[app],True)
    screen('Choose game',[app],True)
    screen('match · ci',[app],True)
    screen('Gameplay and voice',[app])
    print('Stale confirmation rejected, authentication and matchmaking forwarded, voice restored at revision 4',flush=True)
    screen('Reserve seat',[app],True)
    screen(probe,[app])
    platform.collect()
    screen('Release seat',[app],True)
    screen('Release this seat?',[app])
    screen('Cancel',[app],True)
    screen(probe,[app])
    screen('Release seat',[app],True)
    screen('Confirm release',[app],True)
    screen('No game session is assigned to this device.',[app])
    captures=pathlib.Path('android/screens/dual')
    captures.mkdir(parents=True,exist_ok=True)
    (captures/'unassigned.png').write_bytes(run('adb','exec-out','screencap','-p'))
    platform.approve()
    screen('Check again',[app],True)
    screen('Choose game',[app],True)
    screen('match · ci',[app],True)
    screen('Gameplay and voice',[app])
    (captures/'reserve.png').write_bytes(run('adb','exec-out','screencap','-p'))
    screen('Cancel',[app],True)
    screen('Choose game',[app],True)
    screen('match · ci',[app],True)
    screen('Reserve seat',[app],True)
    screen(probe,[app])
    screen('Release seat',[app])
    platform.collect()
    screen('فارسی',[app],True)
    screen('English',[app])
    adb('shell','am','force-stop',app)
    print('Android cancellation retained the seat, confirmed release permitted fresh paid admission',flush=True)
def verify_tcp(user):
    def replace(name, data):
        adb('shell','am','force-stop',app)
        adb('shell','-T',f"run-as {app} sh -c 'cat > files/{name}'",data=data)
        start(app,'.MainActivity')

    def launch(package, ordinary):
        adb('shell','am','force-stop',package)
        adb('shell','am','start','-W','-n',package+'/'+probe+'.Probe','--ez','tcp','true',
            '--ez','ordinary',str(ordinary).lower())

    def ordinary(package):
        launch(package,True)
        with direct.accept()[0] as stream:
            stream.settimeout(8)
            stream.sendall(b'c')
            if stream.recv(1)!=b'd' or stream.recv(1):
                raise RuntimeError('invalid direct TCP response')
        screen('TCP direct',[package])

    original=(client/'mobile.signed').read_bytes()
    fields=original[:-64].decode().split(' ')
    fields[2]=fields[2].rsplit(':',1)[0]+':'+'0'*64
    replace('mobile.signed',sign('catalog',' '.join(fields).encode()))
    screen('English',[app],True)
    screen('No valid profile for an installed game.',[app])
    replace('mobile.signed',original)
    screen(probe,[app])
    grant=(client/'game.grant').read_bytes()
    replace('game.grant',sign('authority',grant[:-64].replace(b' tcp ',b' udp ')))
    screen('No valid profile for an installed game.',[app])
    replace('game.grant',grant)
    screen(probe,[app])
    print('D01 rejected signed wrong APK and UDP proof, accepted exact TCP assignment',flush=True)
    screen('Boost game',[app],True)
    screen('android:id/button1',['com.android.vpndialogs','com.android.systemui','android'],True)
    screen('Waiting for game traffic',[app])
    run('sudo','ip','addr','add',target+prefix,'dev','lo')
    try:
        with socket.socket() as direct:
            direct.bind((target,port))
            direct.listen(2)
            direct.settimeout(12)
            worker=sp.Popen(['sudo','ip','netns','exec','rxmobile','runuser','-u',user,'--',
                             sys.executable,'android/tcp_origin.py',server])
            ordinary(probe+'.other')
            launch(probe,False)
            screen('TCP live',[probe])
            start(app,'.MainActivity')
            screen('Traffic confirmed',[app])
            screen('Disconnect',[app],True)
            wait_closed()
            if worker.wait(timeout=12)!=0:
                raise RuntimeError('TCP origin failed')
            ordinary(probe)
            print('D01 same tuple direct for excluded UID and disconnected game',flush=True)
            # The legacy profile above must remain QUIC-only. Opt into the
            # dual policy separately and require both exact grants.
            alternate=sign('authority',grant[:-64].replace(b' tcp ',b' tls '))
            dual_profile=sign('catalog',original[:-64].replace(b'/tcp1 ',b'/tcp2 '))
            replace('fallback.grant',grant)
            replace('mobile.signed',dual_profile)
            screen('No valid profile for an installed game.',[app])
            replace('fallback.grant',alternate)
            screen(probe,[app])
            backup=root/'backup'
            shutil.copytree(server,backup)
            (backup/'game.grant').write_bytes(alternate)
            screen('Boost game',[app],True)
            screen('Waiting for game traffic',[app])
            worker=sp.Popen(['sudo','ip','netns','exec','rxmobile','runuser','-u',user,'--',
                             sys.executable,'android/tcp_origin.py',server,backup])
            launch(probe,False)
            screen('TCP live',[probe])
            start(app,'.MainActivity')
            screen('Traffic confirmed',[app])
            screen('Disconnect',[app],True)
            wait_closed()
            if worker.wait(timeout=12)!=0:
                raise RuntimeError('dual TCP origin failed')
            print('T04 wrong alternate rejected, TLS delivered, fresh QUIC recovered',flush=True)
            verify_mixed(user,original,grant,ordinary)
    finally:
        run('sudo','ip','addr','del',target+prefix,'dev','lo')

def verify_mixed(user,original,grant,ordinary):
    fields=original[:-64].decode().split()
    games=['192.0.2.1:49110','[2001:db8:90::2]:49111','192.0.2.1:49112']
    fields[0]='routerx/android/mix1'
    fields[3]=','.join(games+[fields[3]])
    fields[4]=','.join(f'10.123.191.2:{p}' for p in (49110,49111,49112,49101))
    run('sudo','ip','-n','rxmobile','addr','add','2001:db8:90::2/128','dev','lo')
    adb('shell','am','force-stop',app)
    def install(name,body):
        adb('shell','-T',f"run-as {app} sh -c 'cat > files/{name}'",data=body)
    for i,game in enumerate(games):
        proof=sign('authority',grant[:32]+f'routerx/game/1 udp {game} {fields[6]}'.encode())
        home=root/f'mixed{i}'
        shutil.copytree(server,home)
        (home/'game.grant').write_bytes(proof)
        install(f'route{i}.grant' if i else 'game.grant',proof)
    install('mobile.signed',sign('catalog',' '.join(fields).encode()))
    install('route3.grant',proof)
    start(app,'.MainActivity')
    screen('No valid profile for an installed game.',[app])
    adb('shell','am','force-stop',app)
    install('route3.grant',grant)
    worker=sp.Popen(['sudo','ip','netns','exec','rxmobile','runuser','-u',user,'--',
                     sys.executable,'android/mixed_origin.py',root,server])
    start(app,'.MainActivity')
    screen('Boost game',[app],True)
    screen('Waiting for game traffic',[app])
    ordinary(probe+'.other')
    adb('shell','am','force-stop',probe)
    adb('shell','am','start','-W','-n',probe+'/.Probe','--ez','mixed','true')
    screen('Mixed confirmed',[probe])
    start(app,'.MainActivity')
    screen('3 / 3',[app])
    screen('Refresh path',[app],True)
    screen('Waiting for game traffic',[app])
    screen('Disconnect',[app],True)
    wait_closed()
    if 'fd00:90::1/' in adb('shell','ip','-6','addr','show'):
        raise RuntimeError('mixed IPv6 address survived disconnect')
    verify_recovery()
    (root/'mixed.done').touch()
    if worker.wait(timeout=12)!=0:
        raise RuntimeError('mixed relay failed')
    print('D02 three signed UDP tuples, both families, 1150 bytes, concurrent TCP and excluded UID',flush=True)

def verify_recovery():
    # This package belongs only to the disposable emulator. Start with
    # notifications allowed, then remove the running process and VPN consent.
    adb('shell','pm','grant',app,'android.permission.POST_NOTIFICATIONS')
    def notification(expected):
        for _ in range(32):
            if (f'|{app}|41|' in adb('shell','cmd','notification','list')) == expected:
                return
            time.sleep(.5)
        raise RuntimeError('foreground notification state')

    def connect():
        screen('Boost game',[app],True)
        screen('Waiting for game traffic',[app])
        notification(True)
        if local not in adb('shell','ip',family,'addr','show'):
            raise RuntimeError('recovery did not establish VPN')

    connect()
    before=adb('shell','pidof',app)
    adb('shell','am','force-stop',app)
    notification(False)
    start(app,'.MainActivity')
    screen('Inactive',[app])
    if before==adb('shell','pidof',app) or local in adb('shell','ip',family,'addr','show'):
        raise RuntimeError('unexpected process or automatic tunnel restoration')
    connect()
    adb('shell','cmd','appops','set',app,'ACTIVATE_VPN','ignore')
    wait_closed()
    notification(False)
    screen('Boost game',[app],True)
    screen('android:id/button2',['com.android.vpndialogs','com.android.systemui','android'],True)
    screen('Connection cancelled',[app])
    if local in adb('shell','ip',family,'addr','show'):
        raise RuntimeError('tunnel opened without new approval')
    print('D04 mixed rebind, process death, explicit recovery, notification cleanup and revoked VPN consent',flush=True)

def stop_fixture(namespace):
    for pid in run('sudo','ip','netns','pids',namespace).split():
        sp.run(['sudo','kill','-TERM',pid],check=False)
    run('sudo','ip','netns','del',namespace)

exit_created=False
run('sudo','ip','netns','add','rxmobile')
try:
    run('sudo','ip','link','add','rxemhost','type','veth','peer','name','rxorigin','netns','rxmobile')
    run('sudo','ip','addr','add','10.123.191.1/30','dev','rxemhost')
    run('sudo','ip','link','set','rxemhost','up')
    run('sudo','ip','-n','rxmobile','link','set','lo','up')
    run('sudo','ip','-n','rxmobile','link','set','rxorigin','up')
    run('sudo','ip','-n','rxmobile','addr','add','10.123.191.2/30','dev','rxorigin')
    origin_ns='rxmobile'
    if transit:
        origin_ns='rxmobileout'
        run('sudo','ip','netns','add',origin_ns)
        exit_created=True
        run('sudo','ip','-n','rxmobile','link','add','rxhop','type','veth','peer','name','rxexit','netns',origin_ns)
        for ns,iface,address in [('rxmobile','rxhop','10.123.191.5/30'),(origin_ns,'rxexit','10.123.191.6/30')]:
            run('sudo','ip','-n',ns,'addr','add',address,'dev',iface)
            run('sudo','ip','-n',ns,'link','set',iface,'up')
        run('sudo','ip','-n',origin_ns,'link','set','lo','up')
        run('sudo','ip','-n','rxmobile','route','add','blackhole',target+prefix)
    run('sudo','ip','-n',origin_ns,'addr','add',target+prefix,'dev','lo')
    # Only the authorized exit owns the game. Direct traffic stays in CI.
    run('sudo','ip','route','add','blackhole',target+prefix)
    if dual:
        for address in ('192.0.2.2/32','192.0.2.3/32','192.0.2.4/32'):
            run('sudo','ip','-n','rxmobile','addr','add',address,'dev','lo')
            run('sudo','ip','route','add','blackhole',address)
    user=run('id','-un').decode().strip()
    if tcp:
        verify_tcp(user)
        sys.exit(0)
    if dual:
        verify_catalog(user)
    if transit:
        with (server/'relay-status').open('xb') as log:
            entry=sp.Popen(['sudo','ip','netns','exec','rxmobile','runuser','-u',user,'--',
                            'target/debug/routerx-relay','10.123.191.2:49101',server],stderr=log)
    workers=[sp.Popen(['sudo','ip','netns','exec',origin_ns,'runuser','-u',user,'--',
                       sys.executable,'android/origin.py',role,host]+(['dual'] if dual else ['transit'] if transit else []))
             for role,host in zip(servers,[target,'192.0.2.2'])]
    try:
        verify()
    except Exception:
        if compare:
            stages=adb('logcat','-d','-v','raw','RouterXComparison:D','*:S').splitlines()
            print('Comparison stages:',[s for s in stages if s in
                  {'signed','unsupported','rebound','matched','incomplete'}],flush=True)
        start(app,'.MainActivity')
        time.sleep(2)
        adb('shell','uiautomator','dump','/sdcard/routerx-view.xml')
        view=ET.fromstring(adb('exec-out','cat','/sdcard/routerx-view.xml'))
        for el in view.iter('node'):
            item=el.attrib
            if item.get('package')==app and re.fullmatch(r'[0-9]+ / [0-9]+|Traffic confirmed|Waiting for game traffic|Inactive',item.get('text','')):
                print('app:',item['text'],flush=True)
        raise
    for role in servers:
        (role/'done').touch()
    if any(worker.wait(timeout=12)!=0 for worker in workers):
        raise RuntimeError("Origin did not verify per-app isolation")
    if transit:
        if entry.poll() is not None:
            raise RuntimeError('Entry stopped before exit teardown')
        print('Two-hop Android UDP verified with independent roots, isolated exit and 13 paired closes',flush=True)
finally:
    if exit_created:
        stop_fixture('rxmobileout')
    stop_fixture('rxmobile')
    sp.run(['sudo','ip','route','del','blackhole',target+prefix],check=False)
    if dual:
        for address in ('192.0.2.2/32','192.0.2.3/32','192.0.2.4/32'):
            sp.run(['sudo','ip','route','del','blackhole',address],check=False)
