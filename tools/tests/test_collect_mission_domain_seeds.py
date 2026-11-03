import hashlib
import importlib.util
import io
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch


TOOL = Path(__file__).resolve().parents[1] / "collect_mission_domain_seeds.py"
SPEC = importlib.util.spec_from_file_location("collect_mission_domain_seeds", TOOL)
COLLECTOR = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(COLLECTOR)


class CollectionTests(unittest.TestCase):
    def collect_fake_trace(self, root, trace_limit_mib, truncated):
        repo = root / "repo"
        runtime = repo / "v2/internal/game/runtime.go"
        runtime.parent.mkdir(parents=True)
        runtime.write_text("unmodified runtime")
        output = root / "output"

        def fake_go(command, **kwargs):
            environment = kwargs["env"]
            self.assertEqual(environment["D1_OFFLINE_SEED_LIMIT_BYTES"], str(trace_limit_mib << 20))
            trace = Path(environment["D1_OFFLINE_SEED_TRACE"])
            rows = [{"kind": "open"}, {"kind": "event"}, {"kind": "drain"}, {"kind": "reload"}]
            if truncated:
                rows.append({"kind": "truncated", "limit_bytes": trace_limit_mib << 20})
            trace.write_text("".join(json.dumps(row) + "\n" for row in rows))
            kwargs["stdout"].write(json.dumps({"Action": "pass", "Test": "TestOriginal"}) + "\n")
            return subprocess.CompletedProcess(command, 0)

        with patch.object(COLLECTOR, "instrument_runtime", return_value="read-only overlay"), \
                patch.object(COLLECTOR.subprocess, "run", side_effect=fake_go):
            manifest = COLLECTOR.collect(repo, output, 30, trace_limit_mib)
        self.assertEqual(runtime.read_text(), "unmodified runtime")
        self.assertEqual(manifest["trace_limit_bytes"], trace_limit_mib << 20)
        self.assertEqual(manifest["operations"], {"drain": 1, "reload": 1})
        self.assertEqual(manifest["test_outcomes"], {"TestOriginal": "pass"})
        self.assertEqual(manifest["truncated"], truncated)
        self.assertEqual(manifest["trace_sha256"], hashlib.sha256((output / "domain-seeds.jsonl").read_bytes()).hexdigest())
        with self.assertRaisesRegex(ValueError, "refusing to append"):
            COLLECTOR.collect(repo, output, 30, trace_limit_mib)

    def test_complete_and_truncated_collections_retain_explicit_evidence(self):
        for truncated in (False, True):
            with self.subTest(truncated=truncated), tempfile.TemporaryDirectory() as directory:
                self.collect_fake_trace(Path(directory), 7, truncated)

    def test_invalid_limit_rejected_before_test_process(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for limit in (0, 1025):
                with self.subTest(limit=limit), self.assertRaisesRegex(ValueError, "trace limit"):
                    COLLECTOR.collect(root, root / "output", 30, limit)

    def test_passing_go_process_cannot_label_truncated_collection_successful(self):
        manifest = {"return_code": 0, "truncated": True, "opens": 1, "events": 1,
                    "expected_or_unexpected_dispatch_errors": 0}
        with patch("sys.argv", [str(TOOL), "--output-dir", "/unused"]), \
                patch.object(COLLECTOR, "collect", return_value=manifest), \
                patch("sys.stdout", new_callable=io.StringIO), \
                self.assertRaises(SystemExit) as result:
            COLLECTOR.main()
        self.assertEqual(result.exception.code, 1)


if __name__ == "__main__":
    unittest.main()
