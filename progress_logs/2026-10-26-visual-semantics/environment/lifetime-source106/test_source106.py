"""Controls reuse the retained native contact fixtures, not a new membership model."""
import hashlib
import json
from pathlib import Path
import sys
import tempfile
from types import SimpleNamespace
import unittest

HERE = Path(__file__).resolve().parent
ACTORS = HERE.parent.parent / "actors"
sys.path[:0] = [str(HERE), str(ACTORS)]
import preflight_volume_membership004 as fixture004
import read_crota_volume_source as source
import read_crota_volume_membership as member
import read_lair_player_reference as player
import read_source106 as reader

GUARDIAN = fixture004.GUARDIAN
CHARACTER = 0x2000000011F35EC8


class Memory(fixture004.Memory):
    def read(self, operation, address):
        if operation == "read32":
            return super().read(operation, address)
        self.counts[address] = self.counts.get(address, 0) + 1
        if self.hook:
            self.hook(self, address, self.counts[address])
        if address not in self.data:
            raise RuntimeError("unqualified offline scalar at " + hex(address))
        return self.data[address]

    def query_string(self, name):
        return {"uuid": reader.UUID, "id": "NPUB31202", "game-version": "01.24"}[name]

    def status(self):
        return {"status": "running"}


def fixture(outside=True):
    original, catalog, _, contacts = fixture004.fixture()
    memory = Memory()
    memory.data = original.data.copy()
    put = memory.put
    registry = catalog["registry_address"]
    # Current-context table, independently source-selected common F16/slot0.
    for address, value in [(0x01A1DEC0, 1), (0x01917100, 0x100),
                           (0x01917104, 0), (0x01917108, 0x40),
                           (0x01917270, registry),
                           (registry + 0x16D50, 0), (registry + 0x16D52, 1),
                           (registry + 0x15510, 108)]:
        put(address, value)

    def allocation(handle, address):
        # Existing fixture's unsigned bank0 stride100 is held; distinct slots.
        table = 0x62000000
        storage = memory.data[table + 0x10]
        put(table + 0x30, 0x100)
        put(table + 0x34, 0)
        slot = storage + (handle & 0x1FFF) * 0x100
        put(slot + 8, slot - address)
        # Enable compaction to keep the independently existing slots intact.
        put(table + 0x34, 0xFFFFFFFF)

    f16_handle, sensor_handle, f33_sensor_handle = 0x40000034, 0x40000035, 0x40000036
    f16, f16_sensor, f33 = 0x63001000, 0x63002000, 0x63000000
    for handle, address in [(f16_handle, f16), (sensor_handle, f16_sensor),
                            (f33_sensor_handle, 0x61100000)]:
        allocation(handle, address)
    for address in (0x63000008, 0x63001008, 0x63002008):
        put(address, 0)
    for index, value in enumerate([f16_handle, 0, 0]):
        put(registry + 0x510 + 28 * 108 + 4 * index, value)
    put(f16, 0)
    put(f16 + 4, 0x60C)
    put(f16 + 0x104, sensor_handle)
    for index, value in enumerate([0x24C67333, 0x10000003, 0xFFFFFFFF, 0x808008A3]):
        put(f16_sensor + 4 * index, value)
    put(f16_sensor + 0x15, 0)
    put(f16_sensor + 0x42, 0)
    for index, value in enumerate([2, 1, 0x77AABBCC, 0]):
        put(f16 + 0x108 + 4 * index, value)
    for address, value in [(f16 + 0x5E0, 0xFFFFFFFF),
                           (f16 + 0x5E4, reader.NULL["Registry"]),
                           (f16 + 0x5E8, 0xFF), (f16 + 0x5EA, 0xFFFF),
                           (f16 + 0x5EC, 0x811C9DC5),
                           (f33 + 4, 0x2A0), (f33 + 0x104, f33_sensor_handle)]:
        put(address, value)

    # Actual owner mapping, Player row, native allocation bitmap and selector.
    mapping, pool, descriptor = 0x66010000, 0x66020000, 0x66030000
    bitmap_descriptor, bitmap, users = 0x66040000, 0x66050000, 0x66060000
    for address, value in [(0x01A1D714, mapping), (0x01A1D728, pool),
                           (0x01A1D72C, 0x1B0), (0x01A1D720, descriptor),
                           (0x01A1D730, 20), (descriptor, pool),
                           (descriptor + 8, bitmap_descriptor), (descriptor + 0x10, 0x1B0),
                           (bitmap_descriptor + 8, bitmap), (bitmap, 1),
                           (pool + 0x18, CHARACTER), (pool + 0x54, GUARDIAN),
                           (0x01897C44, 0x01AB9D7C), (0x01AB9D7C, 0x013E7CF0),
                           (0x013E7D88, 0x01853EC8), (0x01853EC8, 0x002FBA10),
                           (0x01B294F0, users), (users + 0xCC, 0)]:
        put(address, value)
    for index in range(20):
        put(mapping + 8 + index * 4, GUARDIAN if index == 0 else 0xFFFFFFFF)

    state, outer, controller, pending = 0x66070000, 0x66080000, 0x66090000, 0x660A0000
    for address, value in [(0x01A1DC80, state), (state + 0x110C, 0),
                           (0x01ABC8AC, outer), (outer + 0x90, 0),
                           (outer + 0x94, 0x811C9DC5), (outer + 0x98, 0),
                           (outer + 0x3A4, 0xFFFFFFFF), (outer + 0x3A8, 0x811C9DC5),
                           (outer + 0x88, 1), (0x01ABC8C4, controller),
                           (controller, 1), (controller + 1, 1), (controller + 8, 0),
                           (0x01B28860, 0), (0x01ACC0A0, pending), (pending, 0)]:
        put(address, value)
    for offset in range(4, 0x18, 4):
        put(pending + offset, 0)
    fixture004.set_list(memory, [contacts["other"] if outside else contacts["own"]])
    return memory, SimpleNamespace(source=source, member=member, player=player), contacts


