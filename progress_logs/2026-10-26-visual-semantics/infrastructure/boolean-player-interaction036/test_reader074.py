"""CPU-only controls for the exact linked Boolean receiver prerequisite reader."""

import hashlib
import importlib.util
import json
from pathlib import Path
import unittest


ROOT = Path(__file__).parent
SPEC = importlib.util.spec_from_file_location("reader074", ROOT / "read_receiver074.py")
READER = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(READER)
SOURCE = json.loads((ROOT / "finder-source074.json").read_text())


class Memory:
    def __init__(self):
        self.data = {}
        self.calls = {}
        self.change = None

    def put(self, address, value, size=4):
        for index, byte in enumerate(value.to_bytes(size, "big")):
            self.data[address + index] = byte

    def read(self, operation, address):
        size = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}[operation]
        self.calls[address] = self.calls.get(address, 0) + 1
        if self.change == address and self.calls[address] > 1:
            return 0
        return int.from_bytes(bytes(self.data.get(address + index, 0) for index in range(size)), "big")


def fixture():
    memory = Memory()
    p = memory.put
    for span in SOURCE["spans"]:
        start = int(span["start"], 16)
        for offset, byte in enumerate(bytes.fromhex(span["raw_hex"])):
            memory.data[start + offset] = byte
    owner, group_handle, config_handle = 0x2001, 0x4002, 0x6003
    p(0x01896D4C, 0x100000)
    p(0x100000, 0x110000)
    p(0x100010, 0x20)
    p(0x110020 + 0x18, 0x140000)
    p(0x140000, 0x150000)
    p(0x150000 + 0x1C, 16, 2)
    p(0x140008, 0x60300000)
    p(0x140018, 0)
    p(0x14001C, 4)
    p(0x60300004, 0xDEADBEEF)
    p(0x01896D50, 0x120000)
    p(0x120000, 0x130000)
    for index, data in ((2, 0x60100000), (3, 0x60200000)):
        p(0x130000 + index * 64 + 0x10, data)
        p(0x130000 + index * 64 + 0x30, 0x1000)
        p(0x130000 + index * 64 + 0x34, 0)
    p(0x01A1D9E8, 0x60000000)
    p(0x01A1D9EC, 0xC0)
    entity = 0x600000C0
    p(entity + 0xC, owner)
    p(entity + 0x3C, group_handle)
    p(0x01BCE1D8, 0x1234)
    p(0x018C0330, 0x1234)
    p(0x01A21CB8, 0x60100000)
    p(0x01A21CBC, 0x1000)
    p(0x01A21CD4, 0)
    group, config, component = 0x60102000, 0x60203000, 0x60102100
    p(group, 0)
    p(group + 4, config_handle)
    p(group + 8, 0)
    p(group + 0x14, 0xFFFFFFFF)
    table = config + 0x1C
    p(table, 0)
    p(table + 4, 1)
    p(table + 8, 0x80)
    p(table + 0x10, 0x100)
    bucket, record = table + 0x98, table + 0x120
    p(bucket, 0x50A27B49)
    p(bucket + 4, 0, 2)
    p(bucket + 6, 1, 2)
    p(record + 4, 0x100)
    p(record + 0xC, 0x1234)
    # A separate full resource handle resolves the same component. The
    # containing group remains independently materialized by its export.
    p(0x130000 + 2 * 64 + 0x34, 0xFFFFFFFF)
    p(0x60107000 + 8, 0x60107000 - component)
    p(component + 0x14, 0x4007)
    p(component + 0x1C, owner)
    p(component + 0x1E0, 1, 1)
    p(component + 0x1D8, 0, 1)
    p(component + 0x1D4, 0)
    p(0x01A1D728, 0x60400000)
    p(0x01A1D72C, 0x1B0)
    p(0x01A1D720, 0x1B1000)
    p(0x01A1D730, 16)
    p(0x01A1D738, 0)
    p(0x01A1D73C, 0x1B0)
    p(0x01A1D740, 0xFFFFFFFF)
    p(0x01A1D750, 1017)
    p(0x1B1008, 0x1B1100)
    p(0x1B1108, 0x1B1200)
    p(0x1B1200, 3)
    p(0x01B29450, 0x170000)
    p(0x170004, 0x180000)
    p(0x170008, 0x2930)
    p(0x17000C, 2)
    binding = dict(current_index=16, observer_owner=0x77700002)
    for index, label in enumerate(("target", "observer")):
        row, userdata = 0x60400000 + index * 0x1B0, 0x180000 + index * 0x2930
        character, hardware = 0x2000000011F35EC8 + index, 0xABCD0100 + index
        p(row, index + 1)
        p(row + 0x18, character, 8)
        p(row + 8, hardware, 8)
        p(row + 0x4C, ((index + 1) << 16) | index)
        p(row + 0x54, 1)
        p(row + 0x90, 4, 1)
        p(userdata, index + 1, 2)
        p(userdata + 0x644, 0xFFFFFFFF if index == 0 else binding["observer_owner"])
        binding[label] = dict(character_key_hex=f"{character:016x}",
                              hardware_sha256=hashlib.sha256(hardware.to_bytes(8, "big")).hexdigest())
    p(component + 0x1C6, 0x2000000011F35EC8, 8)
    p(0x180000 + 0x3C, 0xDEADBEEF)
    p(0x180000 + 0x40, owner)
    p(0x01A1D714, 0x190000)
    p(0x190000 + 12, binding["observer_owner"])
    p(0x01A1DC80, 0x1A0000)
    p(0x1A0000 + 0x110C, 16)
    p(0x01AA9494, READER.KEY)
    p(0x018F0B70, 0x1B0000)
    p(0x1B0000, 0x80800004)
    p(0x01ACC260, 0x160000)
    p(0x160000, 1)
    p(0x160004, READER.KEY)
    p(0x160008, 0x80800004)
    p(0x16000C, 0x01000000)
    return memory, binding


