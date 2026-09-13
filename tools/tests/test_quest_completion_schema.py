"""Completion responses must not lose alignment at selected state root.0.11."""
import contextlib
import io
import sys
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from decode_bap_schema_bits import (
    BitReader, ElfImageClient, Field, SCHEMA_LAYOUT_INLINE124,
    array_wrapper_for_schema, decode_schema, read_scalar_array_element,
)
from diff_bap_capture import load_frames

ROOT = Path(__file__).resolve().parents[2]
ELF = ROOT / '.d1/ps3-capture/EBOOT.1.24.elf'
CAPTURE = ROOT / 'captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl'


class SelectedStateArray(unittest.TestCase):
    def test_absent_entries_preserve_indices_and_following_field(self):
        field = Field(0, 3, True, 0xffffffff, 1, 2, 0, 0, 124, 639702659, 0)
        client = Mock()
        client.read.side_effect = lambda op, offset: {16: 2048, 20: 1, 24: 1, 28: 1}[offset]
        with patch('decode_bap_schema_bits.read_schema_header',
                   return_value=(1, 0x80804c21, 2048, 2048, 2048)):
            wrapper = array_wrapper_for_schema(client, 0, SCHEMA_LAYOUT_INLINE124, [field])
        self.assertEqual(wrapper.capacity, 2048)
        bits = '0' * 18 + '111' + '0' * (2048 - 19) + '101101'
        bits += '0' * (-len(bits) % 8)
        reader = BitReader(int(bits, 2).to_bytes(len(bits) // 8, 'big'))
        present = {i: value for i in range(wrapper.capacity)
                   for exists, value in [read_scalar_array_element(reader, wrapper.scalar_field)]
                   if exists}
        self.assertEqual(present, {18: 3})
        self.assertEqual(reader.nbit, 2050)
        self.assertEqual(reader.read_uint(6), 0b101101)

    @unittest.skipUnless(ELF.exists() and CAPTURE.exists(), 'requires local v1.24 schema ELF and hardware capture')
    def test_hardware_completion_responses_decode_through_tail(self):
        client = ElfImageClient(ELF, 0x10000)
        expected = {10958: 1480, 11289: 18, 25838: 1491}
        checked = set()
        for frame in load_frames(CAPTURE):
            if frame.conn_index != 8 or frame.frame_order not in expected:
                continue
            for parent in frame.parents:
                for child in parent.children:
                    if child.token != 0xeb4b8439:
                        continue
                    with self.subTest(frame=frame.frame_order):
                        reader = BitReader(child.payload)
                        output = io.StringIO()
                        with contextlib.redirect_stdout(output):
                            decode_schema(client, reader, 0x80801743, depth=0, max_depth=10,
                                          path='root', seen=set(), decode_arrays=True,
                                          array_show_empty=False, array_entry_limit=0)
                        self.assertIn(f'root.0.11: values={expected[frame.frame_order]}:0x3@', output.getvalue())
                        self.assertNotIn('EOF', output.getvalue())
                        self.assertLessEqual(reader.remaining(), 7)
                        self.assertEqual(reader.read_uint(reader.remaining()), 0)
                        checked.add(frame.frame_order)
        self.assertEqual(checked, set(expected))

    @unittest.skipUnless(ELF.exists(), 'requires local v1.24 schema ELF')
    def test_mission_completion_boolean_keeps_xp_and_history_aligned(self):
        path = ROOT / 'captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
        if not path.exists():
            self.skipTest('requires June 16 hardware capture')
        client = ElfImageClient(ELF, 0x10000)
        checked = False
        for frame in load_frames(path):
            if frame.conn_index != 0 or frame.frame_order != 51408:
                continue
            for parent in frame.parents:
                for child in parent.children:
                    if child.token != 0xeb4b8439:
                        continue
                    reader, output = BitReader(child.payload), io.StringIO()
                    with contextlib.redirect_stdout(output):
                        decode_schema(client, reader, 0x80801743, depth=0, max_depth=10,
                                      path='root', seen=set(), decode_arrays=True,
                                      array_show_empty=False, array_entry_limit=0)
                    decoded = output.getvalue()
                    self.assertIn('root.0.6.5: bool width=1 value=1', decoded)
                    self.assertIn('decoded=4435', decoded)
                    self.assertIn('root.0.11: values=43:0x3@', decoded)
                    self.assertEqual(reader.remaining(), 5)
                    self.assertEqual(reader.read_uint(5), 0)
                    checked = True
        self.assertTrue(checked)


if __name__ == '__main__':
    unittest.main()
