"""Replay the real caller main with external guest/process I/O replaced.

Native shape and mixed command stdout come from retained successful tools.
Timing, Shield events and receipts are deterministic test fixtures, not gameplay
evidence. The real orchestration, serialization, hashes and cleanup execute.
"""
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import run_toggle017 as caller
from test_caller010 import actor

FIXTURES = Path(__file__).with_name("fixtures")


class Child:
    def __init__(self, on_wait=None):
        self.returncode = None
        self.on_wait = on_wait

    def poll(self):
        return self.returncode

    def wait(self, timeout=None):
        if self.on_wait is not None:
            self.on_wait()
        self.returncode = 0
        return 0


class Replay:
    def __init__(self, root, mode):
        self.root, self.mode = root, mode
        self.now = 1000.0
        self.template = json.loads((FIXTURES / "native-qualified007.json").read_text())
        self.stdout = (FIXTURES / "weapon-preparation007.stdout.txt").read_text()
        self.enabled = True
        self.committed = actor()
        self.native_path = None
        self.reader = None
        self.freeze_native = False
        self.requests = []
        self.commands = []
        self.environment = dict(DISPLAY=":99", XDG_CONFIG_HOME="/run/client",
                                RPCS3_BIN="/run/bin/rpcn34/rpcs3",
                                RPCS3_RUNTIME_LOG="/run/client/rpcs3/RPCS3.log")
        (root / "runtime-environment001.json").write_text(json.dumps(self.environment))
        (root / "probe").mkdir()
        proof = dict(pid=1176, start_ticks=1115619347, guardian=1392214017,
                     binary_sha256="binary", source_digest="source",
                     server_container="owned-server", assistance_child="/run/vitality-child.json",
                     ammo_child="/run/ammo-child.json", vitality_receipt="/run/original-vitality.json")
        (root / "proof.json").write_text(json.dumps(proof))
        baseline = self.row(0)
        (root / "sensitive.jsonl").write_text(json.dumps(baseline) + "\n")
        qualification = dict(visible_stun_observed=True, identity=caller.Trial.native_identity(baseline),
                             native_samples="sensitive.jsonl", source_contract=caller.Trial.source_identity(baseline),
                             binary_sha256="binary", source_digest="source",
                             native_samples_sha256=hashlib.sha256((root / "sensitive.jsonl").read_bytes()).hexdigest())
        if mode == "wrong_source":
            qualification["source_contract"]["interface_reference"] = 123
        (root / "qualification.json").write_text(json.dumps(qualification))
        if mode.startswith("prequalified"):
            native = self.row(1)
            preflight = dict(proof={key: proof[key] for key in
                                   ("pid", "start_ticks", "guardian", "binary_sha256", "source_digest")},
                             native=native, clock_ratio=30, clock_bounds=dict(lower_hz=30, upper_hz=30), ready_time=self.now,
                             ready_pools=deepcopy(native["pools"]))
            (root / "preflight.json").write_text(json.dumps(preflight))
        if mode == "fresh_lifetime":
            self.template = json.loads((FIXTURES / "native-qualified003.json").read_text())
        self.original_replace = caller.os.replace

    def row(self, shield=1):
        row = deepcopy(self.template)
        row["time"] = self.now
        row["sample_started_unix"] = self.now - .02
        row["native_clock"]["tick"] = round(self.now * 30)
        row["native_clock"]["read_interval_unix"] = [self.now - .03, self.now - .02]
        row["pools"]["fractions"][0] = row["pools"]["fractions"][5] = 1
        row["pools"]["fractions"][1] = row["pools"]["fractions"][6] = shield
        toggle = row["toggle"]
        toggle["named_input_present"] = toggle["interface_row41_selected"] = self.enabled
        toggle["retained_names"] = [0x1702F77D] if self.enabled else []
        toggle["retained_raw"][0] = int(self.enabled)
        toggle["mask_hex"] = "0000020000000000" if self.enabled else "0000000000000000"
        toggle["mask_words"] = [512, 0] if self.enabled else [0, 0]
        return row

    def advance(self, seconds, shield=1):
        self.now += seconds
        if self.native_path is not None and self.reader.poll() is None:
            with self.native_path.open("a") as stream:
                stream.write(json.dumps(self.row(shield)) + "\n")

    def guest_path(self, value):
        return self.root / value.removeprefix("/run/")

    def guest_arguments(self, command):
        if command[:2] != ["docker", "exec"]:
            raise AssertionError(command)
        for key, value in self.environment.items():
            self.assert_environment(command, key + "=" + value)
        index = command.index("owned-client")
        return command[index + 1:]

    @staticmethod
    def assert_environment(command, value):
        index = command.index(value)
        if command[index - 1] != "-e":
            raise AssertionError("shared environment missing")

    def popen(self, command, **kwargs):
        arguments = self.guest_arguments(command)
        metadata = next(value for value in arguments if value.startswith("/run/evidence/") and value.endswith(".json"))
        if metadata.endswith("recorder.json") and self.mode == "recorder_failure":
            raise FileNotFoundError("recorder executable absent")
        path = self.guest_path(metadata)
        path.write_text(json.dumps(dict(pid=123, start_ticks="456", argv=arguments)))
        child = Child()
        if metadata.endswith("reader.json"):
            self.reader = child
            if self.mode == "late_zero":
                child.on_wait = lambda: self.advance(.05, 0)
            output = arguments[arguments.index("--output") + 1]
            self.native_path = self.guest_path(output)
            self.advance(0)
        return child

    def run(self, command, **kwargs):
        self.commands.append(command)
        if command[:2] == ["docker", "stop"]:
            if command[-1] not in ("owned-client", "owned-server"):
                raise AssertionError("foreign container")
            return SimpleNamespace(returncode=0, stdout="stopped\n", stderr="")
        arguments = self.guest_arguments(command)
        if "prepare" in arguments:
            self.advance(4)
            if not self.enabled and self.mode in ("known_failure", "cleanup_lag"):
                raise subprocess.CalledProcessError(1, command, stderr="known tool failure")
            return SimpleNamespace(returncode=0, stdout=self.stdout, stderr="")
        if "/run/local-tools/aim_fire009.py" in arguments:
            if self.mode in ("lane_timeout", "prequalified_lane_timeout"):
                self.advance(12)
                raise subprocess.CalledProcessError(1, command, stderr="qualified firing lane not observed within bound")
            camera = self.guest_path(arguments[arguments.index("--output") + 1])
            camera.write_text(json.dumps(dict(status="controller", time=self.now)) + "\n")
            dose = self.guest_path(arguments[arguments.index("--dose-output") + 1])
            clock = [self.template["native_clock"][key] for key in
                     ("pointer", "hz", "seconds_per_tick_word")]
            report = {name: dict(rounds=rounds, ticks=ticks, pacing_hz=19.54, clock_identity=clock)
                      for name, rounds, ticks in (("heavy",33,170),("primary",34,120))}
            if self.mode == "B_dose_drift" and not self.enabled:
                report["primary"]["rounds"] += 3
            dose.write_text(json.dumps(report))
            if not self.enabled and self.mode == "source_loss":
                self.reader.returncode = 1
            else:
                self.advance(3)
                self.advance(7, 1 if self.mode in ("late_zero", "A_no_zero", "A_no_zero_restore_failure") else 0)
                self.advance(3)
            return SimpleNamespace(returncode=0, stdout="ordinary controller output\n", stderr="")
        if "screenshot" in arguments:
            destination = next(value for value in arguments if value.endswith(".png"))
            self.guest_path(destination).write_bytes(b"synthetic screenshot I/O fixture")
            self.advance(.1)
            return SimpleNamespace(returncode=0, stdout="saved screenshot\n", stderr="")
        if arguments[:2] == ["python3", "-c"]:
            if "assert s==x['start_ticks'] and a==x['argv']" not in arguments[2]:
                raise AssertionError("owned-child stop lost its identity guard")
            return SimpleNamespace(returncode=0, stdout="exact owned child stopped\n", stderr="")
        if "/run/tools/rpcs3_vitality_assist.py" in arguments and self.mode == "A_no_zero_restore_failure":
            return SimpleNamespace(returncode=1, stdout="", stderr="restoration ownership guard refused")
        if "/run/tools/rpcs3_vitality_assist.py" in arguments or "pad" in arguments or arguments[-1] == "stop":
            return SimpleNamespace(returncode=0, stdout="tool output\n", stderr="")
        raise AssertionError(arguments)

    def replace(self, source, destination):
        self.original_replace(source, destination)
        blob = destination.read_bytes()
        request = json.loads(blob)
        self.requests.append(request)
        admission = dict(session_id="same-session", catalog="crotas-end", activity=15,
                         selection="fixture-selection", generation=1, occurrence=1, epoch=2,
                         current=dict(Index=32), character_key="2000000021f35ec8")
        status = "observed"
        result = dict(admission)
        if request["action"] == "capture":
            result["baseline"] = deepcopy(self.committed)
        elif request["action"] in ("publish", "restore"):
            enabled = request["action"] == "restore"
            self.committed = actor(enabled, request["parameters"]["expected_revision"] + 1)
            if not (enabled and self.mode == "cleanup_lag"):
                self.enabled = enabled
            self.advance(.05)
            result["committed"] = deepcopy(self.committed)
            status = "publication_error_state_may_be_uncertain" if self.mode == "uncertain" and not enabled else "written"
        receipt = dict(case_id=request["case_id"], request_sha256=hashlib.sha256(blob).hexdigest(),
                       binary_sha256="binary", source_digest="source", status=status, result=result)
        with (self.root / "probe/receipts.jsonl").open("a") as stream:
            stream.write(json.dumps(dict(receipt, status="planned")) + "\n")
            stream.write(json.dumps(receipt) + "\n")


