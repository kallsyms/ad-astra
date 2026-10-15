import copy
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_inactivity_assist as assist
from test_inactivity_probe import ReadOnlyClient


class WritableClient(ReadOnlyClient):
    def __init__(self, ready=0):
        super().__init__(ready=ready)
        self.values.update(assist.TIMER_OPCODES)
        self.values[0x01ABF3EC] = 0
        self.values[0x01B6AFA0] = 1
        for address in (0x01B6B2A0, 0x01B6B2B0, 0x01B6B2B8):
            self.values[address] = 1000
        self.values[0x01B6B2A8] = 0
        self.values[0x01B6B2AC] = 4
        for index in range(21):
            self.values[0x01B6B1E4 + index] = 0
            self.values[0x01B6B1FA + index * 2] = 0
        self.writes = []
        self.fail_after_write = False

    def write(self, name, address, value):
        self.writes.append((name, address, value))
        self.values[address] = value
        if self.fail_after_write:
            raise RuntimeError("PINE response lost after application")


class InactivityAssistTests(unittest.TestCase):
    def setUp(self):
        self.client = WritableClient()
        self.process = [123, 456]
        self.events = []

    def identity(self):
        return self.process

    def record(self, event, **values):
        if event == "planned":
            self.assertEqual(self.client.writes, [])
        self.events.append(dict(event=event, **values))

    def install(self):
        return assist.install(self.client, self.identity, self.record, selected_user=0)

    def restore(self, receipt):
        assist.restore(self.client, self.identity, receipt, self.record)

    def test_selected_duration_only_with_fallback_clock_and_restore(self):
        before = copy.deepcopy(self.client.values)
        receipt = self.install()
        self.assertEqual(receipt["offset"], 0x94)
        self.assertEqual(self.client.writes, [("write32", 0x30033174, 43200000)])
        self.assertEqual([entry["event"] for entry in self.events],
                         ["planned", "write_call_returned", "applied"])
        changed = {address for address, value in before.items()
                   if self.client.values[address] != value}
        self.assertEqual(changed, {0x30033174})
        self.restore(receipt)
        self.assertEqual(self.client.values, before)
        self.assertEqual(self.events[-1]["event"], "restored")

    def test_each_typed_substate_uses_its_own_observed_field(self):
        for substate, offset in enumerate(assist.SELECTED_OFFSETS):
            with self.subTest(substate=substate):
                self.setUp()
                self.client.values[0x01ABF3EC] = substate
                self.client.values[0x300330E0 + offset] = 900000
                receipt = self.install()
                self.assertEqual(receipt["offset"], offset)
                self.assertEqual(self.client.writes[0][1], 0x300330E0 + offset)

    def test_non900000_zero_negative_and_already_extended_refuse(self):
        for value in (0, 600000, 43200000, 0x80000000):
            with self.subTest(value=value):
                self.setUp()
                self.client.values[0x30033174] = value
                with self.assertRaises(RuntimeError):
                    self.install()
                self.assertEqual(self.client.writes, [])

    def test_wrong_user_stage_opcode_and_missing_user_refuse(self):
        for address, value in ((0x3001033C, 1), (0x30020118, 27),
                               (0x0035EBFC, 0), (0x01B6AF80, 0)):
            with self.subTest(address=address):
                self.setUp()
                self.client.values[address] = value
                with self.assertRaises(RuntimeError):
                    self.install()
                self.assertEqual(self.client.writes, [])

    def test_change_after_durable_plan_refuses_before_write(self):
        def change_substate(event, **values):
            self.record(event, **values)
            if event == "planned":
                self.client.values[0x01ABF3EC] = 1
        with self.assertRaisesRegex(RuntimeError, "admission changed"):
            assist.install(self.client, self.identity, change_substate, selected_user=0)
        self.assertEqual(self.client.writes, [])
        self.assertEqual(self.events[0]["event"], "planned")

    def test_journal_failure_happens_before_any_write(self):
        def unavailable_journal(_event, **_values):
            raise OSError("journal flush failed")
        with self.assertRaises(OSError):
            assist.install(self.client, self.identity, unavailable_journal, selected_user=0)
        self.assertEqual(self.client.writes, [])

    def test_process_config_or_executable_change_never_restores(self):
        changes = ("process", "configuration", "executable", "controller")
        for changed in changes:
            with self.subTest(changed=changed):
                self.setUp()
                receipt = self.install()
                if changed == "process":
                    self.process[1] += 1
                elif changed == "configuration":
                    self.client.values[0x01A1D2E4] += 4
                    for offset in assist.TIMER_OFFSETS:
                        self.client.values[0x300330E4 + offset] = 900000
                elif changed == "controller":
                    self.client.values[0x01ABC89C] += 4
                else:
                    self.client.query_string = lambda name: "wrong executable"
                with self.assertRaises(RuntimeError):
                    self.restore(receipt)
                self.assertEqual(len(self.client.writes), 1)

    def test_external_duration_or_sibling_policy_change_is_preserved(self):
        for address, value in ((0x30033174, 300000), (0x30033178, 700000)):
            with self.subTest(address=address):
                self.setUp()
                receipt = self.install()
                self.client.values[address] = value
                with self.assertRaisesRegex(RuntimeError, "values changed"):
                    self.restore(receipt)
                self.assertEqual(self.client.values[address], value)
                self.assertEqual(len(self.client.writes), 1)

    def test_teardown_can_restore_after_stage_and_substate_change(self):
        receipt = self.install()
        self.client.values[0x30020118] = 27
        self.client.values[0x01ABF3EC] = 1
        self.restore(receipt)
        self.assertEqual(self.client.values[receipt["address"]], 900000)

    def test_paused_maintenance_preserves_exact_owned_duration_without_writing(self):
        receipt = self.install()
        before = copy.deepcopy(self.client.values)
        writes = list(self.client.writes)
        self.client.status = lambda: {"status": "paused"}
        assist.maintain(self.client, self.identity, receipt)
        self.assertEqual(self.client.values, before)
        self.assertEqual(self.client.writes, writes)
        with self.assertRaisesRegex(RuntimeError, "running supported"):
            self.restore(receipt)
        with self.assertRaises(RuntimeError):
            self.install()
        self.assertEqual(self.client.writes, writes)

    def test_paused_maintenance_still_refuses_changed_process_and_policy(self):
        for changed in ("process", "duration", "user", "stage", "executable"):
            with self.subTest(changed=changed):
                self.setUp()
                receipt = self.install()
                self.client.status = lambda: {"status": "paused"}
                if changed == "process":
                    self.process[1] += 1
                elif changed == "duration":
                    self.client.values[receipt["address"]] = 700000
                elif changed == "user":
                    self.client.values[0x3001033C] = 1
                elif changed == "stage":
                    self.client.values[0x30020118] = 27
                else:
                    self.client.query_string = lambda name: "wrong executable"
                with self.assertRaises(RuntimeError):
                    assist.maintain(self.client, self.identity, receipt)
                self.assertEqual(len(self.client.writes), 1)

    def test_already_original_needs_no_second_write(self):
        receipt = self.install()
        self.client.values[receipt["address"]] = 900000
        self.restore(receipt)
        self.assertEqual(len(self.client.writes), 1)
        self.assertEqual(self.events[-1]["event"], "already_original")

    def test_uncertain_applied_write_has_durable_restorable_plan(self):
        self.client.fail_after_write = True
        with self.assertRaisesRegex(RuntimeError, "response lost"):
            self.install()
        self.assertTrue(self.events[-1]["application_unknown"])
        receipt = self.events[0]["receipt"]
        self.client.fail_after_write = False
        self.restore(receipt)
        self.assertEqual([write[2] for write in self.client.writes], [43200000, 900000])

    def test_uncertain_unapplied_write_is_not_retried(self):
        def failed_write(name, address, value):
            self.client.writes.append((name, address, value))
            raise RuntimeError("transport failed before application")
        self.client.write = failed_write
        with self.assertRaises(RuntimeError):
            self.install()
        self.restore(self.events[0]["receipt"])
        self.assertEqual(len(self.client.writes), 1)
        self.assertEqual(self.events[-1]["event"], "already_original")

    def test_failed_restore_is_not_retried(self):
        receipt = self.install()
        self.client.fail_after_write = True
        with self.assertRaises(RuntimeError):
            self.restore(receipt)
        self.assertEqual(len(self.client.writes), 2)
        self.assertEqual(self.events[-1]["event"], "restore_write_failed")

    def test_verification_failure_preserves_plan_without_install_retry(self):
        original_write = self.client.write
        def changed_after_write(name, address, value):
            original_write(name, address, value)
            self.client.values[0x30033178] = 700000
        self.client.write = changed_after_write
        with self.assertRaisesRegex(RuntimeError, "values changed"):
            self.install()
        with self.assertRaisesRegex(RuntimeError, "values changed"):
            self.restore(self.events[0]["receipt"])
        self.assertEqual(len(self.client.writes), 1)

    def test_invalid_or_forged_field_receipt_cannot_write(self):
        receipt = self.install()
        receipt["address"] += 4
        with self.assertRaisesRegex(RuntimeError, "receipt configuration"):
            self.restore(receipt)
        self.assertEqual(len(self.client.writes), 1)

    def test_process_lock_excludes_assists_without_controller_ownership(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            with assist.locked_duration((123, 456), directory=directory):
                with self.assertRaisesRegex(RuntimeError, "another duration assist"):
                    assist.locked_duration((123, 456), directory=directory)
                with assist.locked_duration((123, 457), directory=directory):
                    pass
            with assist.locked_duration((123, 456), directory=directory):
                pass

    def test_signed32_safe_value_and_guards_match_independent_native_fixture(self):
        self.assertLess(assist.EXTENDED_MS, 2**31)
        self.assertEqual(assist.EXTENDED_MS, 12 * 60 * 60 * 1000)
        fixture = json.loads((Path(__file__).resolve().parents[2]
                              / "testdata/research/rpcs3/analysis/20261009-client-inactivity"
                              / "native-input-watchdog-contract.json").read_text())
        for address, opcode in assist.TIMER_OPCODES.items():
            matches = []
            for span in fixture["native_spans"]:
                start = int(span["address"], 16)
                raw = bytes.fromhex(span["hex"])
                if start <= address and address + 4 <= start + len(raw):
                    matches.append(raw[address - start:address - start + 4])
            self.assertEqual(matches, [opcode.to_bytes(4, "big")])

    def run_main(self, directory, *, sleep=None, monotonic=None):
        import rpcs3_assist_probe
        import rpcs3ctl
        import rpcs3_transition_state
        output = Path(directory) / "new-journal.jsonl"
        with (mock.patch.object(sys, "argv", ["assist", "--pid", "123", "--seconds", "1",
                                             "--output", str(output)]),
              mock.patch.object(rpcs3ctl, "PineClient", return_value=self.client),
              mock.patch.object(rpcs3_assist_probe, "process_identity", side_effect=self.identity),
              mock.patch.object(rpcs3_transition_state, "verify_peer"),
              mock.patch.object(assist.signal, "signal"),
              mock.patch.object(assist.time, "sleep", side_effect=sleep),
              mock.patch.object(assist.time, "monotonic", side_effect=monotonic),
              mock.patch("builtins.print")):
            return assist.main()

    def test_actual_cli_duration_exit_restores_and_preserves_durable_order(self):
        with tempfile.TemporaryDirectory() as temporary:
            self.assertEqual(self.run_main(temporary, monotonic=[0, 0, 0, 2]), 0)
            entries = [json.loads(line) for line in (Path(temporary) / "new-journal.jsonl")
                       .read_text().splitlines()]
            events = [entry["event"] for entry in entries]
            self.assertLess(events.index("planned"), events.index("write_call_returned"))
            self.assertEqual(events[-1], "restored")
            self.assertEqual([write[2] for write in self.client.writes], [43200000, 900000])

    def test_actual_cli_guard_loss_restores_after_gameplay_stage_exit(self):
        def exit_gameplay(_seconds):
            self.client.values[0x30020118] = 27
        with tempfile.TemporaryDirectory() as temporary:
            with self.assertRaisesRegex(RuntimeError, "gameplay stage"):
                self.run_main(temporary, sleep=exit_gameplay, monotonic=[0, 0, 0])
            self.assertEqual([write[2] for write in self.client.writes], [43200000, 900000])

    def test_actual_cli_clock_ready_transition_does_not_change_duration_ownership(self):
        def clock_becomes_ready(_seconds):
            self.client.values[0x01A1D670] = 1
            self.client.values[0x01A1D678] = 6000
        with tempfile.TemporaryDirectory() as temporary:
            self.assertEqual(self.run_main(temporary, sleep=clock_becomes_ready,
                                           monotonic=[0, 0, 0, 2]), 0)
            self.assertEqual([write[2] for write in self.client.writes], [43200000, 900000])

    def test_config_only_monitor_rejects_real_policy_or_instance_changes(self):
        for address, value in ((0x30033174, 900000), (0x3001033C, 1),
                               (0x01ABF3EC, 1), (0x01B6AF80, 0),
                               (0x0035EC0C, 0), (0x01ABC89C, 0x30020004)):
            with self.subTest(address=address):
                self.setUp()
                receipt = self.install()
                self.client.values[address] = value
                with self.assertRaises(RuntimeError):
                    assist.maintain(self.client, self.identity, receipt)
                self.assertEqual(len(self.client.writes), 1)
        self.setUp()
        receipt = self.install()
        self.process[1] += 1
        with self.assertRaisesRegex(RuntimeError, "lifetime changed"):
            assist.maintain(self.client, self.identity, receipt)

    def test_actual_cli_uncertain_install_restores_without_reinstall(self):
        self.client.fail_after_write = True
        initial_write = self.client.write
        def uncertain_once(name, address, value):
            try:
                return initial_write(name, address, value)
            finally:
                self.client.fail_after_write = False
        self.client.write = uncertain_once
        with tempfile.TemporaryDirectory() as temporary:
            with self.assertRaisesRegex(RuntimeError, "response lost"):
                self.run_main(temporary, monotonic=[0])
            self.assertEqual([write[2] for write in self.client.writes], [43200000, 900000])


if __name__ == "__main__":
    unittest.main()
