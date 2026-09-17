"""Hardware record alignment through the native family-3 schema arrays."""
import contextlib
import io
import json
import sys
import unittest
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from decode_bap_schema_bits import BitReader, ElfImageClient, decode_schema

ROOT = Path(__file__).resolve().parents[2]
ELF = ROOT / '.d1/ps3-capture/EBOOT.1.24.elf'

@unittest.skipUnless(ELF.exists(), 'requires local v1.24 schema ELF')
class SensorSchemaArrays(unittest.TestCase):
    def test_full_hardware_family_three_records_end_at_sequence(self):
        data = json.loads((ROOT / 'captures/rpcs3/analysis/20260911-collection/mothyards-spinmetal-sensor-diff.json').read_text())
        client = ElfImageClient(ELF, 0x10000)
        checked = 0
        for pair in data['changed'].values():
            if pair['ref']['variant'] != 3:
                continue
            for label in ['ref', 'live']:
                row = pair[label]
                with self.subTest(index=row['index'], source=label), contextlib.redirect_stdout(io.StringIO()):
                    reader = BitReader(bytes.fromhex(row['payload_hex']))
                    self.assertEqual([reader.read_bit() for _ in range(2)], [1, 1])
                    self.decode(client, reader, 0x808004fa)
                    self.assertEqual(reader.nbit, 227)
                    self.assertEqual([reader.read_bit() for _ in range(4)], [1, 0, 1, 1])
                    self.decode(client, reader, 0x80800830)
                    self.assertEqual(reader.read_uint(32), 0)
                    self.assertEqual(reader.nbit, row['bits'])
                    checked += 1
        self.assertEqual(checked, 12)

    def test_cinematic_retirement_character_array_alignment(self):
        from analyze_story_sensors import frames, sensor_records
        handle = 0x8080254d  # Native family6 authority schema.
        for conn, frame in frames(ROOT / 'captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl'):
            if conn != 1 or frame['frame_order'] != 2892 or frame['id'] != 9:
                continue
            packet = bytes.fromhex(frame['payload_hex'])
            for record in sensor_records(packet[17:], True)['records']:
                if (record['key'], record['variant'], record['index']) != ('9243dffb', 6, 22):
                    continue
                reader = BitReader(bytes.fromhex(record['payload_hex']))
                reader.read_bit()
                self.assertEqual(reader.read_bit(), 1)
                with contextlib.redirect_stdout(io.StringIO()):
                    self.decode(ElfImageClient(ELF, 0x10000), reader, handle)
                self.assertEqual(reader.nbit, 233)
                self.assertEqual(reader.nbit, record['bits'])
                return
        self.fail('missing native retirement record')

    def decode(self, client, reader, handle):
        decode_schema(client, reader, handle, depth=0, max_depth=-1, path='root',
                      seen=set(), decode_arrays=True, array_show_empty=False,
                      array_entry_limit=0)

if __name__ == '__main__':
    unittest.main()
