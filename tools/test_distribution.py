"""Hosted X04 rejection tests use generated metadata only."""
import unittest
from artifact_trace import producer, inputs, current_asset
from package_evidence import REQUIRED
from redistribution import canonical, review, documents, npm_integrity
from verify_distribution import checksums, graph, same_files
from tempfile import TemporaryDirectory
from pathlib import Path


class Distribution(unittest.TestCase):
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
