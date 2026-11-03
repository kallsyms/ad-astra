"""Offline fixture checks for the bounded current-mirror read only."""

import importlib.util
from pathlib import Path
import struct
import unittest


path = Path(__file__).with_name("personal-respawn-mirror-012.py")
spec = importlib.util.spec_from_file_location("mirror", path)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class Client:
    def __init__(self, seconds=3):
        self.state = 0x60000008
        self.values = dict(module.CODE)
        self.values[0x01B28860] = self.state - 8
        for offset, value in [(0x125C, 7), (0x1820, 163), (0x17EE, 163), (0x16B0, 7)]:
            self.values[self.state + offset] = value
        for index in range(7):
            row = [index + 1, module.REAL, 0, 0, 0, 0]
            if index == 6:
                row[0] = module.KEY
                row[2] = struct.unpack(">I", struct.pack(">f", seconds))[0]
            for word, value in enumerate(row):
                self.values[self.state + 0x1260 + index * 24 + word * 4] = value
        self.block_reads = 0
        self.drift = False

    def read(self, kind, address):
        return self.values[address]

    def read_many(self, requests):
        result = [self.read(kind, address) for kind, address in requests]
        if len(requests) == 42:
            self.block_reads += 1
            if self.drift and self.block_reads == 2:
                result[5] += 1
        return result


class MirrorTests(unittest.TestCase):
    def test_values_and_owner_callback(self):
        for seconds in (3, 7):
            calls = []
            result = module.snapshot(Client(seconds), {"owner": 9},
                                     lambda client, binding: calls.append(binding), seconds)
            self.assertEqual(result["normal_seconds"], seconds)
            self.assertEqual(calls, [{"owner": 9}, {"owner": 9}])
            self.assertEqual(result["memory_writes"], 0)

    def test_exact_layout_and_context_rejections(self):
        for address, replacement in [(0x0071A33C, 0), (0x01B28860, 0),
                                     (0x60000008 + 0x125C, 6), (0x60000008 + 0x1820, 1),
                                     (0x60000008 + 0x17EE, 1),
                                     (0x60000008 + 0x1260 + 6 * 24, 1),
                                     (0x60000008 + 0x1260 + 6 * 24 + 4, 0)]:
            with self.subTest(address=hex(address)):
                client = Client()
                client.values[address] = replacement
                with self.assertRaises(RuntimeError):
                    module.snapshot(client, {}, lambda *_: None, 3)

    def test_value_and_nonatomic_rejections(self):
        with self.assertRaisesRegex(RuntimeError, "expected"):
            module.snapshot(Client(7), {}, lambda *_: None, 3)
        client = Client()
        client.drift = True
        with self.assertRaisesRegex(RuntimeError, "non-atomic"):
            module.snapshot(client, {}, lambda *_: None, 3)


if __name__ == "__main__":
    unittest.main()