class Source106Tests(unittest.TestCase):
    def observation(self, memory, deps):
        return reader.observe(memory, GUARDIAN, CHARACTER, deps)

    def test_actual_membership_outside_and_inside(self):
        for outside in (True, False):
            memory, deps, _ = fixture(outside)
            result = self.observation(memory, deps)
            self.assertTrue(result["qualified"], result)
            self.assertEqual(result["member"], not outside)
            self.assertEqual(result["diagnostic_ready"], outside)
            self.assertEqual(result["proposed_fixed_setup"]["Unknown4E4"], 0x811C9DC5)
            self.assertEqual(result["membership"]["candidate_key"], fixture004.KEY)

    def test_uninitialized_and_unsupported_contacts_never_false(self):
        edits = [lambda m, p: m.put(0x63200028, 0),
                 lambda m, p: m.put(0x63100084, 0xFFFFFFFF),
                 lambda m, p: fixture004.set_list(m, [p["unknown"]])]
        for edit in edits:
            memory, deps, contacts = fixture()
            edit(memory, contacts)
            result = self.observation(memory, deps)
            self.assertFalse(result["qualified"])
            self.assertNotIn("member", result)

    def test_selected_native_unit_requires_own_row_and_selector(self):
        for address, value in [(0x01897C44, 0x01AB9D80),
                               (0x013E7D88, 0x01853ED0),
                               (0x660600CC, 1), (0x66020054, GUARDIAN + 1),
                               (0x66020018, CHARACTER + 1), (0x66050000, 0)]:
            memory, deps, _ = fixture()
            memory.put(address, value)
            result = self.observation(memory, deps)
            self.assertFalse(result["qualified"], hex(address))

    def test_foreign_second_active_player_refuses_solo_scope(self):
        memory, deps, _ = fixture()
        memory.put(0x66050000, 3)
        memory.put(0x66020000 + 0x1B0 + 0x54, 0x12340006)
        self.assertFalse(self.observation(memory, deps)["qualified"])

    def test_context_and_cache_drift_refuses(self):
        for address, value in [(0x01A1DEC0, 2), (0x66070000 + 0x110C, 8),
                               (0x63001000 + 0x5E4, 0x11223344)]:
            memory, deps, _ = fixture()
            def hook(m, actual, count):
                if actual == address and count == 2:
                    m.put(address, value)
            memory.hook = hook
            self.assertFalse(self.observation(memory, deps)["qualified"])

    def test_valid_predicate_does_not_bypass_later_gates_or_foreign_source(self):
        for address, value in [(0x66080088, 0), (0x66090001, 6),
                               (0x630015E4, 0x11223344), (0x660A0000, 1),
                               (0x66080098, 8)]:
            memory, deps, _ = fixture()
            memory.put(address, value)
            result = self.observation(memory, deps)
            self.assertTrue(result["qualified"], result)
            self.assertTrue(result["source_predicate_sensitive"])
            self.assertFalse(result["diagnostic_ready"])

    def test_options_predicate_reads_full_word(self):
        memory, _, _ = fixture()
        memory.put(0x01B28860, 0x660B0000)
        memory.put(0x660B0000, 1)
        memory.put(0x660B0001, 0)
        memory.put(0x01B28864, 0x660C0000)
        memory.put(0x660C0000, 0x01000000)
        self.assertTrue(reader.request_context(memory)["global_predicate"])

    def test_budget_and_deadline_allow_no_further_request(self):
        memory, _, _ = fixture()
        clock = [0]
        budget = reader.Budget(memory, lambda: clock[0])
        budget.calls = reader.MAX_CALLS
        with self.assertRaisesRegex(RuntimeError, "budget"):
            budget.read("read32", 0x01A1DEC0)
        self.assertEqual(memory.counts, {})
        budget.calls = 0
        clock[0] = reader.MAX_SECONDS
        with self.assertRaisesRegex(RuntimeError, "deadline"):
            budget.read("read32", 0x01A1DEC0)
        self.assertEqual(memory.counts, {})

    def test_frozen_actual_source_proof_load_and_late_source_refusal(self):
        proof = json.loads((HERE / "source106.json").read_bytes())
        self.assertEqual(len(proof["guard_words"]), 99)
        repo = HERE.parents[3]
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        pid_file = Path(temporary.name) / "rpcs3.pid"
        pid_file.write_text("1\n")
        args = SimpleNamespace(pid=1, start=2, pid_file=pid_file, source=HERE / "source106.json",
                               source_sha256=hashlib.sha256((HERE / "source106.json").read_bytes()).hexdigest(),
                               guardian=GUARDIAN, character=CHARACTER)
        for late_change in (False, True):
            memory, deps, _ = fixture()
            for row in proof["guard_words"]:
                memory.put(int(row["address"], 16), int(row["word"], 16))
            if late_change:
                target = int(proof["guard_words"][0]["address"], 16)
                def hook(m, address, count):
                    if address == target and count == 2:
                        m.put(address, m.data[address] ^ 1)
                memory.hook = hook
            deps.process_identity = lambda: (1, 2)
            deps.verify_peer = lambda port, pid: None
            deps.PineClient = lambda *unused, **kwargs: memory
            result = reader.run(args, deps)
            self.assertEqual(result["completed"], not late_change, result)
            self.assertEqual(result["observation"]["qualified"], not late_change)
            self.assertLess(result["values"], reader.MAX_VALUES)
        for group, root in (("tools", repo / "tools"), ("actors", ACTORS)):
            for name, digest in proof["dependencies"][group].items():
                self.assertEqual(hashlib.sha256((root / name).read_bytes()).hexdigest(), digest)

    def run_cli(self, directory, process=(1, 2), edit=None, pid_text="1\n"):
        memory, deps, _ = fixture()
        if edit:
            edit(memory)
        constructions = []
        deps.process_identity = lambda: process
        deps.verify_peer = lambda port, pid: None
        deps.PineClient = lambda *args, **kwargs: constructions.append(1) or memory
        proof = directory / "source.json"
        proof.write_text(json.dumps(dict(guard_words=[], dependencies=dict(tools={}, actors={}))))
        output = directory / "read.json"
        pid_file = directory / "rpcs3.pid"
        pid_file.write_text(pid_text)
        args = ["--tools", str(directory), "--actors", str(directory), "--source", str(proof),
                "--source-sha256", hashlib.sha256(proof.read_bytes()).hexdigest(),
                "--pid", "1", "--start", "2", "--guardian", hex(GUARDIAN),
                "--pid-file", str(pid_file),
                "--character", hex(CHARACTER), "--output", str(output)]
        status = reader.main(args, lambda *unused: deps)
        return status, json.loads(output.read_text()), constructions, args

    def test_real_dependency_pid_binding_is_private_and_read_only(self):
        repo = HERE.parents[3]
        with tempfile.TemporaryDirectory() as temporary:
            pid_file = Path(temporary) / "rpcs3.pid"
            pid_file.write_text("123\n")
            sys.path.insert(0, str(repo / "tools"))
            import rpcs3ctl
            original = rpcs3ctl.PID_FILE
            try:
                deps = reader.dependencies(repo / "tools", ACTORS, pid_file)
                self.assertEqual(rpcs3ctl.PID_FILE, pid_file)
                self.assertIs(deps.PineClient, rpcs3ctl.PineClient)
                self.assertEqual(pid_file.read_text(), "123\n")
            finally:
                rpcs3ctl.PID_FILE = original

    def test_exact235_argv_and_real_main_with_paths_normalized(self):
        actual = json.loads((HERE / "attempt235-cli.json").read_text())
        original_argv = actual["argv"][2:]
        parsed = reader.argument_parser().parse_args(original_argv)
        self.assertEqual((parsed.pid, parsed.start), (45, 518523932))
        self.assertEqual(parsed.guardian, 1207664640)
        self.assertEqual(parsed.character, 0x2000000021F35EC8)
        prefixed = list(original_argv)
        prefixed[prefixed.index("--guardian") + 1] = hex(parsed.guardian)
        prefixed[prefixed.index("--character") + 1] = hex(parsed.character)
        self.assertEqual(reader.argument_parser().parse_args(prefixed), parsed)
        built = reader.command_for_owner(Path(actual["argv"][1]).parent, parsed.pid_file,
                                         (parsed.pid, parsed.start),
                                         {"pid": parsed.pid, "owner": parsed.guardian},
                                         original_argv[original_argv.index("--character") + 1], parsed.output)
        self.assertEqual(reader.argument_parser().parse_args(built[2:]), parsed)
        self.assertEqual(built[built.index("--guardian") + 1], "0x47fb8000")
        self.assertEqual(built[built.index("--character") + 1], "0x2000000021f35ec8")
        # All-digit character IDs are still opaque hex, never guessed decimal.
        self.assertEqual(reader.opaque_hex("2000000000000000", 64), 0x2000000000000000)
        memory, deps, _ = fixture()
        for address, value in list(memory.data.items()):
            if value == GUARDIAN:
                memory.put(address, parsed.guardian)
        fixture004.entity(memory, parsed.guardian, member.INVALID, fixture004.KEY)
        memory.put(0x66020018, parsed.character)
        proof = json.loads((HERE / "source106.json").read_text())
        for row in proof["guard_words"]:
            memory.put(int(row["address"], 16), int(row["word"], 16))
        deps.process_identity = lambda: (parsed.pid, parsed.start)
        deps.verify_peer = lambda port, pid: None
        deps.PineClient = lambda *args, **kwargs: memory
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            pid_file = root / "rpcs3.pid"
            pid_file.write_text(str(parsed.pid) + "\n")
            replacements = {"--tools": HERE.parents[3] / "tools", "--actors": ACTORS,
                            "--source": HERE / "source106.json", "--pid-file": pid_file,
                            "--output": root / "source106-235.json"}
            normalized = list(original_argv)
            for key, value in replacements.items():
                normalized[normalized.index(key) + 1] = str(value)
            self.assertEqual(reader.main(normalized, lambda *unused: deps), 0)
            result = json.loads((root / "source106-235.json").read_text())
            self.assertTrue(result["observation"]["diagnostic_ready"])
            self.assertEqual(result["observation"]["membership"]["guardian"], parsed.guardian)

    def test_actual_cli_temp_files_success_refusal_and_exclusive_output(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            status, result, constructions, args = self.run_cli(directory)
            self.assertEqual(status, 0, result)
            self.assertTrue(result["observation"]["diagnostic_ready"])
            self.assertLess(result["calls"], reader.MAX_CALLS)
            self.assertLess(result["values"], reader.MAX_VALUES)
            original = (directory / "read.json").read_bytes()
            with self.assertRaises(FileExistsError):
                reader.main(args, lambda *unused: self.fail("no dependencies after existing output"))
            self.assertEqual((directory / "read.json").read_bytes(), original)
            self.assertEqual(len(constructions), 1)
        with tempfile.TemporaryDirectory() as temporary:
            status, result, constructions, _ = self.run_cli(Path(temporary), process=(1, 3))
            self.assertEqual(status, 2)
            self.assertFalse(result["completed"])
            self.assertEqual(constructions, [])
        with tempfile.TemporaryDirectory() as temporary:
            status, result, constructions, _ = self.run_cli(Path(temporary), pid_text="2\n")
            self.assertEqual(status, 2)
            self.assertFalse(result["completed"])
            self.assertEqual(constructions, [])
        with tempfile.TemporaryDirectory() as temporary:
            status, result, _, _ = self.run_cli(Path(temporary), edit=lambda m: m.put(0x63200028, 0))
            self.assertEqual(status, 2)
            self.assertFalse(result["observation"]["qualified"])


if __name__ == "__main__":
    unittest.main()
