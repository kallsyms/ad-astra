import hashlib
import json
from pathlib import Path
import struct
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_rsxfifo_probe as probe


ROOT = Path(__file__).resolve().parents[2]
CONTRACT = ROOT / "testdata/research/rpcs3/analysis/20261009-winter-fifo-review/be149-code-spans.json"
ELF_FIXTURE = ROOT / "testdata/research/rpcs3/analysis/20261009-winter-fifo-review/be149-elf-program-headers.json"


class FakeClient:
    def __init__(self):
        self.values = dict(probe.OPCODES)
        self.values.update({0x01ABC8AC: 0x30010000, 0x01897C48: 0x30020000,
                            0x01ABC89C: 0x30030000, 0x30010090: 176,
                            0x3002033C: 0, 0x30030118: 36, 0x01B6AF80: 1})
        # Independent retained native producer fields, not synthetic host evidence.
        receipt = json.loads((ROOT / "testdata/research/rpcs3/analysis/20261009-strike-trials/winter"
                             / "fresh7-presentation-sentinel-followup.json").read_text())
        self.values.update({int(address, 16): int(value, 16) for address, value in
                            receipt["final_producer_sample"]["fixed_words"].items()})
        self.uuid = probe.UUID
        self.read_count = 0

    def status(self):
        return {"status": "running"}

    def query_string(self, name):
        return {"uuid": self.uuid, "id": "NPUB31202", "game-version": "01.24"}[name]

    def read_many(self, requests):
        self.read_count += len(requests)
        return [self.values[address] for _, address in requests]


class FakeHost:
    """Synthetic host state for layout/refusal tests; not a native qualification."""

    def __init__(self):
        self.base = 0x555500000000
        self.guest = 0x700000000000
        self.renderer = self.base + probe.FIXED_TYPEMAP + 0x1000
        self.control = 0x600000001000
        self.fifo = 0x600000002000
        self.values = {}
        self.reads = []
        self.identity_calls = 0
        self.change_identity = False
        self.fifo_reads = 0
        self.advance_fifo = False
        self.reject_get = False
        self.put(self.base + probe.TYPE_INITIALIZED_OFFSET, 4, 0x20)
        self.put(self.base + probe.TYPE_OBJECT_OFFSET, 4, 0x1000)
        self.put(self.base + probe.FIXED_TYPEMAP + 0x2000020, 1, 1)
        self.put(self.renderer + 0x18, 8, self.control)
        self.put(self.renderer + 0x208538, 8, self.fifo)
        self.put(self.base + probe.VM_BASE, 8, self.guest)
        self.put(self.renderer + 0x208418, 4, 0x10000000)
        self.values[self.control + 0x40] = struct.pack(">II", 0x01000000, 0x01000000)
        words = (0x01000000, 0x01000000, 0x20000000, 0, 4, 0, 0, 0x20000000)
        self.values[self.fifo] = struct.pack("<QQQ8I", self.renderer, self.control,
                                            self.renderer + 0x24, *words)
        self.put(self.renderer + 0x24 + 0x3E * 4, 4, 0x33E00000)
        self.put(self.renderer + 0x24 + 0x10 * 4, 4, 0x35000000)
        self.put(self.base + probe.CONFIG + 0x1C34, 1, 0)
        self.put(self.base + probe.CONFIG + 0x202C, 1, 0)
        self.put(self.base + probe.CONFIG + 0x8C4, 1, 1)
        self.put(self.base + probe.CONFIG + 0x954, 4, 1)
        for address, word in probe.OPCODES.items():
            self.values[self.guest + address] = struct.pack(">I", word)
        self.values[self.guest + 0x01BE7C38] = struct.pack(">4I", 0x35000000, 0x35001000,
                                                       0x35000000, 0x01850000)
        self.values[self.guest + 0x33E58000] = bytes.fromhex("eeeeeeee00000000")
        self.values[self.guest + 0x35000000] = bytes.fromhex("20000000") * 16

    def put(self, address, size, value):
        self.values[address] = value.to_bytes(size, "little")

    def check_identity(self):
        self.identity_calls += 1
        if self.change_identity and self.identity_calls > 1:
            raise RuntimeError("process start time changed")
        return 123, 456

    def refresh(self):
        pass

    def read(self, address, size):
        self.reads.append((address, size))
        if address == self.fifo:
            self.fifo_reads += 1
            if self.advance_fifo and self.fifo_reads > 1:
                data = bytearray(self.values[address])
                struct.pack_into("<I", data, 0x18, 0x01000004)
                return bytes(data)
        if self.reject_get and address == self.guest + 0x35000000:
            raise RuntimeError("host range unreadable")
        value = self.values[address]
        if len(value) != size:
            raise RuntimeError("short process-memory read")
        return value


