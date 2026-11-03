import json
from pathlib import Path
import tempfile
import time
import unittest
from contextlib import ExitStack
from unittest.mock import Mock, patch

import call_door009 as call
import call_support009 as support
from decode_record009 import RecordDecoder


def sample(step, current, stamp):
    channel = dict(call.expected(step), current=current)
    return dict(status="sample", read_start_unix=stamp, read_end_unix=stamp,
                physical=dict(channels=[{}, {}, channel]))


class DoorCallerControls(unittest.TestCase):
    def test_actual_main_never_cleans_up_after_ambiguous_return_receipt(self):
        # Exercise the actual caller finally path after normal-close is accepted
        # and return is submitted. The latter may already be written; its bad
        # receipt must not make the predecessor appear eligible for cleanup.
        for failure in ("malformed-written", "read-error"):
            with self.subTest(failure=failure), tempfile.TemporaryDirectory() as temporary:
                root = Path(temporary)
                (root / "evidence").mkdir()
                (root / "probe").mkdir()
                env = root / "environment.json"
                env.write_text("{}")
                proof = dict(pid=1, start_ticks=2, guardian=3, door_owner=4,
                             binary_sha256="binary", source_digest="source", native_elf="mocked",
                             environment_file=str(env), client_container="test-only",
                             container_binding="test-binding", session_id="test-session")
                proof_path = root / "proof.json"
                proof_path.write_text(json.dumps(proof))
                submitted, state = [], {"step": 0, "ticks": 0}
                process = Mock()
                process.poll.return_value = None

                def live(*args, **kwargs):
                    step = args[4] if len(args) > 4 and args[4] is not None else state["step"]
                    current = call.expected(step)["target"] if kwargs.get("settled") or (len(args) > 5 and args[5]) else .5
                    row = sample(step, current, time.time())
                    state["ticks"] += 1
                    row["native_ticks"] = [state["ticks"], state["ticks"] + 1]
                    return row

                def receipts(path):
                    request = json.loads((root / "probe/request.json").read_text())
                    label = request["case_id"]
                    if label not in submitted:
                        submitted.append(label)
                    body = (json.dumps(request, sort_keys=True) + "\n").encode()
                    import hashlib
                    receipt = dict(case_id=label, request_sha256=hashlib.sha256(body).hexdigest(),
                                   binary_sha256="binary", source_digest="source")
                    if request["action"] == "capture":
                        receipt.update(status="observed", result={})
                    elif label.endswith("normal-close"):
                        state["step"] = 1
                        receipt.update(status="written", result=dict(epoch=0, sensor_sequence_after=2,
                                       committed=dict(arguments=[dict(fields=call.fields(1))])))
                    else:
                        self.assertTrue(label.endswith("return"), label)
                        if failure == "read-error":
                            raise OSError("injected receipt read failure after visible submission")
                        receipt.update(status="written", result=None)
                    return [receipt]

                def image_command(argv, **kwargs):
                    if "screenshot" in argv:
                        name = Path(argv[-2]).name
                        (root / "evidence/door-test" / name).write_bytes(b"mock original")
                    return Mock(returncode=0)

                decoder = Mock()
                decoder.decode.side_effect = lambda record: dict(channels=[
                    dict(revision=0, immediate_revision=0, target=0),
                    dict(revision=0, immediate_revision=0, target=0),
                    dict(revision=2, immediate_revision=0, target=0)])
                clock = [0.0]

                def monotonic():
                    clock[0] += .1
                    return clock[0]

                argv = ["call_door009.py", "--root", str(root), "--proof", str(proof_path),
                        "--tools", "tools", "--view", str(root / "view.json"), "--run-id", "test"]
                with ExitStack() as stack:
                    stack.enter_context(patch("sys.argv", argv))
                    stack.enter_context(patch.object(call, "validate_view", return_value={}))
                    stack.enter_context(patch.object(call, "RecordDecoder", return_value=decoder))
                    stack.enter_context(patch.object(call, "BoundedRecording", return_value=Mock(first_frame={"frame": 1})))
                    stack.enter_context(patch.object(call, "latest", side_effect=live))
                    stack.enter_context(patch.object(call, "json_lines", side_effect=lambda path: [live()]))
                    stack.enter_context(patch.object(call, "written_frame", return_value=dict(record={}, frame_ts=0)))
                    stack.enter_context(patch.object(call, "await_step", side_effect=lambda *a, **k: live()))
                    stack.enter_context(patch.object(call, "stop_sampler"))
                    stack.enter_context(patch.object(support, "json_lines", side_effect=receipts))
                    stack.enter_context(patch.object(call.subprocess, "Popen", return_value=process))
                    stack.enter_context(patch.object(call.subprocess, "run", side_effect=image_command))
                    stack.enter_context(patch.object(call.time, "sleep"))
                    stack.enter_context(patch.object(call.time, "monotonic", side_effect=monotonic))
                    self.assertEqual(call.main(), 1)
                result = json.loads((root / "evidence/door-test/result.json").read_text())
                self.assertEqual(result["status"], "uncertain_write_no_retry")
                self.assertTrue(result["uncertain_write"])
                self.assertEqual(result["accepted_step"], 1)
                self.assertEqual([label.rsplit("-", 1)[-1] for label in submitted], ["capture", "close", "return"])
                self.assertFalse(any("cleanup" in label for label in submitted))

    def test_normal_sensitivity_requires_actual_applied_intermediate(self):
        self.assertFalse(call.normal_sensitive([sample(0, .5, 1), sample(1, 0, 2)]))
        self.assertTrue(call.normal_sensitive([sample(1, .4, 2)]))

    def test_first_immediate_sample_cannot_be_replaced_by_later_endpoint(self):
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / "samples.jsonl"
            now = time.time()
            rows = [sample(3, .5, now - .1), sample(3, 0, now)]
            path.write_text("".join(json.dumps(row) + "\n" for row in rows))
            process, recording = Mock(), Mock()
            process.poll.return_value = None
            first = call.await_step(path, process, recording, [{}, {}], 3, after=now - .2)
            self.assertEqual(first["physical"]["channels"][2]["current"], .5)
            self.assertFalse(call.channel_matches(first, 3, settled=True))

    def test_native_restoration_keeps_monotonic_immediate_counter(self):
        self.assertEqual(call.fields(4)["field7"], 0)
        self.assertTrue(call.channel_matches(sample(4, 1, 1), 4, settled=True))
        wrong = sample(4, 1, 1)
        wrong["physical"]["channels"][2]["immediate_revision"] = 0
        self.assertFalse(call.channel_matches(wrong, 4))

    def test_dead_sampler_refuses_even_with_old_good_sample(self):
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / "samples.jsonl"
            path.write_text(json.dumps(sample(2, 1, time.time())) + "\n")
            process = Mock()
            process.poll.return_value = 1
            with self.assertRaisesRegex(RuntimeError, "sampler stopped"):
                call.latest(path, process, Mock(), [{}, {}], 2)

    def test_physical_companion_drift_refuses(self):
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / "samples.jsonl"
            path.write_text(json.dumps(sample(2, 1, time.time())) + "\n")
            process = Mock()
            process.poll.return_value = None
            with self.assertRaisesRegex(RuntimeError, "channels0/1 changed"):
                call.latest(path, process, Mock(), [{"target": 0}, {}], 2)

    def test_missing_visual_gate_does_not_authorize(self):
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / "approval.json"
            path.write_text(json.dumps(dict(normal_motion_visible=False, door_owner=1,
                                            observed_unix=time.time(), images=[])))
            with self.assertRaisesRegex(RuntimeError, "positive visual review"):
                call.validate_normal_approval(path, [], dict(door_owner=1))

    def test_canonical_original_full_record_decoder_and_key_refusal(self):
        decoder = RecordDecoder(".d1/ps3-capture/EBOOT.1.24.elf")
        fixture = json.loads(Path(__file__).with_name("native-decoder-fixture009.json").read_text())
        record = fixture["records"][0]["record"]
        with self.assertRaisesRegex(RuntimeError, "exact held"):
            decoder.decode(record)
        self.assertEqual(decoder.authority(record)["channels"], fixture["records"][0]["channels"])
        wrong = dict(record, bits=record["bits"] + 1)
        with self.assertRaisesRegex(RuntimeError, "incomplete F4"):
            decoder.authority(wrong)


if __name__ == "__main__":
    unittest.main()
