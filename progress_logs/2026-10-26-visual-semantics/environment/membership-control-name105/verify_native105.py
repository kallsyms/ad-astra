"""Check the completed compatibility bodies against pristine native schemas."""
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def main():
    elf = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    digest = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert digest == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    fields, array = reader.layout(0x80800C93)
    counter, = [field for field in fields if field.object_offset == 4]
    assert array is None and counter.type_id == 5 and counter.bit_width == 32
    assert not counter.has_presence and counter.aux0 == 0x80000000
    path = Path(__file__).with_name("serialization105b.json")
    rows = []
    for record in json.loads(path.read_text())["cases"]:
        wire = bytes.fromhex(record["wire_hex"])
        bits = Bits(wire)
        control = reader.read(bits, 0x80800C93)
        assert bits.pos == 43
        reader.read(bits, 0x80800BF9)
        assert bits.pos == len(wire) * 8 == 96
        word, = [field for field in control if field["offset"] == "4"]
        value = record["legacy_json"]["Counter"]
        assert word["present"] and word["value"] == ((value & 0xFFFFFFFF) ^ 0x80000000)
        rows.append(dict(wire_hex=record["wire_hex"], consumed_bits=bits.pos,
                         explicit_native_word=True, legacy_value=value, encoded_word=word["value"]))
    print(json.dumps(dict(status="PASS", canonical_ELF_sha256=digest,
                         control_handle="80800c93", required_word_offset="04", word_width=32,
                         bias="80000000", cases=rows, native_units_or_recipient_claim=False), indent=2))


if __name__ == "__main__":
    main()
