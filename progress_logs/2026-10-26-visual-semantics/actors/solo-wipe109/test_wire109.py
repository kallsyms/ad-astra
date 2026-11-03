"""Independent schema decode of actual normal-handler writer records."""
import copy
import hashlib
import json
from pathlib import Path
import unittest

import read_wire109 as wire


class ActualWriterRecords(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.folder = Path(__file__).resolve().parent
        elf = wire.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
        if hashlib.sha256(elf.read_bytes()).hexdigest() != wire.ELF_SHA:
            raise ValueError('canonical schema image differs')
        cls.native = wire.NativeSchemaReader(wire.ElfImageClient(elf, 0x10000))
        cls.proofs = {}
        for name in ('baseline-mismatched-map20', 'authored-Blast-map2'):
            path = cls.folder / 'evidence109c' / ('proof109c-' + name + '.json')
            cls.proofs[name] = json.loads(path.read_text())['whole_written_records']

    def decoded(self, name):
        return [wire.decode(self.native, row['family'], row['record_hex'], row['bits'])
                for row in self.proofs[name]]

    def test_actual_baseline_and_corrected_full_bodies(self):
        for name, phase, map_bubble, restricted in (
                ('baseline-mismatched-map20', 0, 20, False),
                ('authored-Blast-map2', 4, 2, True)):
            rows = self.decoded(name)
            life = [row for row in rows if row['family'] == 16][-1]
            wipe = [row for row in rows if row['family'] == 34][-1]
            self.assertEqual((life['phase'], life['phase_index'], life['map_bubble']),
                             (3, phase, map_bubble))
            self.assertEqual(wipe['restricted'], restricted)
            self.assertFalse(wipe['timer_running'])

    def test_changed_bit_extent_refuses(self):
        row = self.proofs['authored-Blast-map2'][-1]
        with self.assertRaisesRegex(ValueError, 'boundary'):
            wire.decode(self.native, row['family'], row['record_hex'], row['bits'] - 1)

    def test_nonzero_byte_padding_refuses(self):
        row = self.proofs['authored-Blast-map2'][-1]
        raw = bytearray.fromhex(row['record_hex'])
        self.assertNotEqual(row['bits'] % 8, 0)
        raw[-1] |= 1
        with self.assertRaisesRegex(ValueError, 'padding'):
            wire.decode(self.native, row['family'], raw.hex(), row['bits'])

    def test_absent_authority_refuses(self):
        row = self.proofs['authored-Blast-map2'][-1]
        raw = bytearray.fromhex(row['record_hex'])
        raw[0] &= ~0x40
        with self.assertRaisesRegex(ValueError, 'absent'):
            wire.decode(self.native, row['family'], raw.hex(), row['bits'])

    def test_unknown_family_refuses(self):
        row = self.proofs['authored-Blast-map2'][-1]
        with self.assertRaisesRegex(ValueError, 'family'):
            wire.decode(self.native, 35, row['record_hex'], row['bits'])

    def test_sparse_required_field_refuses(self):
        fields = self.decoded('authored-Blast-map2')[-1]['native_fields']
        changed = copy.deepcopy(fields)
        changed[0]['present'] = False
        with self.assertRaisesRegex(ValueError, 'omitted'):
            wire.value(changed, '0')


if __name__ == '__main__':
    unittest.main()
