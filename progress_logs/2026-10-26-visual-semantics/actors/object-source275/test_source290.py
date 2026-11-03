"""Independent whole outputs plus real caller/finally fault controls.

Caller fixtures model subprocess results only; they are not native observations
or positive full-reader fixtures. Actual native replay runs at prepare289.
"""
import copy
import importlib.util
import json
import os
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
TOOLS = Path(os.environ.get("SOURCE_TOOLS", REPO / "tools"))
ELF = Path(os.environ.get("SOURCE_NATIVE_ELF", REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"))
sys.path[:0] = [str(HERE), str(TOOLS)]

from analyze_story_sensors import sensor_records
import call_source288 as caller
import decode_source285 as decoder
import read_source284 as reader
from replay_source286 import CapturedReads


def original_records():
    records = {}
    for row in json.loads((HERE / "retained/focused283-whole.json").read_text()):
        whole = sensor_records(bytes.fromhex(row["whole_s05_hex"]), include_payload=True)
        records[row["step"]], = [record for record in whole["records"] if record["variant"] == 4]
    return records


class NativeOutputControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.decoder = decoder.RecordDecoder(ELF)
        cls.records = original_records()

    def test_all_final_admitted_whole_outputs(self):
        for step, record in self.records.items():
            self.assertEqual(self.decoder.decode(record, step)["generation"], step + 1)

    def test_wrong_step_or_resource_refuses(self):
        with self.assertRaisesRegex(RuntimeError, "declared fresh-creation"):
            self.decoder.decode(self.records[1], 2)
        changed = dict(self.records[1], index=0)
        with self.assertRaisesRegex(RuntimeError, "another resource"):
            self.decoder.decode(changed, 1)

    def test_absent_native_field_is_not_defaulted(self):
        with self.assertRaises(ValueError):
            decoder.field([dict(offset="8", present=False)], "8")

    def test_wrong_wrapper_or_padding_refuses(self):
        for change in (0x80, 0x01):
            row = copy.deepcopy(self.records[1])
            raw = bytearray.fromhex(row["payload_hex"])
            raw[0 if change == 0x80 else -1] |= change
            row["payload_hex"] = raw.hex()
            with self.assertRaises(RuntimeError):
                self.decoder.decode(row, 1)

    def test_ordered_journal_refuses_missing_or_different_address(self):
        captured = [dict(operations=[["read32", 0x1234]], values=[0x809DD0AD])]
        self.assertEqual(CapturedReads(captured).read("read32", 0x1234), 0x809DD0AD)
        with self.assertRaisesRegex(RuntimeError, "operation/address"):
            CapturedReads(captured).read("read32", 0x1238)
        memory = CapturedReads(captured)
        memory.read("read32", 0x1234)
        with self.assertRaisesRegex(RuntimeError, "absent captured"):
            memory.read("read32", 0x1234)

    def test_partial_or_failed_read_stays_in_journal(self):
        native = types.SimpleNamespace(read_many=lambda operations: [1])
        journal = reader.Journal(native)
        with self.assertRaisesRegex(RuntimeError, "incomplete PINE"):
            journal.words(0x1234, 2)
        self.assertEqual(journal.reads[0]["values"], [1])
        def failed(operation, address):
            raise OSError("injected post-I/O failure")
        journal = reader.Journal(types.SimpleNamespace(read=failed))
        with self.assertRaises(OSError):
            journal.read("read32", 0x1234)
        self.assertEqual(journal.reads[0]["operations"], [["read32", 0x1234]])
        self.assertIn("post-I/O", journal.reads[0]["error"])

    def test_generic_removal_and_flag_drift_refuse(self):
        state = dict(index=1, resource=0x60001000, sensor=0x60002000, activity=4,
                     entity_reference=[0, 0x01000100])
        target = dict(entity_handle="01000100", entity_address=0x60003000, entity_flags="00000010")
        stable = reader.Journal(types.SimpleNamespace(read=lambda operation, address: 0x10))
        self.assertEqual(reader.target(stable, state, lambda *args: target), target)
        changed = reader.Journal(types.SimpleNamespace(read=lambda operation, address: 0))
        with self.assertRaises(reader.CoherenceRead):
            reader.target(changed, state, lambda *args: target)
        removed = dict(target, entity_flags="00000014")
        with self.assertRaisesRegex(RuntimeError, "mask4"):
            reader.target(stable, state, lambda *args: removed)


class CallerControls(unittest.TestCase):
    def run_caller(self, fault=None, stop_error=False):
        records = original_records()
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            observations = root / "observations"
            observations.mkdir()
            clock = types.SimpleNamespace(elapsed=0.)
            now = lambda: 1_800_000_000. + clock.elapsed
            def sleep(seconds):
                clock.elapsed += seconds
            phase = dict(step=0, calls=[], recording_finished=False, sampler_waited=False)
            binding = dict(process=[1, 2], guardian=3, character="2000000021f35ec8",
                           glyph_owner="00000100", chalice_owner="00000101")
            (root / "binding.json").write_text(json.dumps(binding))
            (root / "env.json").write_text("{}")
            proof = dict(binding_file=str(root / "binding.json"), environment_file=str(root / "env.json"),
                         native_elf=str(ELF),
                         host_observation_directory=str(observations), container_observation_directory="/run/observations",
                         observer_pythonpath="/run/tools", client_container="owned-test", observer_directory="/run/observers",
                         container_binding="/run/observations/binding.json", session_id="owned-session",
                         deployment_full_scope_inspect={"status": "observed"}, actual_journal_replay={"status": "PASS"})
            (root / "proof.json").write_text(json.dumps(proof))
            image = root / "before.png"
            image.write_bytes(b"workflow fixture, no rendered claim")
            views = {label: dict(process=[1, 2], guardian=3, glyph_owner="00000100", chalice_owner="00000101",
                                reviewed_neighborhood=True, measured_player_floor=True, observed_unix=now(),
                                position=[0., 0., 0.], angles=[0., 0.], image=str(image),
                                image_sha256=caller.hashlib.sha256(image.read_bytes()).hexdigest(),
                                visible_baseline_chalice_reviewed=True) for label in ("own", "glyph")}
            (root / "views.json").write_text(json.dumps(views))
            def sample(path):
                step = phase["step"]
                if fault == "apply" and step == 2:
                    step = 1
                return [dict(status="sample", qualified=True, start_unix=now(), end_unix=now(),
                             controllers={"1": dict(generation=step + 1, enabled=1, applied=True,
                                 source_words=[0xCBF226C5, 0x04000000] if step == 2 else reader.NULL)},
                             chalice=dict(entity_handle=f"{0x102 if fault == 'owner' and step == 2 else 0x101 + step:08x}", position=[1., 2., 3.]),
                             living=dict(actor=dict(position=[0., 0., 0.], angles=[0., 0.],
                                 camera=dict(position=[0., 0., 1.], forward=[1., 0., 0.]))))]
            def exchange(root, proof, request, output):
                phase["calls"].append((request["action"], request.get("value")))
                if request["action"] == "publish" and request["value"] == 2 and fault in ("known", "uncertain"):
                    if fault == "uncertain":
                        phase["step"] = 2  # A publication may have succeeded.
                        raise caller.UncertainWrite("injected ambiguous written receipt")
                    raise RuntimeError("known zero-action control failure")
                if request["action"] in ("publish", "restore"):
                    phase["step"] = request.get("value", 3)
                return dict(result={}, step=phase["step"])
            class Process:
                def poll(self):
                    return None
                def wait(self, timeout):
                    phase["sampler_waited"] = True
            class Recording:
                def __init__(self, *args):
                    pass
                def start(self):
                    pass
                def check(self):
                    pass
                def finish(self):
                    phase["recording_finished"] = True
            def run(command, **kwargs):
                if "screenshot" in command:
                    (observations / "source-control" / Path(command[-2]).name).write_bytes(b"workflow fixture")
                return types.SimpleNamespace(returncode=0)
            def written_frame(proof, receipt):
                if receipt["step"] == 2 and fault == "frame":
                    raise RuntimeError("injected incomplete whole S05 join")
                record = records[1 if receipt["step"] == 2 and fault == "decode" else receipt["step"]]
                return dict(frame_ts=now(), record=record)
            original_write = Path.write_text
            def write(path, *args, **kwargs):
                if stop_error and path.name == "samples.stop":
                    raise OSError("injected stop-marker error")
                return original_write(path, *args, **kwargs)
            argv = ["call_source288.py", "--root", str(root), "--proof", str(root / "proof.json"),
                    "--views", str(root / "views.json"), "--tools", str(TOOLS), "--run-id", "control"]
            with (patch.object(sys, "argv", argv), patch.object(caller, "exchange", exchange),
                  patch.object(caller, "json_lines", sample), patch.object(caller, "BoundedRecording", Recording),
                  patch.object(caller.subprocess, "Popen", lambda *args, **kwargs: Process()),
                  patch.object(caller.subprocess, "run", run), patch.object(Path, "write_text", write),
                  patch.object(caller.time, "time", now), patch.object(caller.time, "monotonic", lambda: clock.elapsed),
                  patch.object(caller.time, "sleep", sleep),
                  patch.object(decoder, "written_frame", written_frame)):
                if fault:
                    with self.assertRaises(RuntimeError):
                        caller.main()
                else:
                    caller.main()
            result = json.loads((observations / "source-control/block288.json").read_text())
            return phase, result

    def test_complete_sequence_is_two_fresh_legs_then_restore(self):
        phase, result = self.run_caller()
        self.assertEqual(phase["calls"], [("capture", None), ("publish", 1), ("publish", 2), ("restore", None)])
        self.assertEqual(result["status"], "completed_pending_model_review")
        self.assertEqual(len(result["originals"]), 7)
        self.assertTrue(phase["recording_finished"] and phase["sampler_waited"])

    def test_ambiguous_B_never_publishes_cleanup(self):
        phase, result = self.run_caller("uncertain")
        self.assertEqual(phase["calls"], [("capture", None), ("publish", 1), ("publish", 2)])
        self.assertEqual(result["last_accepted_step"], 1)
        self.assertEqual(result["status"], "uncertain_write_no_retry")
        self.assertTrue(phase["recording_finished"] and phase["sampler_waited"])

    def test_known_prepublication_stop_restores_once(self):
        phase, result = self.run_caller("known")
        self.assertEqual(phase["calls"][-1], ("restore", None))
        self.assertEqual(result["last_accepted_step"], 3)
        self.assertIn("cleanup_restored", result)

    def test_postwritten_frame_decode_and_apply_failures_never_cleanup_publish(self):
        for fault in ("frame", "decode", "apply", "owner"):
            with self.subTest(fault=fault):
                phase, result = self.run_caller(fault)
                self.assertEqual(phase["calls"], [("capture", None), ("publish", 1), ("publish", 2)])
                self.assertEqual(result["last_accepted_step"], 2)
                self.assertEqual(result["status"], "uncertain_write_no_retry")
                self.assertTrue(phase["recording_finished"] and phase["sampler_waited"])

    def test_stop_marker_error_does_not_skip_owned_cleanup(self):
        phase, result = self.run_caller(stop_error=True)
        self.assertIn("stop_marker_error", result)
        self.assertTrue(phase["recording_finished"] and phase["sampler_waited"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
