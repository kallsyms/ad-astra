"""Bounded native-descriptor audit of the historical final roster byte."""
import hashlib
import json
import sys
from pathlib import Path

ROOT = Path.cwd()
HERE = ROOT / "progress_logs/2026-10-26-visual-semantics/infrastructure/participation-final-byte006"
sys.path.insert(0, str(ROOT / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def value(fields, offset):
    selected = next(f for f in fields if f["offset"] == offset)
    assert selected["present"]
    return selected["value"]


def signed(code):
    value = code ^ 0x80
    return value - 256 if value >= 128 else value


def main():
    native = NativeSchemaReader(ElfImageClient(ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    field = native.layout(0x80801927)[0][6]
    assert (field.type_id, field.object_offset, field.bit_width, field.aux0, field.has_presence) == (3, 0x3d9, 8, 128, True)
    source = ROOT / "captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl"
    selected = []
    for line in source.read_text().splitlines():
        row = json.loads(line)
        if row.get("frame_order") not in (431, 456, 472, 529, 609):
            continue
        raw = bytes.fromhex(row.get("payload_hex", ""))
        if raw[:2] != bytes.fromhex("02be"):
            continue
        bits = Bits(raw[2:])
        fields = native.read(bits, 0x8080193c)
        roster = value(value(fields, "20"), "10")
        code = value(roster, "3d9")
        used = bits.pos
        padding = (len(raw) - 2) * 8 - used
        assert padding == 4 and bits.u(padding) == 0
        selected.append(dict(frame=row["frame_order"], bytes=len(raw), payload_sha256=hashlib.sha256(raw).hexdigest(),
                             body_bits=used, zero_padding_bits=padding, final_byte_code=code, final_byte_signed=signed(code)))
    assert len(selected) == 5
    literals = []
    for decoded in range(-128, 128):
        code = (decoded & 255) ^ 128
        raw = int("0000001" + f"{code:08b}" + "0", 2).to_bytes(2, "big")
        bits = Bits(raw)
        fields = native.read(bits, 0x80801927)
        assert all(not f["present"] for f in fields[:6])
        assert signed(value(fields, "3d9")) == decoded and bits.pos == 15 and bits.u(1) == 0
        if decoded in (-128, -1, 0, 1, 127):
            literals.append(dict(value=decoded, body_hex=raw.hex()))
    result = dict(source=str(source.relative_to(ROOT)), source_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),
                  native_schema="80801927", descriptor=vars(field), complete_original_reports=selected,
                  independent_signed_domain_codes_checked=256, literal_wire_cases=literals,
                  limits="The historical0/1 temporal correlation is not an assigning predicate or readiness meaning. Native storage is an optional signed byte; no runtime or new visual claim.")
    (HERE / "native-byte-decode006.json").write_text(json.dumps(result, indent=2) + "\n")
    print("PASS5 complete original C02be reports +4zero pad;256 native signed codes; no readiness interpretation")


if __name__ == "__main__":
    main()
