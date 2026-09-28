import copy
import json
from pathlib import Path
import sys
import subprocess
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_visual_drive import validate, decide, Remote
from verify_bubble_roundtrip import Bits, analyze, authority, read_activity_sessions

ROOT = Path(__file__).resolve().parents[2]


class DrivingTests(unittest.TestCase):
    def test_unaligned_bit_reads_and_failed_reads_preserve_position(self):
        bits = Bits(bytes.fromhex("b269"))
        self.assertEqual(bits.u(3), 5)
        self.assertEqual(bits.u(0), 0)
        self.assertEqual(bits.pos, 3)
        for width in (-1, 14):
            with self.assertRaises(ValueError):
                bits.u(width)
            self.assertEqual(bits.pos, 3)
        self.assertEqual(bits.u(7), 73)
        self.assertEqual(bits.u(6), 41)
        self.assertEqual(bits.u(0), 0)
        with self.assertRaises(ValueError):
            bits.u(1)
        self.assertEqual(bits.pos, 16)

    def test_arrival_retries_only_known_read_only_camera_race(self):
        from types import SimpleNamespace
        from rpcs3_memory_drive import wait_actor_after_arrival
        remote = Remote("unused", "unused", "unused", ":99")
        transient = subprocess.CalledProcessError(
            1, ["memory", "actor"], stderr=b"error: transform does not match the following camera owner\n"
        )
        with patch.object(remote, "ctl", side_effect=[transient, SimpleNamespace(stdout='{"position":[1,2,3]}')]) as ctl, patch("rpcs3_memory_drive.time.sleep"):
            self.assertEqual(wait_actor_after_arrival(remote)["position"], [1, 2, 3])
            self.assertTrue(all(call.args == ("memory", "actor") for call in ctl.call_args_list))
        unknown = subprocess.CalledProcessError(1, ["memory", "actor"], stderr=b"unknown failure")
        with patch.object(remote, "ctl", side_effect=unknown), self.assertRaises(subprocess.CalledProcessError):
            wait_actor_after_arrival(remote)
        with patch.object(remote, "ctl", side_effect=transient), self.assertRaises(subprocess.CalledProcessError):
            wait_actor_after_arrival(remote, timeout=0)

    def test_north_route_requires_closed_roundtrip(self):
        from rpcs3_memory_drive import route_legs
        route = json.loads((ROOT / "tools/input_examples/routes/tower_north_eva_boundary.json").read_text())
        self.assertEqual([(x["from"], x["to"]) for x in route_legs(route)], [(24, 0), (0, 24)])
        route["legs"][1]["from"] = 16
        with self.assertRaises(ValueError):
            route_legs(route)

    def test_heading_levels_vertical_view_with_bounded_pad_input(self):
        from types import SimpleNamespace
        remote = Remote("unused", "unused", "unused", ":99")
        views = iter([[0, 0, 1], [1, 0, 0]])
        def ctl(*args):
            if args == ("memory", "pose"):
                return SimpleNamespace(stdout=json.dumps(dict(camera_mode=4, forward=next(views))))
            return SimpleNamespace(stdout="")
        with patch.object(remote, "ctl", side_effect=ctl) as mock:
            result = remote.action(dict(kind="face", control="right", x=1, y=0, seconds=4))
        self.assertTrue(result["reached"])
        self.assertEqual(result["pulses"][0]["reason"], "level_vertical_view")
        self.assertLessEqual(result["pulses"][0]["seconds"], .15)
        self.assertEqual(result["pulses"][0]["y"], 1)
        self.assertEqual(mock.call_args_list[-1].args, ("pad", "clear"))

    def test_super_uses_both_triggers_including_while_moving(self):
        remote = Remote("unused", "unused", "unused", ":99")
        action = dict(kind="press", control="super", x=0, y=0, seconds=.5)
        validate(dict(status="continue", actions=[action]))
        with patch.object(remote, "ctl") as ctl:
            remote.action(action)
        self.assertEqual(ctl.call_args.args, ("pad", "press", "l2", "r2", "--duration", .5))
        action['y'] = -1
        with patch.object(remote, "ctl") as ctl, patch("rpcs3_visual_drive.time.sleep"):
            remote.action(action)
        args = ctl.call_args_list[0].args
        self.assertEqual(args[:4], ("pad", "set", "--buttons", "l2,r2"))
        self.assertEqual(args[args.index("--l2")+1], 255)
        self.assertEqual(args[args.index("--r2")+1], 255)
        self.assertEqual(ctl.call_args_list[-1].args, ("pad", "clear"))

    def test_tiny_negative_camera_angle_survives_cli(self):
        import argparse
        remote = Remote("unused", "unused", "unused", ":99")
        with patch.object(remote, "command") as command:
            remote.ctl("memory", "actor", "--expect-angles", 3.14, -8.4e-5)
        argv = command.call_args.args[0]
        parser = argparse.ArgumentParser()
        parser.add_argument("--expect-angles", nargs=2, type=float)
        parsed = parser.parse_args(argv[4:])
        self.assertAlmostEqual(parsed.expect_angles[1], -8.4e-5)

    def test_initial_host_identity_retains_embedded_peer_report(self):
        fixture = json.loads((ROOT / "captures/rpcs3/analysis/20260911-collection/shore-host-initial-state.json").read_text())
        data = bytes.fromhex(fixture["frame"]["payload_hex"])[21:]
        decoded = authority(data)
        self.assertEqual(decoded["current"]["index"], 48)
        self.assertEqual(decoded["requested"]["index"], 88)
        self.assertEqual(decoded["requested"]["peer"]["role"], 1)
        self.assertEqual(decoded["requested"]["peer"]["owner"], 0)
        self.assertEqual(len(bytes.fromhex(decoded["identity"]["1"])), 128)
        for size in range(len(data)):
            with self.subTest(size=size), self.assertRaises(ValueError):
                authority(data[:size])
        with self.assertRaises(ValueError):
            authority(data + b"\x01")

    def test_heading_uses_shortest_controller_turn_and_clears_pad(self):
        import math
        from types import SimpleNamespace
        action = {"kind": "face", "control": "right", "x": math.cos(2.8), "y": math.sin(2.8), "seconds": 4}
        with self.assertRaises(ValueError):
            validate({"status": "continue", "actions": [action]})
        validate({"status": "continue", "actions": [action]}, allow_face=True)
        angles = iter([-2.8, 3.0, 2.8])
        def ctl(*args):
            if args == ("memory", "pose"):
                angle = next(angles)
                return SimpleNamespace(stdout=json.dumps({"camera_mode": 4, "forward": [math.cos(angle), math.sin(angle), 0]}))
            return SimpleNamespace(stdout="")
        remote = Remote("unused", "unused", "unused", ":99")
        with patch.object(remote, "ctl", side_effect=ctl) as mock:
            result = remote.action(action)
        self.assertTrue(result["reached"])
        self.assertEqual([p["x"] for p in result["pulses"]], [1, 1])
        self.assertTrue(all(p["seconds"] <= 0.3 for p in result["pulses"]))
        self.assertEqual(mock.call_args_list[-1].args, ("pad", "clear"))
        with patch.object(remote, "ctl", return_value=SimpleNamespace(stdout='{"camera_mode":1}')) as mock:
            with self.assertRaises(RuntimeError):
                remote.action(action)
            self.assertEqual(mock.call_args_list[-1].args, ("pad", "clear"))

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

    def test_live_guard_history_preserves_scene_and_departure_boundaries(self):
        capture = ROOT / "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"
        prefix, departure = [], None
        for line in capture.read_text().splitlines(keepends=True):
            row = json.loads(line)
            if row.get('frame_order') == 1782:
                departure = line
                break
            prefix.append(line)
        self.assertIsNotNone(departure)
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory)/'live.jsonl'
            path.write_text(''.join(prefix) + departure[:len(departure)//2])
            session = read_activity_sessions(path, decode_sensor_state=False)[1]
            self.assertEqual([(x['index'], x['frame']) for x in session['transitions']],
                             [(24, 916), (16, 1102), (24, 1405)])
            self.assertEqual([(e['kind'], e['epoch']) for e in session['events']
                              if not e['client'] and e['kind'] in (23, 24)],
                             [(23, 1), (24, 2), (23, 3), (24, 4)])
            self.assertFalse(any(e['client'] and e['kind'] == 14 for e in session['events']))
            before = session['last_client']
            path.write_text(''.join(prefix) + departure)
            session = read_activity_sessions(path, decode_sensor_state=False)[1]
            self.assertEqual([e['frame'] for e in session['events'] if e['client'] and e['kind'] == 14], [1782])
            self.assertGreater(session['last_client'], before)
            self.assertEqual(session['last_client'], 1781652481.455106)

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
