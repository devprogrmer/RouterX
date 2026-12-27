"""Hosted X04 rejection tests use generated metadata only."""
import unittest
from artifact_trace import producer, inputs, current_asset, udp_package
from package_evidence import REQUIRED
from redistribution import canonical, review, documents, npm_integrity, candidate, package_url
from verify_distribution import checksums, graph, same_files, compare_candidate, maven_coverage
from unittest.mock import patch
from tempfile import TemporaryDirectory
from pathlib import Path
from maven_evidence import location, declaration, resolve, source_notices
from io import BytesIO
from zipfile import ZipFile
from notice_policy import TERMS, assess, hash_bytes, materialize, proposal
from verify_distribution import check_attribution, check_choices, check_drafts, private_readback
from notice_inputs import rust_terms, supplement


class Distribution(unittest.TestCase):
    def test_locked_go_notice(self):
        with TemporaryDirectory() as folder:
            row = dict(name="github.com/cespare/xxhash/v2",version="v2.3.0",ecosystem="go",
                       texts={"LICENSE.txt":hash_bytes(b"substituted")})
            def collect():
                supplement({"module":row},{hash_bytes(b"substituted"):b"substituted"},{},Path(folder),False)
            with self.assertRaisesRegex(ValueError,"xxhash attribution"):
                collect()
            row["texts"]["LICENSE.txt"]="f566a9f97bacdaf00d9f21dd991e81dc11201c4e016c86b470799429a1c9a79c"
            row["texts"]["LICENSE"]=hash_bytes(b"substituted")
            with self.assertRaisesRegex(ValueError,"xxhash attribution"):
                collect()
            del row["texts"]["LICENSE"]
            row["name"]="example.invalid/unreviewed"
            collect()
            self.assertIsNone(row["declaration"])

    def test_upstream_attribution(self):
        body = BytesIO()
        header = b"/* Copyright 2000 Example\n * Licensed under Example */"
        with ZipFile(body,"w") as archive:
            archive.writestr("a.java",header+b"\nclass Omit {}")
            archive.writestr("b.kt",header+b"\nfun omit() {}")
            archive.writestr("META-INF/NOTICE.txt",b"Example attribution")
            archive.writestr("example.kt",b'val text = "Copyright is a string"')
        found = source_notices(body.getvalue())
        self.assertEqual(set(found.values()),{header,b"Example attribution"})
        self.assertTrue(all(hash_bytes(data)==key for key,data in found.items()))
        source = dict(sha256=hash_bytes(body.getvalue()), notices=sorted(found),
                      url="https://repo.maven.apache.org/maven2/g/demo/1/demo-1-sources.jar")
        row = dict(name="g:demo",version="1",embedded=[],source_archive=source,
                   matched_archives=[],texts={str(i):v for i,v in enumerate(found)})
        check_attribution(row,{"notices":[]})
        row["texts"].pop("0")
        with self.assertRaisesRegex(ValueError,"attribution coverage"):
            check_attribution(row,{"notices":[]})
        row["matched_archives"].append(source["sha256"])
        with self.assertRaisesRegex(ValueError,"wrong Maven source"):
            check_attribution(row,{"notices":[]})

    def test_missing_conjunct(self):
        row = dict(name="lib", declaration="(MIT OR Apache-2.0) AND Unicode-3.0",ecosystem="cargo",texts={"LICENSE":"x"})
        row["commercial"] = assess(row)
        check_choices(row,TERMS)
        row["commercial"]["obligations"].pop()
        with self.assertRaisesRegex(ValueError,"obligation"):
            check_choices(row,TERMS)
        row["commercial"]["proposed"].pop()
        with self.assertRaisesRegex(ValueError,"selection"):
            check_choices(row,TERMS)

    def test_source_bundle(self):
        data = b"private license"
        value = hash_bytes(data)
        with TemporaryDirectory() as root:
            directory = Path(root)
            source = directory/"covered-source"/"module-1.crate"
            source.parent.mkdir()
            source.write_bytes(b"fixture")
            packages = {"k":dict(name="module",version="1",declaration="MPL-2.0",ecosystem="cargo",
                                 texts={"LICENSE":value},covered_source="fixture",integrity=hash_bytes(b"fixture"))}
            targets = {"delivery/fixture":["k"]}
            drafts = materialize(directory/"notice-sets",packages,targets,{value:data})
            report = dict(packages=packages,targets=targets,drafts=drafts)
            private_readback(report,directory)
            archive = next((directory/"notice-sets").glob("*.zip"))
            archive.write_bytes(archive.read_bytes()+b"!")
            with self.assertRaisesRegex(ValueError,"bundle digest"):
                private_readback(report,directory)

    @patch("notice_inputs.fetch")
    def test_minimal_toolchain(self, fetch):
        compiler = "release: 1.91.1\ncommit-hash: "+"a"*40
        docs = {"LICENSE-APACHE":b"existing"}
        with self.assertRaisesRegex(ValueError,"release"):
            rust_terms(docs,"1.90.0",compiler)
        fetch.assert_not_called()
        fetch.return_value = b"invalid"
        with self.assertRaisesRegex(ValueError,"missing Rust"):
            rust_terms(docs,"1.91.1",compiler)
        fetch.return_value = b"copyright permission is hereby granted, free of charge substantial portions without warranty"
        self.assertEqual(rust_terms(docs,"1.91.1",compiler),"a"*40)
        self.assertIn("a"*40+"/LICENSE-MIT",fetch.call_args.args[1])

    def test_license_paths(self):
        self.assertEqual(proposal("MIT OR Apache-2.0 OR LGPL-2.1-or-later","cargo"),["MIT"])
        self.assertEqual(proposal("(MIT OR Apache-2.0) AND Unicode-3.0","cargo"),["MIT","Unicode-3.0"])
        self.assertEqual(proposal("BSD-3-Clause AND MIT","cargo"),["BSD-3-Clause","MIT"])
        with self.assertRaisesRegex(ValueError,"invalid license alternative"):
            assess(dict(name="lib", declaration="MIT", ecosystem="cargo", texts={}, alternative="Apache-2.0"))
        for expression in ("MIT AND LicenseRef-Unknown", "MIT/unknown", "MIT OR", None):
            decision = assess(dict(name="lib", declaration=expression, ecosystem="cargo", texts={"LICENSE":"x"}))
            self.assertFalse(decision["authorized"])
            self.assertEqual(decision["status"],"hold")

    def test_private_notice_readback(self):
        data = "verbatim\r\n©".encode()
        value = hash_bytes(data)
        row = dict(declaration="MIT", ecosystem="npm", texts={"LICENSE":value})
        packages = {"a":row,"b":dict(row,texts={})}
        targets = {"web":["a","b"],"desktop":["a"]}
        with TemporaryDirectory() as root:
            with self.assertRaisesRegex(ValueError,"changed"):
                materialize(root,packages,targets,{value:data+b"!"})
            folder = Path(root)/"notice-sets"
            drafts = materialize(folder,packages,targets,{value:data})
            report = dict(packages=packages, targets=targets, drafts=drafts)
            private_readback(report,Path(root))
            self.assertEqual(drafts["web"]["missing"],["b"])
            for path in folder.glob("*.txt"):
                self.assertIn(data,path.read_bytes())
            path.write_bytes(path.read_bytes().replace(data, b"x"*len(data)))
            with self.assertRaisesRegex(ValueError,"digest mismatch"):
                private_readback(report,Path(root))
            drafts["web"]["missing"].clear()
            with self.assertRaisesRegex(ValueError,"draft coverage"):
                check_drafts(report)
            drafts["web"]["missing"].append("b")
            drafts["desktop"]["entries"].clear()
            with self.assertRaisesRegex(ValueError,"omitted"):
                check_drafts(report)

    def test_maven_coverage(self):
        a, b = "a"*64, "b"*64
        platform = {"artifacts": {}}
        debug = {":app": {}, "g:bom:1": platform, "g:lib:1": {"artifacts": {"lib.jar": a}}}
        release = {"g:lib:1": {"artifacts": {"lib.jar": a, "other.aar": b}}}
        android = dict(variants=dict(debug=debug, release=release),
                       licenses={"g:lib:1": {}, "g:bom:1": {}})
        lib = dict(name="g:lib", version="1", ecosystem="maven", integrity="c"*64,
                   matched_archives=[a, b])
        packages = {"maven:g:lib@1": lib,
                    "maven:g:bom@1": dict(lib, name="g:bom", matched_archives=[])}
        maven_coverage(android, packages)
        with self.assertRaisesRegex(ValueError, "missing Maven package"):
            maven_coverage(android, {"maven:g:lib@1": lib})
        for matches in ([], [a], [b, b], [a, b, b], [a, "d"*64]):
            with self.subTest(matches=matches), self.assertRaisesRegex(ValueError, "archive coverage"):
                maven_coverage(android, packages | {"maven:g:lib@1": dict(lib, matched_archives=matches)})

    @patch("maven_evidence.fetch", return_value=None)
    def test_missing_maven_archive(self, fetch):
        android = dict(variants={"debug": {"g:lib:1": {"artifacts": {"lib.jar": "a"*64}}}},
                       licenses={"g:lib:1": dict(pom="b"*64, notices=[])})
        with self.assertRaisesRegex(ValueError, "missing Maven runtime archive"):
            resolve(android)
        fetch.assert_called_once()

    def test_pom_identity(self):
        body = b"""<project xmlns="http://maven.apache.org/POM/4.0.0">
        <parent><groupId>androidx.test</groupId><version>1</version></parent>
        <artifactId>demo</artifactId><licenses><license><name>Example</name></license></licenses>
        </project>"""
        self.assertEqual(declaration("androidx.test:demo:1",body),["Example"])
        self.assertEqual(location("androidx.test:demo:1")[0],"dl.google.com")
        for key in ("androidx.test:other:1","androidx.test:demo:2"):
            with self.assertRaises(ValueError):
                declaration(key,body)
        with self.assertRaises(ValueError):
            location("androidx.test:../demo:1")

    def test_udp_wrong_revision_and_extra_file(self):
        body = {"routerx-dtls-relay":b"", "revision":b"old\n", "SHA256SUMS":b""}
        for files in (body,body | {"revision":b"new\n","other":b""}):
            with self.assertRaisesRegex(ValueError,"unexpected native UDP package"):
                udp_package(files,"new")

    def test_candidate_profiles_and_determinism(self):
        run = dict(revision="a"*40,workflow_sha256="b"*64,files={"file":"c"*64})
        runs = {name:dict(run) for name in ("windows","desktop","android","transport")}
        runs["android"]["jni"] = {"x":"hash"}
        runs["transport"]["native_sha256"] = {"y":"hash"}
        runs["transport"]["udp"] = {"files":{"routerx-dtls-relay":"hash"}}
        report = dict(revision="d"*40,version="v",runs=runs,support={},operations={})
        win = dict(files={n:n for n in "Installer App Service Uninstaller Sys Inf Cat".split()},
                   fonts={},fixtures={},driverVersion="0.0.1.1")
        portal = {"index.html":"hash"}
        inputs = dict(desktop=win,portal=portal)
        first = candidate(report,inputs)
        runs["desktop"]["expires_at"] = "later"
        self.assertEqual(first,candidate(report,inputs))
        kit = {"candidate.json":first,"windows-inputs.json":canonical(win),
               "portal-inputs.json":canonical(dict(files=portal)),
               "redistribution.json":canonical({}),"source-inputs.cdx.json":canonical({}),
               "provenance.json":canonical({})}
        compare_candidate(kit,report,{})
        win["files"]["Sys"] = "other"
        kit["windows-inputs.json"] = canonical(win)
        with self.assertRaises(ValueError):
            compare_candidate(kit,report,{})

    def test_bundled_member_requires_pinned_owner(self):
        packages = {"parent":dict(bundleDependencies=["child"], dependencies={"child":"1"}, integrity="sha512-test"),
                    "parent/node_modules/child":dict(inBundle=True)}
        path = "parent/node_modules/child"
        self.assertEqual(npm_integrity(packages,path), "bundled in parent sha512-test")
        packages["parent"]["bundleDependencies"] = []
        with self.assertRaises(ValueError):
            npm_integrity(packages,path)
        packages[path]["inBundle"] = False
        with self.assertRaises(ValueError):
            npm_integrity(packages,path)

    def test_exact_attempt(self):
        run = dict(run_attempt=2, id=1, head_sha="a"*40, conclusion="success")
        job = dict(run_attempt=2, run_id=1, head_sha=run["head_sha"], started_at="20", completed_at="30",
                   name="verify", status="completed", conclusion="success", labels=["ubuntu-24.04"],
                   steps=[dict(name=n, conclusion="success") for n in REQUIRED["transport"]])
        jobs = [job, job | dict(name="native-udp / resolve"), job | dict(name="fabric-comparison")]
        self.assertEqual(producer("transport", run, dict(total_count=3,jobs=jobs)),job)
        for change in (dict(name="verify"),dict(conclusion="failure"),dict(run_attempt=1),dict(labels=["local"])):
            with self.assertRaises(ValueError):
                producer("transport",run,dict(total_count=3,jobs=jobs[:2]+[jobs[2] | change]))
        asset = dict(name="ui",expired=False,created_at="25",workflow_run=run)
        older = asset | dict(created_at="15")
        self.assertEqual(current_asset(run,job,[older,asset],"ui"),asset)
        for group in ([older],[asset,asset],[asset | dict(expired=True)]):
            with self.assertRaises(ValueError):
                current_asset(run,job,group,"ui")

    def test_benchmark_producer(self):
        run = dict(run_attempt=2, id=1, head_sha="a"*40, conclusion="success")
        def fixture(name, contract):
            return dict(name=name, run_attempt=2, run_id=1, head_sha=run["head_sha"],
                        labels=["ubuntu-24.04"], status="completed", conclusion="success",
                        steps=[dict(name=n, conclusion="success") for n in REQUIRED[contract]])
        frame = fixture("benchmark", "benchmark")
        relay = fixture("relay", "benchmark-relay")
        self.assertEqual(producer("benchmark", run, dict(total_count=2, jobs=[relay, frame])), frame)
        for jobs in ([frame], [frame, frame], [frame, relay, relay],
                     [frame, relay | dict(run_attempt=1)], [frame, relay | dict(steps=[])],
                     [frame, relay | dict(labels=["self-hosted"])], [frame, relay | dict(conclusion="failure")]):
            with self.assertRaises(ValueError):
                producer("benchmark", run, dict(total_count=len(jobs), jobs=jobs))

    def test_windows_profile(self):
        files = {role:"a"*64 for role in "Installer App Service Uninstaller Sys Inf Cat".split()}
        good = dict(revision="rev",version="v",driverVersion="0.0.1.1",files=files,
                    fixtures={"candidate.msi":"b"*64,"service.msix":"c"*64},fonts={"font.woff2":"d"*64})
        def parse(doc):
            return inputs("windows-inputs.json",canonical(doc),"rev","v")
        self.assertEqual(parse(good),good)
        for change in (dict(version="other"),dict(revision="other"),dict(driverVersion="0"),
                       dict(files=files | {"Sys":"0"*64}),dict(files={}),dict(fonts={"../secret":"a"*64})):
            with self.assertRaises(ValueError):
                parse(good | change)

    def test_android_closure(self):
        package = "org.test:example:1"
        nodes = {":app":dict(dependencies=[package],artifacts={}),
                 package:dict(dependencies=[],artifacts={"a.jar":"a"*64})}
        doc = dict(revision="rev",variants=dict(debug=nodes,release=nodes),
                   licenses={package:dict(pom=None,notices=[],declarations=[])})
        def parse(item):
            return inputs("android-inputs.json",canonical(item),"rev","v")
        self.assertEqual(parse(doc),doc)
        for change in (dict(licenses={}),dict(variants={"debug":nodes})):
            with self.assertRaises(ValueError):
                parse(doc | change)
        nodes[":app"]["dependencies"] = ["missing"]
        with self.assertRaises(ValueError):
            parse(doc)

    def test_redistribution(self):
        self.assertEqual(package_url(dict(name="@fontsource-variable/vazirmatn",version="5.2.0",ecosystem="npm")),
                         "pkg:npm/%40fontsource-variable/vazirmatn@5.2.0")
        self.assertEqual(package_url(dict(name="org.example:artifact",version="1+2",ecosystem="maven")),
                         "pkg:maven/org.example/artifact@1%2B2")
        self.assertTrue(any("font" in action for action in review("OFL-1.1",True)))
        self.assertTrue(any("linking" in action for action in review("LGPL-2.1-only OR MIT",True)))
        self.assertIn("identify license terms", review(None,False))
        with TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root/"NOTICE").write_bytes(b"notice")
            (root/"unrelated.txt").write_bytes(b"omit")
            self.assertEqual(documents(root),{"NOTICE":b"notice"})

    def test_verifier(self):
        with self.assertRaises(ValueError):
            checksums(("a"*64+"  file\n").encode()*2)
        with self.assertRaises(ValueError):
            same_files({"extra":b"x"},{})
        doc = {"metadata":{"component":{"bom-ref":"root"}},"components":[{"bom-ref":"lib"}],
               "dependencies":[{"ref":"root","dependsOn":["lib"]}]}
        graph(canonical(doc))
        doc["dependencies"][0]["dependsOn"]=["missing"]
        with self.assertRaises(ValueError):
            graph(canonical(doc))


if __name__ == "__main__":
    unittest.main()
