"""Independent concrete native layouts for the read-only Taniks UI join."""

import hashlib
import importlib.util
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest import mock


HERE = Path(__file__).parent
ROOT = HERE.parents[3]
sys.path.insert(0, str(ROOT / "tools"))


def module(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    result = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(result)
    return result


READ = module("taniks042", HERE / "read_taniks_ui042.py")
LINKED = module("linked061", HERE.parents[1] /
                "infrastructure/boolean-player-interaction036/read_receiver061.py")
HUD = module("hud192", HERE.parents[1] / "presentation/P12-direct-wrapper-read192.py")
SOURCE040 = json.loads((HERE / "native-consumer040.json").read_text())
SOURCE041 = json.loads((HERE / "reader-source041.json").read_text())


class Memory:
    def __init__(self):
        self.data = {}
        self.calls = {}
        self.change = None

    def put(self, address, value, size=4):
        for offset, byte in enumerate(value.to_bytes(size, "big")):
            self.data[address + offset] = byte

    def words(self, address, values):
        for index, value in enumerate(values):
            self.put(address + index * 4, value)

    def read(self, operation, address):
        size = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}[operation]
        self.calls[address] = self.calls.get(address, 0) + 1
        if self.change == address and self.calls[address] > 1:
            return 0
        return int.from_bytes(bytes(self.data.get(address + offset, 0)
                                    for offset in range(size)), "big")

    def read_many(self, requests):
        return [self.read(operation, address) for operation, address in requests]


def fixture():
    memory = Memory()
    p = memory.put
    for span in SOURCE040["raw_native_spans"] + SOURCE041["spans"]:
        start = int(span["start"], 16)
        for offset, byte in enumerate(bytes.fromhex(span["raw_hex"])):
            memory.data[start + offset] = byte

    # Current logical player, full userdata generation and selected local datum.
    character, hardware, player_owner, target_owner = (
        0x200000000EF35EC8, 0xABCD0100, 0x77700002, 0x24680001)
    binding = dict(player=dict(character_key_hex=f"{character:016x}",
                               hardware_sha256=hashlib.sha256(hardware.to_bytes(8, "big")).hexdigest()),
                   player_owner=player_owner, target_owner=target_owner, current_index=96)
    memory.words(0x01A1D720, [0x100000, 0, 0x60400000, 0x1B0, 16, 0,
                            0, 0x1B0, 0xFFFFFFFF, 0, 0, 0, 1017])
    p(0x100008, 0x101000)
    p(0x101008, 0x102000)
    p(0x102000, 1)
    p(0x60400000, 1)
    p(0x60400008, hardware, 8)
    p(0x60400018, character, 8)
    p(0x6040004C, 0x10000)
    p(0x01B29450, 0x110000)
    memory.words(0x110004, [0x200000, 0x2930, 1])
    p(0x200000, 1, 2)
    p(0x200644, player_owner)
    p(0x2025BC, 0x4005)
    p(0x01B294F0, 0x120000)
    p(0x1200CC, 0x10000)
    p(0x1200D0, 0xFFFFFFFF)
    p(0x01A1DC80, 0x130000)
    p(0x13110C, 96)

    # Resource resolver and its separate runtime/file-backed banks.
    p(0x01896D50, 0x140000)
    p(0x140000, 0x150000)
    banks = set()

    def resource(handle, address, installed=False):
        bank = LINKED.pool_index(handle)
        table = 0x150000 + bank * 64
        data = 0x76000000 if installed else 0x60100000
        if bank not in banks:
            p(table + 0x10, data)
            p(table + 0x30, 0x1000)
            p(table + 0x34, 0xFFFFFFFF if installed else 0)
            banks.add(bank)
        slot = data + (handle & 0x1FFF) * 0x1000
        p(slot + 8, (slot - address) & 0xFFFFFFFF)

    for handle, address in [(0x4002, 0x60102000), (0x4003, 0x60103000),
                            (0x4005, 0x60105000)]:
        resource(handle, address)
    for handle, address in [(0x80D547D3, 0x72002000), (0x80D00010, 0x72003000),
                            (0x80D547D8, 0x72004000), (0x80AAF353, 0x72006000)]:
        resource(handle, address, installed=True)

    # Main entity, two current component groups and native object pool24B slots.
    p(0x01A1D9E8, 0x60000000)
    p(0x01A1D9EC, 0xC0)
    memory.words(0x600000C4, [0x9C020, 0, target_owner])
    p(0x600000FC, 0x4002)
    pool = 0x01A21CB0
    for offset, value in [(8, 0x60300000), (12, 24), (16, 8192), (24, 4),
                          (28, 24), (32, 0xFFFFFFFF), (36, 0xFFFFFFFF), (48, 2)]:
        p(pool + offset, value)
    for index, address in [(2, 0x60102000), (3, 0x60103000), (5, 0x60105000)]:
        slot = 0x60300000 + index * 24
        p(slot + 8, (slot - address) & 0xFFFFFFFF)
        p(slot + 0x14, 0x4003 if index == 2 else 0xFFFFFFFF)
    memory.words(0x60102000, [0, 0x80D547D3, 0])
    p(0x60102014, 0x4003)
    p(0x6010203C, target_owner)
    memory.words(0x60103000, [0, 0x80D00010, 0])
    p(0x60103014, 0xFFFFFFFF)
    p(0x6010501C, player_owner)

    for config, type_id in [(0x72002000, 0x1234), (0x72003000, 0x5678)]:
        table = config + 0x1C
        memory.words(table, [0, 1, 0x80])
        p(table + 0x10, 0x100)
        p(table + 0x98, type_id)
        p(table + 0x9E, 1, 2)
        p(table + 0x120 + 4, 0x100)
    p(0x01BD3D88, 0x1234)
    p(0x018C0A44, 0x1234)
    p(0x01AADC90, 0x5678)
    p(0x018993C8, 0x5678)

    # Source-specific expression and its retained/output float4 vectors.
    expression = 0x60103100
    memory.words(expression, [0x80D547D8, 0xDA8, 0x808008F6])
    p(expression + 0x14, 0x4003)
    p(expression + 0x1C, target_owner)
    memory.words(expression + 0x30, [52, 0x45C, 9, 0x694])
    p(expression + 0x640, 0x3F000000)
    p(expression + 0x750, 0x3F000000)
    definition = 0x72004DA8
    memory.words(definition + 0x70, [52, 0x100])
    channel = definition + 0x184 + 26 * 64
    p(channel, 0xDDB0F48B)
    p(channel + 0x2C, 7, 2)

    # Registered exact query node and its actual resolved member function.
    component = 0x60102100
    memory.words(component, [0x809DD0AD, 0x240, 0x80802089])
    p(component + 0x14, 0x4002)
    p(component + 0x1C, target_owner)
    memory.words(component + 0x188, [0x4003, 0x100, 0, 26])
    memory.words(component + 0x68, [0x809DD0AD, 0x27C, 0x80AAF353,
                                     0x4002, 0x100, 0x80802089, target_owner])
    memory.words(component + 0x8C, [0xFFFFFFFF, 0])
    p(0x01ACBD2C, 0x160000)
    memory.words(0x160000, [0x4002, 0x168])
    p(0x72006010, 0x10)
    memory.words(0x72006038, [0x0185D378, 0])

    # Per-player retained output and the active subscribed UI container.
    row = 0x01AB6B30 + 0x550
    p(row, 1)
    p(row + 0x10, target_owner)
    p(row + 0x92, 1, 1)
    p(row + 0x3C, 0x3F000000)
    p(0x01C60EA0, 1)
    memory.words(0x01C60E80, [0x61000000, 0x01870330])
    p(0x61000000, 0x013F74D0)
    p(0x61001604, 1, 1)
    p(0x61000012, 0x80, 2)
    p(0x610015D0, 3)
    p(0x01B2C7F8 + 3 * 0x5D0 + 4, 0)
    p(0x610015CC, 1)
    memory.words(0x6100091C, [target_owner, 0, 0])
    p(0x6100094C, 0xDEADBEEF)
    p(0x61000918, 1)
    memory.words(0x610006D8, [0xDEADBEEF, 0, 0x62000000])
    p(0x62002480, 1)
    memory.words(0x62000070, [target_owner, 0, 0, 0x63000000])
    p(0x63000014, 0xDEADBEEF)
    p(0x620000C8, 0x3F000000)
    return memory, binding