def install_relation_fallback(memory):
    memory.put(0x130000 + 4 * 64 + 0x10, 0x60500000)
    memory.put(0x130000 + 4 * 64 + 0x30, 0x1000)
    for index in (0, 1):
        row, handle = 0x60400000 + index * 0x1B0, 0x8004 + index
        primary = 0x60500000 + (handle & 0x1FFF) * 0x1000
        memory.put(row + 0x54, 0xFFFFFFFF)
        memory.put(row + 0x50, handle)
        for offset, value in ((4, 0x27C), (8, 0x8080295E), (0x14, 0x80802236),
                              (0x1C, handle), (0x130, ((index + 1) << 23) | 0x7F2000 | index),
                              (0x13C, handle), (0x140, 0x180)):
            memory.put(primary + offset, value)
        memory.put(primary + 0x189, 4, 1)


class ReceiverControls(unittest.TestCase):
    def test_authored_guid_and_runtime_class_have_distinct_roles(self):
        memory, binding = fixture()
        result = READER.sample(memory, binding, SOURCE)
        receiver = result["receiver"]
        self.assertEqual(receiver["interface_guid"], 0x50A27B49)
        self.assertEqual(receiver["runtime_type"], 0x1234)
        self.assertEqual(receiver["group_handle"], 0x4002)
        self.assertEqual(receiver["self_handle"], 0x4007)
        memory, binding = fixture()
        memory.put(0x6020301C + 0x98, 0x1234)
        with self.assertRaisesRegex(RuntimeError, "one exact interaction receiver"):
            READER.sample(memory, binding, SOURCE)
        memory, binding = fixture()
        memory.put(0x6020301C + 0x120 + 0xC, 0x5678)
        with self.assertRaisesRegex(RuntimeError, "runtime class or owner"):
            READER.sample(memory, binding, SOURCE)

    def test_component_handle_must_resolve_the_exact_materialized_component(self):
        for handle in (0, 0xFFFFFFFF, 0x4002):
            with self.subTest(handle=handle):
                memory, binding = fixture()
                memory.put(0x60102114, handle)
                with self.assertRaisesRegex(RuntimeError, "self-handle"):
                    READER.sample(memory, binding, SOURCE)
        memory, binding = fixture()
        memory.change = 0x60102114
        with self.assertRaisesRegex(RuntimeError, "changed during sample"):
            READER.sample(memory, binding, SOURCE)

    def test_file_backed_definition_domain_keeps_runtime_arena_separate(self):
        memory, binding = fixture()
        old, new = 0x60203000, 0x72003000
        for address, value in list(memory.data.items()):
            if old <= address < old + 0x1000:
                memory.data[new + address - old] = value
                del memory.data[address]
        memory.put(0x130000 + 3 * 64 + 0x10, 0x72000000)
        result = READER.sample(memory, binding, SOURCE)
        self.assertEqual(result["receiver"]["component"], 0x60102100)
        with self.assertRaisesRegex(RuntimeError, "bounded native pointer"):
            READER.Reader(memory).resource(0x6003)
        self.assertEqual(READER.Reader(memory).resource(0x6003, installed=True), new)
        memory.put(0x60400054, 0xFFFFFFFF)
        memory.put(0x60400050, 0x6003)
        with self.assertRaisesRegex(RuntimeError, "bounded native pointer"):
            READER.sample(memory, binding, SOURCE)

    def test_signed_native_resource_pool_index_domain(self):
        self.assertEqual(READER.pool_index(0x00804002), 2)
        self.assertEqual(READER.pool_index(0x80804002), 0x402)
        self.assertEqual(READER.pool_index(0x00004002), 2)

    def test_qualified_link_and_false_value(self):
        memory, binding = fixture()
        result = READER.sample(memory, binding, SOURCE)
        self.assertEqual(result["receiver"]["component"], 0x60102100)
        self.assertEqual(result["relationship_result"], 1)
        self.assertEqual(result["writes"], 0)
        memory, binding = fixture()
        memory.put(0x60102100 + 0x1E0, 0, 1)
        memory.put(0x16000C, 0)
        self.assertFalse(READER.sample(memory, binding, SOURCE)["effective"]["value"])

    def test_refuse_changed_identity_generation_owner_and_binding(self):
        for address, value, size, message in (
            (0x180000, 2, 2, "userdata generation"),
            (0x600000CC, 0x2002, 4, "entity full generation"),
            (0x60300004, 1, 4, "allocation marker"),
            (0x6010211C, 0x2002, 4, "runtime class or owner"),
            (0x601022C6, 1, 8, "bound reference"),
            (0x19000C, 1, 4, "observer body"),
        ):
            with self.subTest(message=message):
                memory, binding = fixture()
                memory.put(address, value, size)
                with self.assertRaisesRegex(RuntimeError, message):
                    READER.sample(memory, binding, SOURCE)

    def test_refuse_missing_wrong_type_source_and_changed_roots(self):
        for address, value, message in (
            (0x160000, 0, "explicit effective typed"),
            (0x160008, 0x80800005, "explicit effective typed"),
            (0x01BCE1D8, 1, "runtime type ID"),
            (0x1A110C, 24, "Current differs"),
            (0x180644, 123, "absent target"),
        ):
            with self.subTest(message=message):
                memory, binding = fixture()
                memory.put(address, value)
                with self.assertRaisesRegex(RuntimeError, message):
                    READER.sample(memory, binding, SOURCE)
        memory, binding = fixture()
        memory.change = 0x01A1D728
        with self.assertRaisesRegex(RuntimeError, "bounded native pointer|changed during sample"):
            READER.sample(memory, binding, SOURCE)

    def test_independent_closed_guards_and_unqualified_relation_refuse(self):
        for address, value, size, message in (
            (0x601022D8, 1, 1, "block or delay"),
            (0x601022D4, 1, 4, "block or delay"),
            (0x60400240, 5, 1, "relationship predicate1"),
        ):
            with self.subTest(message=message):
                memory, binding = fixture()
                memory.put(address, value, size)
                with self.assertRaisesRegex(RuntimeError, message):
                    READER.sample(memory, binding, SOURCE)

    def test_native_relation_primary_f12_fallback_and_absence(self):
        memory, binding = fixture()
        install_relation_fallback(memory)
        result = READER.sample(memory, binding, SOURCE)
        self.assertEqual(result["relationship_codes"], [4, 4])
        memory.put(0x60504130, 0x1234)
        with self.assertRaisesRegex(RuntimeError, "logical player generation"):
            READER.sample(memory, binding, SOURCE)
        memory, binding = fixture()
        memory.put(0x60400054, 0xFFFFFFFF)
        memory.put(0x60400050, 0xFFFFFFFF)
        with self.assertRaisesRegex(RuntimeError, "relationship predicate1"):
            READER.sample(memory, binding, SOURCE)

    def test_inactive_logical_player_and_ambiguous_type_registration_refuse(self):
        memory, binding = fixture()
        memory.put(0x1B1200, 2)
        with self.assertRaisesRegex(RuntimeError, "slot is inactive"):
            READER.sample(memory, binding, SOURCE)
        memory, binding = fixture()
        memory.put(0x01BCE1D8, 0)
        memory.put(0x018C0330, 0)
        with self.assertRaisesRegex(RuntimeError, "runtime type ID"):
            READER.sample(memory, binding, SOURCE)

    def test_exact_type_query_ambiguity_and_list_cycle_refuse(self):
        memory, binding = fixture()
        table = 0x6020301C
        memory.put(table + 0x98 + 6, 2, 2)
        memory.put(table + 0x120 + 0x1C + 4, 0x100)
        memory.put(table + 0x120 + 0x1C + 0xC, 0x1234)
        with self.assertRaisesRegex(RuntimeError, "one exact interaction receiver"):
            READER.sample(memory, binding, SOURCE)
        memory, binding = fixture()
        memory.put(0x60102014, 0x4002)
        with self.assertRaisesRegex(RuntimeError, "list cycle"):
            READER.sample(memory, binding, SOURCE)

    def test_last_matching_typed_entry_not_first_match(self):
        memory, binding = fixture()
        memory.put(0x160000, 2)
        memory.put(0x160004 + 24, READER.KEY)
        memory.put(0x160008 + 24, 0x80800004)
        memory.put(0x16000C + 24, 0)
        memory.put(0x601022E0, 0, 1)
        result = READER.sample(memory, binding, SOURCE)
        self.assertEqual(result["effective"]["matches"][-1][0], 1)
        self.assertFalse(result["effective"]["value"])


if __name__ == "__main__":
    unittest.main()
