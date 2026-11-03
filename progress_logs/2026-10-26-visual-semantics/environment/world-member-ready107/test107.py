import copy
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import time
from types import SimpleNamespace
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
PRIOR = HERE.parent / "world-member-ready104"
sys.path[:0] = [str(HERE), str(PRIOR)]
import read_ready104 as prior
import test_ready104 as old_controls
import read_ready107 as reader
import trigger107 as trigger


def fixture():
    old = old_controls.ReadyDiscoveryTests("test_pre_world_coherent_false_and_true_are_observations_without_player")
    old.setUp()
    client = old.client
    client.put(old.outer + 0x49A, 2, 1)
    table, manager, external = 0x60060000, 0x60070000, 0x60100000
    for address, value in [(0x01ABC79C, table), (0x01ABC8A4, manager), (0x01ABCA14, external)]:
        client.put(address, value)
    for index in range(4):
        client.put(table + index * 4, index)
    client.put(manager + 0x4E0, 6)
    client.put(manager + 3 * 0x170 + 0x4E0, 0xFFFFFFFF)
    client.put(external, 1, 1)
    record = external + 2 * 0x12208
    client.put(record + 8, 0)
    bank = record + 0x9100 + 0x10
    client.put(bank + 0x8468, 2)
    client.query_string = lambda name: {"uuid": prior.UUID, "id": "NPUB31202", "game-version": "01.24"}[name]
    client.status = lambda: {"status": "running"}
    expected = dict(schema="ready107-trigger-v1", group_selector=2, requested_index=24,
                    generation=3, member_owner=1, member_group=2, ready=False, unix=time.time(),
                    frame_order=123, connection=1, member_slot=0, decoded_memberships=1,
                    prefix_bytes=100, complete_bits_with_padding=8, padding_zero_bits=7,
                    membership_payload_sha256="a" * 64,
                    trace_prefix_sha256="b" * 64)
    return client, expected, old, dict(table=table, manager=manager, external=external, record=record, bank=bank)


