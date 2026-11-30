"""Tests for BAP schema bitstream decoding, array wrappers, and inline-124 field locations."""

import contextlib
import io
import json
from pathlib import Path
import sys
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import decode_bap_schema_bits as codec
from resolve_bap7b_descriptors import validate_inline124_schema_root


class DescriptorMemory:
    def __init__(self):
        fixture = json.loads(
            (Path(__file__).parent / "fixtures/squad-inline124-descriptor.json").read_text()
        )
        self.root = fixture["root"]
        self.base = fixture["base"]
        self.data = bytes.fromhex(fixture["hex"])

    def read(self, operation, address):
        size = int(operation.removeprefix("read")) // 8
        offset = address - self.base
        if offset < 0 or offset + size > len(self.data):
            raise ValueError("outside bounded descriptor fixture")
        return int.from_bytes(self.data[offset : offset + size], "big")

    def schema_root_for_handle(self, handle):
        if handle != 0x8080071E:
            raise ValueError("unexpected schema handle")
        return "native-fixture", self.root


class NestedSchemaArrayTests(unittest.TestCase):
    def test_child_pair_keeps_next_field_aligned(self):
        class SyntheticClient:
            def schema_root_for_handle(self, handle):
                return "synthetic", handle

            def read(self, operation, address):
                return {0x1010: 2, 0x1014: 4, 0x1018: 4, 0x101C: 0}[address]

        field = codec.Field(0, 9, False, 0xFFFFFFFF, 0, 32, 0, 0, 4, 4, 0)
        reader = codec.BitReader(bytes.fromhex("123456789abcdef05a"))
        with (
            patch.object(codec, "schema_root_layout", return_value=codec.SCHEMA_LAYOUT_INLINE124),
            patch.object(codec, "read_schema_header", return_value=(1, 0x1000, 8, 8, 0)),
            patch.object(codec, "read_fields", return_value=[field]),
            contextlib.redirect_stdout(io.StringIO()),
        ):
            present, lines = codec.decode_array_entry(
                SyntheticClient(), reader, 0x1000, path="pair", seen=set()
            )
        self.assertTrue(present)
        self.assertEqual(reader.read_uint(8), 0x5A)
        self.assertIn("0x12345678", "\n".join(lines))
        self.assertIn("0x9abcdef0", "\n".join(lines))


class RosterSchemaArrayTests(unittest.TestCase):
    def test_present_s16_arrays_keep_per_element_presence(self):
        field = codec.Field(0, 4, True, 0xFFFFFFFF, 32768, 16, 0, 0, 0, 0, 0)
        for handle, capacity in [(0x808045C4, 16), (0x8080599A, 32)]:
            values = {16: capacity, 20: 2, 24: 2, 28: 1}
            client = Mock()
            client.read.side_effect = lambda op, offset, v=values: v[offset]
            with patch(
                "decode_bap_schema_bits.read_schema_header",
                return_value=(1, handle, capacity * 2, capacity * 2, capacity),
            ):
                wrapper = codec.array_wrapper_for_schema(
                    client, 0, codec.SCHEMA_LAYOUT_INLINE124, [field]
                )
            self.assertEqual(wrapper.capacity, capacity)
            # Present -1, absent, present +5; absent entry consumes one presence bit.
            bits = "1" + format(0x7FFF, "016b") + "0" + "1" + format(0x8005, "016b")
            bits += "0" * (-len(bits) % 8)
            reader = codec.BitReader(int(bits, 2).to_bytes(len(bits) // 8, "big"))
            self.assertEqual(
                [codec.read_scalar_array_element(reader, wrapper.scalar_field) for _ in range(3)],
                [(True, 0x7FFF), (False, None), (True, 0x8005)],
            )
            self.assertEqual(reader.nbit, 35)

    def test_unknown_presence_wrapper_stays_unsupported(self):
        field = codec.Field(0, 4, True, 0xFFFFFFFF, 32768, 16, 0, 0, 0, 0, 0)
        client = Mock()
        client.read.side_effect = lambda op, offset: {16: 16, 20: 2, 24: 2, 28: 1}[offset]
        with patch(
            "decode_bap_schema_bits.read_schema_header",
            return_value=(1, 0x80800000, 32, 32, 16),
        ):
            self.assertIsNone(
                codec.array_wrapper_for_schema(
                    client, 0, codec.SCHEMA_LAYOUT_INLINE124, [field]
                )
            )


class InlineSchemaLocationTests(unittest.TestCase):
    def test_current_field_location_not_next_field(self):
        memory = DescriptorMemory()
        self.assertEqual(validate_inline124_schema_root(memory, memory.root), (True, "ok"))
        fields = codec.read_fields(memory, memory.root)
        offsets = [
            0, 8, 0x10, 0x2C, 0x40, 0x44, 0x48, 0x4C, 0x50,
            0x58, 0x60, 0x64, 0x68, 0x6C, 0x70, 0x74, 0x75, 0x78,
        ]
        self.assertEqual([field.object_offset for field in fields], offsets)
        self.assertEqual([field.bit_or_hash for field in fields], offsets)
        self.assertEqual([field.tag for field in fields], list(range(15)) + [0, 0, 15])
        self.assertEqual(
            (fields[10].type_id, fields[10].has_presence, fields[10].bit_width),
            (5, True, 31),
        )
        self.assertEqual(fields[-1].object_offset + 4, 0x7C)

    def test_field_ten_delta_keeps_wire_layout(self):
        memory = DescriptorMemory()
        bits = "0" * 10 + "1" + format(1, "031b") + "0" * 4 + "01" + "001" + "0"
        data = int(bits + "0" * (-len(bits) % 8), 2).to_bytes((len(bits) + 7) // 8, "big")
        reader = codec.BitReader(data)
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            codec.decode_schema(
                memory,
                reader,
                0x8080071E,
                depth=0,
                max_depth=0,
                path="root",
                seen=set(),
                decode_arrays=True,
                array_show_empty=False,
                array_entry_limit=0,
            )
        self.assertEqual(reader.nbit, len(bits))
        self.assertIn("off=0x60", output.getvalue())


if __name__ == "__main__":
    unittest.main()