class WholeCallerCases(unittest.TestCase):
    def replay(self, mode, expected_exception=None, stage="compare"):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        replay = Replay(root, mode)
        arguments = ["caller", "--root", str(root), "--container", "owned-client", "--proof", str(root / "proof.json"),
                     "--stage", stage, "--qualification", str(root / "qualification.json")]
        if mode.startswith("prequalified"):
            arguments += ["--preflight", str(root / "preflight.json")]
        with patch.object(sys, "argv", arguments), patch.object(caller.time, "time", lambda: replay.now), \
                patch.object(caller.time, "monotonic", lambda: replay.now), \
                patch.object(caller.time, "sleep", replay.advance), \
                patch.object(caller.subprocess, "Popen", replay.popen), \
                patch.object(caller.subprocess, "run", replay.run), \
                patch.object(caller.os, "replace", replay.replace):
            if expected_exception is None:
                caller.main()
            else:
                with self.assertRaises(expected_exception):
                    caller.main()
        events = [json.loads(line) for line in (root / ("evidence/toggle-" + stage + "010/events.jsonl")).read_text().splitlines()]
        preserved = stage == "compare" and mode in ("wrong_source", "recorder_failure", "A_no_zero", "lane_timeout", "prequalified_lane_timeout")
        self.assertEqual(any(event["kind"] == "owned_native_stop" for event in events), stage == "compare" and not preserved)
        self.assertEqual([command[-1] for command in replay.commands if command[:2] == ["docker", "stop"]],
                         ["owned-client", "owned-server"] if stage == "compare" and not preserved else [])
        self.assertEqual(events[-1]["kind"], "trial_closed")
        self.assertEqual(events[-1]["elapsed_bound_overrun"], 0)
        return replay, events

    def test_B_dose_drift_runs_single_immediate_guarded_restore(self):
        replay, events = self.replay("B_dose_drift", RuntimeError)
        self.assertEqual([r["action"] for r in replay.requests], ["inspect", "capture", "publish", "restore"])
        self.assertTrue(any(e["kind"] == "guarded_cleanup_written" for e in events))

    def test_unique_run_ids_ignore_prior_receipts_and_capture_names(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        replay = Replay(root, "success")
        proof = json.loads((root / "proof.json").read_text())
        with patch.object(caller.os, "replace", replay.replace):
            for run_id in ("first", "second"):
                trial = caller.Trial(root, "owned-client", proof, "compare", run_id=run_id)
                self.assertEqual(trial.request("inspect", "inspect")["session_id"], "same-session")
        self.assertEqual(len({request["case_id"] for request in replay.requests}), 2)
        self.assertEqual(len({request["baseline_id"] for request in replay.requests}), 2)

    def test_lane_timeout_before_fire_cannot_publish_B(self):
        replay, events = self.replay("lane_timeout", subprocess.CalledProcessError)
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture"])
        self.assertTrue(any(event["kind"] == "healthy_owned_native_preserved" for event in events))

    def test_prequalified_A_has_no_redundant_clock_or_weapon_setup(self):
        replay, events = self.replay("prequalified_success")
        first_fire = next(i for i, command in enumerate(replay.commands) if "/run/local-tools/aim_fire009.py" in command)
        self.assertFalse(any("prepare" in command for command in replay.commands[:first_fire]))
        args = replay.guest_arguments(replay.commands[first_fire])
        self.assertEqual(args[args.index("--wait-seconds") + 1], "0")
        controller = next(event for event in events if event["kind"] == "qualified_preflight_handoff")
        self.assertEqual(controller["unix"], controller["ready_time"])
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture", "publish", "restore"])

    def test_prequalified_zero_field_refusal_retains_bounded_combat_assistance(self):
        replay, events = self.replay("prequalified_lane_timeout", subprocess.CalledProcessError)
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture"])
        self.assertFalse(any(event["kind"] in ("vitality_restore", "owned_assistance_stop") for event in events))
        kept = next(event for event in events if event["kind"] == "healthy_owned_native_preserved")
        self.assertTrue(kept["bounded_player_assists_retained"])

    def test_zero_field_preservation_is_denied_when_assist_restore_refuses(self):
        replay, events = self.replay("A_no_zero_restore_failure", RuntimeError)
        self.assertFalse(any(event["kind"] == "healthy_owned_native_preserved" for event in events))
        self.assertEqual(sum(event["kind"] == "vitality_restore" for event in events), 1)
        self.assertTrue(any(event["kind"] == "vitality_restore" and event["returncode"] == 1 for event in events))

    def test_zero_field_A_failure_preserves_only_freshly_qualified_owned_client(self):
        replay, events = self.replay("A_no_zero", RuntimeError)
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture"])
        self.assertTrue(any(event["kind"] == "healthy_owned_native_preserved" for event in events))
        self.assertTrue(any(event["kind"] == "vitality_restore" and event["returncode"] == 0 for event in events))

    def test_late_final_zero_is_included_after_owned_reader_drain(self):
        replay, events = self.replay("late_zero", stage="baseline")
        provisional = next(event for event in events if event["kind"] == "provisional_baseline_numeric_result")
        final = next(event for event in events if event["kind"] == "sensitive_baseline_numeric_result")
        self.assertFalse(provisional["shield_zero"])
        self.assertTrue(final["shield_zero"])
        self.assertTrue(final["reader_drained"])
        self.assertEqual(replay.requests, [])

    def test_approved_source_recipe_allows_fresh_lifetime_only_after_current_A_zero(self):
        replay, events = self.replay("fresh_lifetime")
        self.assertTrue(any(event["kind"] == "comparison_completed" for event in events))
        first_zero = next(index for index, event in enumerate(events)
                          if event["kind"] == "ordinary_fire_finished" and event["label"] == "A-true")
        first_write = next(index for index, event in enumerate(events)
                           if event["kind"] == "request_published" and event["action"] == "publish")
        self.assertTrue(events[first_zero]["shield_zero"])
        self.assertLess(first_zero, first_write)

    def test_foreign_source_recipe_refuses_before_any_private_request(self):
        replay, events = self.replay("wrong_source", RuntimeError)
        self.assertEqual(replay.requests, [])

    def test_recorder_start_failure_stops_started_reader_and_publishes_nothing(self):
        replay, events = self.replay("recorder_failure", FileNotFoundError)
        self.assertEqual(replay.requests, [])
        self.assertTrue(any(event["kind"] == "owned_child_stop" and event["name"] == "reader" for event in events))

    def test_successful_main_roundtrip_uses_real_mixed_stdout_and_complete_native_rows(self):
        replay, events = self.replay("success")
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture", "publish", "restore"])
        self.assertTrue(any(event["kind"] == "comparison_completed" for event in events))
        outputs = [event["stdout"] for event in events if event["kind"] == "ordinary_weapon_preparation"]
        self.assertEqual(outputs, [replay.stdout] * 3)

    def test_known_tool_failure_after_B_has_one_immediate_guarded_restore(self):
        replay, events = self.replay("known_failure", subprocess.CalledProcessError)
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture", "publish", "restore"])
        self.assertTrue(replay.requests[-1]["case_id"].endswith("failure-restore"))
        self.assertTrue(any(event["kind"] == "guarded_cleanup_written" for event in events))

    def test_uncertain_write_never_retries_or_publishes_cleanup(self):
        replay, events = self.replay("uncertain", caller.UncertainPublication)
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture", "publish"])
        self.assertFalse(any(event["kind"] == "guarded_cleanup_written" for event in events))

    def test_source_loss_after_B_prevents_any_further_field_publication(self):
        replay, events = self.replay("source_loss", caller.NativeGuardFailure)
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture", "publish"])
        self.assertFalse(any(event["kind"] == "guarded_cleanup_written" for event in events))

    def test_cleanup_native_timeout_never_publishes_a_second_restore(self):
        replay, events = self.replay("cleanup_lag", caller.KnownActionFailure)
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture", "publish", "restore"])
        self.assertFalse(any(event["kind"] == "comparison_completed" for event in events))


if __name__ == "__main__":
    unittest.main()
