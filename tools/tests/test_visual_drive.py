"""Tests for visual-drive remote control, lift jump presets, navigation deltas, and super camera settling."""

from concurrent.futures import ThreadPoolExecutor
import contextlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_visual_drive import (
    Remote,
    execute_action_batch,
    lift_jump_script,
    navigation_delta,
    settle_super_camera,
    validate,
)
from rpcs3ctl import D1_PAD_BUTTON_BITS, run_input_script


class RemoteActionTests(unittest.TestCase):
    def test_following_camera_requires_owned_player_before_heading_input(self):
        turn = {"kind": "face", "control": "right", "x": 0, "y": 1, "seconds": 4}
        for owned in (False, True):
            with self.subTest(owned=owned):
                remote = Remote("host", "container", "/run/tools/rpcs3ctl.py", ":99")
                sent = []

                def control(*args):
                    sent.append(args)
                    if args == ("memory", "pose"):
                        return Mock(stdout=json.dumps({"camera_mode": 0, "forward": [0, 1, 0]}))
                    if args == ("memory", "actor"):
                        if not owned:
                            raise RuntimeError("transform does not match the following camera owner")
                        return Mock(
                            stdout=json.dumps(
                                {"camera": {"camera_mode": 0, "forward": [0, 1, 0]}}
                            )
                        )
                    return Mock(stdout="")

                with patch.object(remote, "ctl", side_effect=control):
                    if owned:
                        self.assertTrue(remote.action(turn)["reached"])
                    else:
                        with self.assertRaisesRegex(RuntimeError, "camera owner"):
                            remote.action(turn)
                self.assertIn(("memory", "actor"), sent)
                self.assertFalse(any(call[:2] == ("pad", "stick") for call in sent))
                self.assertEqual(sent[-1], ("pad", "clear"))

    def test_failed_heading_does_not_execute_dependent_movement(self):
        turn = {"kind": "face", "control": "right", "x": 0, "y": -1, "seconds": 4}
        walk = {"kind": "stick", "control": "left", "x": 0, "y": -1, "seconds": 4}
        for reached in (False, True):
            with self.subTest(reached=reached), tempfile.TemporaryDirectory() as folder:
                remote = Mock(action_details=None)
                remote.action.side_effect = [{"reached": reached}, None]
                decision = {"actions": [turn, walk]}
                log = Path(folder) / "inputs.jsonl"
                execute_action_batch(remote, decision, 0, log, 4)
                sent = [call.args[0] for call in remote.action.call_args_list]
                self.assertEqual(sent, [turn, walk] if reached else [turn])
                records = [json.loads(line) for line in log.read_text().splitlines()]
                self.assertEqual(
                    records[0]["status"], "completed" if reached else "heading_not_reached"
                )
                self.assertEqual(bool(decision.get("remaining_actions_skipped")), not reached)

    def test_bounded_hint_timeout_and_default(self):
        remote = Remote("host", "container", "/run/tools/rpcs3ctl.py", ":99")
        with patch("rpcs3_visual_drive.subprocess.run") as run:
            remote.command(["python3", "-c", "pass"], capture_output=True, timeout=20)
            self.assertEqual(run.call_args.kwargs["timeout"], 20)
            self.assertTrue(run.call_args.kwargs["check"])
            remote.command(["true"])
            self.assertEqual(run.call_args.kwargs["timeout"], 45)

    def test_concurrent_screenshots_keep_each_observation(self):
        remote = Remote("host", "container", "/run/tools/rpcs3ctl.py", ":99")
        captures = {}
        ready = threading.Barrier(2)

        def capture(_command, path, _mode):
            captures[path] = threading.current_thread().name.encode()
            ready.wait(timeout=5)

        def command(args, **kwargs):
            if args[0] == "cat":
                kwargs["stdout"].write(captures[args[1]])
            elif args[0] == "rm":
                captures.pop(args[-1], None)
            else:
                self.fail(f"unexpected command: {args}")

        def observe(path):
            expected = threading.current_thread().name.encode()
            remote.shot(path)
            return path.read_bytes(), expected

        with tempfile.TemporaryDirectory() as folder:
            with (
                patch.object(remote, "ctl", side_effect=capture),
                patch.object(remote, "command", side_effect=command),
                ThreadPoolExecutor(max_workers=2) as pool,
            ):
                results = list(
                    pool.map(observe, [Path(folder) / "driver.png", Path(folder) / "supervisor.png"])
                )
        for actual, expected in results:
            self.assertEqual(actual, expected)
        self.assertEqual(captures, {})


