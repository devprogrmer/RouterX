"""Live paid Android assignment on an isolated hosted runner."""
import base64
import hashlib
import http.client
import json
import os
import secrets
import shutil
import socket
import ssl
import subprocess as sp
import time
import sys
import atexit
from pathlib import Path


class Platform:
    def __init__(self, root, signer, public, artifact, personal=False):
        if os.environ.get('RUNNER_ENVIRONMENT') != 'github-hosted' or os.environ.get('GITHUB_ACTIONS') != 'true':
            raise RuntimeError('Hosted emulator required')
        os.umask(0o077)
        self.root = root
        self.dir = root/'platform'
        self.dir.mkdir(mode=0o700)
        self.bin = Path('out/routerx-platform').resolve()
        self.merchant = secrets.token_hex(32)
        self.signer = signer
        self.artifact = artifact
        self.selector = dict(Game='match', Region='ci', Application=self.artifact, Category='gameplay', Transport='udp')
        for leaf in ('leaf.pem', 'key.pem', 'trust.der'):
            shutil.copyfile(root/'server'/leaf, self.dir/leaf)
        db = 'rx_personal' if personal else 'rx_android'
        (self.dir/'database').write_text(f'host=/var/run/postgresql dbname={db} sslmode=disable')
        self.run(self.bin, 'migrate', self.dir)
        password = secrets.token_hex(32)
        self.run(self.bin, 'bootstrap', self.dir, data=f'operator\n{password}\n'.encode())
        self.staff_db = db
        self.enroll_fixture("mobile-owner")
        self.keys()
        self.routes()
        self.server = sp.Popen([self.bin, '127.0.0.1:39502', self.dir], env=dict(os.environ, RX_PRIVILEGED_ORIGIN='https://relay.routerx.test:39502'))
        atexit.register(self.close)
        for _ in range(60):
            if self.server.poll() is not None:
                raise RuntimeError('Native platform exited')
            try:
                admin = self.request('login', dict(Name='operator', Password=password))
                break
            except ConnectionRefusedError:
                time.sleep(.15)
        else:
            raise TimeoutError('Native Android platform did not start')
        self.request('admin-plan', dict(Reason='policy',Plan='standard', Days=30, Toman=175000, Seats=1, Available=True), admin)
        self.admin = admin
        reviewer = dict(Name='mobile-reviewer', Password=secrets.token_hex(32))
        self.request('register', reviewer)
        self.enroll_fixture('mobile-reviewer')
        self.reviewer = self.request('login', reviewer)
        reviewer_id = self.request('me', {}, self.reviewer)['ID']
        code = self.request('desk-code', {}, self.reviewer)
        head = self.request('admin-overview', {}, admin)['head'][0]['version']
        self.request('admin-grant', dict(Target=reviewer_id, Code=code, Scope='catalog-review',
                                         Reason='review', Version=head), admin)
        player = dict(Name='mobile-player', Password=secrets.token_hex(32))
        self.request('register', player)
        session = self.request('login', player)
        encode=lambda raw: base64.b64encode(raw).decode()
        enrollment=dict(Session=admin.split('=',1)[1],Personal=personal,Player=player['Name'],Address='10.0.2.2:39502',
                        Name='relay.routerx.test',Certificate=encode((root/'client/leaf.der').read_bytes()),
                        Public=encode(public),PlatformCA=encode((root/'client/trust.der').read_bytes()),
                        RelayCA=encode((root/'client/trust.der').read_bytes()))
        if personal:
            ref=self.request('submit-phone-key',dict(Device=encode(public)),session)
            if self.request('download-phone-key',dict(Pair=ref),admin)!=encode(public):
                raise RuntimeError('Phone public key changed')
            enrollment['Request']=ref
        def enroll(args,valid=False):
            result=sp.run([self.bin,'enroll-phone',self.dir],input=json.dumps(args).encode(),
                          stdout=sp.PIPE,stderr=sp.PIPE,timeout=15)
            if (result.returncode==0)!=valid or (not valid and result.stdout):
                raise RuntimeError('Unexpected enrollment result')
            return result.stdout
        enroll(dict(enrollment,Session=session.split('=',1)[1]))
        enroll(dict(enrollment,Name='wrong.invalid'))
        enroll(dict(enrollment,Public=encode(public[:-1])))
        if not personal:
            # Provision the predecessor against a separate, temporary CLI
            # binding. The running platform keeps only the successor routes.
            previous=(root/'client/previous.der').read_bytes()
            routes=self.dir/'delivery.json'
            original=routes.read_bytes()
            try:
                routes.write_bytes(original.replace(hashlib.sha256((root/'client/leaf.der').read_bytes()).hexdigest().encode(),
                                                     hashlib.sha256(previous).hexdigest().encode()))
                self.previous_policy=enroll(dict(enrollment,Certificate=encode(previous)),True)
            finally:
                routes.write_bytes(original)
            enrollment['Previous']=encode(previous)
        policy=enroll(enrollment,True)
        enroll(enrollment)
        if not personal:
            self.replacement=policy
            record=base64.b64decode(json.loads(policy)['Replacement'],validate=True)
            if record[:36]!=b'RXD1'+hashlib.sha256(previous).digest():
                raise RuntimeError('Replacement predecessor mismatch')
            policy=record[36:-64]
        if set(json.loads(policy))!={'leaf.der','trust.der','authority.pub','catalog.pub','platform.addr','platform.name','platform-ca.der'}:
            raise RuntimeError('Unexpected policy')
        if personal:
            self.device = hashlib.sha256((root/'client/leaf.der').read_bytes()).hexdigest()
            setup = self.request('phone-setup',dict(Device=self.device),session)
            payload = base64.b64decode(setup['File'],validate=True)
            self.code = setup['Code']
            if hashlib.sha256(payload).hexdigest()[:32]!=self.code or json.loads(payload)['Profile']!=json.loads(policy):
                raise RuntimeError('Invalid player download')
            (root/'routerx-phone.json').write_bytes(payload)
        else:
            (root/'client/fixture.json').write_bytes(self.replacement)
        print('Native enrollment rejected unauthorized, wrong-host, wrong-key and replayed enrollment',flush=True)
        self.order = self.request('order', dict(Plan='standard'), session)['order']
        self.settle('paid')
        self.player = player
        self.request('logout', {}, session)
        shutil.copytree(root/'server',root/'secondary')
        for folder in ('server','secondary'):
            shutil.copyfile(root/'client/authority.pub',root/folder/'authority.pub')
        self.approve()

    def approve(self):
        self.approval = self.request('login', self.player)
        device = hashlib.sha256((self.root/'client/leaf.der').read_bytes()).hexdigest()
        self.request('allow-mobile-start', dict(Device=device), self.approval)

    def collect(self):
        self.request('logout', {}, self.approval)
        for directory,identity in [('server','unrelated'),('secondary','voice-relay')]:
            grant = self.request('relay-grant', None, identity=identity)
            (self.root/directory/'game.grant').write_bytes(grant)
        print('Both relay identities fetched grants after Android reserved the seat', flush=True)

    def extend_relays(self):
        deadlines = set()
        for directory,identity in [('server','unrelated'),('secondary','voice-relay')]:
            path = self.root/directory/'game.grant'
            old = path.read_bytes()
            new = self.request('relay-grant', None, identity=identity)
            before, initial = old[:-64].rsplit(b' ',1)
            after, renewed = new[:-64].rsplit(b' ',1)
            if before != after or int(renewed) <= int(initial) or time.time() >= int(initial):
                raise RuntimeError('No live same-scope extension')
            deadlines.add((int(initial),int(renewed)))
            staged = path.with_suffix('.next')
            staged.write_bytes(new)
            os.replace(staged,path)
        if len(deadlines)!=1:
            raise RuntimeError('Gameplay and voice deadlines differ')
        self.original_expiry = deadlines.pop()[0]
        print('Both relay identities received extended proofs on the active seat',flush=True)

    def verify_renewal(self):
        time.sleep(max(0,self.original_expiry+3-time.time()))
        for directory in ['server','secondary']:
            lines = (self.root/directory/'relay-status').read_bytes().splitlines()
            if lines.count(b'renewed UDP grant') != 1 or lines.count(b'listening') != 1:
                raise RuntimeError('Relay did not adopt renewal in place')
        print('Both live workers crossed the original signed deadline',flush=True)

    @staticmethod
    def run(*args, data=None):
        return sp.check_output(args, input=data, timeout=20)

    def close(self):
        if self.server.poll() is None:
            self.server.terminate()
            self.server.wait(timeout=10)

    def keys(self):
        for name in ('issuer', 'catalog', 'mobile', 'payment'):
            key = self.root/(name+'.pem')
            self.run('openssl','genpkey','-algorithm','ED25519','-out',key)
            public = self.run('openssl','pkey','-in',key,'-pubout','-outform','DER')[-32:]
            (self.dir/(name+'.pub')).write_bytes(public)
            if name in ('issuer','mobile'):
                seed = self.run('openssl','pkey','-in',key,'-outform','DER')[-32:]
                (self.dir/(name+'.seed')).write_bytes(seed)
        client = self.root/'client'
        shutil.copyfile(self.dir/'issuer.pub', client/'authority.pub')
        (self.dir/'payment.merchant').write_text(self.merchant)

    def routes(self):
        def write(path, data):
            path.write_text(json.dumps(data,separators=(',',':')))
        def fingerprint(name):
            return hashlib.sha256((self.root/name/'leaf.der').read_bytes()).hexdigest()
        for identity in ('voice-relay','authentication','matchmaking'):
            voice = self.root/identity
            voice.mkdir(mode=0o700)
            self.run('openssl','req','-new','-newkey','ed25519','-nodes','-subj',f'/CN={identity}',
                     '-keyout',voice/'key.pem','-out',voice/'leaf.csr')
            self.run('openssl','x509','-req','-in',voice/'leaf.csr','-CA',self.root/'client.crt',
                     '-CAkey',self.root/'client.key','-CAcreateserial','-days','1',
                     '-extfile',self.root/'unrelated/ext','-out',voice/'leaf.pem')
            self.run('openssl','x509','-in',voice/'leaf.pem','-outform','DER','-out',voice/'leaf.der')
        rules,bindings,mobile = [],[],[]
        for i,category in enumerate(('gameplay','voice'),start=1):
            rule = dict(self.selector, Category=category)
            rules.append(dict(rule,Target=f'192.0.2.{i}:49100'))
            relay = fingerprint('unrelated' if i==1 else 'voice-relay')
            bindings.append(dict(Relay=relay,Device=fingerprint('client'),Application=self.artifact,
                                 Game='match',Region='ci',Category=category,Transport='udp'))
            mobile.append(dict(Relay=relay,Package='net.routerx.probe',Endpoint=f'10.123.191.2:{49100+i}',
                               Name='relay.routerx.test'))
        for index,category in enumerate(('authentication','matchmaking'),start=3):
            relay = fingerprint(category)
            bindings.append(dict(bindings[1],Relay=relay,Category=category))
            mobile.append(dict(mobile[1],Relay=relay,Endpoint=f'10.123.191.2:{49100+index}'))
        write(self.dir/'delivery.json',bindings)
        write(self.dir/'mobile.json',mobile)
        # Only the disposable hosted probe is enrolled. The sibling APK
        # shares its signing certificate, but has another package and hash.
        now = int(time.time())
        build = dict(Platform='android', Image='net.routerx.probe', Version='1',
                     Publisher=self.signer, Application=self.artifact, Role='game', Regions=['ci'])
        review = dict(Game='match', **build, VerifiedAt=now, ValidUntil=now+7200,
                      SourceVerified=True, PublisherVerified=True, CompatibilityReviewed=True,
                      EvidenceSHA256=hashlib.sha256((self.signer+self.artifact).encode()).hexdigest())
        record = json.dumps(review,separators=(',',':')).encode()
        build['ReviewSHA256'] = hashlib.sha256(record).hexdigest()
        (self.root/(build['ReviewSHA256']+'.json')).write_bytes(record)
        title = dict(Game='match',Name='Hosted probe',Revision=1,Builds=[build])
        direct=[dict(Application=self.artifact,Category=category,Host=f'192.0.2.{suffix}')
                for category,suffix in [('update',5),('bulk',6),('bulk',7)]]
        write(self.root/'input.json',dict(Version=1,Expires=now+3600,Rules=rules,Titles=[title],Direct=direct))
        seed = self.run('openssl','pkey','-in',self.root/'catalog.pem','-outform','DER')[-32:]
        self.run('out/routerx-control','catalog',self.root/'input.json',self.dir/'catalog.pub',
                 self.dir/'catalog.signed','--initial',self.root,data=seed)
        (self.dir/'catalog.version').write_text('1')
        self.previous = self.dir/'catalog.signed'

    def publish(self, version, category):
        document = json.loads((self.root/'input.json').read_bytes())
        document['Version'] = version
        document['Rules'][1]['Category'] = category
        document['Rules'][1]['Target'] = f'192.0.2.{2 if category=="voice" else version+1}:49100'
        document['PreviousSHA256'] = hashlib.sha256(self.previous.read_bytes()).hexdigest()
        draft = self.root/'update.json'
        draft.write_text(json.dumps(document,separators=(',',':')))
        signed = self.root/f'catalog-{version}.signed'
        seed = self.run('openssl','pkey','-in',self.root/'catalog.pem','-outform','DER')[-32:]
        self.run('out/routerx-control','catalog',draft,self.dir/'catalog.pub',signed,
                 self.previous,self.root,data=seed)
        raw = signed.read_bytes()
        self.request('admin-catalog',raw[:-1]+bytes([raw[-1]^1]),self.admin,revision=version-1,expected=403)
        self.request('admin-catalog',raw,self.admin,revision=version-1,expected=403)
        self.request('admin-catalog-approve',raw,self.admin,expected=403)
        self.request('admin-catalog-approve',raw,self.reviewer,expected=204)
        self.request('admin-catalog',raw,self.reviewer,revision=version-1,expected=403)
        self.request('admin-catalog',raw,self.admin,revision=version-1,expected=204)
        self.request('admin-catalog',self.previous.read_bytes(),self.admin,revision=version,expected=403)
        self.previous = signed

    def check_assignment(self, version):
        proof = self.request('relay-grant',None,identity='unrelated')
        if b'routerx/game/1 udp 192.0.2.1:49100 ' not in proof[32:-64]:
            raise RuntimeError('Unexpected primary grant')
        companion = self.request('relay-grant',None,identity={2:'authentication',3:'matchmaking'}[version])
        if f'routerx/game/1 udp 192.0.2.{version+1}:49100 '.encode() not in companion[32:-64]:
            raise RuntimeError('Unexpected companion grant')
        (self.root/'server/game.grant').write_bytes(proof)
        (self.root/'secondary/game.grant').write_bytes(companion)
        self.request('logout',{},self.approval)
        print(f'Confirmed paired Android admission at catalog {version}',flush=True)

    def enroll_fixture(self, actor):
        env = dict(os.environ, RX_STAFF_LAB=str(self.root.resolve()),
                   RX_STAFF_ACTOR=actor, RX_STAFF_DATABASE=self.staff_db)
        sp.run(['out/staff.test', '-test.run', '^TestHostedStaffSetup$'],
               env=env, check=True, timeout=30)

    def request(self, action, body, session=None, identity='client',revision=None,expected=200,proof=None):
        if action in ('admin-catalog','admin-catalog-approve') and proof is None:
            reviewer = session == self.reviewer
            if reviewer != (action == 'admin-catalog-approve'):
                if expected != 403:
                    raise RuntimeError('Wrong catalog role')
                return self.request(action, body, session, revision=revision, expected=403, proof='begin')
            options = self.request(action, body, session, revision=revision, proof='begin')
            actor = 'mobile-reviewer' if reviewer else 'operator'
            signed = self.run(sys.executable, 'lab/staff_assertion.py', self.root, actor,
                              data=json.dumps(options).encode())
            proof = base64.b64encode(signed).decode('ascii')
        if action in ('admin-plan', 'admin-grant') and proof is None:
            options = self.request(action, body, session, proof='begin')
            signed = self.run(sys.executable, 'lab/staff_assertion.py', self.root,
                              'operator', data=json.dumps(options).encode())
            proof = base64.b64encode(signed).decode('ascii')
        name = 'relay.routerx.test'
        ctx = ssl.create_default_context(cafile=str(self.root/'server.crt'))
        ctx.minimum_version = ssl.TLSVersion.TLSv1_3
        ctx.load_cert_chain(self.root/identity/'leaf.pem',self.root/identity/'key.pem')
        conn = http.client.HTTPSConnection(name,39502,context=ctx,timeout=5)
        with socket.create_connection(('127.0.0.1',39502),timeout=5) as local:
            conn.sock = ctx.wrap_socket(local,server_hostname=name)
            headers = {'Content-Type':'application/json','X-RouterX':'1'}
            if proof:
                headers['X-RouterX-Proof'] = proof
            if proof or action == 'privileged/assert':
                headers['Origin'] = 'https://relay.routerx.test:39502'
            if session:
                headers['Cookie'] = session
            try:
                if action=='admin-catalog-approve':
                    headers.update({'Content-Type':'application/octet-stream','X-RouterX-Game':'match'})
                    conn.request('POST','/v1/'+action,body,headers)
                elif action=='admin-catalog':
                    headers.update({'Content-Type':'application/octet-stream','If-Match':f'"{revision}"'})
                    conn.request('POST','/v1/admin-catalog',body,headers)
                elif action=='relay-grant':
                    conn.request('GET','/v1/relay-grant')
                else:
                    conn.request('POST','/v1/'+action,json.dumps(body),headers)
                response = conn.getresponse()
                data = response.read()
                if response.status != expected:
                    raise RuntimeError(f'{action} returned {response.status}')
                if proof == 'begin' and expected == 200:
                    return json.loads(data)
                if action in ('admin-catalog','admin-catalog-approve') or expected==403:
                    return
                if action=='relay-grant':
                    return data
                if action in ('login', 'privileged/assert'):
                    cookie = response.getheader('Set-Cookie').split(';',1)[0]
                    if action == 'login' and body['Name'] in ('operator', 'mobile-reviewer'):
                        if body['Name'] == 'operator':
                            self.request('admin-overview', {}, cookie, expected=403)
                        proof = self.run(sys.executable, 'lab/staff_assertion.py',
                                         self.root, body['Name'], data=data)
                        verified = self.request('privileged/assert', dict(Response=json.loads(proof)), cookie)
                        if verified == cookie:
                            raise RuntimeError('Session was not rotated')
                        return verified
                    return cookie
                return json.loads(data)
            finally:
                conn.close()

    def settle(self, state):
        body = f'routerx/payment/1 {self.merchant} {state} {self.order} mobile-receipt 175000'.encode()
        message = self.root/'statement'
        message.write_bytes(body)
        sig = self.run('openssl','pkeyutl','-sign','-rawin','-inkey',self.root/'payment.pem','-in',message)
        self.run(self.bin,'payment',self.dir,data=body+sig)