def player(client, expected_owner):
    return {"address": 0x60001090, "camera": {"address": 0x30040000,
                                            "camera_mode": 4}}, expected_owner


class RSXFifoProbeTests(unittest.TestCase):
    def inspect(self, client=None, host=None, **kwargs):
        return probe.snapshot(client or FakeClient(), host or FakeHost(), 519799503, 0,
                              player_reader=player, **kwargs)

    def test_pending_marker_static_context_and_fifo_empty(self):
        result = self.inspect()
        self.assertTrue(result["qualified"])
        self.assertTrue(result["coherent"])
        self.assertEqual(result["native"]["command_context_words"][2], 0x35000000)
        self.assertEqual(result["marker_mapping"]["ea"], 0x33E58000)
        self.assertEqual(result["fifo_before"]["put"], result["fifo_before"]["internal_get"])
        self.assertEqual(result["native"]["ring_raw8"], "eeeeeeee00000000")
        self.assertEqual((result["writes"], result["inputs_sent"]), (0, 0))

    def test_opcodes_match_independent_native_code(self):
        fixture = json.loads((ROOT / "testdata/research/ps3/analysis/20261009-winter-scheduler-review"
                              / "presentation-inline-fence-contract.json").read_text())
        for address, word in probe.OPCODES.items():
            matches = []
            for span in fixture["native_spans"]:
                start = int(span["address"], 16)
                data = bytes.fromhex(span["bytes_hex"])
                if start <= address and address + 4 <= start + len(data):
                    matches.append(data[address - start:address - start + 4])
            self.assertEqual(matches, [word.to_bytes(4, "big")])

    def test_exact_host_contract_and_tamper_refusal(self):
        value = probe.load_contract(CONTRACT)
        self.assertEqual(len(value["spans"]), 10)
        with tempfile.TemporaryDirectory() as directory:
            altered = Path(directory) / "code.json"
            altered.write_text(CONTRACT.read_text() + " ")
            with self.assertRaisesRegex(RuntimeError, "contract hash"):
                probe.load_contract(altered)

    def test_wrong_guest_uuid_stops_before_memory_reads(self):
        client, host = FakeClient(), FakeHost()
        client.uuid = "foreign"
        with self.assertRaisesRegex(RuntimeError, "supported running"):
            self.inspect(client, host)
        self.assertEqual((client.read_count, host.reads), (0, []))

    def test_wrong_current_selected_user_and_opcode_reject(self):
        for address, value in [(0x30010090, 48), (0x3002033C, 1), (0x0060B088, 0),
                               (0x01B6AF80, 0)]:
            with self.subTest(address=address):
                client = FakeClient()
                client.values[address] = value
                with self.assertRaises(RuntimeError):
                    self.inspect(client)

    def test_foreign_player_and_camera_reject(self):
        for owner, mode in [(2, 4), (519799503, 5)]:
            with self.subTest(owner=owner, mode=mode):
                actor = {"address": 0x60001090, "camera": {"address": 0x30040000,
                                                         "camera_mode": mode}}
                with self.assertRaisesRegex(RuntimeError, "guardian/camera"):
                    probe.snapshot(FakeClient(), FakeHost(), 519799503, 0,
                                   player_reader=lambda *args: (actor, owner))

    def test_process_reuse_and_guest_mapping_mismatch_reject(self):
        host = FakeHost()
        host.change_identity = True
        with self.assertRaisesRegex(RuntimeError, "start time"):
            self.inspect(host=host)
        host = FakeHost()
        host.values[host.guest + next(iter(probe.OPCODES))] = b"\0" * 4
        with self.assertRaisesRegex(RuntimeError, "differs from PINE"):
            self.inspect(host=host)

    def test_registry_and_fifo_identity_guards(self):
        host = FakeHost()
        host.put(host.base + probe.TYPE_OBJECT_OFFSET, 4, 0x1FFFFFF)
        with self.assertRaisesRegex(RuntimeError, "registry offsets"):
            self.inspect(host=host)
        host = FakeHost()
        data = bytearray(host.values[host.fifo])
        struct.pack_into("<Q", data, 8, host.control + 8)
        host.values[host.fifo] = bytes(data)
        with self.assertRaisesRegex(RuntimeError, "identity differs"):
            self.inspect(host=host)

    def test_context_pointer_and_marker_outside_ring_reject(self):
        for address, value in [(0x01BE7C48, 0x30000000), (0x01ADD068, 0x33E58008)]:
            with self.subTest(address=address):
                client = FakeClient()
                client.values[address] = value
                with self.assertRaisesRegex(RuntimeError, "typed ring"):
                    self.inspect(client)

    def test_unmapped_marker_preserved_without_claiming_correct_copy(self):
        host = FakeHost()
        host.put(host.renderer + 0x24 + 0x3E * 4, 4, 0xFFFFFFFF)
        result = self.inspect(host=host)
        self.assertTrue(result["coherent"])
        self.assertIsNone(result["marker_mapping"]["ea"])

    def test_unreadable_get_retained_without_retry_or_scan(self):
        host = FakeHost()
        host.reject_get = True
        result = self.inspect(host=host)
        self.assertIn("get_read_rejected", result)
        self.assertNotIn("get_raw", result)
        self.assertEqual(host.reads.count((host.guest + 0x35000000, 64)), 1)

    def test_moving_fifo_is_retained_as_incoherent(self):
        host = FakeHost()
        host.advance_fifo = True
        result = self.inspect(host=host)
        self.assertTrue(result["qualified"])
        self.assertFalse(result["coherent"])
        self.assertNotEqual(result["fifo_before"], result["fifo_after"])

    def test_proc_maps_bounds_and_load_bias(self):
        rows = probe.parse_maps("555500000000-555500001000 r--p 00000000 08:01 7 /own/rpcs3\n"
                                "555500001000-555500004000 r-xp 00001000 08:01 7 /own/rpcs3\n")
        self.assertEqual(probe.load_bias(rows, {"inode": 7, "device": (8, 1)},
                                        [(0, 0), (0x1000, 0x1000)]), 0x555500000000)
        probe.readable(rows, 0x555500000FF0, 32)
        with self.assertRaisesRegex(RuntimeError, "unreadable"):
            probe.readable(rows, 0x555500003FF0, 32)
        with self.assertRaisesRegex(RuntimeError, "unbounded"):
            probe.readable(rows, 0x555500001000, 4097)
        with self.assertRaisesRegex(RuntimeError, "ambiguous"):
            probe.load_bias(rows, {"inode": 8, "device": (8, 1)}, [(0, 0)])

    def test_actual_elf_segments_with_relro_split_and_shared_file_page(self):
        raw = ELF_FIXTURE.read_bytes()
        self.assertEqual(hashlib.sha256(raw).hexdigest(),
                         "52efa96c0381aa89dacce4e2b9938e05d24b4d01a662a8eabbcb5ac8bceaabc1")
        fixture = json.loads(raw)
        self.assertEqual(fixture["binary_sha256"], probe.BINARY_SHA256)
        header = bytes.fromhex(fixture["elf_header"]["raw_hex"])
        programs = bytes.fromhex(fixture["program_headers"]["raw_hex"])
        segments = probe.elf_load_segments(header, programs)
        self.assertEqual(segments, [(0, 0), (0x11B7B00, 0x11B8B00),
                                    (0x48F65E0, 0x48F85E0), (0x4A36CC0, 0x4A39CC0)])
        # Synthetic maps model these independently retained ELF segments. The
        # RELRO tail and final PT_LOAD share file page4a36000 at different VAs.
        base = 0x555500000000
        rows = []
        for low, high, file_offset, permissions in [
                (0, 0x11B8000, 0, "r--p"),
                (0x11B8000, 0x48F8000, 0x11B7000, "r-xp"),
                (0x48F8000, 0x4A38000, 0x48F6000, "r--p"),
                (0x4A38000, 0x4A39000, 0x4A36000, "r--p"),
                (0x4A39000, 0x4A79000, 0x4A36000, "rw-p")]:
            rows.append(dict(low=base + low, high=base + high, offset=file_offset,
                             permissions=permissions, inode=7, device=(8, 1)))
        executable = {"inode": 7, "device": (8, 1)}
        self.assertEqual(probe.load_bias(rows, executable, segments), base)
        # A genuinely second whole executable mapping remains ambiguous.
        duplicate = [dict(row, low=row["low"] + 0x100000000,
                          high=row["high"] + 0x100000000) for row in rows]
        with self.assertRaisesRegex(RuntimeError, "ambiguous"):
            probe.load_bias(rows + duplicate, executable, segments)

    def test_short_or_foreign_elf_program_headers_reject(self):
        fixture = json.loads(ELF_FIXTURE.read_text())
        header = bytes.fromhex(fixture["elf_header"]["raw_hex"])
        programs = bytes.fromhex(fixture["program_headers"]["raw_hex"])
        with self.assertRaisesRegex(RuntimeError, "short executable"):
            probe.elf_load_segments(header, programs[:-1])
        foreign = bytearray(header)
        struct.pack_into("<H", foreign, 18, 183)  # AArch64, not this x86-64 build.
        with self.assertRaisesRegex(RuntimeError, "x86-64 PIE"):
            probe.elf_load_segments(bytes(foreign), programs)

    def test_configuration_and_mapping_changes_are_incoherent(self):
        class ChangingHost(FakeHost):
            def __init__(self, changed_address, replacement):
                super().__init__()
                self.changed_address = changed_address
                self.replacement = replacement
                self.count = 0

            def read(self, address, size):
                if address == self.changed_address:
                    self.count += 1
                    if self.count == 2:
                        self.values[address] = self.replacement
                return super().read(address, size)

        baseline = FakeHost()
        for address, replacement in [
                (baseline.base + probe.CONFIG + 0x202C, b"\x01"),
                (baseline.renderer + 0x24 + 0x10 * 4, struct.pack("<I", 0x36000000)),
                (baseline.renderer + 0x208418, struct.pack("<I", 0x08000000))]:
            with self.subTest(address=address):
                result = self.inspect(host=ChangingHost(address, replacement))
                self.assertTrue(result["qualified"])
                self.assertFalse(result["coherent"])

    def test_existing_output_refuses_before_peer_or_memory_access(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "existing.jsonl"
            output.write_text("retained evidence\n")
            argv = ["probe", "--pid", "123", "--start-ticks", "456",
                    "--guardian", "519799503", "--code-contract", str(CONTRACT),
                    "--output", str(output)]
            with patch.object(sys, "argv", argv), \
                    patch("rpcs3_transition_state.verify_peer") as peer, \
                    patch.object(probe, "ProcessMemory") as memory:
                with self.assertRaises(FileExistsError):
                    probe.main()
                peer.assert_not_called()
                memory.assert_not_called()
            self.assertEqual(output.read_text(), "retained evidence\n")

    def test_actual_executable_hash_refusal_precedes_proc_memory_open(self):
        contract = probe.load_contract(CONTRACT)
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "comm").write_text("rpcs3\n")
            (root / "stat").write_text("123 (rpcs3) S" + " 0" * 18 + " 456\n")
            (root / "exe").write_bytes(b"unsupported executable")
            with patch.object(probe.sys, "platform", "linux"), patch.object(probe, "Path", return_value=root), \
                    patch.object(probe.os, "open") as memory_open:
                with self.assertRaisesRegex(RuntimeError, "executable SHA256"):
                    probe.ProcessMemory(123, 456, contract)
                memory_open.assert_not_called()

    def test_short_proc_read_refuses_instead_of_returning_partial_bytes(self):
        host = object.__new__(probe.ProcessMemory)
        host.fd = 7
        host.maps = [dict(low=0x10000, high=0x20000, permissions="r--p")]
        with patch.object(probe.os, "pread", return_value=b"\0"):
            with self.assertRaisesRegex(RuntimeError, "short process"):
                host.read(0x10000, 4)

    def test_cli_peer_refusal_is_journaled_without_opening_proc_memory(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "refused.jsonl"
            argv = ["probe", "--pid", "123", "--start-ticks", "456",
                    "--guardian", "519799503", "--code-contract", str(CONTRACT),
                    "--output", str(output)]
            with patch.object(sys, "argv", argv), \
                    patch("rpcs3_transition_state.verify_peer", side_effect=RuntimeError("foreign peer")), \
                    patch.object(probe, "ProcessMemory") as memory, patch("builtins.print"):
                self.assertEqual(probe.main(), 1)
                memory.assert_not_called()
            result = json.loads(output.read_text())
            self.assertFalse(result["qualified"])
            self.assertIn("foreign peer", result["error"])
            self.assertEqual((result["writes"], result["inputs_sent"]), (0, 0))


if __name__ == "__main__":
    unittest.main()