class LiftJumpTests(unittest.TestCase):
    def action(self):
        return {"kind": "press", "control": "lift_jump", "x": 0, "y": -1, "seconds": 1.2}

    def test_preset_is_opt_in_and_cannot_exceed_controller_bound(self):
        action = self.action()
        decision = {"status": "continue", "actions": [action]}
        with self.assertRaisesRegex(ValueError, "explicit"):
            validate(decision)
        validate(decision, allow_lift_jump=True)
        for duration in (0.35, 4.01, float("nan")):
            with self.subTest(duration=duration), self.assertRaises(ValueError):
                lift_jump_script(dict(action, seconds=duration))
        for kind in ("wait", "face", "stick"):
            with self.subTest(kind=kind), self.assertRaises(ValueError):
                validate(
                    {"status": "continue", "actions": [dict(action, kind=kind)]},
                    allow_lift_jump=True,
                    allow_face=True,
                )
        remote = Remote("host", "container", "/run/tools/rpcs3ctl.py", ":99")
        with patch.object(remote, "command") as command:
            with self.assertRaisesRegex(ValueError, "not enabled"):
                remote.action(action)
            command.assert_not_called()

    def test_ctl_replay_preserves_airborne_second_press_and_continuous_movement(self):
        clock = 0.0
        states = []

        def sleep(seconds):
            nonlocal clock
            clock += seconds

        def state(**values):
            states.append((round(clock, 9), values))

        client = Mock()
        client.d1_pad_set.side_effect = state
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "lift.d1script"
            path.write_text(lift_jump_script(self.action()))
            with (
                patch("rpcs3ctl.PineClient", return_value=client),
                patch("rpcs3ctl.time.sleep", side_effect=sleep),
                contextlib.redirect_stdout(io.StringIO()),
            ):
                run_input_script(path)
        cross = 1 << D1_PAD_BUTTON_BITS["cross"]
        self.assertEqual(
            [(at, values["buttons"]) for at, values in states],
            [(0.0, cross), (0.12, 0), (0.24, cross), (0.36, 0)],
        )
        self.assertTrue(all(values["lx"] == 128 and values["ly"] == 0 for _, values in states))
        self.assertAlmostEqual(clock, 1.2)
        self.assertTrue(all(values["ttl_ms"] == 1700 for _, values in states))
        self.assertGreaterEqual(client.d1_pad_clear.call_count, 2)

    def test_one_remote_replay_and_durable_completed_or_failed_receipt(self):
        for failed in (False, True):
            with self.subTest(failed=failed), tempfile.TemporaryDirectory() as folder:
                remote = Remote(
                    "host",
                    "container",
                    "/run/tools/rpcs3ctl.py",
                    ":99",
                    allow_lift_jump=True,
                )
                failure = subprocess.CalledProcessError(1, ["replay"])
                result = failure if failed else Mock(stdout=b"pad script finished\n")
                log = Path(folder) / "inputs.jsonl"
                decision = {"actions": [self.action()]}
                with patch.object(remote, "command", side_effect=[result]) as command:
                    if failed:
                        with self.assertRaises(subprocess.CalledProcessError):
                            execute_action_batch(remote, decision, 0, log, 4)
                    else:
                        execute_action_batch(remote, decision, 0, log, 4)
                command.assert_called_once()
                argv = command.call_args.args[0]
                self.assertEqual(argv[:2], ["python3", "-c"])
                self.assertIn("sys.argv=[control,'script',str(path)]", argv[2])
                self.assertIn("finally: path.unlink(missing_ok=True)", argv[2])
                self.assertEqual(argv[3], remote.control)
                self.assertTrue(argv[4].startswith("/run/shots/lift-jump-"))
                self.assertEqual(argv[5], lift_jump_script(self.action()))
                receipt = json.loads(log.read_text())
                self.assertEqual(receipt["detail"]["preset"], "lift_jump")
                self.assertEqual(receipt["detail"]["script"], argv[5])
                self.assertEqual(
                    receipt["status"], "interrupted_or_failed" if failed else "completed"
                )
                self.assertEqual(
                    receipt["detail"]["status"], "unverified" if failed else "completed"
                )


class NavigationDeltaTests(unittest.TestCase):
    def test_wall_attempts_and_turns_are_observations_not_progress(self):
        pose = {"uuid": "same-game", "position": [1, 2, 3]}
        walk = {"kind": "stick", "control": "left", "x": 0, "y": -1, "seconds": 2}
        turn = {"kind": "face", "control": "right", "x": -1, "y": 0, "seconds": 4}
        feedback, stalled = navigation_delta(pose, pose, [walk], 0)
        self.assertTrue(feedback["low_displacement_after_movement"])
        self.assertEqual(stalled, 1)
        feedback, stalled = navigation_delta(pose, pose, [turn], stalled)
        self.assertFalse(feedback["low_displacement_after_movement"])
        self.assertEqual(stalled, 1)
        feedback, stalled = navigation_delta(pose, pose, [walk], stalled)
        self.assertEqual(stalled, 2)
        moved = dict(pose, position=[1, 5, 3])
        feedback, stalled = navigation_delta(pose, moved, [walk], stalled)
        self.assertEqual(feedback["delta_xyz"], [0, 3, 0])
        self.assertEqual(stalled, 0)

    def test_missing_or_changed_telemetry_does_not_carry_stalls(self):
        pose = {"uuid": "same-game", "position": [1, 2, 3]}
        for other in ({}, dict(pose, uuid="other"), dict(pose, position=[float("nan"), 0, 0])):
            self.assertEqual(navigation_delta(pose, other, [], 3), (None, 0))
        self.assertEqual(navigation_delta(None, pose, [], 3), (None, 0))


class SuperCameraTests(unittest.TestCase):
    def test_waits_for_real_super_animation(self):
        remote = Mock()
        remote.ctl.side_effect = [
            SimpleNamespace(stdout=json.dumps({"camera_mode": mode}).encode())
            for mode in (0, 0, 4)
        ]
        with patch("rpcs3_visual_drive.time.sleep"):
            settle_super_camera(remote, 4)
        self.assertEqual(remote.ctl.call_count, 3)

    def test_other_camera_does_not_get_grace(self):
        remote = Mock()
        remote.ctl.return_value.stdout = b'{"camera_mode":7}'
        with self.assertRaises(RuntimeError):
            settle_super_camera(remote, 4)

    def test_stuck_following_camera_expires(self):
        remote = Mock()
        remote.ctl.return_value.stdout = b'{"camera_mode":0}'
        with self.assertRaises(RuntimeError):
            settle_super_camera(remote, 4, timeout=0)


if __name__ == "__main__":
    unittest.main()
