"""Nested arrays must consume complete elements before the next field."""
import contextlib
import io
import sys
import unittest
from pathlib import Path
from unittest.mock import patch
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import decode_bap_schema_bits as codec

class NestedSchemaArray(unittest.TestCase):
    def test_child_pair_keeps_next_field_aligned(self):
        class Client:
            def schema_root_for_handle(self, handle):
                return 'synthetic', handle
            def read(self, operation, address):
                return {0x1010: 2, 0x1014: 4, 0x1018: 4, 0x101c: 0}[address]
        field = codec.Field(0, 9, False, 0xffffffff, 0, 32, 0, 0, 4, 4, 0)
        reader = codec.BitReader(bytes.fromhex('123456789abcdef05a'))
        with patch.object(codec, 'schema_root_layout', return_value=codec.SCHEMA_LAYOUT_INLINE124), \
             patch.object(codec, 'read_schema_header', return_value=(1, 0x1000, 8, 8, 0)), \
             patch.object(codec, 'read_fields', return_value=[field]), \
             contextlib.redirect_stdout(io.StringIO()):
            present, lines = codec.decode_array_entry(Client(), reader, 0x1000, path='pair', seen=set())
        self.assertTrue(present)
        self.assertEqual(reader.read_uint(8), 0x5a)
        self.assertIn('0x12345678', '\n'.join(lines))
        self.assertIn('0x9abcdef0', '\n'.join(lines))

if __name__ == '__main__':
    unittest.main()
