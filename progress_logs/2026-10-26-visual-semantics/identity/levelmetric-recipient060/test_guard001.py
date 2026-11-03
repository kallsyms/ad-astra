import copy
import json
from pathlib import Path
import unittest

import observe001 as observe
import read_binding001 as binding


class NativeFixture:
    """Retained Team010 ownership inputs plus synthetic resolver/metric controls.

    This does not assign the synthetic 53.5 value to the retained live sample.
    """

    def __init__(self):
        path = Path(__file__).with_name("retained-binding-fixture001.json")
        retained = json.loads(path.read_text())
        native = retained["local_player_binding"]
        self.character = int(retained["character_key"], 16)
        self.guardian = retained["player_metadata"]["guardian"]
        self.resource = native["player_resource"]
        self.handle = native["player_resource_handle"]
        self.words = dict(binding.CODE)
        self.words.update({0x01897C44: native["singleton"],
                           native["singleton"]: 0x013E7CF0,
                           0x013E7CF0 + 0x98: 0x01853EC8, 0x01853EC8: 0x002FBA10,
                           0x01B294F0: native["inputs"],
                           native["inputs"] + 0xCC: native["selected_input"]})
        self.words.update({binding.POOL + offset: word
                           for offset, word in zip(binding.POOL_FIELDS, native["pool_words"])})
        self.words[native["manager"] + 8] = native["bitmap_owner"]
        self.words[native["bitmap_owner"] + 8] = native["bitmap"]
        self.words[native["bitmap"]] = native["bitmap_word"]
        self.words[native["generation_address"]] = native["generation_word"]
        players = retained["player_metadata"]["row_address"]
        self.words.update({players + 0x18: self.character >> 32,
                           players + 0x1C: self.character & 0xFFFFFFFF,
                           players + 0x50: self.handle, players + 0x54: self.guardian})
        self.words.update({self.resource + 4: 0x27C, self.resource + 8: 0x8080295E,
                           self.resource + 0x14: 0x80802236, self.resource + 0x1C: self.handle,
                           self.resource + 0x130: native["full_player_handle"],
                           self.resource + 0x180: self.character >> 32,
                           self.resource + 0x184: self.character & 0xFFFFFFFF,
                           self.resource + 0x134: self.handle, self.resource + 0x138: 0x1B8,
                           self.resource + 0x1B8 + 0x34: 0x42560000})
        owner, tables, stride = 0x30000000, 0x30001000, 0x400
        table = tables + binding.bank(self.handle) * 64
        self.words.update({0x01896D50: owner, owner: tables,
                           table + 0x10: self.resource - (self.handle & 0x1FFF) * stride,
                           table + 0x30: stride, table + 0x34: 0,
                           self.resource + 8: 0x8080295E})

    def read_many(self, requests):
        return [self.words[address] for kind, address in requests]


def successful_framework_log():
    rows = [f"Qd1TraceAdd:{pc:08x} (identity LevelMetric {pc:08x}) -> OK" for pc in observe.PCS]
    for prefix, count in (("Qd1TraceMemCond:", 5), ("Qd1TraceCond:", 1), ("Qd1TraceMemAdd:", 4)):
        rows += [f"{prefix}{index} -> OK" for index in range(count)]
    rows += ["trace SIGUSR1 trigger armed for pid 1", "Qd1TraceRemoveAll -> OK"]
    for pc in observe.PCS:
        rows += [f"Qd1TraceDump:{pc:08x}:10 -> counts;005ae46c=0;005ae49c=0"]
    return "\n".join(rows)


