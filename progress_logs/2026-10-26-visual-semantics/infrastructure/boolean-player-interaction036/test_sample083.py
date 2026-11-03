"""Finite controls for the new S01-origin and higher-override fences."""
from pathlib import Path
import sys
import shutil
import tempfile
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
FAMILY = HERE.parents[1]
sys.path[:0] = [str(HERE), str(FAMILY / 'environment/lifetime-boolean027'),
               str(FAMILY / 'environment/phase-index021'), str(HERE.parents[3] / 'tools')]
import sample083


class Client:
    def __init__(self, boolean=False):
        self.root = 0x30000000
        self.address = self.root + 8 + 0x125C
        self.resource = 0x60010000
        self.memory = {0x01B28860: self.root, self.address: 1,
                       self.resource + 0x5F0: 0,
                       0x01AA9574: 1, 0x01AA9578: 2, 0x01AA957C: 3}
        self.entry([sample083.KEY, 0x80800004, int(boolean) << 24, 0, 0, 0])

    def entry(self, words):
        self.memory.update({self.address + 4 + i * 4: word for i, word in enumerate(words)})

    def read(self, operation, address):
        assert operation == 'read32'
        return self.memory[address]

    def read_many(self, operations):
        return [self.read(*operation) for operation in operations]

    def lifetime(self):
        return dict(catalog_entry=dict(resource_address=self.resource),
                    parameters=dict(count=0))


class Controls(unittest.TestCase):
    def test_actual_pinned_source_proofs_load_both_coordinate_formats(self):
        with tempfile.TemporaryDirectory() as directory:
            destination = Path(directory)
            shutil.copy2(HERE / 's01-map-bridge083.json', destination)
            shutil.copy2(FAMILY / 'environment/global-options-bridge060/native-proof060.json', destination)
            with patch.object(sample083, '__file__', str(destination / 'sample083.py')):
                words = sample083.source_words()
            self.assertEqual(words[0x003AD840], 0x807F125C)
            self.assertEqual(words[0x0071A150], 0x38A02960)
            addresses = []
            for high, low in ((0x003ADAA4, 0x003ADAB0),
                              (0x003ADAE0, 0x003ADAF0),
                              (0x003ADB1C, 0x003ADB28)):
                displacement = int.from_bytes((words[low] & 0xFFFF).to_bytes(2, 'big'),
                                              'big', signed=True)
                addresses.append(((words[high] & 0xFFFF) << 16) + displacement)
            self.assertEqual(tuple(addresses), sample083.FINAL_KEY_ADDRESSES)

    def test_both_canonical_values_and_separate_live_base(self):
        for boolean in (False, True):
            with self.subTest(boolean=boolean):
                client = Client(boolean)
                value = sample083.origin(client, client.lifetime())
                self.assertEqual(value['boolean'], boolean)
                self.assertEqual(value['live'], client.root + 8)
                self.assertEqual(value['address'], client.root + 8 + 0x125C)

    def test_wrong_key_and_wrong_schema_refuse(self):
        for words in ([1, 0x80800004, 0, 0, 0, 0],
                      [sample083.KEY, 0x80800005, 0, 0, 0, 0]):
            with self.subTest(words=words):
                client = Client()
                client.entry(words)
                with self.assertRaisesRegex(RuntimeError, 'canonical cold S01 Boolean'):
                    sample083.origin(client, client.lifetime())

    def test_noncanonical_boolean_payload_refuses(self):
        client = Client()
        client.entry([sample083.KEY, 0x80800004, 1, 0, 0, 0])
        with self.assertRaisesRegex(RuntimeError, 'canonical cold S01 Boolean'):
            sample083.origin(client, client.lifetime())

    def test_absent_and_duplicate_target_refuse(self):
        for count in (0, 2):
            with self.subTest(count=count):
                client = Client()
                client.memory[client.address] = count
                client.entry([sample083.KEY, 0x80800004, 0, 0, 0, 0] * count)
                with self.assertRaisesRegex(RuntimeError, 'canonical cold S01 Boolean'):
                    sample083.origin(client, client.lifetime())

    def test_f16_parameter_or_modifier_source_refuses(self):
        for parameters, modifiers in ((1, 0), (0, 1)):
            with self.subTest(parameters=parameters, modifiers=modifiers):
                client = Client()
                lifetime = client.lifetime()
                lifetime['parameters']['count'] = parameters
                client.memory[client.resource + 0x5F0] = modifiers
                with self.assertRaisesRegex(RuntimeError, 'could override'):
                    sample083.origin(client, lifetime)

    def test_each_later_fixed_key_refuses(self):
        for address in (0x01AA9574, 0x01AA9578, 0x01AA957C):
            with self.subTest(address=address):
                client = Client()
                client.memory[address] = sample083.KEY
                with self.assertRaisesRegex(RuntimeError, 'later fixed key'):
                    sample083.origin(client, client.lifetime())

    def test_changed_origin_and_late_source_refuse(self):
        for address in (0x01B28860, 0x01AA957C, 0x30001264):
            with self.subTest(address=address):
                client = Client()
                initial = client.read
                counts = {}

                def read(operation, location):
                    counts[location] = counts.get(location, 0) + 1
                    value = initial(operation, location)
                    return value ^ 4 if location == address and counts[location] > 1 else value

                client.read = read
                with self.assertRaisesRegex(RuntimeError, 'fences changed'):
                    sample083.origin(client, client.lifetime())

    def test_out_of_bounds_count_refuses_before_entries(self):
        client = Client()
        client.memory[client.address] = 51
        with self.assertRaisesRegex(RuntimeError, 'count exceeds'):
            sample083.origin(client, client.lifetime())


if __name__ == '__main__':
    unittest.main()
