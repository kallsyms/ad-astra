"""Offline caller regression using the installed CLI and retained admission row.

Guest/process boundaries are fixtures. The production memory actor parser and
prewrite code execute; this does not qualify native identity or physics guards.
"""
import argparse
import copy
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import struct
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

HERE = Path(__file__).parent
sys.path.insert(0, "/run/tools")


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, HERE / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


runtime = load("timer_runtime_test", "object-timer-runtime014.py")
runtime.configure()
import rpcs3ctl
import rpcs3_memory as memory
import rpcs3_assist_probe
import rpcs3_transition_state

ROOT = Path("/run/evidence/object-timer006")
ADMISSION = ROOT / "native/admission-liveness.json"


class RuntimeCallerTests(unittest.TestCase):
    def rejected_inspection(self):
        return dict(classification=runtime.RESTORED_INSPECT, preserve_healthy_owned_native=True,
                    timer_mutations=0, issued_private_actions=["inspect"],
                    inspection_rejection=dict(validated_identity=True, receipt=dict(
                        case_id="ENV-OBJECT-TIMER015-inspect", status="rejected", result=None,
                        binary_sha256=runtime.BINARY, source_digest=runtime.SOURCE, request_sha256="a" * 64,
                        request=dict(case_id="ENV-OBJECT-TIMER015-inspect", action="inspect",
                                     domain="object_timer_enabled", expected_session_id=""))),
                    hop=dict(status="applied", write_call_returned=True), vitality_restored=True,
                    assist_stopped=True, recorder_stopped=True,
                    owned_native=dict(process=[56, 494440370], guardian=123,
                                      player_identity={}, pose=[1., 2., 3.], angles=[0., 0.]))

    def test_only_validated_rejected_inspect_and_restored_setup_may_preserve_world(self):
        good = self.rejected_inspection()
        self.assertTrue(runtime.preservation_candidate(good))
        for key, value in (("classification", "unknown"), ("timer_mutations", 1),
                           ("issued_private_actions", ["inspect", "capture_original"]),
                           ("hop", {"status": "planned", "write_call_returned": False}),
                           ("vitality_restored", False), ("assist_stopped", False), ("recorder_stopped", False)):
            bad = copy.deepcopy(good)
            bad[key] = value
            with self.subTest(key=key):
                self.assertFalse(runtime.preservation_candidate(bad))
        for key, value in (("status", "publication_error_state_may_be_uncertain"),
                           ("binary_sha256", "foreign"), ("source_digest", "foreign"),
                           ("request_sha256", None), ("result", {})):
            bad = copy.deepcopy(good)
            bad["inspection_rejection"]["receipt"][key] = value
            with self.subTest(receipt_key=key):
                self.assertFalse(runtime.preservation_candidate(bad))

    def world_fixture(self):
        reader = load("preserve_reader_test", "object-timer-reader010.py")
        old = load("preserve_memory_fixture", "object-timer-reader009-test.py")
        old.m = reader
        client, _, owner, _, dependencies, _ = old.fixture()
        living = reader.living(client, owner, player_snapshot=dependencies["player_snapshot"],
                               cache_snapshot=dependencies["cache_snapshot"])
        expected = dict(process=[12, 345], guardian=owner,
                        player_identity={key: living[key] for key in reader.PLAYER_KEYS},
                        pose=[1., 2., 3.], angles=[0., 0.])
        return reader, client, dependencies, expected

    def test_world_preservation_requires_same_body_current_pose_and_native_progress(self):
        reader, client, dependencies, expected = self.world_fixture()
        def advance(seconds):
            client.set(0x3003000C, client.read("read32", 0x3003000C) + 1)

        with patch.object(runtime, "owned_native", return_value=dict(process=expected["process"], uuid=runtime.UUID)), \
                patch.object(runtime.time, "sleep", side_effect=advance):
            result = runtime._owned_world(expected, reader=reader, client=client,
                player_snapshot=dependencies["player_snapshot"], cache_snapshot=dependencies["cache_snapshot"], raw={})
            self.assertEqual(result["native_tick_delta"], 1)
            self.assertEqual(result["guardian"], expected["guardian"])
        for changed in ("body", "current", "pose", "late_body"):
            reader, client, dependencies, expected = self.world_fixture()
            if changed == "body":
                client.set(0x61000644, 987)
            elif changed == "current":
                client.set(0x30040090, 24)
            elif changed == "pose":
                expected["pose"] = [9., 2., 3.]
            else:
                clock_header_reads = 0

                def replace_body_after_clock(kind, address):
                    nonlocal clock_header_reads
                    if (kind, address) == ("read32", 0x30030004):
                        clock_header_reads += 1
                        if clock_header_reads == 2:
                            client.set(0x61000644, 987)

                client.hook = replace_body_after_clock
            with self.subTest(changed=changed), \
                    patch.object(runtime, "owned_native", return_value=dict(process=expected["process"], uuid=runtime.UUID)):
                with self.assertRaises(RuntimeError):
                    runtime._owned_world(expected, reader=reader, client=client,
                        player_snapshot=dependencies["player_snapshot"], cache_snapshot=dependencies["cache_snapshot"], raw={})

    def test_stalled_or_replaced_native_never_qualifies_world_preservation(self):
        reader, client, dependencies, expected = self.world_fixture()
        times = iter([0., 0., 2.1])
        with patch.object(runtime, "owned_native", return_value=dict(process=expected["process"], uuid=runtime.UUID)), \
                patch.object(runtime.time, "monotonic", side_effect=lambda: next(times)), \
                patch.object(runtime.time, "sleep"):
            with self.assertRaisesRegex(RuntimeError, "within2s"):
                runtime._owned_world(expected, reader=reader, client=client,
                    player_snapshot=dependencies["player_snapshot"], cache_snapshot=dependencies["cache_snapshot"], raw={})
        with patch.object(runtime, "owned_native", side_effect=RuntimeError("owned native process changed")):
            with self.assertRaisesRegex(RuntimeError, "process changed"):
                runtime._owned_world(expected, reader=reader, client=client,
                    player_snapshot=dependencies["player_snapshot"], cache_snapshot=dependencies["cache_snapshot"], raw={})

    def test_children_and_docker_commands_share_the_same_environment(self):
        expected = json.loads((HERE / "object-timer-runtime-environment011.json").read_text())
        argv = runtime.docker_environment()
        self.assertEqual(dict(item.split("=", 1) for item in argv[1::2]), expected)
        child = [sys.executable, "-c", "import json,os,sys;sys.path.insert(0,'/run/tools');"
                 "import rpcs3ctl,rpcs3_assist_probe,rpcs3_vitality_assist;"
                 "print(json.dumps(dict(log=str(rpcs3ctl.rpcs3_runtime_log_path()),"
                 "values={k:os.environ[k] for k in " + repr(list(expected)) + "})))"]
        for environment in (None, runtime.environment()):
            result = subprocess.run(child, env=environment, check=True, capture_output=True, text=True)
            values = json.loads(result.stdout)
            self.assertEqual(values["values"], expected)
            self.assertEqual(values["log"], expected["RPCS3_RUNTIME_LOG"])

    def test_output_canaries_check_every_real_directory_as_effective_user(self):
        proof = runtime.check_outputs(ROOT, require_log=True)
        self.assertEqual(proof["effective_uid"], os.geteuid())
        self.assertEqual(len(proof["output_directories"]), 6)
        self.assertTrue(Path(proof["runtime_log"]).is_file())

    def test_missing_directory_is_classified_and_foreign_canary_is_preserved(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            with self.assertRaises(runtime.SetupPrerequisiteMissing):
                runtime.check_outputs(root, require_log=False)
            for name in ("setup", "client", "server", "native015", "display"):
                (root / name).mkdir()
            canary = root / "setup/.timer-runtime013-write-canary"
            canary.write_text("preexisting")
            with self.assertRaises(runtime.SetupPrerequisiteMissing):
                runtime.check_outputs(root, require_log=False)
            self.assertEqual(canary.read_text(), "preexisting")

    def test_only_exact_zero_action_setup_result_can_request_preservation(self):
        good = dict(status="classified pre-input setup refusal", preserve_healthy_owned_native=True,
                    controller_actions=0, field_block_started=False, owned_native={"process": [56, 494440370]})
        self.assertTrue(runtime.preservation_candidate(good))
        for key, value in (("status", "unknown failure"), ("controller_actions", 1),
                           ("field_block_started", True), ("preserve_healthy_owned_native", False),
                           ("owned_native", {})):
            bad = dict(good)
            bad[key] = value
            self.assertFalse(runtime.preservation_candidate(bad))

    def test_preservation_rechecks_native_lifetime_and_running_metadata(self):
        process = (56, 494440370)
        client = Mock()
        client.status.return_value = {"status": "running"}
        client.query_string.side_effect = lambda key: {"id": "NPUB31202", "game-version": "01.24", "uuid": runtime.UUID}[key]
        with patch.object(rpcs3ctl, "PineClient", return_value=client), \
                patch.object(rpcs3_assist_probe, "process_identity", return_value=process), \
                patch.object(rpcs3_transition_state, "verify_peer"):
            self.assertEqual(runtime.owned_native({"process": list(process)})["process"], list(process))
            with self.assertRaisesRegex(RuntimeError, "process changed"):
                runtime.owned_native({"process": [57, process[1]]})
            client.status.return_value = {"status": "paused"}
            with self.assertRaisesRegex(RuntimeError, "metadata"):
                runtime.owned_native({"process": list(process)})

    def test_entry_records_classified_refusal_before_any_controller_command(self):
        entry = load("timer_entry_test", "object-timer-entry014.py")
        process = (56, 494440370)
        with tempfile.TemporaryDirectory() as temporary, \
                patch.object(entry, "ROOT", Path(temporary)), \
                patch.object(rpcs3ctl, "PineClient"), \
                patch.object(rpcs3_assist_probe, "process_identity", return_value=process), \
                patch.object(rpcs3_transition_state, "verify_peer"), \
                patch.object(entry.runtime, "owned_native", return_value={"process": list(process)}), \
                patch.object(entry, "preflight", side_effect=entry.runtime.SetupPrerequisiteMissing("fixture missing output")), \
                patch.object(entry, "checked") as checked:
            with self.assertRaises(entry.runtime.SetupPrerequisiteMissing):
                entry.run()
            checked.assert_not_called()
            result = json.loads((Path(temporary) / "entry-result014.json").read_text())
            self.assertTrue(runtime.preservation_candidate(result))

    def test_actual_memory_actor_parser_reaches_prewrite_guard_with_configured_log(self):
        observed = json.loads(ADMISSION.read_text())["settled"]
        log = rpcs3ctl.rpcs3_runtime_log_path()
        self.assertEqual(str(log), "/run/client/rpcs3/RPCS3.log")
        with log.open(errors="replace") as source:
            match = re.search(r"vm::g_base_addr = ([0-9a-fA-F]+)", source.read(1024 * 1024))
        self.assertIsNotNone(match)
        base = int(match[1], 16)
        table = observed["address"] - 0x90
        stride = 0xC0
        data = bytearray(stride * 0x2000)
        struct.pack_into(">I", data, 0xC, 0x12340000)
        struct.pack_into(">8f", data, 0x80, *(observed["quaternion"] + observed["position"] + [1.0]))
        players = observed["camera"]["address"] - 0x460
        client = Mock()
        client.status.return_value = {"status": "running"}
        client.read_many.side_effect = lambda rows: [{0x01A1D9E8: table, 0x01A1D9EC: stride, 0x01B28210: players}[address] for _, address in rows]
        client.read.return_value = 0xDEADBEEF
        physics = dict(body=0x33000000, positions=[[0, 0, 0, 0]] * 3)
        pid = os.getpid()
        original_read_text = Path.read_text

        def read_text(path, *args, **kwargs):
            if path == Path("/proc") / str(pid) / "comm":
                return "rpcs3"
            return original_read_text(path, *args, **kwargs)

        def pread(fd, length, offset):
            if (fd, length, offset) == (1234, 4, base + 0x10000):
                return struct.pack(">I", 0xDEADBEEF)
            self.assertEqual((fd, length, offset), (1234, len(data), base + table))
            return bytes(data)

        with tempfile.TemporaryDirectory() as temporary:
            output = Path(temporary) / "must-not-be-planned.json"
            wrong = [observed["position"][0] + 1] + observed["position"][1:]
            command = ["memory", "actor", "--physics-component", "auto", "--expect"] + [str(v) for v in wrong]
            command += ["--position", "-618.561401367", "795.871154785", "-1133.828002930", "--output", str(output)]
            parser = argparse.ArgumentParser()
            memory.configure(parser.add_subparsers(required=True))
            args = parser.parse_args(command)
            with patch.object(rpcs3ctl, "PineClient", return_value=client), \
                    patch.object(rpcs3ctl, "read_pid", return_value=pid), \
                    patch.object(memory, "relocation_lifetime", return_value=({"fixture": True}, None)), \
                    patch.object(memory, "pose_snapshot", return_value=observed["camera"]), \
                    patch.object(memory, "floats", return_value=observed["head_position"]), \
                    patch.object(memory, "actor_snapshot", return_value=copy.deepcopy(observed)), \
                    patch.object(memory, "discover_physics_component", return_value=0x60010000), \
                    patch.object(memory, "physics_snapshot", return_value=physics), \
                    patch.object(Path, "read_text", read_text), \
                    patch.object(os, "open", return_value=1234), \
                    patch.object(os, "pread", side_effect=pread), \
                    patch.object(os, "close"):
                with self.assertRaisesRegex(RuntimeError, "actor moved since"):
                    args.func(args)
            client.write_many.assert_not_called()
            self.assertFalse(output.exists())

    def test_actual_physics_discovery_opens_configured_log_before_native_boundary(self):
        observed = json.loads(ADMISSION.read_text())["settled"]
        table = observed["address"] - 0x90
        client = Mock()
        client.read_many.return_value = [table, 0xC0]
        client.read.return_value = 0x12340000
        pid = os.getpid()
        original_read_text = Path.read_text

        def read_text(path, *args, **kwargs):
            if path == Path("/proc") / str(pid) / "comm":
                return "rpcs3"
            return original_read_text(path, *args, **kwargs)

        class NativeBoundaryReached(Exception):
            pass

        with patch.object(rpcs3ctl, "read_pid", return_value=pid), \
                patch.object(Path, "read_text", read_text), \
                patch.object(os, "open", side_effect=NativeBoundaryReached) as opened:
            with self.assertRaises(NativeBoundaryReached):
                memory.discover_physics_component(client, observed)
            opened.assert_called_once_with("/proc/" + str(pid) + "/mem", os.O_RDONLY)
        client.write_many.assert_not_called()


if __name__ == "__main__":
    unittest.main()
