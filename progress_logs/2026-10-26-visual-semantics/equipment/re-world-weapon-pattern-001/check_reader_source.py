"""Check new read-only offsets against pristine descriptors before any boot."""

import hashlib
import json
from pathlib import Path
import struct

import read_weapon_pattern_state as probe
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
STAGE = ROOT / "evidence/world-weapon-pattern-stage001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def main():
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    world, _ = native.layout(0x808017FD)
    build, _ = native.layout(0x80801855)
    _, equipment = native.layout(0x808045D9)
    record, _ = native.layout(0x8080183C)
    assert world[3].object_offset == probe.WORLD_BUILD
    assert build[6].object_offset == probe.BUILD_EQUIPMENT
    assert equipment.capacity == 20 and equipment.child_stride == probe.EQUIPMENT_STRIDE
    assert [field.object_offset for field in record[:4]] == [0, 8, 10, 12]
    assert [field.type_id for field in record[:4]] == [6, 4, 4, 4]
    assert probe.PRIMARY_SLOT == 6
    # The exact old owned-source reader and native getter receipt already bind
    # context+B50 to this same raw Primary vector. This arithmetic crosscheck
    # derives the new equipment address from that qualified build base.
    assert probe.ASSEMBLED_BUILD + build[13].object_offset == 0xB50
    assert probe.WORLD_BUILD + probe.BUILD_EQUIPMENT + 6*equipment.child_stride + record[2].object_offset == 0x342
    assert probe.ASSEMBLED_CONTEXT + probe.ASSEMBLED_BUILD + probe.BUILD_EQUIPMENT + 6*equipment.child_stride + record[2].object_offset == 0xF5A
    for pattern in (5, 8):
        raw = bytearray(equipment.child_stride)
        struct.pack_into(">Qhhh", raw, 0, probe.PRIMARY_KEY, 0x0E17, pattern, 2339)
        decoded = probe.decode_equipment(raw)
        assert decoded["key"] == "60000019d4484597"
        assert decoded["raw_kind_equivalent"] == 0x8E17
        assert decoded["pattern"] == pattern and decoded["art"] == 2339
    try:
        probe.decode_equipment(bytes(equipment.child_stride - 1))
    except RuntimeError:
        pass
    else:
        raise AssertionError("unqualified object extent accepted")
    result = {
        "status": "Offline native-descriptor/arithmetic/decode checks passed; no game running or live read.",
        "pristine_elf_sha256": hashlib.sha256(ELF.read_bytes()).hexdigest(),
        "world_build_offset": world[3].object_offset,
        "build_equipment_offset": build[6].object_offset,
        "equipment_capacity": equipment.capacity,
        "equipment_stride": equipment.child_stride,
        "record_field_offsets": [field.object_offset for field in record],
        "received_primary_pattern_offset": 0x342,
        "assembled_primary_pattern_offset": 0xF5A,
        "existing_source_base": "read_owned_stat_source_base.py, exact previous qualified read-only source/pool/ownership guard; no guard removed.",
        "file_hashes": {name: hashlib.sha256((STAGE/name).read_bytes()).hexdigest()
                        for name in ("read_weapon_pattern_state.py", "read_owned_stat_source_base.py", "check_reader_source.py")},
        "limit": "Addresses derive from known native object bases and descriptors. This is not live application, firing-mode or a new visual claim.",
    }
    with (STAGE / "reader-source-check001.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
