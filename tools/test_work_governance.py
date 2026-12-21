"""Run real plan checks in an isolated hosted checkout with one synthetic skill."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


class GovernanceTests(unittest.TestCase):
    def test_plan_lifecycle_and_recovery(self):
        self.assertEqual(os.environ.get("RUNNER_ENVIRONMENT"), "github-hosted")
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "tools").mkdir()
            (root / "docs/engineering").mkdir(parents=True)
            for name in ("skill-governance.ps1", "checkpoint.ps1"):
                shutil.copyfile(Path("tools") / name, root / "tools" / name)
            skill = root / ".agents/skills/sample/SKILL.md"
            skill.parent.mkdir(parents=True)
            skill.write_text("---\nname: sample\ndescription: sample\n---\nUse isolated fixtures.\n")
            env = dict(os.environ, USERPROFILE=tmp + "/home", CODEX_HOME=tmp + "/codex")

            def git(*args):
                return subprocess.check_output(["git", *args], cwd=root, env=env, text=True).strip()

            git("init", "-q")
            git("add", "tools", ".agents")
            git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                "commit", "-qm", "Synthetic checkout")
            head = git("rev-parse", "HEAD")
            folder = root / ".git/routerx-skill-governance/J01"
            path = folder / "plan.json"

            def run(mode, error=None):
                command = ["pwsh", "-NoProfile", "-File"]
                if mode == "checkpoint":
                    command.append("tools/checkpoint.ps1")
                else:
                    command.extend(["tools/skill-governance.ps1", "-Mode", mode, "-TaskId", "J01"])
                result = subprocess.run(command, cwd=root, env=env, text=True, capture_output=True)
                if error:
                    self.assertNotEqual(result.returncode, 0, mode)
                    self.assertIn(error, result.stderr)
                else:
                    self.assertEqual(result.returncode, 0, result.stderr)
                print(mode, error or "passed")

            run("CheckPlan", "Run Discover first")
            run("Discover")
            run("CheckPlan", "scope")
            catalog = json.loads((folder / "catalog.json").read_text())
            entry, = catalog["entries"]
            plan = json.loads(path.read_text())
            item = dict(id=entry["id"], read_sha256=entry["sha256"], why="fixture",
                        screening="local", references_reviewed="none", disposition="apply", applied=[])
            plan.update(scope="initial", provider_catalog_review="fixture", selected=[item],
                        verified_revision=head, acceptance_evidence="Synthetic lifecycle only")

            def save(**overrides):
                path.write_text(json.dumps(plan | overrides))

            save(selected=[item, item])
            run("CheckPlan", "classified twice")
            save(selected=[])
            run("CheckPlan", "No applicable skills selected")
            save()
            run("CheckPlan")
            run("Verify", "No applied instruction")
            run("checkpoint")
            snapshot = root / "docs/engineering/GIT_CHECKPOINT.json"
            self.assertEqual(json.loads(snapshot.read_text())["head"], head)
            item["applied"] = [dict(instruction="Use isolated fixtures.", result="isolated",
                                    evidence_paths=["tools/checkpoint.ps1"])]
            save()
            run("Verify")
            save(verified_revision="0" * 40)
            run("Verify", "verified_revision")
            save(task_id="J02")
            run("Verify", "Task/catalog mismatch")
            save(scope="changed")
            run("Verify", "CheckPlan required")
            run("CheckPlan")
            run("Verify")
            run("Discover")
            run("Verify", "CheckPlan required")
            run("CheckPlan")
            skill.write_text("changed fixture")
            run("Verify", "Task/catalog mismatch")
            run("checkpoint")
            self.assertEqual(json.loads(snapshot.read_text())["head"], head)
            self.assertNotIn("routerx-skill-governance", git("status", "--porcelain"))
