"""Tests for mission route validation, replay guards, story sensor decoding, and bubble driving."""

import argparse
import copy
import json
import math
from pathlib import Path
import subprocess
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from analyze_story_sensors import first_sense_record, frames, sensor_records
from analyze_story_waypoints import waypoint_delta
from rpcs3_memory_drive import route_legs, wait_actor_after_arrival
from rpcs3_mission_route import (
    live_context,
    main,
    observed_trigger_signals,
    relocation_rejected_before_write,
    require_loaded_support,
    validate_route,
    wait_for_trigger_signal,
)
from rpcs3_visual_drive import Remote, decide, primary_activity_connection, validate
from verify_bubble_roundtrip import Bits, analyze, authority, read_activity_sessions

ROOT = Path(__file__).resolve().parents[2]
HARDWARE_CAPTURE = ROOT / "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"


class LoadedSupportTests(unittest.TestCase):
    def route(self):
        return {
            "version": 1,
            "mission": "Known upper floor",
            "selector_hex": "00",
            "game_uuid": "native-uuid",
            "hops": [
                {
                    "id": "upper-floor",
                    "position": [-414, -834, -188],
                    "angles": [0, 0],
                    "from_bubble": 88,
                    "to_bubble": 200,
                    "required_loaded_bubble": 200,
                    "prealign_view": True,
                    "expect_text": "",
                    "verify_bubble_only": True,
                }
            ],
        }

    def test_replay_mismatch_leaves_memory_writer_and_prealignment_untouched(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            route = root / "route.json"
            route.write_text(json.dumps(self.route()))
            output = root / "result"
            remote = Mock()
            argv = [
                "rpcs3_mission_route.py",
                "replay",
                str(route),
                "--container",
                "owned-trial",
                "--trace",
                str(root / "trace"),
                "--output-dir",
                str(output),
            ]
            with (
                patch("rpcs3_mission_route.Remote", return_value=remote),
                patch(
                    "rpcs3_mission_route.live_context",
                    return_value=(1, 88, {"uuid": "native-uuid"}),
                ),
                patch.object(sys, "argv", argv),
            ):
                self.assertEqual(main(), 1)
            self.assertTrue(remote.ctl.called)
            self.assertTrue(all(call.args[0] == "pad" for call in remote.ctl.call_args_list))
            remote.command.assert_not_called()
            remote.shot.assert_not_called()
            result = json.loads((output / "summary.json").read_text())
            self.assertIn("requires loaded bubble 200", result["error"])

    def test_requirement_is_separate_from_destination_expectation(self):
        hop = self.route()["hops"][0]
        hop["to_bubble"] = 88
        with self.assertRaisesRegex(RuntimeError, "current bubble is 88"):
            require_loaded_support(hop, 88)
        require_loaded_support(hop, 200)

    def test_metadata_requires_a_real_bubble_index(self):
        for value in (-1, 1024, True, "200", None):
            with self.subTest(value=value):
                route = self.route()
                route["hops"][0]["required_loaded_bubble"] = value
                with self.assertRaisesRegex(ValueError, "required_loaded_bubble"):
                    validate_route(route)

    def test_legacy_boundary_route_is_not_universally_prohibited(self):
        route = self.route()
        del route["hops"][0]["required_loaded_bubble"]
        validate_route(route)
        require_loaded_support(route["hops"][0], 88)


class RelocationRetryTests(unittest.TestCase):
    def test_retry_requires_a_known_guard_and_no_write_journal(self):
        remote = Mock()
        self.assertTrue(
            relocation_rejected_before_write(
                remote,
                "/run/shots/hop.json",
                "error: actor moved since the expected position was recorded",
            )
        )
        remote.command.assert_called_once_with(
            ["test", "!", "-e", "/run/shots/hop.json"], capture_output=True
        )

    def test_compaction_owner_guard_reacquires_only_before_a_write(self):
        remote = Mock()
        self.assertTrue(
            relocation_rejected_before_write(
                remote,
                "/run/shots/hop.json",
                "error: physics component belongs to another entity",
            )
        )
        remote.command.assert_called_once_with(
            ["test", "!", "-e", "/run/shots/hop.json"], capture_output=True
        )

    def test_existing_journal_or_failed_probe_prevents_retry(self):
        for error in (
            subprocess.CalledProcessError(1, "test"),
            subprocess.CalledProcessError(255, "ssh"),
            subprocess.TimeoutExpired("ssh", 45),
        ):
            with self.subTest(error=error):
                remote = Mock()
                remote.command.side_effect = error
                self.assertFalse(
                    relocation_rejected_before_write(
                        remote,
                        "/run/shots/hop.json",
                        "error: player posture must settle before relocating",
                    )
                )

    def test_postwrite_or_unknown_failures_are_never_retried(self):
        for error in (
            "error: relocation did not settle at the requested position",
            "error: camera did not settle at the requested orientation",
            "connection lost",
        ):
            remote = Mock()
            self.assertFalse(relocation_rejected_before_write(remote, "hop.json", error))
            remote.command.assert_not_called()


class TriggerWaitTests(unittest.TestCase):
    @patch("rpcs3_mission_route.time.sleep")
    @patch("rpcs3_mission_route.observed_trigger_signals")
    def test_delayed_report_is_verified_without_replaying_inputs(self, observed, sleep):
        observed.side_effect = [set(), {"scene:29:30"}]
        guard = Mock()
        self.assertEqual(
            wait_for_trigger_signal(None, 1, 100, "scene:29:30", guard),
            {"scene:29:30"},
        )
        self.assertEqual(guard.call_count, 2)
        sleep.assert_called_once_with(0.5)

    @patch("rpcs3_mission_route.time.monotonic", side_effect=[0, 16])
    @patch("rpcs3_mission_route.observed_trigger_signals", return_value=set())
    def test_missing_signal_still_fails(self, observed, clock):
        with self.assertRaisesRegex(RuntimeError, "expected trigger"):
            wait_for_trigger_signal(None, 1, 100, "scene:29:30", Mock())

    def test_disconnected_context_stops_wait(self):
        with self.assertRaisesRegex(RuntimeError, "disconnected"):
            wait_for_trigger_signal(
                None, 1, 100, "scene:29:30", Mock(side_effect=RuntimeError("disconnected"))
            )


class StoryRouteTests(unittest.TestCase):
    def test_sensor_payload_hash_distinguishes_nonbyte_aligned_representation(self):
        # Hand-framed S05: epoch 0x12, no owner update, sequence 0x01020304,
        # one 4c63792c:1:24 record, five payload bits 10110, then list end.
        # Those bits are b0 when MSB-aligned and 16 when right-aligned.
        body = bytes.fromhex("1200810182298c6f2580a006000000016c")
        legacy = sensor_records(body)["records"][0]
        record = sensor_records(body, include_payload=True)["records"][0]
        self.assertEqual(
            (record["key"], record["variant"], record["index"], record["bits"]),
            ("4c63792c", 1, 24, 5),
        )
        self.assertEqual(record["payload_hex"], "b0")
        self.assertEqual(
            record["payload_sha256"],
            "f4f97c88c409dcf3789b5b518da3f7d266c488066e97a606e38a150779880735",
        )
        self.assertEqual(
            record["sha256"],
            "7cb7c4547cf2653590d7a9ace60cc623d25148adfbc88a89aeb0ef88da7839ba",
        )
        self.assertEqual(
            legacy,
            {
                key: value
                for key, value in record.items()
                if key not in ("payload_hex", "payload_sha256")
            },
        )

    def test_sensor_payload_hash_agrees_for_byte_aligned_record(self):
        # Same independently framed header, with eight payload bits 10110110.
        body = bytes.fromhex("1200810182298c6f2580a006000000022d80")
        record = sensor_records(body, include_payload=True)["records"][0]
        self.assertEqual(record["bits"], 8)
        self.assertEqual(record["payload_hex"], "b6")
        self.assertEqual(record["sha256"], record["payload_sha256"])
        self.assertEqual(
            record["payload_sha256"],
            "ca41841c5c98e34f4a3ae83d9220940395301a9616f69d6672b04ea322f28eb0",
        )

    def test_devils_routes_and_view_policy(self):
        for name in ("devils_lair_approach", "devils_lair_refinery_combat"):
            route = json.loads(
                (ROOT / "tools/input_examples/routes" / f"{name}.json").read_text()
            )
            validate_route(route)
            route["hops"][0]["prealign_view"] = "yes"
            with self.assertRaisesRegex(ValueError, "prealign_view"):
                validate_route(route)
            route["hops"][0].update(prealign_view=True, preserve_view=True)
            with self.assertRaisesRegex(ValueError, "conflicts"):
                validate_route(route)

    def test_trigger_guard_is_scoped_to_current_launch_and_connection(self):
        fixture = json.loads(
            (ROOT / "captures/ps3/analysis/20260912-mission-reconciliation/trigger47.json")
            .read_text()
        )
        conn, row = fixture["connection"], fixture["frame"]
        with patch("rpcs3_mission_route.frames", return_value=[(conn, row)]):
            self.assertEqual(
                observed_trigger_signals(Path("unused"), conn, row["frame_ts"]),
                {"41d61614:29:47"},
            )
            self.assertEqual(observed_trigger_signals(Path("unused"), conn + 1, 0), set())
            self.assertEqual(
                observed_trigger_signals(Path("unused"), conn, row["frame_ts"] + 0.001),
                set(),
            )

    def test_trigger_envelope_opaque_word_does_not_change_the_native_body(self):
        fixture = json.loads(
            (ROOT / "captures/ps3/analysis/20260912-mission-reconciliation/trigger47.json")
            .read_text()
        )
        conn = fixture["connection"]
        for header in (0, 1, 2):
            with self.subTest(header=header):
                row = copy.deepcopy(fixture["frame"])
                payload = bytearray.fromhex(row["payload_hex"])
                payload[17:21] = header.to_bytes(4, "big")
                row["payload_hex"] = payload.hex()
                with patch("rpcs3_mission_route.frames", return_value=[(conn, row)]):
                    self.assertEqual(
                        observed_trigger_signals(Path("unused"), conn, 0),
                        {"41d61614:29:47"},
                    )
                    self.assertEqual(
                        observed_trigger_signals(Path("unused"), conn + 1, 0), set()
                    )
                    self.assertEqual(
                        observed_trigger_signals(
                            Path("unused"), conn, row["frame_ts"] + 0.001
                        ),
                        set(),
                    )
                payload[16] ^= 1
                row["payload_hex"] = payload.hex()
                with patch("rpcs3_mission_route.frames", return_value=[(conn, row)]):
                    self.assertEqual(observed_trigger_signals(Path("unused"), conn, 0), set())

    def test_primary_binding_survives_world_retirement_but_not_primary_failure(self):
        sessions = {
            1: {
                "events": [{"time": 101, "client": False, "kind": 5}],
                "transitions": [{"time": 102, "index": 48}],
                "last_client": 120,
            },
            2: {
                "events": [
                    {"time": 103, "client": False, "kind": 5},
                    {"time": 121, "client": True, "kind": 14},
                ],
                "transitions": [{"time": 104, "index": 48}],
                "last_client": 121,
            },
            3: {
                "events": [{"time": 110, "client": False, "kind": 5}],
                "transitions": [{"time": 111, "index": 48}],
                "last_client": 122,
            },
        }
        self.assertEqual(primary_activity_connection(sessions, 100), 1)
        remote = Mock()
        remote.ctl.side_effect = [
            SimpleNamespace(stdout='{"status":"running"}'),
            SimpleNamespace(stdout='{"uuid":"test"}'),
        ]
        with (
            patch("rpcs3_mission_route.latest_selection", return_value=("0801", 100)),
            patch("rpcs3_mission_route.read_activity_sessions", return_value=sessions),
            patch("rpcs3_mission_route.time.time", return_value=123),
        ):
            self.assertEqual(live_context(remote, Path("unused"), "0801")[:2], (1, 48))
        sessions[1]["last_client"] = 100
        remote.ctl.side_effect = [SimpleNamespace(stdout='{"status":"running"}')]
        with (
            patch("rpcs3_mission_route.latest_selection", return_value=("0801", 100)),
            patch("rpcs3_mission_route.read_activity_sessions", return_value=sessions),
            patch("rpcs3_mission_route.time.time", return_value=123),
        ):
            with self.assertRaisesRegex(RuntimeError, "traffic stalled"):
                live_context(remote, Path("unused"), "0801")

    def test_reconnected_primary_requires_same_admitted_service(self):
        def session(token, admitted, last):
            return {
                "admission_token": token,
                "admitted_at": admitted,
                "events": [{"time": admitted, "client": False, "kind": 5}],
                "transitions": [{"time": admitted + 1, "index": 16}],
                "last_client": last,
            }

        sessions = {
            1: session("primary", 101, 120),
            2: session("world-host", 105, 140),
            3: session("primary", 125, 140),
        }
        self.assertEqual(primary_activity_connection(sessions, 100), 3)
        sessions[1]["last_client"] = 130
        self.assertEqual(primary_activity_connection(sessions, 100), 1)
        sessions[1]["last_client"] = 120
        sessions[1]["events"].append({"time": 120, "client": True, "kind": 14})
        self.assertEqual(primary_activity_connection(sessions, 100), 1)

    def test_restoration_marker_and_ghost_reference(self):
        marker = ghost = None
        for conn, row in frames(HARDWARE_CAPTURE):
            payload = bytes.fromhex(row["payload_hex"])
            if (
                conn == 2
                and row["frame_order"] == 2286
                and row["id"] == 9
                and payload[9:13] == bytes.fromhex("00000005")
            ):
                for record in sensor_records(payload[17:], include_payload=True)["records"]:
                    if record["variant"] == 32:
                        marker = waypoint_delta(record)
                        bad = dict(record, bits=record["bits"] + 1)
                        with self.assertRaises(ValueError):
                            waypoint_delta(bad)
            if (
                conn == 3
                and row["frame_order"] == 2637
                and row["id"] == 8
                and payload[9:13] == bytes.fromhex("00000006")
            ):
                ghost = first_sense_record(payload[21:])
        self.assertEqual(marker["state"], 3)
        self.assertAlmostEqual(marker["points"][0]["position"][0], -83.9132538)
        self.assertAlmostEqual(marker["points"][0]["position"][1], -651.8060913)
        self.assertEqual(len(marker["points"]), 10)
        self.assertEqual((ghost["key"], ghost["variant"], ghost["index"]), ("d7f68da0", 4, 52))
        self.assertEqual(ghost["payload_start_bit"], 66)

    def test_capture_scene_framing_and_truncation(self):
        seen = {}
        for _, row in frames(HARDWARE_CAPTURE):
            if row["frame_order"] in (917, 1110, 1410):
                data = bytes.fromhex(row["payload_hex"])[17:]
                parsed = sensor_records(data)
                seen[row["frame_order"]] = len(parsed["records"])
                with self.assertRaises(ValueError):
                    sensor_records(data[:-1])
        self.assertEqual(seen, {917: 120, 1110: 115, 1410: 120})

    def test_replay_rejects_missing_evidence_and_unbounded_input(self):
        route = json.loads(
            (ROOT / "tools/input_examples/routes/tower_retrieve_ship.json").read_text()
        )
        self.assertEqual(len(validate_route(route)), 3)
        bad = copy.deepcopy(route)
        del bad["hops"][0]["verify_bubble_only"]
        with self.assertRaises(ValueError):
            validate_route(bad)
        bad = copy.deepcopy(route)
        bad["hops"][0]["actions"][0]["seconds"] = 600
        with self.assertRaises(ValueError):
            validate_route(bad)
        bad = copy.deepcopy(route)
        bad["hops"][1]["id"] = bad["hops"][0]["id"]
        with self.assertRaises(ValueError):
            validate_route(bad)

    def test_authored_ghost_hold_keeps_visual_limits(self):
        route = json.loads(
            (ROOT / "tools/input_examples/routes/restoration_ghost_transition.json").read_text()
        )
        self.assertEqual(len(validate_route(route)), 4)
        action = route["hops"][-1]["actions"][0]
        with self.assertRaises(ValueError):
            validate({"status": "continue", "actions": [action]})
        route["hops"][-1]["actions"][0]["seconds"] = 9
        with self.assertRaises(ValueError):
            validate_route(route)

    def test_wrong_activity_stops_before_any_emulator_control(self):
        remote = Mock()
        with patch("rpcs3_mission_route.latest_selection", return_value=("0801", 1)):
            with self.assertRaisesRegex(RuntimeError, "wrong mission"):
                live_context(remote, Path("unused"), "0802")
        remote.ctl.assert_not_called()


class BubbleDrivingTests(unittest.TestCase):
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
        remote = Remote("unused", "unused", "unused", ":99")
        transient = subprocess.CalledProcessError(
            1,
            ["memory", "actor"],
            stderr=b"error: transform does not match the following camera owner\n",
        )
        with (
            patch.object(
                remote,
                "ctl",
                side_effect=[transient, SimpleNamespace(stdout='{"position":[1,2,3]}')],
            ) as ctl,
            patch("rpcs3_memory_drive.time.sleep"),
        ):
            self.assertEqual(wait_actor_after_arrival(remote)["position"], [1, 2, 3])
            self.assertTrue(all(call.args == ("memory", "actor") for call in ctl.call_args_list))
        unknown = subprocess.CalledProcessError(1, ["memory", "actor"], stderr=b"unknown failure")
        with (
            patch.object(remote, "ctl", side_effect=unknown),
            self.assertRaises(subprocess.CalledProcessError),
        ):
            wait_actor_after_arrival(remote)
        with (
            patch.object(remote, "ctl", side_effect=transient),
            self.assertRaises(subprocess.CalledProcessError),
        ):
            wait_actor_after_arrival(remote, timeout=0)

    def test_north_route_requires_closed_roundtrip(self):
        route = json.loads(
            (ROOT / "tools/input_examples/routes/tower_north_eva_boundary.json").read_text()
        )
        self.assertEqual([(leg["from"], leg["to"]) for leg in route_legs(route)], [(24, 0), (0, 24)])
        route["legs"][1]["from"] = 16
        with self.assertRaises(ValueError):
            route_legs(route)

    def test_heading_levels_vertical_view_with_bounded_pad_input(self):
        remote = Remote("unused", "unused", "unused", ":99")
        views = iter([[0, 0, 1], [1, 0, 0]])
        calls = []

        def ctl(*args):
            calls.append(args)
            if args == ("memory", "pose"):
                return SimpleNamespace(
                    stdout=json.dumps({"camera_mode": 4, "forward": next(views)})
                )
            return SimpleNamespace(stdout="")

        with patch.object(remote, "ctl", side_effect=ctl):
            result = remote.action({"kind": "face", "control": "right", "x": 1, "y": 0, "seconds": 4})
        self.assertTrue(result["reached"])
        self.assertEqual(result["pulses"][0]["reason"], "level_vertical_view")
        self.assertLessEqual(result["pulses"][0]["seconds"], 0.15)
        self.assertEqual(result["pulses"][0]["y"], 1)
        self.assertEqual(calls[-1], ("pad", "clear"))

    def test_super_uses_both_triggers_including_while_moving(self):
        remote = Remote("unused", "unused", "unused", ":99")
        action = {"kind": "press", "control": "super", "x": 0, "y": 0, "seconds": 0.5}
        validate({"status": "continue", "actions": [action]})
        calls = []
        with patch.object(remote, "ctl", side_effect=lambda *a: calls.append(a)):
            remote.action(action)
        self.assertEqual(calls[-1], ("pad", "press", "l2", "r2", "--duration", 0.5))

        calls.clear()
        action["y"] = -1
        with (
            patch.object(remote, "ctl", side_effect=lambda *a: calls.append(a)),
            patch("rpcs3_visual_drive.time.sleep"),
        ):
            remote.action(action)
        self.assertEqual(calls[0][:4], ("pad", "set", "--buttons", "l2,r2"))
        self.assertEqual(calls[0][calls[0].index("--l2") + 1], 255)
        self.assertEqual(calls[0][calls[0].index("--r2") + 1], 255)
        self.assertEqual(calls[-1], ("pad", "clear"))

    def test_tiny_negative_camera_angle_survives_cli(self):
        remote = Remote("unused", "unused", "unused", ":99")
        with patch.object(remote, "command") as command:
            remote.ctl("memory", "actor", "--expect-angles", 3.14, -8.4e-5)
        argv = command.call_args.args[0]
        parser = argparse.ArgumentParser()
        parser.add_argument("--expect-angles", nargs=2, type=float)
        parsed = parser.parse_args(argv[4:])
        self.assertAlmostEqual(parsed.expect_angles[1], -8.4e-5)

    def test_initial_host_identity_retains_embedded_peer_report(self):
        fixture = json.loads(
            (ROOT / "captures/rpcs3/analysis/20260911-collection/shore-host-initial-state.json")
            .read_text()
        )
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
        action = {
            "kind": "face",
            "control": "right",
            "x": math.cos(2.8),
            "y": math.sin(2.8),
            "seconds": 4,
        }
        with self.assertRaises(ValueError):
            validate({"status": "continue", "actions": [action]})
        validate({"status": "continue", "actions": [action]}, allow_face=True)
        angles = iter([-2.8, 3.0, 2.8])
        calls = []

        def ctl(*args):
            calls.append(args)
            if args == ("memory", "pose"):
                angle = next(angles)
                return SimpleNamespace(
                    stdout=json.dumps(
                        {"camera_mode": 4, "forward": [math.cos(angle), math.sin(angle), 0]}
                    )
                )
            return SimpleNamespace(stdout="")

        remote = Remote("unused", "unused", "unused", ":99")
        with patch.object(remote, "ctl", side_effect=ctl):
            result = remote.action(action)
        self.assertTrue(result["reached"])
        self.assertEqual([pulse["x"] for pulse in result["pulses"]], [1, 1])
        self.assertTrue(all(pulse["seconds"] <= 0.3 for pulse in result["pulses"]))
        self.assertEqual(calls[-1], ("pad", "clear"))

        calls.clear()
        with patch.object(
            remote,
            "ctl",
            side_effect=lambda *a: calls.append(a) or SimpleNamespace(stdout='{"camera_mode":1}'),
        ):
            with self.assertRaises(RuntimeError):
                remote.action(action)
        self.assertEqual(calls[-1], ("pad", "clear"))

    def test_moving_jump_releases_pad_even_when_wait_interrupted(self):
        remote = Remote("unused", "unused", "unused", ":99")
        action = {"kind": "press", "control": "cross", "x": 0, "y": -1, "seconds": 1}
        validate({"status": "continue", "actions": [action]})
        calls = []
        with (
            patch.object(remote, "ctl", side_effect=lambda *a: calls.append(a)),
            patch("rpcs3_visual_drive.time.sleep", side_effect=KeyboardInterrupt),
        ):
            with self.assertRaises(KeyboardInterrupt):
                remote.action(action)
        self.assertEqual(calls[0][:4], ("pad", "set", "--buttons", "cross"))
        self.assertEqual(calls[0][calls[0].index("--ly") + 1], 0)
        self.assertEqual(calls[0][calls[0].index("--ttl-ms") + 1], 1500)
        self.assertEqual(calls[-1], ("pad", "clear"))

    def test_rejects_unbounded_or_unrelated_actions(self):
        valid = {
            "status": "continue",
            "actions": [{"kind": "stick", "control": "left", "x": 0, "y": -1, "seconds": 1}],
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
            candidate = copy.deepcopy(valid)
            candidate["actions"][0][field] = value
            with self.subTest(field=field, value=value), self.assertRaises(ValueError):
                validate(candidate)

    def test_codex_resumes_exact_thread_in_fast_mode(self):
        args = SimpleNamespace(
            model="gpt-5.6-luna",
            decision_timeout=10,
            reasoning_effort="medium",
            reference_images=[Path("reference.png")],
        )
        commands = []

        def fake_popen(cmd, **kwargs):
            commands.append(cmd)
            kwargs["stdout"].write(
                json.dumps({"type": "thread.started", "thread_id": "driver-thread"}) + "\n"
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
        result = analyze(HARDWARE_CAPTURE)
        self.assertTrue(result["passed"])
        with tempfile.TemporaryDirectory() as tmp:
            cut = Path(tmp) / "cut.jsonl"
            with HARDWARE_CAPTURE.open() as source, cut.open("w") as out:
                for line in source:
                    row = json.loads(line)
                    if row.get("frame_ts", 0) < 1781652399:
                        out.write(line)
            self.assertFalse(analyze(cut)["passed"])

    def test_live_guard_history_preserves_scene_and_departure_boundaries(self):
        prefix, departure = [], None
        for line in HARDWARE_CAPTURE.read_text().splitlines(keepends=True):
            row = json.loads(line)
            if row.get("frame_order") == 1782:
                departure = line
                break
            prefix.append(line)
        self.assertIsNotNone(departure)
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "live.jsonl"
            path.write_text("".join(prefix) + departure[: len(departure) // 2])
            session = read_activity_sessions(path, decode_sensor_state=False)[1]
            self.assertEqual(
                [(item["index"], item["frame"]) for item in session["transitions"]],
                [(24, 916), (16, 1102), (24, 1405)],
            )
            self.assertEqual(
                [
                    (event["kind"], event["epoch"])
                    for event in session["events"]
                    if not event["client"] and event["kind"] in (23, 24)
                ],
                [(23, 1), (24, 2), (23, 3), (24, 4)],
            )
            self.assertFalse(
                any(event["client"] and event["kind"] == 14 for event in session["events"])
            )
            before = session["last_client"]
            path.write_text("".join(prefix) + departure)
            session = read_activity_sessions(path, decode_sensor_state=False)[1]
            self.assertEqual(
                [
                    event["frame"]
                    for event in session["events"]
                    if event["client"] and event["kind"] == 14
                ],
                [1782],
            )
            self.assertGreater(session["last_client"], before)
            self.assertEqual(session["last_client"], 1781652481.455106)

    def test_missing_sensor_reacquisition_cannot_pass(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "without-maps.jsonl"
            with HARDWARE_CAPTURE.open() as source, path.open("w") as out:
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
