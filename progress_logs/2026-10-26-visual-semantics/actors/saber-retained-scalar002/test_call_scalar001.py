"""Exercise the complete caller with filesystem receipts and opaque tool output.

The tool adapter below is synthetic. It tests supervision and refusal behavior;
only the framing test uses a retained original S05, not a live scalar endpoint.
"""

import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from unittest.mock import patch

import call_scalar001 as caller


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
TOOLS = REPO / "tools"
sys.path.insert(0, str(TOOLS))
ORIGINAL = REPO / "captures/rpcs3/analysis/20261010-saber-carry-native/independent-intro-kills-and-boss-publication.json"


def retained_body():
    raw = ORIGINAL.read_bytes()
    if hashlib.sha256(raw).hexdigest() != "6c8d4f5402502908c73d067c7183404bd253e0599ffea3099f1d2d3e09bd41a2":
        raise AssertionError("retained original differs")
    row = json.loads(raw)["ordered_boss_argument_publications"][0]
    body = bytes.fromhex(row["body_hex"])
    if hashlib.sha256(body).hexdigest() != row["body_sha256"]:
        raise AssertionError("retained body differs")
    return body


def envelope(body):
    return bytes(9) + (5).to_bytes(4, "big") + len(body).to_bytes(4, "big") + body


class Pipeline:
    """Small external-tool adapter; the caller still performs real file I/O."""

    def __init__(self, root, proof, mode, stdout, stderr):
        self.root, self.proof, self.mode = root, proof, mode
        self.samples = root / "evidence/scalar-offline/samples.jsonl"
        self.done = threading.Event()
        self.seen = []
        self.value = 0
        self.error = None
        self.thread = threading.Thread(target=self.run, daemon=True)
        stdout.write(b"opaque command output, deliberately not JSON\n")
        stderr.write(b"opaque diagnostic output\n")
        self.thread.start()

    def poll(self):
        return 0 if self.done.is_set() else None

    def wait(self, timeout=None):
        if not self.done.wait(timeout):
            raise subprocess.TimeoutExpired("owned synthetic sampler", timeout)
        if self.error:
            raise AssertionError("pipeline fixture failed") from self.error
        return 0

    def append(self, path, row):
        with path.open("a") as output:
            output.write(json.dumps(row) + "\n")

    def frame(self, sequence):
        # Change only the 32-bit sequence in this framing fixture. Payload
        # semantics are independently checked by the producer/native tests.
        bits = "".join(f"{byte:08b}" for byte in retained_body())
        assert bits[8] == "0"
        bits = bits[:9] + f"{sequence:032b}" + bits[41:]
        body = bytes(int(bits[i:i + 8], 2) for i in range(0, len(bits), 8))
        return dict(kind="bap_frame", direction="server_to_client", conn_index=1,
                    id=9, frame_order=sequence, frame_ts=time.time(),
                    payload_hex=envelope(body).hex())

    def run(self):
        try:
            self.samples.touch()
            while not self.samples.with_suffix(".stop").exists():
                request_path = self.root / "probe/request-saber002.json"
                if request_path.exists():
                    raw = request_path.read_bytes()
                    request = json.loads(raw)
                    label = request["case_id"]
                    if label not in self.seen:
                        self.seen.append(label)
                        action = request["action"]
                        mutating = action in ("publish", "restore")
                        status = "written" if mutating else "observed"
                        if label.endswith("-one") and self.mode == "uncertain":
                            status = "publication_error_state_may_be_uncertain"
                        if label.endswith("-cleanup-restore") and self.mode == "uncertain_cleanup":
                            status = "publication_error_state_may_be_uncertain"
                        result = {}
                        if mutating and status == "written":
                            self.value = request["value"][0]["Values"][0] if action == "publish" else 0
                            frame = self.frame(len(self.seen))
                            if label.endswith("-one") and self.mode == "late":
                                frame["frame_ts"] -= 1
                            self.append(Path(self.proof["trace_path"]), frame)
                            if label.endswith("-one") and self.mode in ("duplicate", "uncertain_cleanup", "stale"):
                                self.append(Path(self.proof["trace_path"]), frame)
                            result = dict(epoch=0, sensor_sequence_after=len(self.seen))
                        receipt = dict(case_id=label, request_sha256=hashlib.sha256(raw).hexdigest(),
                                       binary_sha256=self.proof["binary_sha256"],
                                       source_digest=self.proof["source_digest"], status=status, result=result)
                        self.append(self.root / "probe/receipts-saber002.jsonl", receipt)
                        if label.endswith("-one") and self.mode == "stale":
                            break
                now = time.time()
                self.append(self.samples, dict(status="sample", value=self.value,
                                              read_start_unix=now, read_end_unix=now))
                time.sleep(.002)
        except BaseException as error:
            self.error = error
        finally:
            self.done.set()


