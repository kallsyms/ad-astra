#!/usr/bin/env python3
"""Check the real retained guard with exact A/B and adversarial batch inputs."""
import importlib.util
from pathlib import Path
import struct
import unittest


def module(name, filename):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(filename))
    result = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(result)
    return result


m = module("p23_adapter", "P23-coalesced-timer003.py")
f = module("p23_fixture", "P23-fake-memory001.py")
base = m.load_base(Path(__file__).with_name("P23-timer-reader-base001.py"))


def prepared():
    client, address, owner, handle, deps, binding = f.fixture()
    recorder = m.RecordingReads(client)
    first = base.capture(recorder, binding, "u", **deps)
    binding["player_identity"] = {key: first["living"][key] for key in base.PLAYER_KEYS}
    recorder = m.RecordingReads(client)
    base.capture(recorder, binding, "u", **deps)
    plan = {"base_sha256": m.BASE_SHA, "binding_sha256": m.digest(binding),
            "commands": recorder.commands, "commands_sha256": m.digest(recorder.commands)}
    return client, address, deps, binding, plan


class CoalescedTest(unittest.TestCase):
    def test_exact_A_and_B_with_same_ordered_plan(self):
        client, address, deps, binding, plan = prepared()
        a = m.sample(base, client, binding, plan, deps)
        self.assertEqual(a["label"], "A-unexpired")
        self.assertEqual(a["observation"]["timer"]["fraction"], 0)
        client.set(address + 0x30, 300)
        client.set(address + 0x34, 0)
        client.set(address + 0xE8, struct.unpack(">I", struct.pack(">f", 1))[0])
        b = m.sample(base, client, binding, plan, deps)
        self.assertEqual(b["label"], "B-completed")
        self.assertEqual(b["observation"]["timer"]["fraction"], 1)
        self.assertEqual(a["commands_sha256"], b["commands_sha256"])
        self.assertEqual(a["memory_writes"], 0)
        self.assertEqual(b["controller_inputs"], 0)

    def test_duplicate_before_after_reads_are_preserved(self):
        client, address, deps, binding, plan = prepared()
        sentinel = ("read32", address)
        self.assertGreater(plan["commands"].count(sentinel), 2)
        count = 0

        def race(operation, target):
            nonlocal count
            if (operation, target) == sentinel:
                count += 1
                if count == 2:
                    client.set(address, 123)

        client.hook = race
        with self.assertRaises(RuntimeError):
            m.sample(base, client, binding, plan, deps)

    def test_illegal_third_core_and_wrong_owner_refuse(self):
        for offset, value in ((0x30, 99), (0x1C, 999)):
            with self.subTest(offset=offset):
                client, address, deps, binding, plan = prepared()
                client.set(address + offset, value)
                with self.assertRaises(RuntimeError):
                    m.sample(base, client, binding, plan, deps)

    def test_retired_source_refuses_without_reading_stale_timer_as_B(self):
        client, address, deps, binding, plan = prepared()
        original = deps["read_target"]
        deps["read_target"] = lambda *args: {**original(*args), "sensed_has_live_entity": False}
        with self.assertRaises(base.ObservationRefused) as error:
            m.sample(base, client, binding, plan, deps)
        self.assertNotIn("timer", error.exception.partial)

    def test_new_pointer_and_changed_shape_refuse(self):
        client, address, deps, binding, plan = prepared()
        client.set(0x01B29450, 0x30020010)
        with self.assertRaises(RuntimeError):
            m.sample(base, client, binding, plan, deps)

    def test_real_prepare_path_qualifies_three_coalesced_A_samples(self):
        client, address, deps, _, _ = prepared()
        binding, plan, positive = m.prepare(base, client, 8, 42, lambda *_: (12, address), deps)
        self.assertEqual(len(positive), 3)
        self.assertTrue(all(row["label"] == "A-unexpired" for row in positive))
        m.check_plan(plan, binding)


class PacketBoundsTest(unittest.TestCase):
    def test_large_ordered_vector_preserves_every_duplicate_and_boundary(self):
        commands = [("read64", 0x60000000 + 8 * i) for i in range(15001)]
        commands += [("read8", 0x60000010)] * 12001
        batches = m.packet_batches(commands)
        self.assertGreater(len(batches), 2)
        self.assertEqual([command for batch in batches for command in batch], commands)
        for batch in batches:
            self.assertLessEqual(len(batch) * 5 + 4, m.MAX_REQUEST_BYTES)
            self.assertLessEqual(sum(m.WIDTHS[operation] for operation, _ in batch) + 5, m.MAX_RESPONSE_BYTES)


if __name__ == "__main__":
    unittest.main()
