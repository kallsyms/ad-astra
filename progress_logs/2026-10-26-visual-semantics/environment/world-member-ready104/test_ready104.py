import copy
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

import read_ready104 as READER


class Memory:
    def __init__(self):
        self.bytes = {}
        self.calls = 0

    def put(self, address, value, size=4):
        for offset, byte in enumerate(value.to_bytes(size, "big")):
            self.bytes[address + offset] = byte

    def read(self, operation, address):
        self.calls += 1
        size = {"read8": 1, "read32": 4}[operation]
        return int.from_bytes(bytes(self.bytes.get(address + offset, 0)
                                    for offset in range(size)), "big")

    def read_many(self, requests):
        return [self.read(operation, address) for operation, address in requests]


class ReadyDiscoveryTests(unittest.TestCase):
    def setUp(self):
        self.client = Memory()
        self.outer, self.controller = 0x60001000, 0x60010000
        self.config, self.options, self.tail = 0x60040000, 0x60050000, 0x60051000
        values = [self.outer, self.controller, self.options, self.tail, self.config]
        for address, value in zip(READER.GLOBALS.values(), values):
            self.client.put(address, value)
        self.slot = self.controller + 2 * 0x6368
        self.client.put(self.controller + 0x80, 1, 1)
        self.client.put(self.slot + 0x88, 1)
        self.client.put(self.slot + 0xA8, 1, 1)
        self.client.put(self.slot + 0xA9, 1, 1)
        self.client.put(self.config + 0x2085, 1, 1)
        for offset, value, size in [(0x89, 2, 1), (0x8A, 8, 1), (0x98, 24, 4),
                                    (0x138, 24, 4), (0x1D0, 3, 1), (0x3B4, 2, 4),
                                    (0x490, 24, 4), (0x499, 1, 1), (0x4CA, 3, 1)]:
            self.client.put(self.outer + offset, value, size)

    def test_pre_world_coherent_false_and_true_are_observations_without_player(self):
        for ready in (0, 1):
            with self.subTest(ready=ready):
                self.client.put(self.outer + 0x4A9, ready, 1)
                sample = READER.coherent_sample(self.client)
                self.assertTrue(sample["values"]["native_status1"])
                self.assertTrue(sample["values"]["possible_ready_interval"])
                self.assertEqual(sample["values"]["cached_ready"], ready)
        # The fake offers only read/read_many; no input, writes, guest calls,
        # camera, body or player-root API is available or required.

    def test_independent_gates_or_alternate_routes_do_not_qualify(self):
        controls = [
            (self.outer + 0x499, 2, 1), (self.outer + 0x81, 1, 1),
            (self.outer + 0x80, 1, 1), (self.outer + 0x89, 9, 1),
            (self.outer + 0x8A, 0x28, 1), (self.outer + 0x8A, 0x48, 1),
            (self.outer + 0x8A, 0, 1), (self.outer + 0x490, 25, 4),
            (self.outer + 0x1D0, 4, 1), (self.outer + 0x4A9, 2, 1),
            (self.controller + 0x80, 0, 1), (self.slot + 0x88, 0xFFFFFFFF, 4),
            (self.slot + 0xA8, 0, 1), (self.slot + 0xA9, 2, 1),
            (self.config + 0x2085, 0, 1),
        ]
        baseline = copy.deepcopy(self.client.bytes)
        for address, value, size in controls:
            with self.subTest(address=hex(address), value=value):
                self.client.bytes = copy.deepcopy(baseline)
                self.client.put(address, value, size)
                self.assertFalse(READER.coherent_sample(self.client)["values"]["possible_ready_interval"])

    def test_tail_predicate_reads_entire_word_including_low_nonzero_byte(self):
        self.client.put(self.options, 1, 1)
        self.client.put(self.tail, 1)
        sample = READER.coherent_sample(self.client)["values"]
        self.assertTrue(sample["global_connection_predicate"])
        self.assertFalse(sample["possible_ready_interval"])

    def test_status1_bit4_and_config_kind0_follow_native_prefix(self):
        self.client.put(self.slot + 0xA9, 4, 1)
        self.assertTrue(READER.snapshot(self.client)["values"]["native_status1"])
        self.client.put(self.slot + 0x88, 0)
        self.assertFalse(READER.snapshot(self.client)["values"]["native_status1"])
        self.client.put(self.config + 0x2084, 1, 1)
        self.assertTrue(READER.snapshot(self.client)["values"]["native_status1"])

    def test_partial_initialization_and_moving_roots_refuse(self):
        baseline = copy.deepcopy(self.client.bytes)
        for address, value in [(READER.GLOBALS["outer"], 0), (self.outer + 0x3B4, 20)]:
            with self.subTest(address=hex(address)):
                self.client.bytes = copy.deepcopy(baseline)
                self.client.put(address, value)
                with self.assertRaises(RuntimeError):
                    READER.coherent_sample(self.client)
        self.client.bytes = baseline
        read_many = self.client.read_many
        count = 0

        def move_root(requests):
            nonlocal count
            count += 1
            if count == 4:
                self.client.put(READER.GLOBALS["outer"], self.outer + 4)
            return read_many(requests)

        self.client.read_many = move_root
        with self.assertRaisesRegex(RuntimeError, "roots changed|double sample"):
            READER.coherent_sample(self.client)

    def test_wrong_process_refuses_before_any_peer_or_native_query(self):
        def forbidden(*args):
            self.fail("wrong process must not contact PINE or query peer")

        with self.assertRaisesRegex(RuntimeError, "leased process changed"):
            READER.guard(object(), (10, 20), lambda: (11, 20), forbidden)

    def test_real_main_cli_filesystem_success_partial_source_and_process_refusals(self):
        source = Path(__file__).with_name("source-proof104.json")
        source_hash = hashlib.sha256(source.read_bytes()).hexdigest()
        baseline = copy.deepcopy(self.client.bytes)
        for variant in ("success", "uninitialized", "wrong-source", "wrong-process"):
            with self.subTest(variant=variant), tempfile.TemporaryDirectory() as temporary:
                self.client.bytes = copy.deepcopy(baseline)
                for row in json.loads(source.read_text())["guard_words"]:
                    self.client.put(int(row["address"], 16), int(row["word"], 16))
                if variant == "wrong-source":
                    self.client.put(0x340230, 0)
                if variant == "uninitialized":
                    self.client.put(READER.GLOBALS["outer"], 0)
                self.client.query_string = lambda name: {
                    "uuid": READER.UUID, "id": "NPUB31202", "game-version": "01.24"
                }[name]
                self.client.status = lambda: {"status": "running"}
                constructed = []

                def client_factory(*args, **kwargs):
                    constructed.append(True)
                    return self.client

                probe = types.ModuleType("rpcs3_assist_probe")
                probe.process_identity = lambda: (10, 20)
                transition = types.ModuleType("rpcs3_transition_state")
                transition.verify_peer = lambda port, pid: self.assertEqual((port, pid), (28012, 10))
                control = types.ModuleType("rpcs3ctl")
                control.PineClient = client_factory
                output = Path(temporary) / "samples.jsonl"
                clock = [0.0]

                def sleep(seconds):
                    clock[0] += seconds

                argv = ["read_ready104.py", "--tools", temporary, "--source", str(source),
                        "--source-sha256", source_hash, "--pid", "11" if variant == "wrong-process" else "10",
                        "--start", "20", "--seconds", "0.01", "--output", str(output)]
                modules = {"rpcs3_assist_probe": probe, "rpcs3_transition_state": transition,
                           "rpcs3ctl": control}
                with patch.object(sys, "argv", argv), patch.dict(sys.modules, modules), \
                        patch.object(READER.time, "monotonic", lambda: clock[0]), \
                        patch.object(READER.time, "sleep", sleep):
                    if variant == "wrong-process":
                        with self.assertRaisesRegex(RuntimeError, "before PINE"):
                            READER.main()
                        self.assertFalse(constructed)
                        self.assertFalse(output.exists())
                        continue
                    if variant == "wrong-source":
                        with self.assertRaises(SystemExit) as exc:
                            READER.main()
                        self.assertEqual(exc.exception.code, 2)
                    else:
                        READER.main()
                records = [json.loads(line) for line in output.read_text().splitlines()]
                self.assertTrue(all(record["writes"] == record["guest_calls"] == 0 for record in records))
                if variant == "wrong-source":
                    self.assertFalse(records[-1]["completed"])
                    self.assertIn("source words", records[-1]["refusal"])
                else:
                    self.assertTrue(records[-1]["completed"])
                    observation = records[0]["observation"]
                    if variant == "success":
                        self.assertTrue(observation["values"]["possible_ready_interval"])
                    else:
                        self.assertFalse(observation["qualified"])


if __name__ == "__main__":
    unittest.main()
