"""Full-main caller controls with disclosed synthetic endpoints and real decoder fixtures."""
import copy
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
REPO = next((path for path in HERE.parents if (path / "tools").is_dir()), HERE)
TOOLS = Path(os.environ.get("CURSOR_TOOLS", REPO / "tools"))
ELF = Path(os.environ.get("CURSOR_NATIVE_ELF", REPO / ".d1/ps3-capture/EBOOT.1.24.elf"))
sys.path.insert(0, str(TOOLS))
import call_cursor001 as caller


def set_bits(payload, start, width, value):
    data = bytearray(payload)
    for index in range(width):
        position = start + index
        mask = 1 << (7 - position % 8)
        data[position // 8] = (data[position // 8] & ~mask) | (
            mask if value & (1 << (width - index - 1)) else 0)
    return bytes(data)


class CallerControls(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.root = Path(self.directory.name)
        (self.root / "probe").mkdir()
        (self.root / "evidence").mkdir()
        self.original = dict(Generation=1, Unknown04=0, Unknown05=0, Enabled=True,
            Route=None, Passengers=None, Commands=dict(Revision=2, StartingCursor=0,
                Entries=[dict(Key=dict(NameHash=0x1702F77D, Enabled=True),
                              Value=dict(Schema=0x808007B3))]))
        self.state = copy.deepcopy(self.original)
        self.input = True
        self.requests = []
        self.mode = "success"
        self.missed = False
        self.proof = dict(native_elf=str(ELF), decoder_fixture=str(HERE / "cursor-decoder-fixture001.json"),
            session_id="owned-test", binary_sha256="a" * 64, source_digest="b" * 64,
            activity_connection=1, trace_path=str(self.root / "trace.jsonl"),
            environment_file=str(self.root / "environment.json"), client_container="owned-client",
            pid=10, start_ticks=20, guardian=30, container_binding="/run/binding.json")
        (self.root / "environment.json").write_text("{}")
        self.proof_path = self.root / "proof.json"
        self.proof_path.write_text(json.dumps(self.proof))

    def sample(self):
        now = time.time()
        command = self.state["Commands"]
        return dict(status="qualified_read_only", identity=[1, 2, 3, 4, 5, 6, 7],
            read_start_unix=now, read_end_unix=now,
            command=dict(acknowledged_cursor=1, applied_revision=command["Revision"],
                         iterator_position=1, active_count=1, has_current=False),
            toggle=dict(named_input_present=self.input, interface_row41_selected=self.input))

    def exchange(self, root, proof, request, output):
        self.requests.append(copy.deepcopy(request))
        label = request["case_id"].rsplit("-", 1)[-1]
        if self.mode == "uncertain_skip" and label == "skip":
            raise caller.UncertainWrite("actual writer outcome uncertain")
        if request["action"] == "capture":
            return dict(status="observed", result=dict(baseline=copy.deepcopy(self.original)))
        previous = self.state["Commands"]
        self.assertEqual(request["parameters"], dict(expected_revision=previous["Revision"],
            expected_cursor=previous["StartingCursor"], expected_enabled=previous["Entries"][0]["Key"]["Enabled"]))
        next_state = copy.deepcopy(self.original if request["action"] == "restore" else self.state)
        if request["action"] == "publish":
            next_state["Commands"] = copy.deepcopy(request["value"])
        next_state["Commands"]["Revision"] = previous["Revision"] + 1
        self.state = next_state
        if self.state["Commands"]["StartingCursor"] == 0:
            self.input = self.state["Commands"]["Entries"][0]["Key"]["Enabled"]
        return dict(status="written", case_id=request["case_id"], result=dict(
            committed=copy.deepcopy(self.state), epoch=0,
            sensor_sequence_after=self.state["Commands"]["Revision"]))

    def native(self, proof, output, label):
        if self.mode == "prefield_refusal" and label == "before":
            raise RuntimeError("native owner refused before capture")
        if self.mode == "owner_loss" and (label.startswith("skip-") or label == "cleanup-current"):
            raise RuntimeError("full owner changed")
        if self.mode == "incoherent_once" and label.startswith("off-") and not self.missed:
            self.missed = True
            raise caller.UnqualifiedNativeRead("failed final coherence bracket")
        return self.sample()

    def frame(self, proof, receipt):
        # Actual349 delta is retained unchanged except these instruction-derived
        # revision/cursor/Boolean bit positions for synthetic caller controls.
        record = copy.deepcopy(json.loads((HERE / "cursor-decoder-fixture001.json").read_text())["records"][1]["record"])
        command = receipt["result"]["committed"]["Commands"]
        payload = bytes.fromhex(record["payload_hex"])
        for start, width, value in [(12, 31, command["Revision"]),
                                    (43, 6, command["StartingCursor"]),
                                    (94, 1, int(command["Entries"][0]["Key"]["Enabled"]))]:
            payload = set_bits(payload, start, width, value)
        record["payload_hex"] = payload.hex()
        if self.mode == "decode_after_write" and receipt["case_id"].endswith("-off"):
            record["payload_hex"] = "00"
        return dict(frame_ts=time.time() - .001, record=record)

    def run_main(self):
        argv = ["caller", "--root", str(self.root), "--proof", str(self.proof_path),
                "--tools", str(TOOLS), "--run-id", "test"]
        with patch.object(sys, "argv", argv), patch.object(caller, "exchange", self.exchange), \
                patch.object(caller, "native_read", self.native), patch.object(caller, "written_frame", self.frame):
            caller.main()
        return json.loads((self.root / "evidence/cursor-test/result.json").read_text())

    def test_full_success_and_real_fixture_decoder(self):
        result = self.run_main()
        self.assertEqual(result["status"], "qualified_cursor_skip_apply_and_semantic_restoration")
        self.assertEqual([row["label"] for row in result["writes"]], ["off", "skip", "execute", "restore"])
        self.assertEqual([row["decoded_command"]["starting_cursor"] for row in result["writes"]], [0, 1, 0, 0])
        self.assertTrue(self.input)
        self.assertEqual(len(self.requests), 5)

    def test_prefield_refusal_sends_nothing(self):
        self.mode = "prefield_refusal"
        result = self.run_main()
        self.assertEqual(result["status"], "refused_before_field")
        self.assertEqual(self.requests, [])

    def test_uncertain_write_has_no_restore_or_retry(self):
        self.mode = "uncertain_skip"
        result = self.run_main()
        self.assertEqual(result["status"], "uncertain_write_no_retry")
        self.assertTrue(result["uncertain_write"])
        self.assertEqual(len(self.requests), 3)
        self.assertFalse(result["restoration_attempted"])

    def test_owner_loss_prevents_cleanup_publication(self):
        self.mode = "owner_loss"
        result = self.run_main()
        self.assertEqual(result["status"], "guarded_endpoint_failure")
        self.assertIn("full owner changed", result["cleanup_error"])
        self.assertEqual(len(self.requests), 3)

    def test_exact_incoherent_discard_then_fresh_success(self):
        self.mode = "incoherent_once"
        result = self.run_main()
        self.assertEqual(result["status"], "qualified_cursor_skip_apply_and_semantic_restoration")
        self.assertEqual(result["writes"][0]["native"][0]["status"], "discarded_read")
        self.assertEqual(len(self.requests), 5)

    def test_decode_failure_preserves_whole_write_and_guarded_restore(self):
        self.mode = "decode_after_write"
        result = self.run_main()
        self.assertEqual(result["status"], "guarded_endpoint_failure")
        self.assertEqual(len(result["writes"]), 1)
        self.assertEqual(result["writes"][0]["receipt"]["status"], "written")
        self.assertIn("cleanup_restore_native", result)
        self.assertTrue(self.input)
        self.assertEqual(len(self.requests), 3)

    def test_opaque_tool_output_is_not_json_evidence(self):
        output = self.root / "evidence/opaque"
        output.mkdir()
        sample = self.sample()
        def run(command, **kwargs):
            self.assertEqual(command[-1], "/run/evidence/opaque/check.native.json")
            (output / "check.native.json").write_text(json.dumps(sample))
            return subprocess.CompletedProcess(command, 0, b"\xffopaque stdout", b"diagnostic")
        with patch.object(subprocess, "run", run):
            actual = caller.native_read(self.proof, output, "check")
        self.assertEqual(actual, sample)

    def test_actual_exchange_protocol_and_uncertainty(self):
        output = self.root / "evidence/exchange"
        output.mkdir()
        for index, status in enumerate(["written", "publication_error_state_may_be_uncertain"]):
            request = dict(case_id="test-" + str(index), action="publish")
            body = (json.dumps(request, sort_keys=True) + "\n").encode()
            receipt = dict(case_id=request["case_id"], status=status, result={},
                           request_sha256=hashlib.sha256(body).hexdigest(),
                           binary_sha256=self.proof["binary_sha256"], source_digest=self.proof["source_digest"])
            (self.root / "probe/receipts.jsonl").write_text(json.dumps(receipt) + "\n")
            if index == 0:
                actual = caller.exchange(self.root, self.proof, request, output)
                self.assertEqual(actual["status"], "written")
            else:
                with self.assertRaises(caller.UncertainWrite):
                    caller.exchange(self.root, self.proof, request, output)
            self.assertEqual((self.root / "probe/request.json").read_bytes(), body)


if __name__ == "__main__":
    unittest.main()
