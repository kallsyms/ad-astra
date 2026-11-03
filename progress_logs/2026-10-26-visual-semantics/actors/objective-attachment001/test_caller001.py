#!/usr/bin/env python3
"""Focused serialized-receipt and finite recovery cases; no native access."""
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch


HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("attachment_trial", HERE / "run_attachment001.py")
caller = importlib.util.module_from_spec(spec)
spec.loader.exec_module(caller)


class CallerCases(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        root = Path(self.directory.name)
        (root / "probe").mkdir()
        (root / "runtime-environment001.json").write_text(json.dumps({
            "DISPLAY": ":99", "XDG_CONFIG_HOME": "/run/client", "RPCS3_BIN": "/run/bin/rpcs3",
            "RPCS3_RUNTIME_LOG": "/run/client/rpcs3/RPCS3.log"}))
        self.trial = caller.Trial(root, "owned-client", dict(binary_sha256="binary", source_digest="source",
                                                          server_container="owned-server"), dict(pid=123))
        self.trial.session = "same-admission"
        self.trial.admission = {"session_id": "same-admission", "generation": 2, "epoch": 1}
        self.trial.baseline = dict(AIObjective=dict(Registry=0x4C63792C, Family=3, Index=1),
                                   DesiredMemberCounts=[5, 0], Generation=1, SpawnSeed=3773021793,
                                   Unknown68=6, ObjectiveAttachment=4, Unknown75=2)

    def serialized_receipt(self, status="written", wrong_source=False):
        original_replace = caller.os.replace
        publications = []

        def publish(source, destination):
            original_replace(source, destination)
            request_blob = destination.read_bytes()
            request = json.loads(request_blob)
            publications.append(request)
            result = dict(self.trial.admission)
            expected = dict(self.trial.baseline)
            if request["action"] == "publish":
                expected["ObjectiveAttachment"] = request["value"]
            result["committed"] = expected
            receipt = dict(case_id=request["case_id"], request=request,
                           request_sha256=caller.hashlib.sha256(request_blob).hexdigest(),
                           binary_sha256="binary", source_digest="foreign" if wrong_source else "source",
                           status=status, result=result)
            with (self.trial.root / "probe/receipts.jsonl").open("a") as stream:
                stream.write(json.dumps(dict(receipt, status="planned")) + "\n")
                stream.write(json.dumps(receipt) + "\n")
        return publications, publish

    def test_written_receipt_decodes_whole_sole_field_and_no_retry(self):
        publications, publish = self.serialized_receipt()
        with patch.object(caller.os, "replace", publish):
            result = self.trial.request("publish", "B", -1)
        self.assertEqual(len(publications), 1)
        self.assertEqual(self.trial.last_written, -1)
        held = dict(result["committed"], ObjectiveAttachment=4)
        self.assertEqual(held, self.trial.baseline)

    def test_uncertain_written_outcome_is_not_retried(self):
        publications, publish = self.serialized_receipt("publication_error_state_may_be_uncertain")
        with patch.object(caller.os, "replace", publish), self.assertRaises(caller.UncertainPublication):
            self.trial.request("publish", "B", -1)
        self.assertEqual(len(publications), 1)
        self.assertTrue(self.trial.field_write_attempted)
        self.assertEqual(self.trial.last_written, 4)

    def test_foreign_source_receipt_never_qualifies(self):
        publications, publish = self.serialized_receipt(wrong_source=True)
        with patch.object(caller.os, "replace", publish), self.assertRaisesRegex(RuntimeError, "identity differs"):
            self.trial.request("publish", "B", -1)
        self.assertEqual(len(publications), 1)
        self.assertEqual(self.trial.last_written, 4)

    def test_delayed_native_application_polls_reads_only(self):
        values = iter([(4, 4, True), (-1, 4, True), (-1, -1, True), (-1, -1, False)])
        count = [0]

        def native(label, cap=8):
            count[0] += 1
            a, cache, linked = next(values)
            return dict(authority={"ObjectiveAttachment": a}, cached_attachment=cache,
                        linked_in_row4=linked, tick=count[0] * 30, completed_buffer_sequence=count[0])
        with patch.object(self.trial, "native", native), patch.object(caller.time, "sleep"):
            result = self.trial.applied("B", -1, 4)
        self.assertEqual(count[0], 4)
        self.assertEqual(result["cached_attachment"], -1)
        self.assertFalse((self.trial.root / "probe/request.json").exists())

    def test_foreign_native_tuple_refuses_instead_of_waiting(self):
        native = dict(authority={"ObjectiveAttachment": 0}, cached_attachment=0,
                      linked_in_row4=True, tick=30, completed_buffer_sequence=1)
        with patch.object(self.trial, "native", return_value=native), self.assertRaises(caller.NativeGuardFailure):
            self.trial.applied("B", -1, 4)

    def test_known_lag_timeout_gets_one_immediate_cleanup_even_if_cleanup_times_out(self):
        self.trial.last_written = -1
        native = dict(authority={"ObjectiveAttachment": -1}, cached_attachment=-1,
                      linked_in_row4=False, tick=30, completed_buffer_sequence=1)
        publications, publish = self.serialized_receipt()
        with patch.object(caller.os, "replace", publish), patch.object(self.trial, "native", return_value=native), \
                patch.object(self.trial, "applied", side_effect=caller.NativeApplyTimeout("cleanup lag")):
            with self.assertRaises(caller.NativeApplyTimeout):
                self.trial.cleanup()
            self.trial.cleanup()
        self.assertEqual([p["action"] for p in publications], ["restore"])
        self.assertTrue(self.trial.cleanup_started)

    def test_source_loss_before_cleanup_never_publishes(self):
        self.trial.last_written = -1
        with patch.object(self.trial, "native", side_effect=caller.NativeGuardFailure("owner replaced")), \
                self.assertRaises(caller.NativeGuardFailure):
            self.trial.cleanup()
        self.assertFalse((self.trial.root / "probe/request.json").exists())

    def test_every_client_subprocess_uses_the_shared_runtime_environment(self):
        command = self.trial.command(["python3", "/run/tools/rpcs3ctl.py", "status"])
        for key, value in self.trial.env.items():
            position = command.index(key + "=" + value)
            self.assertEqual(command[position - 1], "-e")
        self.assertEqual(command[-4:], ["owned-client", "python3", "/run/tools/rpcs3ctl.py", "status"])


if __name__ == "__main__":
    unittest.main()