def sample(memory, binding):
    return READ.sample(memory, binding, LINKED, HUD, SOURCE040, SOURCE041, {})


class TaniksUIControls(unittest.TestCase):
    def test_full_native_binding_high_definition_domain_and_16byte_UI_alignment(self):
        memory, binding = fixture()
        result = sample(memory, binding)
        self.assertEqual(result["unit_UI_instance"]["instance"], 0x62000070)
        self.assertEqual(result["unit_UI_instance"]["payload"], 0x620000A0)
        self.assertTrue(result["value_words_equal"])
        self.assertEqual(result["writes"], 0)
        self.assertFalse(result["sampled_request_instruction"])

    def test_current_registry_ids_are_dynamic_but_still_exactly_qualified(self):
        memory, binding = fixture()
        READ.source_guard(LINKED.Reader(memory), SOURCE040, SOURCE041)
        memory.put(0x018C0A44, 0)
        with self.assertRaisesRegex(ValueError, "class registration"):
            sample(memory, binding)

    def test_wrong_selected_player_generation_and_body_refuse(self):
        for address, value, size in [(0x200000, 2, 2), (0x200644, 0x1234, 4),
                                      (0x1200CC, 0x20000, 4)]:
            with self.subTest(address=hex(address)):
                memory, binding = fixture()
                memory.put(address, value, size)
                with self.assertRaises((RuntimeError, ValueError)):
                    sample(memory, binding)

    def test_wrong_target_component_generation_and_producer_refuse(self):
        for address, value in [(0x600000CC, 0x24680002), (0x60103114, 0x4004),
                                (0x60102294, 25), (0x60102288, 0x4002)]:
            with self.subTest(address=hex(address)):
                memory, binding = fixture()
                memory.put(address, value)
                with self.assertRaises((RuntimeError, ValueError)):
                    sample(memory, binding)

    def test_retired_request_and_wrong_dispatch_refuse(self):
        for address, value in [(0x160000, 0xFFFFFFFF), (0x72006038, 0x0185D380)]:
            memory, binding = fixture()
            memory.put(address, value)
            with self.assertRaisesRegex(ValueError, "registered|OPD"):
                sample(memory, binding)

    def test_foreign_context_or_recycled_UI_key_refuses(self):
        for address, value in [(0x01B2C7F8 + 3 * 0x5D0 + 4, 1),
                                (0x62000070, 0x24680002), (0x63000014, 0xBAD)]:
            memory, binding = fixture()
            memory.put(address, value)
            with self.assertRaisesRegex(ValueError, "UI instance|layout/style"):
                sample(memory, binding)

    def test_duplicate_live_container_does_not_select_arbitrarily(self):
        memory, binding = fixture()
        memory.put(0x01C60EA0, 2)
        memory.words(0x01C60E88, [0x61000000, 0x01870330])
        with self.assertRaisesRegex(ValueError, "one exact live"):
            sample(memory, binding)

    def test_value_disagreement_is_reported_without_fabricating_a_broken_binding(self):
        memory, binding = fixture()
        memory.put(0x620000C8, 0x3E800000)
        result = sample(memory, binding)
        self.assertTrue(result["qualified"])
        self.assertFalse(result["value_words_equal"])
        self.assertEqual(result["values"]["unit_UI_instance"], 0.25)

    def test_changed_native_code_or_late_root_refuses(self):
        memory, binding = fixture()
        memory.put(0x5771F0, 0)
        with self.assertRaisesRegex(ValueError, "native source changed"):
            sample(memory, binding)
        memory, binding = fixture()
        memory.change = 0x01ACBD2C
        with self.assertRaisesRegex(RuntimeError, "changed during sample"):
            sample(memory, binding)

    def test_target_recycled_during_final_source_reread_refuses(self):
        memory, binding = fixture()
        original_read = memory.read

        def recycle(operation, address):
            value = original_read(operation, address)
            if address == 0x0137EE68 and memory.calls[address] == 2:
                memory.put(0x600000CC, 0x24E80001)
            return value

        memory.read = recycle
        with self.assertRaisesRegex(RuntimeError, "allocation|ownership|lifetime"):
            sample(memory, binding)
        self.assertEqual(memory.calls[0x0137EE68], 2)
        self.assertEqual(memory.data[0x600000CC], 0x24)

    def run_main(self, memory, binding, actual_identity):
        import rpcs3_assist_probe
        import rpcs3_memory
        import rpcs3_transition_state
        import rpcs3ctl

        binding["process"] = [975, 507110859]
        lifetime = dict(process=tuple(binding["process"]), uuid=READ.UUID,
                        owner=binding["player_owner"])
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            source = directory / "binding.json"
            output = directory / "result.json"
            source.write_text(json.dumps(binding))
            argv = ["reader", "--binding", str(source), "--source040", str(HERE / "native-consumer040.json"),
                    "--source041", str(HERE / "reader-source041.json"), "--tools", str(ROOT / "tools"),
                    "--linked-reader", str(HERE.parents[1] /
                        "infrastructure/boolean-player-interaction036/read_receiver061.py"),
                    "--hud-reader", str(HERE.parents[1] / "presentation/P12-direct-wrapper-read192.py"),
                    "--output", str(output)]
            with mock.patch.object(sys, "argv", argv), \
                    mock.patch.object(rpcs3_assist_probe, "process_identity", return_value=actual_identity), \
                    mock.patch.object(rpcs3_transition_state, "verify_peer") as peer, \
                    mock.patch.object(rpcs3_memory, "relocation_lifetime", return_value=(lifetime, 0)), \
                    mock.patch.object(rpcs3ctl, "PineClient", return_value=memory) as pine:
                status = 0
                try:
                    READ.main()
                except SystemExit as error:
                    status = error.code
                return status, json.loads(output.read_text()), pine.call_count, peer.call_count

    def test_actual_main_success_and_native_refusal_preserve_partial(self):
        memory, binding = fixture()
        status, result, calls, peers = self.run_main(memory, binding, (975, 507110859))
        self.assertEqual((status, calls, peers), (0, 1, 2))
        self.assertTrue(result["qualified"])
        memory, binding = fixture()
        memory.put(0x13110C, 97)
        status, result, calls, peers = self.run_main(memory, binding, (975, 507110859))
        self.assertEqual((status, calls, peers), (2, 1, 1))
        self.assertFalse(result["qualified"])
        self.assertEqual(result["diagnostic"]["stage"], "selected_player")
        self.assertGreater(len(result["diagnostic"]["reads"]), 100)

    def test_actual_main_wrong_process_never_connects_PINE(self):
        memory, binding = fixture()
        status, result, calls, peers = self.run_main(memory, binding, (976, 507110859))
        self.assertEqual((status, calls, peers), (2, 0, 0))
        self.assertEqual(result["diagnostic"]["stage"], "owned_process")


if __name__ == "__main__":
    unittest.main()