class GuardTests(unittest.TestCase):
    def test_retained_owner_selects_sensed_buffer(self):
        fixture = NativeFixture()
        result = binding.snapshot(fixture, fixture.character, fixture.guardian)
        self.assertEqual(result["selected_mode"], "local_sensed_state")
        self.assertEqual(result["LevelMetric"], 53.5)
        self.assertLess(result["guest_bytes_read"], 2048)

    def test_received_and_sensed_stay_distinct(self):
        fixture = NativeFixture()
        fixture.words[fixture.resource + 0x138] = 0x144
        fixture.words[fixture.resource + 0x178] = 0x42200000
        self.assertEqual(binding.snapshot(fixture, fixture.character, fixture.guardian)["selected_mode"], "received_authority")

    def test_wrong_key_guardian_handle_and_code_refuse(self):
        fixture = NativeFixture()
        for address in (fixture.resource + 0x180, fixture.resource + 0x130, 0x005AE46C):
            changed = copy.deepcopy(fixture)
            changed.words[address] ^= 1
            with self.subTest(address=address), self.assertRaises(ValueError):
                binding.snapshot(changed, changed.character, changed.guardian)
        with self.assertRaises(ValueError):
            binding.snapshot(fixture, fixture.character, fixture.guardian ^ 1)

    def test_unjoined_getter_buffer_refuses(self):
        fixture = NativeFixture()
        fixture.words[fixture.resource + 0x138] = 0x154
        with self.assertRaises(ValueError):
            binding.snapshot(fixture, fixture.character, fixture.guardian)

    def test_owner_changes_during_read_refuse(self):
        fixture = NativeFixture()
        original = fixture.read_many
        address = fixture.resource + 0x130
        count = 0

        def changing(requests):
            nonlocal count
            result = original(requests)
            if any(a == address for _, a in requests):
                count += 1
                if count == 2:
                    result[[a for _, a in requests].index(address)] ^= 1
            return result

        fixture.read_many = changing
        with self.assertRaises(ValueError):
            binding.snapshot(fixture, fixture.character, fixture.guardian)

    def test_signed_bank_control(self):
        self.assertEqual(binding.bank(0x808027F3), 0x401)
        self.assertEqual(binding.bank(0x80CC2001), 0x661)

    def test_saved_lr_capture_uses_native_std_displacement(self):
        self.assertEqual(binding.CODE[0x005AE474], 0xF821FF71)
        self.assertEqual(binding.CODE[0x005AE478], 0xF80100A0)
        self.assertEqual(observe.saved_lr_offset(), 0xA0)
        arguments = observe.trace_arguments({"character": "2000000021f35ec8", "selected_state": 0x60000144})
        self.assertIn("0x5ae49c:r1:0xa0:0x8", arguments)
        self.assertNotIn("0x5ae49c:r1:0x90:0x8", arguments)

    def test_actual_decoder_gate_rejects_fast_and_llvm(self):
        good = "Used configuration:\n  PPU Decoder: Interpreter (static)\n  SPU Decoder: Recompiler (LLVM)\nBoot path: x"
        observe.require_static_decoder(good)
        for bad in (good.replace("Interpreter (static)", "Interpreter (fast)"),
                    good.replace("Interpreter (static)", "Recompiler (LLVM)"),
                    "invalid enum or integer\n" + good):
            with self.assertRaises(ValueError):
                observe.require_static_decoder(bad)

    def test_zero_hits_are_a_successful_bounded_window(self):
        self.assertEqual(observe.require_framework_success(0, successful_framework_log()),
                         {"005ae46c": 0, "005ae49c": 0})

    def test_framework_errors_or_missing_cleanup_refuse(self):
        text = successful_framework_log()
        for code, bad in ((2, text), (0, text.replace(" -> OK", " -> E03", 1)),
                          (0, text.replace("Qd1TraceRemoveAll -> OK", "")),
                          (0, text.replace("Qd1TraceDump:005ae49c:10 -> counts", ""))):
            with self.assertRaises(ValueError):
                observe.require_framework_success(code, bad)

    def test_partial_registration_cleanup_is_process_guarded(self):
        events = []

        class Remote:
            def __init__(self, *args):
                events.append("connect")

            def send(self, command, **kwargs):
                events.append(command)
                return "OK"

            def close(self):
                events.append("close")

        class Framework:
            pass

        Framework.Remote = Remote

        def guard(**kwargs):
            events.append("identity")

        observe.cleanup_partial_registration(Framework, guard)
        self.assertEqual(events, ["identity", "connect", "Qd1TraceRemoveAll", "D", "close"])
        events.clear()

        def replaced(**kwargs):
            raise ValueError("replacement process")

        with self.assertRaises(ValueError):
            observe.cleanup_partial_registration(Framework, replaced)
        self.assertEqual(events, [])


if __name__ == "__main__":
    unittest.main()
