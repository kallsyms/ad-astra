"""Serialized acknowledgements and bounded recovery; no native controls."""
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import Mock, patch
from types import SimpleNamespace

import run_toggle014 as caller
import toggle_contract001 as contract


def actor(enabled=True, revision=1):
    return dict(Generation=1, Unknown04=0, Unknown05=0, Enabled=True, Route=None, Passengers=None,
                Commands=dict(Revision=revision, StartingCursor=0,
                              Entries=[dict(Key=dict(NameHash=0x1702F77D, Enabled=enabled),
                                            Value=dict(Schema=0x808007B3))]))


def toggle(enabled=True):
    return dict(interface_reference=0x12345001, initial_names=[],
                retained_names=[0x1702F77D] if enabled else [],
                mask_hex="0000020000000000" if enabled else "0000000000000000",
                named_input_present=enabled, interface_row41_selected=enabled)


class CallerCases(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        (root / "probe").mkdir()
        (root / "runtime-environment001.json").write_text(json.dumps(dict(
            DISPLAY=":99", XDG_CONFIG_HOME="/run/client", RPCS3_BIN="/run/bin/rpcn34/rpcs3",
            RPCS3_RUNTIME_LOG="/run/client/rpcs3/RPCS3.log")))
        self.trial = caller.Trial(root, "owned-client", dict(pid=123, start_ticks=456, guardian=789, binary_sha256="binary", source_digest="source",
                                                          server_container="owned-server"), "compare")
        self.trial.session = "same-session"
        self.trial.admission = dict(session_id="same-session", generation=2)
        self.trial.baseline = self.trial.current = actor()

    def receipts(self, status="written"):
        original_replace = caller.os.replace
        publications = []

        def replace(source, destination):
            original_replace(source, destination)
            blob = destination.read_bytes()
            request = json.loads(blob)
            publications.append(request)
            enabled = request.get("value", actor()["Commands"])["Entries"][0]["Key"]["Enabled"]
            revision = request["parameters"]["expected_revision"] + 1
            result = dict(self.trial.admission, committed=actor(enabled, revision))
            receipt = dict(case_id=request["case_id"], request_sha256=hashlib.sha256(blob).hexdigest(),
                           binary_sha256="binary", source_digest="source", status=status, result=result)
            with (self.trial.root / "probe/receipts.jsonl").open("a") as stream:
                stream.write(json.dumps(dict(receipt, status="planned")) + "\n")
                stream.write(json.dumps(receipt) + "\n")
        return publications, replace

    def test_whole_acknowledged_roundtrip_keeps_actor_and_fresh_revision(self):
        publications, replace = self.receipts()
        with patch.object(caller.os, "replace", replace):
            self.trial.request("publish", "B", False)
            self.trial.request("restore", "A2")
        self.assertEqual([x["parameters"] for x in publications], [
            dict(expected_revision=1, expected_enabled=True), dict(expected_revision=2, expected_enabled=False)])
        self.assertEqual(self.trial.current, actor(True, 3))
        self.assertEqual(len(publications), 2)

    def test_uncertain_ack_has_one_publication_and_no_adopted_state(self):
        publications, replace = self.receipts("publication_error_state_may_be_uncertain")
        with patch.object(caller.os, "replace", replace), self.assertRaises(caller.UncertainPublication):
            self.trial.request("publish", "B", False)
        self.assertEqual(len(publications), 1)
        self.assertEqual(self.trial.current, actor())
        self.assertTrue(self.trial.last_written)

    def test_native_lag_accepts_only_source_ordered_reads(self):
        pairs = iter([(True, True), (False, True), (False, False)])
        times = iter([10, 11, 12])

        def sample(**unused):
            tick = next(times)
            return dict(time=tick, native_clock=dict(tick=tick)), next(pairs)

        with patch.object(self.trial, "sample", sample):
            result = self.trial.applied(True, False, "B")
        self.assertEqual(result["time"], 12)
        self.assertFalse((self.trial.root / "probe/request.json").exists())

    def test_foreign_sibling_input_or_mask_never_qualifies(self):
        for field, value in (("retained_names", [0x1702F77D, 123]), ("mask_hex", "0000020000000001")):
            with self.subTest(field=field):
                foreign = toggle()
                foreign[field] = value
                with self.assertRaisesRegex(RuntimeError, "foreign"):
                    contract.native_pair(foreign, toggle())
        changed = actor(False, 2)
        changed["Generation"] = 2
        with self.assertRaisesRegex(RuntimeError, "whole committed"):
            contract.committed(actor(), changed, False)

    def test_immediate_cleanup_is_single_even_when_cleanup_application_times_out(self):
        self.trial.current = actor(False, 2)
        self.trial.last_written = False
        publications, replace = self.receipts()
        with patch.object(caller.os, "replace", replace), \
                patch.object(self.trial, "sample", return_value=({}, (False, True))), \
                patch.object(self.trial, "applied", side_effect=caller.KnownActionFailure("restore lag")):
            with self.assertRaises(caller.KnownActionFailure):
                self.trial.cleanup()
            self.trial.cleanup()
        self.assertEqual([x["action"] for x in publications], ["restore"])
        self.assertTrue(self.trial.cleanup_started)

    def test_source_loss_before_cleanup_cannot_publish(self):
        self.trial.last_written = False
        with patch.object(self.trial, "sample", side_effect=caller.NativeGuardFailure("owner changed")), \
                self.assertRaises(caller.NativeGuardFailure):
            self.trial.cleanup()
        self.assertFalse((self.trial.root / "probe/request.json").exists())

    def test_sustained_fire_retains_zero_row_even_when_latest_has_recovered(self):
        self.trial.identity = "same"
        self.trial.native_baseline = toggle()
        full = dict(status="qualified", time=101, toggle=toggle(), pools=dict(fractions=[1, 1, 0, 0, 0, 1, 1],
                    target=dict(owner=99)), native_clock=dict(tick=3030), sample_started_unix=101)
        zero = dict(full, time=102, pools=dict(fractions=[1, 0, 0, 0, 0, 1, 0]))
        recovered = dict(full, time=103)
        def fire_once(arguments, cap=None):
            self.trial.sample_path.write_text("\n".join(json.dumps(row) for row in [zero, recovered]) + "\n")
            if "--output" in arguments:
                (self.trial.output / "camera-positive-baseline.jsonl").write_text(
                    json.dumps(dict(status="controller", time=100)) + "\n")
            return SimpleNamespace(stdout='pad pressed square\n{"status":"normally_prepared"}\n')
        with patch.object(self.trial, "sample", side_effect=[(full, (True, True)), (recovered, (True, True))]) as sample, \
                patch.object(self.trial, "native_identity", return_value="same"), \
                patch.object(self.trial, "run", side_effect=fire_once) as run, \
                patch.object(self.trial, "pad_clear") as clear, patch.object(self.trial, "screenshot"), \
                patch.object(caller.time, "time", return_value=100), patch.object(caller.time, "sleep"):

            result = self.trial.fire(True, "positive-baseline", cap=13)
        self.assertEqual(result, zero)
        self.assertEqual(sample.call_count, 2)
        self.assertEqual(run.call_count, 2)
        self.assertEqual(run.call_args_list[0].args[0], ["python3", "/run/local-tools/fire_sequence004.py", "prepare", "--pid", "123", "--start-ticks", "456", "--guardian", "789"])
        argv = run.call_args.args[0]
        self.assertEqual(argv[:2], ["python3", "/run/local-tools/aim_fire008.py"])
        self.assertEqual(float(argv[argv.index("--seconds") + 1]), 13)
        self.assertEqual(float(argv[argv.index("--wait-seconds") + 1]), 12)
        self.assertEqual(run.call_args.kwargs["cap"], 28)
        clear.assert_called_once()

    def test_zero_during_lane_wait_does_not_qualify_as_fire_result(self):
        self.trial.identity = "same"
        self.trial.native_baseline = toggle()
        full = dict(status="qualified", time=101, toggle=toggle(), pools=dict(fractions=[1, 1, 0, 0, 0, 1, 1],
                    target=dict(owner=99)), native_clock=dict(tick=3030), sample_started_unix=101)
        waiting_zero = dict(full, time=102, pools=dict(fractions=[1, 0, 0, 0, 0, 1, 0]))
        after = dict(full, time=104, sample_started_unix=104)

        def run(arguments, cap=None):
            self.trial.sample_path.write_text("\n".join(json.dumps(row) for row in [waiting_zero, after]) + "\n")
            if "--output" in arguments:
                (self.trial.output / "camera-delayed.jsonl").write_text(
                    json.dumps(dict(status="controller", time=103)) + "\n")
            return SimpleNamespace(stdout="ordinary tool output")

        with patch.object(self.trial, "sample", side_effect=[(full, (True, True)), (after, (True, True))]), \
                patch.object(self.trial, "native_identity", return_value="same"), \
                patch.object(self.trial, "run", side_effect=run), patch.object(self.trial, "pad_clear"), \
                patch.object(self.trial, "screenshot"), patch.object(caller.time, "time", return_value=100):
            self.assertIsNone(self.trial.fire(True, "delayed"))
        self.assertEqual(self.trial.last_fire_started, 103)

    def test_repeated_reader_timestamp_waits_for_fresh_row(self):
        self.trial.reader = Mock()
        self.trial.reader.poll.return_value = None
        self.trial.native_baseline = toggle()
        self.trial.identity = "same"
        self.trial.last_sample_time = 99
        old = dict(status="qualified", time=99, toggle=toggle(), native_clock=dict(tick=2970))
        fresh = dict(old, time=100, native_clock=dict(tick=3000))
        self.trial.sample_path.write_text(json.dumps(old) + "\n")
        def publish_next(unused):
            self.trial.sample_path.write_text(json.dumps(old) + "\n" + json.dumps(fresh) + "\n")
        with patch.object(self.trial, "native_identity", return_value="same"), \
                patch.object(caller.time, "time", return_value=100), \
                patch.object(caller.time, "sleep", side_effect=publish_next) as sleep:
            result = self.trial.applied(True, True, "fresh-clock", cap=1)
        self.assertEqual(result["time"], 100)
        self.assertEqual(result["native_clock"]["tick"], 3000)
        sleep.assert_called_once()

    def test_repeated_reader_timestamp_refuses_with_bounded_guard(self):
        self.trial.reader = Mock()
        self.trial.reader.poll.return_value = None
        self.trial.native_baseline = toggle()
        self.trial.identity = "same"
        self.trial.last_sample_time = 99
        self.trial.sample_path.write_text(json.dumps(dict(status="qualified", time=99,
            toggle=toggle(), native_clock=dict(tick=2970))) + "\n")
        with patch.object(self.trial, "native_identity", return_value="same"), \
                patch.object(caller.time, "time", return_value=100), \
                patch.object(caller.time, "sleep"), \
                patch.object(caller.time, "monotonic", side_effect=[1, 1, 1, 1, 2]), \
                self.assertRaisesRegex(caller.NativeGuardFailure, "no new complete native observation"):
            self.trial.applied(True, True, "stale-clock", cap=.1)

    def test_shared_environment_is_on_every_guest_command(self):
        command = self.trial.command(["python3", "/run/tools/rpcs3ctl.py", "status"])
        for key, value in self.trial.env.items():
            index = command.index(key + "=" + value)
            self.assertEqual(command[index - 1], "-e")
        self.assertEqual(command[-4:], ["owned-client", "python3", "/run/tools/rpcs3ctl.py", "status"])


if __name__ == "__main__":
    unittest.main()
