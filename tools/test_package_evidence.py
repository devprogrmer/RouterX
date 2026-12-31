"""Tests run only on the hosted inventory job."""
import binary_inventory as inventory
import io
import hashlib
import unittest
import zipfile
import zlib

from compare_frames import MODES, SIZES, PAIRS, compare
from package_evidence import UX1_FILES, v04_reference_headers
from package_evidence import UI_FILES, screenshot_headers, windows_declarations, check_windows_tree, check_attempt, check_native, NATIVE_ROLES, check_costs, REFERENCE, check_elf, check_pe, check_mobile, check_job, REQUIRED, check_mobile_pair, check_archive_paths


def elf(machine):
    header = bytearray(64)
    header[:7] = b"\x7fELF\x02\x01\x01"
    header[16:18] = (3).to_bytes(2, "little")
    header[18:20] = machine.to_bytes(2, "little")
    return bytes(header)


class BinaryIdentity(unittest.TestCase):
    def test_go_role_and_dependency_identity(self):
        rev = "a"*40
        module = dict(Path="github.com/jackc/pgx/v5",Version="v5.13.0",Sum="h1:fixture")
        locked = {(module["Path"],module["Version"]): module["Sum"]}
        info = dict(Compiler="go1.27.5",Module=inventory.MODULE,OS="linux",Arch="amd64",
                    Command=inventory.MODULE+"/cmd/routerx-platform",
                    Revision=rev,Modified="false",Dependencies=[module])
        inventory.verify_identity(info,"routerx-platform",rev,locked)
        for override in [dict(Modified="true"),dict(Modified=""),dict(Revision=""),
                         dict(Arch="arm64"),dict(Revision="f"*40),dict(Compiler="go1.23.1"),
                         dict(Module="example.invalid"),dict(Command="different"),dict(Dependencies=[]),
                         dict(Dependencies=[module | dict(Sum="h1:other")]),
                         dict(Dependencies=[module | dict(Version="v5.12.0")]),
                         dict(Dependencies=[module,module])]:
            with self.assertRaises(ValueError):
                inventory.verify_identity(info | override,"routerx-platform",rev,locked)

    def test_binary_inventory_links(self):
        rev = "a"*40
        run = dict(files={"test":"b"*64}, revision=rev)
        android = run | dict(files={"a.apk":"c"*64,"a.aab":"d"*64},
                             jni={"a.apk":{"lib/a.so":"e"*64},"a.aab":{"base/lib/a.so":"e"*64}})
        native = run | dict(native_sha256={k:"f"*64 for k in (*inventory.GO_ROLES,"routerx-relay")})
        report = dict(revision=rev,version="test",runs=dict(android=android,transport=native,
                                                           windows=run,desktop=run))
        builds = {role:dict(Compiler="go1.27.5",Revision=rev,Modified="false",
                            Dependencies=[dict(Path="dep",Version="v1",Sum="h1:fixture")])
                  for role in inventory.GO_ROLES}
        doc = inventory.generate(report,builds)
        components = [c["bom-ref"] for c in doc["components"]]
        self.assertEqual(len(set(components)),len(components))
        self.assertEqual(components.count("jni/lib/a.so"),1)
        self.assertEqual(components.count("go/dep@v1"),1)
        self.assertEqual(doc["compositions"][0]["aggregate"],"incomplete")
        for edge in doc["dependencies"]:
            self.assertTrue(set(edge["dependsOn"]).issubset(components))
        android["jni"]["a.apk"]["lib/a.so"]="0"*64
        with self.assertRaises(ValueError):
            inventory.generate(report,builds)

    def test_native_roles_and_manifest_bytes(self):
        rev = "a"*40
        roles = {name: elf(62)+name.encode() for name in NATIVE_ROLES}
        roles["routerx-relay"] += b"routerx/tcp-open/1"
        files = roles | {"revision": (rev+"\n").encode()}
        def seal(parts):
            lines = [hashlib.sha256(data).hexdigest()+"  "+name+"\n" for name, data in parts.items()]
            return parts | {"SHA256SUMS": "".join(lines).encode()}
        valid = seal(files)
        proof = check_native(valid, rev)
        self.assertEqual(len(proof), 8)
        self.assertEqual(proof["SHA256SUMS"], hashlib.sha256(valid["SHA256SUMS"]).hexdigest())
        for wrong in (
            seal(files | {"revision": rev.encode()}),
            seal(files | {"revision": ("b"*40+"\n").encode()}),
            seal(files | {"routerx-relay": elf(183)+b"routerx/tcp-open/1"}),
            seal(files | {"routerx-relay": elf(62)}),
            valid | {"routerx-link": elf(62)},
            valid | {"SHA256SUMS": valid["SHA256SUMS"].replace(b"\n",b"\r\n")},
            valid | {"SHA256SUMS": valid["SHA256SUMS"].rstrip()},
            seal({k:v for k,v in files.items() if k != "routerx-platform"}),
            seal(files | {"unexpected": elf(62)}),
        ):
            with self.assertRaises(ValueError):
                check_native(wrong, rev)

    def test_paired_cost_record(self):
        matrix = {f"{m}-{n}": dict(p50_ns=120, p95_ns=140, p99_ns=160)
                  for m in MODES for n in SIZES}
        matrix["process"] = dict(cpu_ms=150, rss_kib=3000)
        base = [matrix]*PAIRS
        samples = dict(baseline=base, candidate=base)
        report = dict(reference=REFERENCE, revision="a"*40, samples=samples, checks=compare(base, base))
        self.assertEqual(check_costs(report, "a"*40)["checks"], 38)
        slow = [matrix | {"process": dict(cpu_ms=400, rss_kib=3000)}]*PAIRS
        for change in (dict(revision="b"*40), dict(reference="c"*40), dict(checks=[]),
                       dict(samples=samples | {"candidate": base[:-1]}),
                       dict(samples=samples | {"candidate": slow}),
                       dict(samples=samples | {"candidate": slow},checks=compare(base,slow))):
            with self.assertRaises(ValueError):
                check_costs(report | change, "a"*40)

    def test_portal_capture_contract(self):
        import re
        from pathlib import Path
        spec = Path(__file__).resolve().parents[1] / "web" / "portal.spec.ts"
        outputs = set(re.findall(r"""path\s*:\s*['"]screens/([^'"]+\.png)['"]""",
                                 spec.read_text(encoding="utf-8")))
        self.assertEqual(outputs, UI_FILES["transport"][1])
        self.assertTrue({"pair-en.png", "recovery-fa.png"} <= outputs)

    def test_screenshot_metadata(self):
        import struct
        import zlib
        def chunk(name, body):
            return struct.pack(">I",len(body))+name+body+struct.pack(">I",zlib.crc32(name+body))
        png = (b"\x89PNG\r\n\x1a\n"+chunk(b"IHDR",struct.pack(">IIBBBBB",1,1,8,2,0,0,0))
               +chunk(b"IDAT",zlib.compress(bytes(4)))+chunk(b"IEND",b""))
        def package(names, image):
            data=io.BytesIO()
            with zipfile.ZipFile(data,"w") as archive:
                for name in names:
                    archive.writestr(name,image)
            return data.getvalue()
        for component,(_,names) in UI_FILES.items():
            if component == "transport":
                for missing in ("pair-en.png", "recovery-fa.png"):
                    with self.assertRaises(ValueError):
                        screenshot_headers(component,package(names - {missing},png))
            retained = names - UX1_FILES[component]
            counts = {"desktop": (10, 12), "android": (22, 4), "transport": (16, 0)}
            self.assertEqual((len(retained), len(UX1_FILES[component])), counts[component])
            original = package(retained, png)
            self.assertEqual(set(v04_reference_headers(component, original)), retained)
            with self.assertRaises(ValueError):
                v04_reference_headers(component, package(sorted(retained)[1:], png))
            if UX1_FILES[component]:
                with self.assertRaises(ValueError):
                    screenshot_headers(component, original)
                with self.assertRaises(ValueError):
                    v04_reference_headers(component, package(names, png))
                for missing in UX1_FILES[component]:
                    with self.assertRaises(ValueError):
                        screenshot_headers(component, package(names - {missing}, png))
                with self.assertWarns(UserWarning):
                    repeated = package([*names, min(UX1_FILES[component])], png)
                with self.assertRaises(ValueError):
                    screenshot_headers(component, repeated)
            report=screenshot_headers(component,package(names,png))
            self.assertEqual(set(report),names)
            self.assertEqual({row["width"] for row in report.values()},{1})
            for blob in (package([],png),package(names | {"extra.png"},png),
                         package(names,png[:-1]),package(names,png[:16]+bytes(8)+png[24:])):
                with self.assertRaises(ValueError):
                    screenshot_headers(component,blob)

    def test_license_declarations(self):
        import tempfile
        from pathlib import Path
        row = dict(name="tauri",version="2")
        doc = dict(components=[row])
        locked = row | dict(source="registry",checksum="a"*64)
        item = row | dict(source="registry",license="MIT OR Apache-2.0",authors=["omitted"])
        def report(*packages):
            return windows_declarations(doc,[locked],dict(packages=packages))
        result = report(item)
        self.assertEqual(result["counts"],{"declared":1})
        self.assertNotIn("omitted",str(result))
        self.assertFalse(result["reviewed"])
        self.assertEqual(report(item | dict(license=None))["counts"],{"missing":1})
        for rows in ([],[item,item],[item | dict(source="other")],[item | dict(license="MIT\nextra")]):
            with self.assertRaises(ValueError):
                report(*rows)
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root/"pkg").mkdir()
            (root/"pkg/Cargo.toml").write_text("")
            (root/"pkg/NOTICE").write_text("fixture")
            package = item | dict(license=None,license_file="NOTICE",manifest_path=str(root/"pkg/Cargo.toml"))
            result = report(package)
            self.assertEqual(result["counts"],{"file":1})
            self.assertNotIn(tmp,str(result))
            (root/"other").write_text("outside")
            with self.assertRaises(ValueError):
                report(package | dict(license_file="../other"))

    def test_target_inventory(self):
        packages = [dict(name="app",version="1"),
                    dict(name="tauri",version="2",source="registry"),
                    dict(name="inactive",version="1",source="registry")]
        graph = "app v1 (/path)\ntauri v2\ntauri v2 (*)"
        row = dict(name="tauri",version="2",purl="pkg:cargo/tauri@2",type="library")
        doc = dict(bomFormat="CycloneDX",specVersion="1.5",version=1,components=[row])
        self.assertEqual(check_windows_tree(doc,packages,graph),1)
        for override in [dict(bomFormat="other"),dict(components=[]),dict(components=[row,row]),
                         dict(components=[row | dict(purl="pkg:cargo/tauri@1")]),
                         dict(components=[row,dict(name="inactive",version="1",purl="pkg:cargo/inactive@1",type="library")])]:
            with self.assertRaises(ValueError):
                check_windows_tree(doc | override,packages,graph)
        for wrong in ("app v1", graph+"\nunknown v3", graph+"\ninactive v1"):
            with self.assertRaises(ValueError):
                check_windows_tree(doc,packages,wrong)

    def test_archive_paths(self):
        version = "0.0.1-rc.1"
        apk = "apk/debug/app-debug.apk"
        bundle = "bundle/release/app-release.aab"
        from package_evidence import check_route_accessibility
        files = [bundle, apk, "android-inputs.json", "route-accessibility.json"]
        check_archive_paths("android", version, files)
        for invalid in (files[:-1], files + files[-1:], files + ["other.json"]):
            with self.assertRaises(ValueError):
                check_archive_paths("android", version, invalid)
        result = b'["compactPersian","enlargedDestinationsStayReadable","largeEnglish","largePersian"]'
        self.assertEqual(len(check_route_accessibility(result)), 4)
        for data in (b"{}", b"[]", b"[", result.replace(b"largeEnglish", b"largePersian"),
                     result.replace(b'"compactPersian",', b""), result + b" " * 1024):
            with self.assertRaises(ValueError):
                check_route_accessibility(data)
        check_archive_paths("desktop", version, ["RouterX_0.0.1-rc.1_x64-setup.exe", "windows-inputs.json"])
        check_archive_paths("assurance", version, ["windows.cdx.json","routerx.cdx.json"])
        for component, files in [
            ("assurance", ["routerx.cdx.json"]),
            ("android", [apk, bundle]), ("desktop", ["RouterX_0.0.1-rc.1_x64-setup.exe"]),
            ("android", [apk, apk]), ("android", [apk, "bundle/debug/app-release.aab"]),
            ("android", [apk, bundle, "extra"]), ("windows", ["routerx.exe"]),
            ("desktop", ["RouterX_0.0.0_x64-setup.exe"]),
            ("assurance", ["nested/routerx.cdx.json"]),
            ("transport", ["./routerx-linux-x86_64.tar.gz"]),
        ]:
            with self.assertRaises(ValueError):
                check_archive_paths(component, version, files)

    def test_job_evidence(self):
        for name, required in REQUIRED.items():
            runner = "windows-2025" if name in ("desktop", "windows", "driver") else "ubuntu-24.04"
            steps = [dict(name=s, conclusion="success") for s in required]
            if name == "assurance":
                steps.append(dict(name="Dependency advisory gate", conclusion="success"))
            job = dict(status="completed", conclusion="success", labels=[runner], steps=steps)
            self.assertEqual(check_job(name, job, "success")["runner_label"], runner)
            for invalid in [dict(labels=["self-hosted"]), dict(status="queued"), dict(steps=steps[:-1]),
                            dict(steps=steps+steps[:1]), dict(conclusion="failure")]:
                with self.assertRaises(ValueError):
                    check_job(name, job | invalid, "success")
            for step in steps:
                step["conclusion"] = "skipped"
                with self.assertRaises(ValueError):
                    check_job(name, job, "success")
                step["conclusion"] = "success"
            if name == "assurance":
                job["conclusion"] = "failure"
                with self.assertRaises(ValueError):
                    check_job(name, job, "failure")
                steps[-1]["conclusion"] = "failure"
                self.assertEqual(check_job(name, job, "failure")["full_advisory_scan"], "failure")

    def test_attempt_binding(self):
        run = dict(run_attempt=2, id=12, head_sha="a"*40)
        job = dict(run_attempt=2, run_id=12, head_sha=run["head_sha"],
                   started_at="2026-12-16T17:00:00Z", completed_at="2026-12-16T17:15:00Z")
        asset = dict(workflow_run=run, created_at="2026-12-16T17:13:59Z")
        check_attempt(run, job, asset)
        for override in [dict(run_attempt=1), dict(run_id=11), dict(head_sha="b"*40)]:
            with self.assertRaises(ValueError):
                check_attempt(run, job | override)
        for override in [dict(created_at="2026-12-16T16:59:59Z"), dict(created_at="2026-12-16T17:15:01Z"),
                         dict(workflow_run=run | dict(id=11)), dict(workflow_run=run | dict(head_sha="b"*40))]:
            with self.assertRaises(ValueError):
                check_attempt(run, job, asset | override)

    def test_mobile_pair(self):
        apk = {"lib/arm64-v8a/librouterx_mobile.so": "a"*64,
               "lib/x86_64/librouterx_mobile.so": "b"*64}
        aab = {"base/"+path: digest for path, digest in apk.items()}
        check_mobile_pair({"game.apk": apk, "game.aab": aab})
        for name in aab:
            with self.assertRaises(ValueError):
                check_mobile_pair({"game.apk": apk, "game.aab": aab | {name: "c"*64}})
        with self.assertRaises(ValueError):
            check_mobile_pair({"game.apk": apk, "game.aab": apk})

    def test_mobile(self):
        for prefix, extension in [("", "apk"), ("base/", "aab")]:
            for bad in [None, "size", "signature", "sum", "order", "personal", "setup", "spki", "swap", "missing", "extra", "policy", "key", "bridge", "dex", "header", "secret", "grant", "trust"]:
                buf = io.BytesIO()
                with zipfile.ZipFile(buf, "w") as archive:
                    if bad in ("secret", "grant", "trust", "setup", "spki"):
                        name = {"secret":"shipping.P12","grant":"game.grant","trust":"LEAF.der",
                                "setup":"RouterX-Phone.JSON", "spki":"renamed.SPKI"}[bad]
                        archive.writestr(prefix+"assets/"+name, b"forbidden")
                    if bad != "dex":
                        bytecode = b"dex\n039\0" + bytes(104) + b"routerx_device_v1\0signHandshake"
                        if bad != "key":
                            bytecode += b"\0AndroidKeyStore"
                        if (extension == "apk") != (bad == "policy"):
                            bytecode += b"\0fixture.json"
                        if bad != "personal":
                            bytecode += b"\0Verify phone\0Phone verification code"
                        bytecode = bytearray(bytecode)
                        bytecode[32:36] = (len(bytecode)+(bad == "size")).to_bytes(4,"little")
                        bytecode[36:40] = (112).to_bytes(4,"little")
                        bytecode[40:44] = (0x12345678).to_bytes(4,"little")
                        bytecode[12:32] = hashlib.sha1(bytecode[32:],usedforsecurity=False).digest()
                        if bad == "signature":
                            bytecode[12] ^= 1
                        bytecode[8:12] = zlib.adler32(bytecode[12:]).to_bytes(4,"little")
                        if bad == "sum":
                            bytecode[8] ^= 1
                        if bad == "header":
                            bytecode = b"bad" + bytecode[3:]
                        dex = "classes2.dex" if bad=="order" else "classes.dex"
                        archive.writestr(("base/dex/" if prefix else "")+dex, bytecode)
                    for abi, machine in [("arm64-v8a", 183), ("x86_64", 62)]:
                        if bad == "missing" and machine == 62:
                            continue
                        archive.writestr(prefix+"lib/"+abi+"/librouterx_mobile.so",
                                         elf(245-machine if bad == "swap" else machine) +
                                         (b"" if bad=="bridge" else b"Java_net_routerx_mobile_Signed_bindKey"))
                    if bad == "extra":
                        archive.writestr(prefix+"lib/x86/librouterx_mobile.so", elf(3))
                if bad:
                    with self.assertRaises(ValueError):
                        check_mobile(extension, buf.getvalue())
                else:
                    self.assertEqual(len(check_mobile(extension, buf.getvalue())), 2)

    def test_native_headers(self):
        for machine in (62, 183):
            check_elf(elf(machine), machine)
            with self.assertRaises(ValueError):
                check_elf(elf(machine), 3)
        pe = bytearray(512)
        pe[:2] = b"MZ"
        pe[60:64] = (128).to_bytes(4, "little")
        pe[128:134] = b"PE\0\0\x64\x86"
        self.assertEqual(check_pe(pe, False), "x86_64")
        pe[132:134] = b"\x4c\x01"
        self.assertEqual(check_pe(pe, True), "x86")
        with self.assertRaises(ValueError):
            check_pe(pe, False)
        for size in (0, 60, 127, 133):
            with self.assertRaises(ValueError):
                check_pe(pe[:size], True)
        pe[60:64] = b"\xff"*4
        with self.assertRaises(ValueError):
            check_pe(pe, True)


if __name__ == "__main__":
    unittest.main()
