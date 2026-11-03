"""Concrete selected-registry/F2 full-owner and iterator controls."""

import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest import mock

from test_read_taniks_ui042 import fixture, module, LINKED, ROOT, HERE


READ = module("controller042", Path(__file__).with_name("read_controller042.py"))


def controller_fixture():
    memory, binding = fixture()
    binding["current_index"] = 64
    memory.put(0x13110C, 64)
    for address, value in READ.CODE_WORDS.items():
        memory.put(address, value)
    memory.put(0x01A1DEC0, 1, 2)
    memory.words(0x01917100, [0x5000, 0, 0x100])
    memory.put(0x0191C230, 0x64000000)
    memory.put(0x64000004, 1)
    memory.words(0x64000008, [20, 0, READ.REGISTRY])
    memory.words(0x6400060C, [0x6008, 0, 0])
    table = 0x150000 + 3 * 64
    memory.put(table + 0x10, 0x64600000)
    memory.words(table + 0x30, [0x1000, 0xFFFFFFFF])
    for handle, address in [(0x6008, 0x65000000), (0x6009, 0x65002000)]:
        slot = 0x64600000 + (handle & 0x1FFF) * 0x1000
        memory.put(slot + 8, (slot - address) & 0xFFFFFFFF)
    memory.words(0x65000000, [0x80D40001, 0xA64, 0x80800904])
    memory.put(0x65000104, 0x6009)
    memory.put(0x65000108, 7)
    memory.put(0x65000144, 0x3F800000)
    memory.put(0x65000174, 0x12340003)
    memory.words(0x65002000, READ.SENSOR)
    memory.words(0x01A1E168, [0x66000000, 0x28E0])
    memory.words(0x66000000 + 3 * 0x28E0 + 0x2C, [0x12340003, binding["target_owner"]])
    return memory, binding


class ControllerControls(unittest.TestCase):
    def test_empty_authored_vector_has_no_unfinished_command(self):
        memory, binding = controller_fixture()
        # Default cache words are observations; zero active entries suffices.
        memory.put(0x65000114, 0xFFFFFFFF)
        result = READ.sample(memory, binding, LINKED, 7, 0)
        self.assertEqual(result["target"]["owner"], binding["target_owner"])
        self.assertEqual(result["resource_handle"], 0x6008)
        self.assertEqual(result["command"]["active_count"], 0)

    def test_private_command_completed_at_each_real_revision(self):
        for revision in (1, 2):
            memory, binding = controller_fixture()
            for offset, value in [(0x114, 1), (0x118, revision), (0x188, 1), (0x190, 1)]:
                memory.put(0x65000000 + offset, value)
            result = READ.sample(memory, binding, LINKED, 7, revision)
            self.assertEqual(result["command"]["applied_revision"], revision)

    def test_wrong_generation_sensor_owner_and_pending_refuse(self):
        for address, value, size in [(0x65000108, 8, 4), (0x65002000, 0xBAD, 4),
                (0x65002042, 1, 1), (0x66000000 + 3 * 0x28E0 + 0x30, 0x24680002, 4)]:
            memory, binding = controller_fixture()
            memory.put(address, value, size)
            with self.assertRaises(RuntimeError):
                READ.sample(memory, binding, LINKED, 7, 0)

    def test_unfinished_or_wrong_private_revision_refuses(self):
        memory, binding = controller_fixture()
        memory.put(0x65000190, 1)
        with self.assertRaisesRegex(RuntimeError, "active authored"):
            READ.sample(memory, binding, LINKED, 7, 0)
        for revision, cursor, position in [(0, 1, 1), (1, 0, 1), (1, 1, 0)]:
            memory.words(0x65000114, [cursor, revision])
            memory.put(0x65000188, position)
            with self.assertRaisesRegex(RuntimeError, "not completed"):
                READ.sample(memory, binding, LINKED, 7, 1)

    def test_late_registry_or_target_recycling_refuses(self):
        memory, binding = controller_fixture()
        memory.change = 0x65000174
        with self.assertRaisesRegex(RuntimeError, "changed during sample"):
            READ.sample(memory, binding, LINKED, 7, 0)
        memory, binding = controller_fixture()
        original = memory.read

        def recycle(operation, address):
            value = original(operation, address)
            if address == 0x00257140 and memory.calls[address] == 2:
                memory.put(0x600000CC, 0x24E80001)
            return value

        memory.read = recycle
        with self.assertRaisesRegex(RuntimeError, "lifetime"):
            READ.sample(memory, binding, LINKED, 7, 0)

    def test_exact_iterator_code_is_canonical(self):
        elf = Path(__file__).resolve().parents[4] / ".d1/ps3-capture/EBOOT.1.24.elf"
        if not elf.exists():
            self.skipTest("canonical ELF stays on the analysis host")
        with elf.open("rb") as source:
            for address, word in READ.CODE_WORDS.items():
                source.seek(address - 0x10000)
                self.assertEqual(int.from_bytes(source.read(4), "big"), word)

    def test_actual_main_process_guard_and_partial_native_refusal(self):
        import rpcs3_assist_probe
        import rpcs3_memory
        import rpcs3_transition_state
        import rpcs3ctl

        for identity, generation, expected in [((975, 123), 7, 0), ((976, 123), 7, 2), ((975, 123), 8, 2)]:
            memory, binding = controller_fixture()
            binding["process"] = [975, 123]
            lifetime = dict(process=(975, 123), owner=binding["player_owner"],
                            uuid="PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a")
            with tempfile.TemporaryDirectory() as temporary:
                directory = Path(temporary)
                source, output = directory / "binding.json", directory / "result.json"
                source.write_text(json.dumps(binding))
                argv = ["reader", "--binding", str(source), "--linked-reader", str(HERE.parents[1] /
                        "infrastructure/boolean-player-interaction036/read_receiver061.py"),
                        "--tools", str(ROOT / "tools"), "--generation", str(generation),
                        "--revision", "0", "--output", str(output)]
                with mock.patch.object(sys, "argv", argv), \
                        mock.patch.object(rpcs3_assist_probe, "process_identity", return_value=identity), \
                        mock.patch.object(rpcs3_transition_state, "verify_peer"), \
                        mock.patch.object(rpcs3_memory, "relocation_lifetime", return_value=(lifetime, 0)), \
                        mock.patch.object(rpcs3ctl, "PineClient", return_value=memory) as pine:
                    status = 0
                    try:
                        READ.main()
                    except SystemExit as error:
                        status = error.code
                result = json.loads(output.read_text())
                self.assertEqual(status, expected)
                if identity[0] != 975:
                    self.assertEqual(pine.call_count, 0)
                elif generation != 7:
                    self.assertGreater(len(result["diagnostic"]["reads"]), 10)


if __name__ == "__main__":
    unittest.main()
