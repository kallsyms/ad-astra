"""Independent assets/whole outputs and actual caller/finally fault controls.

Synthetic subprocess/memory cases test safeguards only; they are not native
positive observations. Preparation must replay the actual ordered raw journal.
"""
import copy
import hashlib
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
TOOLS = Path(os.environ.get("PATROL_TOOLS", REPO / "tools"))
ELF = Path(os.environ.get("PATROL_NATIVE_ELF", REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"))
ASSETS = Path(os.environ.get("PATROL_ASSETS", REPO / ".d1/patrol-reference270"))
sys.path[:0] = [str(HERE), str(TOOLS)]
import package_component_graph as component
from analyze_story_sensors import sensor_records
import call_patrol313 as caller
import decode_patrol312 as decoder
import patrol_receiver299 as receiver
from replay_patrol311 import CapturedReads


def records():
    result = {}
    for row in json.loads((HERE / "retained/focused308-whole.json").read_text()):
        state = sensor_records(bytes.fromhex(row["whole_s05_hex"]), include_payload=True)
        result[row["step"]], = [entry for entry in state["records"]
                                if (entry["key"], entry["variant"], entry["index"]) == ("639c0b08", 4, 1)]
    return result


class SourceControls(unittest.TestCase):
    def test_actual_definition_and_runtime_namespaces_differ(self):
        raw = (ASSETS / "raw-components275/80aa9f2d_ref-80800861_type-10_subtype-00.bin").read_bytes()
        self.assertEqual(hashlib.sha256(raw).hexdigest(), "84914c49222501074486fd9e62ee781c9aac841b84310c2266d4ba3aba0e9ed7")
        layout = component.layout(raw)
        self.assertEqual(receiver.HEADER, [0x80AA9F2D, layout["definition"]["offset"], int(layout["definition"]["schema"], 16)])
        self.assertEqual(receiver.RUNTIME_CLASS, int(layout["runtime"]["schema"], 16))
        self.assertNotEqual(receiver.RUNTIME_CLASS, receiver.HEADER[2])
        template = (ASSETS / "80aa9f29_ref-80800734_type-10_subtype-00.bin").read_bytes()
        exports = component.entity_interface_exports(template, receiver.INTERFACE)
        self.assertEqual(len(exports), 5)
        selected, = [row for row in exports if row["component_resource"] == "80aa9f2d"]
        self.assertEqual(selected["native_class_reference"], "808028db")
        self.assertNotEqual(exports[0], selected)

    def test_actual_controller_definition_view(self):
        raw = (ASSETS / "80cc2fbd_ref-80800861_type-10_subtype-00.bin").read_bytes()
        self.assertEqual(hashlib.sha256(raw).hexdigest(), "f150a59d9ac81e17890bde5420003dc825bfd4580c39cd0723157d780f6c2b39")
        self.assertEqual(component.layout(raw)["definition"], dict(offset=0x334, schema="808007dd"))

    def test_exact_order_missing_bytes_and_width_are_not_fabricated(self):
        rows = [dict(operations=[["read32", 0x1234]], values=[1])]
        self.assertEqual(CapturedReads(rows).read("read32", 0x1234), 1)
        for operation, address in (("read16", 0x1234), ("read32", 0x1238)):
            with self.assertRaisesRegex(RuntimeError, "operation/address"):
                CapturedReads(rows).read(operation, address)
        with self.assertRaisesRegex(RuntimeError, "absent captured"):
            CapturedReads([]).read("read32", 0x1234)

    def test_native_whole_outputs_hold_every_other_field(self):
        read = decoder.RecordDecoder(ELF)
        actual = records()
        baseline = read.decode(actual[2])
        self.assertEqual(baseline["generation"], 1)
        self.assertEqual(read.check(actual[1], 1, baseline)["reference_native"], [0x0EC11855, 34, 32951])
        self.assertEqual(read.check(actual[2], 2, baseline)["reference_native"], [0x811C9DC5, 0, 32767])

    def test_wrong_resource_sparse_absence_and_wrong_step_refuse(self):
        read = decoder.RecordDecoder(ELF)
        actual = records()
        with self.assertRaisesRegex(RuntimeError, "wrong full terminal"):
            read.decode(dict(actual[1], index=2))
        with self.assertRaises(ValueError):
            decoder.field([dict(offset="4", present=False)], "4")
        with self.assertRaisesRegex(RuntimeError, "Reference/reset/sensed"):
            read.check(actual[1], 2, read.decode(actual[2]))

    def test_nonzero_native_padding_refuses(self):
        read = decoder.RecordDecoder(ELF)
        record = copy.deepcopy(records()[1])
        raw = bytearray.fromhex(record["payload_hex"])
        raw[-1] |= 1
        record["payload_hex"] = raw.hex()
        with self.assertRaisesRegex(RuntimeError, "padding"):
            read.decode(record)


class CallerControls(unittest.TestCase):
    def run_caller(self, fault=None, stop_error=False):
        actual = records()
        baseline = decoder.RecordDecoder(ELF).decode(actual[2])
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            observations = root / "observations"
            observations.mkdir()
            clock = types.SimpleNamespace(elapsed=0.)
            now = lambda: 1_800_000_000. + clock.elapsed
            def sleep(seconds):
                clock.elapsed += seconds
            phase = dict(step=0, calls=[], finished=False, waited=False)
            binding = dict(process=[1, 2], guardian=3, terminal_owner="00000100", generation=1)
            (root / "binding.json").write_text(json.dumps(binding))
            (root / "env.json").write_text("{}")
            proof = dict(binding_file=str(root / "binding.json"), environment_file=str(root / "env.json"),
                native_elf=str(ELF), host_observation_directory=str(observations), container_observation_directory="/run/observations",
                observer_pythonpath="/run/tools", client_container="owned-test", observer_directory="/run/observers",
                container_binding="/run/observations/binding.json", session_id="owned-session", baseline_native=baseline,
                actual_journal_replay=dict(status="PASS"), deployment_full_scope_inspect=dict(status="observed"))
            (root / "proof.json").write_text(json.dumps(proof))
            image = root / "view.png"
            image.write_bytes(b"workflow fixture, no actual UI assertion")
            view = dict(process=[1, 2], guardian=3, terminal_owner="00000100", get_mission_reviewed=True,
                        observed_unix=now(), image=str(image), image_sha256=hashlib.sha256(image.read_bytes()).hexdigest(),
                        position=[0., 0., 0.], angles=[0., 0.])
            (root / "view.json").write_text(json.dumps(view))
            def sample(path):
                step = phase["step"]
                reference = [0x0EC11855, 0x210000B7] if step == 1 and fault != "apply" else [0x811C9DC5, 0xFF00FFFF]
                return [dict(status="sample", qualified=True, start_unix=now(), end_unix=now(),
                    target=dict(entity_handle="00000100"), controllers={"terminal": dict(generation=1, reference_words=reference)},
                    receiver=dict(source_words=reference, available=True),
                    living=dict(actor=dict(position=[0., 0., 0.], angles=[0., 0.])))]
            def exchange(root, proof, request, output):
                phase["calls"].append(request["action"])
                if request["action"] == "publish" and fault == "uncertain":
                    phase["step"] = 1
                    raise caller.UncertainWrite("injected ambiguous receipt")
                if request["action"] == "publish" and fault == "known":
                    raise RuntimeError("injected known zero-action refusal")
                if request["action"] in ("publish", "restore"):
                    phase["step"] = 1 if request["action"] == "publish" else 2
                return dict(step=phase["step"], result={})
            def written_frame(proof, receipt):
                if receipt["step"] == 1 and fault == "frame":
                    raise RuntimeError("injected whole-frame join failure")
                step = 2 if receipt["step"] == 1 and fault == "decode" else receipt["step"]
                return dict(frame_ts=now(), record=actual[step])
            class Process:
                def poll(self):
                    return None
                def wait(self, timeout):
                    phase["waited"] = True
            class Recording:
                def __init__(self, *args):
                    pass
                def start(self):
                    pass
                def check(self):
                    pass
                def finish(self):
                    phase["finished"] = True
            def run(command, **kwargs):
                if "screenshot" in command:
                    if fault == "later-image" and "B-filter-early" in command[-2]:
                        raise OSError("injected later framing/image failure")
                    (observations / "patrol-control" / Path(command[-2]).name).write_bytes(b"workflow fixture")
                return types.SimpleNamespace(returncode=0)
            old_write = Path.write_text
            def write(path, *args, **kwargs):
                if stop_error and path.name == "samples.stop":
                    raise OSError("injected stop-marker failure")
                return old_write(path, *args, **kwargs)
            argv = ["call_patrol313.py", "--root", str(root), "--proof", str(root / "proof.json"),
                    "--view", str(root / "view.json"), "--tools", str(TOOLS), "--run-id", "control"]
            with (patch.object(sys, "argv", argv), patch.object(caller, "exchange", exchange),
                  patch.object(caller, "json_lines", sample), patch.object(caller, "BoundedRecording", Recording),
                  patch.object(caller.subprocess, "Popen", lambda *args, **kwargs: Process()),
                  patch.object(caller.subprocess, "run", run), patch.object(Path, "write_text", write),
                  patch.object(caller.time, "time", now), patch.object(caller.time, "monotonic", lambda: clock.elapsed),
                  patch.object(caller.time, "sleep", sleep), patch.object(decoder, "written_frame", written_frame)):
                if fault:
                    with self.assertRaises(RuntimeError if fault != "later-image" else OSError):
                        caller.main()
                else:
                    caller.main()
            result = json.loads((observations / "patrol-control/block313.json").read_text())
            return phase, result

    def test_complete_finite_A_B_A2(self):
        phase, result = self.run_caller()
        self.assertEqual(phase["calls"], ["capture", "publish", "restore"])
        self.assertEqual(len(result["originals"]), 6)
        self.assertEqual(result["status"], "completed_pending_prompt_review")
        self.assertTrue(phase["finished"] and phase["waited"])

    def test_uncertain_submission_or_postwritten_failures_never_restore(self):
        for fault in ("uncertain", "frame", "decode", "apply"):
            with self.subTest(fault=fault):
                phase, result = self.run_caller(fault)
                self.assertEqual(phase["calls"], ["capture", "publish"])
                self.assertEqual(result["status"], "uncertain_write_no_retry")
                self.assertTrue(phase["finished"] and phase["waited"])

    def test_known_nonwrite_has_nothing_to_restore(self):
        phase, result = self.run_caller("known")
        self.assertEqual(phase["calls"], ["capture", "publish"])
        self.assertEqual(result["last_accepted_step"], 0)
        self.assertFalse(result["uncertain"])

    def test_later_image_failure_restores_only_after_known_qualified_B(self):
        phase, result = self.run_caller("later-image")
        self.assertEqual(phase["calls"], ["capture", "publish", "restore"])
        self.assertIn("first_qualified_application", result["writes"][0])
        self.assertIn("cleanup_restored", result)

    def test_stop_marker_failure_still_finishes_owned_sampler_and_recorder(self):
        phase, result = self.run_caller(stop_error=True)
        self.assertIn("stop_marker_error", result)
        self.assertTrue(phase["finished"] and phase["waited"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