class CallerTests(unittest.TestCase):
    def run_main(self, mode):
        with tempfile.TemporaryDirectory(prefix="saber-caller-offline-") as temporary:
            root = Path(temporary)
            (root / "probe").mkdir()
            (root / "evidence").mkdir()
            environment = root / "environment.json"
            environment.write_text("{}")
            proof = dict(binary_sha256="1" * 64, source_digest="2" * 64,
                         trace_path=str(root / "trace.jsonl"), activity_connection=1,
                         environment_file=str(environment), client_container="owned-offline",
                         session_id="owned-session", pid=12, start_ticks=345, guardian=789,
                         container_binding="/run/evidence/binding.json")
            proof_path = root / "proof.json"
            proof_path.write_text(json.dumps(proof))
            adapters = []

            def start(command, stdout, stderr):
                self.assertEqual(command[:2], ["docker", "exec"])
                adapter = Pipeline(root, proof, mode, stdout, stderr)
                adapters.append(adapter)
                return adapter

            arguments = [str(HERE / "call_scalar001.py"), "--root", str(root),
                         "--proof", str(proof_path), "--tools", str(TOOLS), "--run-id", "offline"]
            def stop_then_report_cleanup_error(*args):
                original_stop(*args)
                raise RuntimeError("synthetic cleanup status failure after owned helper exit")

            original_stop = caller.stop_sampler
            stop = stop_then_report_cleanup_error if mode == "cleanup_error" else original_stop
            with patch.object(sys, "argv", arguments), patch.object(caller.subprocess, "Popen", start), \
                    patch.object(caller, "stop_sampler", stop):
                code = caller.main()
            result = json.loads((root / "evidence/scalar-offline/result.json").read_text())
            adapter, = adapters
            self.assertTrue(adapter.done.is_set())
            self.assertIsNone(adapter.error)
            self.assertEqual((root / "evidence/scalar-offline/sampler.stdout").read_text(),
                             "opaque command output, deliberately not JSON\n")
            self.assertFalse(result["live_client_and_server_stopped"])
            return code, result, adapter.seen

    def test_complete_cli_success_with_actual_framing_and_opaque_tool_output(self):
        code, result, seen = self.run_main("success")
        self.assertEqual(code, 0)
        self.assertEqual([entry["label"] for entry in result["actual_writes"]], ["control", "one", "restore"])
        self.assertEqual([entry["sample"]["value"] for entry in result["immediate"]], [0, 1, 0])
        self.assertEqual(len(seen), 4)
        self.assertTrue(result["sampler_closed"])

    def test_uncertain_publication_never_retries_or_restores(self):
        code, result, seen = self.run_main("uncertain")
        self.assertEqual(code, 1)
        self.assertEqual(result["status"], "uncertain_write_no_retry")
        self.assertFalse(result["restoration_attempted"])
        self.assertEqual(len(seen), 3)

    def test_late_value_is_retained_without_qualifying_the_immediacy_bound(self):
        code, result, seen = self.run_main("late")
        self.assertEqual(code, 1)
        self.assertEqual(result["status"], "observed_scalar_values_outside_immediacy_bound")
        self.assertEqual([row["within_half_second"] for row in result["immediate"]], [True, False, True])
        self.assertEqual(result["immediate"][1]["sample"]["value"], 1)
        self.assertTrue(result["restoration_attempted"])
        self.assertEqual(len(seen), 4)

    def test_known_whole_write_collection_failure_allows_one_fresh_cleanup_restore(self):
        code, result, seen = self.run_main("duplicate")
        self.assertEqual(code, 1)
        self.assertTrue(result["treatment_whole_write"])
        self.assertTrue(result["restoration_attempted"])
        self.assertEqual(seen[-1], "ACTORS-SABER-SCALAR-offline-cleanup-restore")
        self.assertEqual(len(seen), 4)

    def test_uncertain_cleanup_is_explicit_and_never_retried(self):
        code, result, seen = self.run_main("uncertain_cleanup")
        self.assertEqual(code, 1)
        self.assertEqual(result["status"], "uncertain_cleanup_write_no_retry")
        self.assertTrue(result["uncertain_write"])
        self.assertEqual(len(seen), 4)

    def test_expired_sampler_after_whole_write_refuses_cleanup_field(self):
        code, result, seen = self.run_main("stale")
        self.assertEqual(code, 1)
        self.assertTrue(result["treatment_whole_write"])
        self.assertFalse(result["restoration_attempted"])
        self.assertIn("fresh native ownership", result["cleanup_error"])
        self.assertEqual(len(seen), 3)

    def test_cleanup_error_is_reported_without_another_field_or_client_stop(self):
        code, result, seen = self.run_main("cleanup_error")
        self.assertEqual(code, 1)
        self.assertEqual(result["status"], "sampler_cleanup_requires_owned_process_check")
        self.assertFalse(result["sampler_closed"])
        self.assertIn("synthetic cleanup status failure", result["sampler_cleanup_error"])
        self.assertEqual(len(seen), 4)

    def test_retained_original_whole_s05_and_wrong_connection_epoch_duplicates_refuse(self):
        from analyze_story_sensors import sensor_records
        body = retained_body()
        decoded = sensor_records(body, include_payload=True)
        with tempfile.TemporaryDirectory() as temporary:
            trace = Path(temporary) / "trace.jsonl"
            row = dict(kind="bap_frame", direction="server_to_client", conn_index=1,
                       id=9, frame_order=9297, frame_ts=1791670177.4100747,
                       payload_hex=envelope(body).hex())
            trace.write_text(json.dumps(row) + "\n")
            proof = dict(trace_path=str(trace), activity_connection=1)
            receipt = dict(result=dict(epoch=decoded["epoch"], sensor_sequence_after=decoded["sequence"]))
            actual = caller.written_frame(proof, receipt)
            self.assertEqual(actual["record"]["bits"], 308)
            self.assertEqual(actual["record"]["payload_hex"],
                             "49a0000000000102393b8a01fffc00000000f6c3a8711fc0000000000000000000000000000000")
            for changed_proof, changed_receipt in [
                    (dict(proof, activity_connection=2), receipt),
                    (proof, dict(result=dict(epoch=255, sensor_sequence_after=decoded["sequence"]))),
            ]:
                with self.assertRaises(RuntimeError):
                    caller.written_frame(changed_proof, changed_receipt)
            trace.write_text((json.dumps(row) + "\n") * 2)
            with self.assertRaises(RuntimeError):
                caller.written_frame(proof, receipt)

    def test_sampler_fallback_targets_only_exact_owned_python_process(self):
        class Process:
            def __init__(self):
                self.waits = 0

            def wait(self, timeout):
                self.waits += 1
                if self.waits == 1:
                    raise subprocess.TimeoutExpired("owned sampler", timeout)

        with tempfile.TemporaryDirectory() as temporary:
            sample = Path(temporary) / "samples.jsonl"
            process = Process()
            with patch.object(caller.subprocess, "run") as run:
                caller.stop_sampler(process, sample, "owned-container", "/run/evidence/owned/samples.jsonl")
            self.assertTrue(sample.with_suffix(".stop").exists())
            command = run.call_args.args[0]
            self.assertEqual(command[:4], ["docker", "exec", "owned-container", "python3"])
            self.assertIn("start_ticks", command[5])
            self.assertIn("native_reader001.py", command[5])
            self.assertEqual(command[-1], "/run/evidence/owned/samples.jsonl")
            self.assertEqual(process.waits, 2)


if __name__ == "__main__":
    unittest.main()
