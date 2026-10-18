"""Identity and incomplete-source regressions for the offline population audit."""

import argparse
import contextlib
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import tempfile
import types
import unittest
from unittest.mock import patch


SPEC = importlib.util.spec_from_file_location(
    "population_roster_audit", Path(__file__).resolve().parents[1] / "population_roster_audit.py")
audit = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(audit)


class PopulationRosterAuditTest(unittest.TestCase):
    @contextlib.contextmanager
    def probe_fixture(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for path in ("v2/internal/bap", "v2/internal/game", "tools"):
                (root / path).mkdir(parents=True)
            (root / "v2/internal/bap/source.go").write_bytes(b"package bap\n")
            (root / "v2/internal/game/script.js").write_bytes(b"var phase = 1;\n")
            (root / "tools/population_generator_probe.go.txt").write_bytes(b"package bap\n")
            requests = root / "requests.json"
            requests.write_text("{}")
            args = argparse.Namespace(requests=requests, output=root / "output/runtime.json", timeout="1m")
            with patch.object(audit, "REPO", root):
                yield root, args

    def successful_probe(self, _command, *, cwd, env):
        Path(env["D1_POPULATION_OUTPUT"]).write_text('{"positive_commands": []}')
        return types.SimpleNamespace(returncode=0)

    def assert_probe_removed(self, root):
        self.assertEqual(list((root / "v2/internal/bap").glob("zz_population_audit_*_test.go")), [])

    def fixture(self):
        scenes = []
        bindings = []
        for map_bubble in (0, 1):
            scenes.append(dict(map_bubble=map_bubble, state_index=0, state_hash=str(map_bubble),
                               sensors=[dict(key="12345678", variant=1, index=7, name="guard", resource_groups=[2]),
                                        dict(key="abcdef01", variant=2, index=2, name="guard_actor", resource_groups=[2])]))
            bindings.append(dict(map_bubble=map_bubble, state_index=0, key="abcdef01", index=2,
                                 squad_key="12345678", squad_packed="01000007"))
        return {"activity": dict(scenario_tag="80abcdef", source_complete=True, roster_complete=True,
                                  scenes=scenes, fixed_actor_bindings=bindings, unresolved=[])}

    def compare(self, source, runtime, node=None):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "source.json").write_text(json.dumps(source))
            (root / "runtime.json").write_text(json.dumps(runtime))
            audit.compare(argparse.Namespace(rosters=root / "source.json", runtime=root / "runtime.json",
                                             catalog=["activity"], node=node, output_dir=root))
            return json.loads((root / "groups.json").read_text()), json.loads((root / "summary.json").read_text())

    def test_fixed_parent_join_keeps_exact_scene_and_alias(self):
        runtime = {"positive_commands": [
            dict(catalog="activity", node=1, registry="abcdef01", family=2, index=2, effect="fixed", scene_index=0),
            dict(catalog="activity", node=2, registry="12345678", family=1, index=7, effect="quest", scene_index=8),
        ]}
        rows, _ = self.compare(self.fixture(), runtime, node=1)
        self.assertEqual([r["existing_activation"] for r in rows],
                         ["fixed_actor", "enabled_actor", "unobserved", "unobserved"])
        rows, _ = self.compare(self.fixture(), runtime, node=2)
        self.assertEqual([r["existing_activation"] for r in rows],
                         ["unobserved", "unobserved", "squad_demand", "unobserved"])
        with self.assertRaisesRegex(ValueError, "multiple observed nodes"):
            self.compare(self.fixture(), runtime)

    def test_unscoped_positive_does_not_claim_every_scene(self):
        runtime = {"positive_commands": [dict(catalog="activity", registry="12345678", family=1, index=7, effect="legacy")]}
        rows, _ = self.compare(self.fixture(), runtime)
        self.assertTrue(all(r["existing_activation"] == "unscoped_positive" for r in rows if r["family"] == 1))
        self.assertTrue(all(r["classification"] == "unknown" for r in rows))

    def test_missing_source_has_no_zero_denominator(self):
        source = self.fixture()
        source["activity"].update(source_complete=False, roster_complete=False, scenes=[],
                                  unresolved=[{"stage": "scene_resources", "reason": "missing entry"}])
        rows, summary = self.compare(source, {"positive_commands": []})
        self.assertEqual(rows, [])
        self.assertIsNone(summary[0]["roster_counts"])
        self.assertFalse(summary[0]["source_complete"])
        self.assertTrue(summary[0]["unresolved"])

    def test_conflicted_candidate_bytes_do_not_close_source(self):
        state = dict(state_hash="state", entry_tag="11111111", state_index=0)
        package = types.SimpleNamespace(
            parse_scenario=lambda _: dict(name="scenario", states=[state]),
            scene_objects=lambda *_: dict(objects=["33333333"], object_groups=[[], [], ["33333333"]], map_bubble=0),
            build_catalog=lambda *_: dict(sources={}, objects=[], missing_tags=[]),
            scene_roster=lambda *_: [],
        )
        candidates = dict(scenes=[dict(squads=[dict(definition_tag="22222222")])])
        world = types.SimpleNamespace(export=lambda *_args, **_kwargs: (candidates, []))
        tags = {0x80ABCDEF: (0, b"scenario", "scenario.bin"), 0x22222222: (0, b"candidate", "candidate.bin")}
        with patch.dict("sys.modules", package_sensor_catalog=package, public_world_catalog=world):
            with patch.object(audit, "build_placed_catalog", package.build_catalog), contextlib.redirect_stderr(io.StringIO()):
                result = audit.extract_scenario(tags, {"22222222"}, "activity", 0x80ABCDEF)
        self.assertTrue(result["roster_complete"])
        self.assertFalse(result["candidates_complete"])
        self.assertFalse(result["source_complete"])
        self.assertEqual(result["unresolved"][-1]["tags"], ["22222222"])

    def test_probe_setup_failure_does_not_install_test(self):
        with self.probe_fixture() as (root, args):
            args.output.parent.write_text("a file prevents output-directory creation")
            with patch.object(audit.subprocess, "run") as runner:
                with self.assertRaises(OSError):
                    audit.probe(args)
                runner.assert_not_called()
            self.assert_probe_removed(root)

    def test_probe_runner_exception_removes_installed_test(self):
        with self.probe_fixture() as (root, args):
            with patch.object(audit.subprocess, "run", side_effect=RuntimeError("runner failed")):
                with self.assertRaisesRegex(RuntimeError, "runner failed"):
                    audit.probe(args)
            self.assert_probe_removed(root)

    def test_probe_cleanup_tolerates_already_removed_test(self):
        with self.probe_fixture() as (root, args):
            def remove_test(_command, *, cwd, env):
                target, = (root / "v2/internal/bap").glob("zz_population_audit_*_test.go")
                target.unlink()
                return types.SimpleNamespace(returncode=1)

            with patch.object(audit.subprocess, "run", side_effect=remove_test):
                self.assertEqual(audit.probe(args), 1)
            self.assert_probe_removed(root)

    def test_probe_name_collision_preserves_existing_test(self):
        with self.probe_fixture() as (root, args):
            target = root / "v2/internal/bap/zz_population_audit_existing_test.go"
            target.write_text("preexisting owned file")
            with patch.object(audit.uuid, "uuid4", return_value=types.SimpleNamespace(hex="existing")):
                with self.assertRaises(FileExistsError):
                    audit.probe(args)
            self.assertEqual(target.read_text(), "preexisting owned file")

    def test_probe_source_changes_reject_exact_source_claim(self):
        for changed_path in ("v2/internal/bap/source.go", "v2/internal/game/added.go"):
            with self.subTest(changed_path=changed_path), self.probe_fixture() as (root, args):
                def change_source(command, *, cwd, env):
                    result = self.successful_probe(command, cwd=cwd, env=env)
                    (root / changed_path).write_text("package changed\n")
                    return result

                with patch.object(audit.subprocess, "run", side_effect=change_source):
                    with contextlib.redirect_stderr(io.StringIO()):
                        self.assertEqual(audit.probe(args), 1)
                output = json.loads(args.output.read_text())
                self.assertNotIn("source_files_sha256", output)
                self.assertEqual(output["source_verification"], {"status": "changed", "changed_paths": [changed_path]})
                self.assert_probe_removed(root)

    def test_probe_unreadable_source_after_execution_stays_unqualified(self):
        with self.probe_fixture() as (root, args):
            before = audit.probe_source_hashes()
            with patch.object(audit.subprocess, "run", side_effect=self.successful_probe):
                with patch.object(audit, "probe_source_hashes", side_effect=[before, PermissionError("source unavailable")]):
                    with contextlib.redirect_stderr(io.StringIO()):
                        self.assertEqual(audit.probe(args), 1)
            output = json.loads(args.output.read_text())
            self.assertNotIn("source_files_sha256", output)
            self.assertEqual(output["source_verification"]["status"], "unreadable_after_probe")
            self.assert_probe_removed(root)

    def test_probe_stable_source_records_pre_execution_hashes(self):
        with self.probe_fixture() as (root, args):
            with patch.object(audit.subprocess, "run", side_effect=self.successful_probe):
                self.assertEqual(audit.probe(args), 0)
            output = json.loads(args.output.read_text())
            self.assertEqual(output["source_files_sha256"]["v2/internal/bap/source.go"],
                             hashlib.sha256(b"package bap\n").hexdigest())
            self.assertEqual(output["source_verification"], {"status": "matched_before_and_after", "file_count": 3})
            self.assert_probe_removed(root)


if __name__ == "__main__":
    unittest.main()
