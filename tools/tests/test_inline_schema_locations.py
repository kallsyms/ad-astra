"""Metadata locations and wire alignment from a bounded native descriptor."""
import contextlib
import hashlib
import io
import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from decode_bap_schema_bits import BitReader, decode_schema, read_fields
from resolve_bap7b_descriptors import validate_inline124_schema_root


class DescriptorMemory:
    def __init__(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/squad-inline124-descriptor.json").read_text())
        self.root, self.base = fixture["root"], fixture["base"]
        self.data = bytes.fromhex(fixture["hex"])
        assert hashlib.sha256(self.data).hexdigest() == fixture["sha256"]

    def read(self, operation, address):
        size = int(operation.removeprefix("read")) // 8
        offset = address - self.base
        if offset < 0 or offset + size > len(self.data):
            raise ValueError("outside bounded descriptor fixture")
        return int.from_bytes(self.data[offset:offset+size], "big")

    def schema_root_for_handle(self, handle):
        if handle != 0x8080071e:
            raise ValueError("unexpected schema handle")
        return "native-fixture", self.root


class InlineSchemaLocations(unittest.TestCase):
    def test_current_field_location_not_next_field(self):
        memory = DescriptorMemory()
        self.assertEqual(validate_inline124_schema_root(memory, memory.root), (True, "ok"))
        fields = read_fields(memory, memory.root)
        offsets = [0, 8, 0x10, 0x2c, 0x40, 0x44, 0x48, 0x4c, 0x50,
                   0x58, 0x60, 0x64, 0x68, 0x6c, 0x70, 0x74, 0x75, 0x78]
        self.assertEqual([f.object_offset for f in fields], offsets)
        self.assertEqual([f.bit_or_hash for f in fields], offsets)
        self.assertEqual([f.tag for f in fields], list(range(15)) + [0, 0, 15])
        self.assertEqual((fields[10].type_id, fields[10].has_presence, fields[10].bit_width), (5, True, 31))
        # Final location is inside the 0x7c-byte structure. Old labels read
        # unrelated data after the final field and missed this boundary.
        self.assertEqual(fields[-1].object_offset + 4, 0x7c)

    def test_field_ten_delta_keeps_wire_layout(self):
        memory = DescriptorMemory()
        bits = "0" * 10 + "1" + format(1, "031b") + "0" * 4 + "01" + "001" + "0"
        data = int(bits + "0" * (-len(bits) % 8), 2).to_bytes((len(bits) + 7) // 8, "big")
        reader = BitReader(data)
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            decode_schema(memory, reader, 0x8080071e, depth=0, max_depth=0,
                          path="root", seen=set(), decode_arrays=True,
                          array_show_empty=False, array_entry_limit=0)
        self.assertEqual(reader.nbit, len(bits))
        self.assertIn("off=0x60", output.getvalue())


if __name__ == "__main__":
    unittest.main()
