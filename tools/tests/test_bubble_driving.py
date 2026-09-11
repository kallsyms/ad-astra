import copy
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_visual_drive import validate, decide, Remote
from verify_bubble_roundtrip import analyze

ROOT = Path(__file__).resolve().parents[2]


class DrivingTests(unittest.TestCase):
    def test_moving_jump_releases_pad_even_when_wait_interrupted(self):
        remote = Remote("unused", "unused", "unused", ":99")
        action = {"kind": "press", "control": "cross", "x": 0, "y": -1, "seconds": 1}
        validate({"status": "continue", "actions": [action]})
        with patch.object(remote, "ctl") as ctl, patch(
            "rpcs3_visual_drive.time.sleep", side_effect=KeyboardInterrupt
        ):
            with self.assertRaises(KeyboardInterrupt):
                remote.action(action)
        args = ctl.call_args_list[0].args
        self.assertEqual(args[:4], ("pad", "set", "--buttons", "cross"))
        self.assertEqual(args[args.index("--ly") + 1], 0)
        self.assertEqual(args[args.index("--ttl-ms") + 1], 1500)
        self.assertEqual(ctl.call_args_list[-1].args, ("pad", "clear"))

    def test_rejects_unbounded_or_unrelated_actions(self):
        valid = {
            "status": "continue",
            "actions": [
                {"kind": "stick", "control": "left", "x": 0, "y": -1, "seconds": 1}
            ],
        }
        validate(valid)
        for field, value in [
            ("seconds", 60),
            ("seconds", 0),
            ("x", float("nan")),
            ("x", 2),
            ("control", "shell"),
            ("kind", "memory"),
        ]:
            d = copy.deepcopy(valid)
            d["actions"][0][field] = value
            with self.subTest(field=field, value=value), self.assertRaises(ValueError):
                validate(d)

    def test_codex_resumes_exact_thread_in_fast_mode(self):
        from types import SimpleNamespace

        args = SimpleNamespace(
            model="gpt-5.6-luna",
            decision_timeout=10,
            reasoning_effort="medium",
            reference_images=[Path("reference.png")],
        )
        commands = []

        def fake_popen(cmd, **kw):
            commands.append(cmd)
            kw["stdout"].write(
                json.dumps({"type": "thread.started", "thread_id": "driver-thread"})
                + "\n"
            )
            Path(cmd[cmd.index("-o") + 1]).write_text(
                json.dumps({"status": "continue", "actions": []})
            )
            return SimpleNamespace(communicate=lambda *a, **k: None, returncode=0)

        with (
            tempfile.TemporaryDirectory() as tmp,
            patch("rpcs3_visual_drive.subprocess.Popen", side_effect=fake_popen),
        ):
            folder = Path(tmp)
            _, _, thread = decide(args, folder / "shot.png", "start", folder)
            decide(args, folder / "shot.png", "continue", folder, thread)
        self.assertIn("reference.png", commands[0])
        self.assertNotIn("reference.png", commands[1])
        self.assertNotIn("--ephemeral", commands[0])
        self.assertIn('service_tier="fast"', commands[0])
        self.assertEqual(commands[1][commands[1].index("resume") + 1], "driver-thread")
        self.assertIn("--ignore-user-config", commands[1])
        self.assertIn("shell_tool", commands[1])

    def test_hardware_roundtrip_and_missing_return(self):
        capture = (
            ROOT / "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"
        )
        result = analyze(capture)
        self.assertTrue(result["passed"])
        with tempfile.TemporaryDirectory() as tmp:
            cut = Path(tmp) / "cut.jsonl"
            with capture.open() as source, cut.open("w") as out:
                for line in source:
                    row = json.loads(line)
                    if row.get("frame_ts", 0) < 1781652399:
                        out.write(line)
            self.assertFalse(analyze(cut)["passed"])

    def test_missing_sensor_reacquisition_cannot_pass(self):
        capture = (
            ROOT / "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"
        )
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "without-maps.jsonl"
            with capture.open() as source, path.open("w") as out:
                for line in source:
                    row = json.loads(line)
                    if row.get("id") == 9 and row.get("frame_order") in (1106, 1408):
                        continue
                    out.write(line)
            result = analyze(path)
            self.assertFalse(result["passed"])
            self.assertFalse(result["checks"]["sensor_reacquisition"])


if __name__ == "__main__":
    unittest.main()