class Ready107Tests(unittest.TestCase):
    def test_sensitive_false_and_true_use_real104_predicate_and_creator(self):
        client, expected, _, _ = fixture()
        result = reader.snapshot(client, expected, prior)
        self.assertTrue(result["qualified"], result)
        self.assertTrue(result["sensitive_false_baseline"])
        client.put(0x60001000 + 0x4A9, 1, 1)
        expected["ready"] = True
        result = reader.snapshot(client, expected, prior)
        self.assertTrue(result["qualified"])
        self.assertFalse(result["sensitive_false_baseline"])

    def test_actual_mapping_gates_and_alternate_routes_cannot_be_qualified_away(self):
        edits = [lambda c, o, p: c.put(p["manager"] + 0x4E0, 5),
                 lambda c, o, p: c.put(p["manager"] + 3 * 0x170 + 0x4E0, 6),
                 lambda c, o, p: c.put(p["bank"] + 0x8468, 8),
                 lambda c, o, p: c.put(p["bank"] + 0x8468, 10),
                 lambda c, o, p: c.put(o.outer + 0x81, 1, 1),
                 lambda c, o, p: c.put(o.outer + 0x8A, 0x28, 1),
                 lambda c, o, p: c.put(o.outer + 0x8A, 0x48, 1)]
        for edit in edits:
            client, expected, old, paths = fixture()
            edit(client, old, paths)
            result = reader.snapshot(client, expected, prior)
            self.assertTrue(result["qualified"], result)
            self.assertFalse(result["sensitive_false_baseline"])
        client, expected, old, _ = fixture()
        client.put(old.outer + 0x499, 2, 1)
        expected["member_owner"] = 2
        result = reader.snapshot(client, expected, prior)
        self.assertTrue(result["qualified"])
        self.assertFalse(result["sensitive_false_baseline"])

    def test_uninitialized_foreign_generation_and_unsupported_mapping_refuse(self):
        for address, value in [(0x60001000 + 0x3B4, 0xFFFFFFFF),
                               (0x60001000 + 0x1D0, 4),
                               (0x60001000 + 0x49A, 3),
                               (0x60060000 + 12, 0xFFFFFFFF),
                               (0x60100000 + 2 * 0x12208 + 8, 2)]:
            client, expected, _, _ = fixture()
            size = 1 if address in (0x600011D0, 0x6000149A) else 4
            client.put(address, value, size)
            result = reader.snapshot(client, expected, prior)
            self.assertFalse(result["qualified"], hex(address))
            self.assertIn("projection_head", result)

    def make_deps(self, client):
        calls = []
        deps = SimpleNamespace(prior=prior, process_identity=lambda: (10, 20),
                               verify_peer=lambda *unused: None,
                               PineClient=lambda *args, **kwargs: calls.append(1) or client)
        return deps, calls

    def test_stale_original_and_wrong_process_are_zero_pine(self):
        for stale, process in [(True, (10, 20)), (False, (11, 20))]:
            client, expected, _, _ = fixture()
            if stale:
                expected["unix"] -= 4
            deps, calls = self.make_deps(client)
            deps.process_identity = lambda: process
            with tempfile.TemporaryDirectory() as temporary:
                pid_file = Path(temporary) / "rpcs3.pid"
                pid_file.write_text("10\n")
                with self.assertRaises(RuntimeError):
                    reader.run(SimpleNamespace(pid=10, start=20, pid_file=pid_file),
                               {"guard_words": []}, expected, deps)
            self.assertEqual(calls, [])
            self.assertEqual(client.calls, 0)

    def test_exact_main_cli_temp_files_and_late_source_refusal(self):
        source = json.loads((HERE / "source107.json").read_text())
        for corrupt in (False, True):
            client, expected, _, _ = fixture()
            for row in source["guard_words"]:
                client.put(int(row["address"], 16), int(row["word"], 16))
            if corrupt:
                target = int(source["guard_words"][0]["address"], 16)
                original = client.read_many
                guard_reads = [0]
                def change(requests, target_address=target):
                    if requests and requests[0][1] == target_address:
                        guard_reads[0] += 1
                        if guard_reads[0] == 2:
                            client.put(target_address, 0)
                    return original(requests)
                client.read_many = change
            deps, _ = self.make_deps(client)
            with tempfile.TemporaryDirectory() as temporary:
                root = Path(temporary)
                (root / "source107.json").write_bytes((HERE / "source107.json").read_bytes())
                for name in source["dependencies"]:
                    path = PRIOR / "read_ready104.py" if name == "read_ready104.py" else HERE.parents[3] / name
                    target = root / name
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_bytes(path.read_bytes())
                expected_path = root / "trigger.json"
                expected_path.write_text(json.dumps(expected))
                pid_file = root / "rpcs3.pid"
                pid_file.write_text("10\n")
                output = root / "observed.json"
                argv = ["--input", str(root), "--source-sha256", hashlib.sha256((root / "source107.json").read_bytes()).hexdigest(),
                        "--expected", str(expected_path), "--expected-sha256", hashlib.sha256(expected_path.read_bytes()).hexdigest(),
                        "--pid-file", str(pid_file), "--pid", "10", "--start", "20", "--output", str(output)]
                self.assertEqual(reader.main(argv, lambda *unused: deps), 2 if corrupt else 0)
                value = json.loads(output.read_text())
                self.assertEqual(value["qualified"], not corrupt)
                if not corrupt:
                    self.assertTrue(value["sensitive_false_baseline"])
                old = output.read_bytes()
                with self.assertRaises(FileExistsError):
                    reader.main(argv, lambda *unused: self.fail("occupied output must not construct dependencies"))
                self.assertEqual(output.read_bytes(), old)

    def test_budget_refuses_before_another_request(self):
        client, _, _, _ = fixture()
        clock = [0]
        bounded = reader.LimitedPine(client, lambda: clock[0])
        clock[0] = 2
        with self.assertRaises(RuntimeError):
            bounded.read("read32", 0x01ABC8AC)
        self.assertEqual(client.calls, 0)

    def test_partial_updates_preserve_only_explicit_prior_fields(self):
        old = [dict(offset="a0", present=True, value=[dict(offset="8", present=True, value=42)])]
        absent = [dict(offset="a0", present=False, value=None)]
        self.assertEqual(trigger.merge_value(old, absent), old)
        missing = trigger.merge_value(None, absent)
        with self.assertRaises(ValueError):
            trigger.field(missing, "a0")
        # Dynamic arrays replace at their descriptor-validated new size.
        self.assertEqual(trigger.merge_value([[dict(offset="1", present=True, value=1)]], []), [])

    def test_server_envelope_length_presence_and_zero_tail(self):
        class Bits:
            def __init__(self, data):
                self.data, self.nbit = data, 0
            def u(self, width):
                result = 0
                for _ in range(width):
                    result = (result << 1) | ((self.data[self.nbit // 8] >> (7 - self.nbit % 8)) & 1)
                    self.nbit += 1
                return result
            def remaining(self):
                return len(self.data) * 8 - self.nbit
        class Schema:
            def read(self, bits, handle):
                self.asserted = handle
                return bits.u(3)
        def payload(body=b"\xd0", size=None, opaque=0x93):
            return b"x" * 8 + bytes([opaque]) + (11).to_bytes(4, "big") + (len(body) if size is None else size).to_bytes(4, "big") + body
        self.assertEqual(trigger.decode_body(Schema(), payload(), Bits), (5, 8, 4))
        self.assertEqual(trigger.decode_body(Schema(), payload(opaque=2), Bits), (5, 8, 4))
        for bad in (payload(size=2), payload(b"\xd1"), payload(b"\x50"), payload(b"\xd0\x00")):
            with self.assertRaises(ValueError):
                trigger.decode_body(Schema(), bad, Bits)

    def test_later_retired_target_cannot_reuse_previous_trigger(self):
        records = [dict(frame_order=frame, conn_index=1, direction="server_to_client", id=9,
                        frame_ts=frame, payload_hex="00") for frame in (1, 2)]
        # Envelope filtering is retained; decoding/projection are isolated here
        # to test retirement of an already independently qualified witness.
        payload = b"x" * 8 + b"\x93" + (11).to_bytes(4, "big") + (1).to_bytes(4, "big") + b"\x80"
        for row in records:
            row["payload_hex"] = payload.hex()
        with tempfile.TemporaryDirectory() as temporary:
            trace = Path(temporary) / "original.jsonl"
            trace.write_text("".join(json.dumps(row) + "\n" for row in records))
            with patch.object(trigger, "decode_body", return_value=([], 8, 7)), \
                    patch.object(trigger, "project", side_effect=[dict(requested_index=24), ValueError("retired")]):
                with self.assertRaisesRegex(ValueError, "no explicitly sourced"):
                    trigger.collect(trace, 1, 0, 24, object(), object())


if __name__ == "__main__":
    unittest.main()
