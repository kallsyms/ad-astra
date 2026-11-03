"""Read-only verification of ENV's exact sealed cinematic source capsule.

Run on epyc2 with Python 3. This reads existing files only. Its JSON output is
the identity lane's independent review evidence, not a runtime observation.
"""

import hashlib
import json
import re
import struct
from pathlib import Path


BASE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001")
ROOT = BASE / "cinematic-interface-fixup-004"
PRIOR = BASE / "cinematic-stopping-consumer-003"
OLD = BASE / "cinematic-stopping-consumer-002"
ELF = Path(
    "/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/"
    "EBOOT.1.24.ca.elf"
)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    elf = ELF.read_bytes()
    assert digest(elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert elf[:6] == b"\x7fELF\x02\x02"
    section_offset = struct.unpack_from(">Q", elf, 40)[0]
    section_stride, section_count = struct.unpack_from(">HH", elf, 58)
    sections = [
        struct.unpack_from(">IIQQQQIIQQ", elf, section_offset + i * section_stride)
        for i in range(section_count)
    ]

    def read(address, length):
        matches = [
            s for s in sections
            if s[1] != 8 and s[3] <= address and address + length <= s[3] + s[5]
        ]
        assert len(matches) == 1, (hex(address), length)
        s = matches[0]
        offset = s[4] + address - s[3]
        return elf[offset:offset + length]

    def word(address):
        return struct.unpack(">I", read(address, 4))[0]

    checked = []
    manifests = {}
    for directory in [ROOT, PRIOR, OLD]:
        path = directory / "sealed-manifest.json"
        manifests[str(directory.relative_to(BASE))] = digest(path.read_bytes())
        manifest = json.loads(path.read_bytes())
        rows = {row.get("path", row.get("file")): row for row in manifest["files"]}
        if directory == ROOT:
            names = list(rows)
        elif directory == PRIOR:
            names = [
                "film-register-other-owner-type.json",
                "film-register-other-class-store.json",
                "film-register-owner-methods.json",
                "film-register-other-owner-entry-429290.txt",
                "film-entry-register-tail-42531c.txt",
                "interface-export-resolver-147340.txt",
                "interface-view-materializer-1fbaf4.txt",
                "interface-output-base-204754.txt",
                "film-stop-delegate-291aa0.txt",
                "film-readiness-delegate-2920a8.txt",
            ]
        else:
            names = [
                "authority-apply-580a98.txt",
                "film-callee-4257b0.txt",
                "film-callee-4257b0-tail.txt",
                "film-callee-425c00.txt",
                "film-callee-425c00-tail.txt",
                "method-table-resolver-12acc8.txt",
                "registration-base-971450.txt",
            ]
        for name in names:
            data = (directory / name).read_bytes()
            assert len(data) == rows[name]["bytes"]
            assert digest(data) == rows[name]["sha256"]
            count = 0
            for match in re.finditer(rb"(?m)^(?:0x)?([0-9a-f]{8}): ([0-9a-f]{8})\s", data):
                address = int(match[1], 16)
                assert read(address, 4) == bytes.fromhex(match[2].decode())
                count += 1
            checked.append({
                "file": str((directory / name).relative_to(BASE)),
                "sha256": digest(data), "bytes": len(data),
                "pristine_instruction_words_matched": count,
            })

    metadata_path = PRIOR / "film-receiver-extract-002/tags/80aa9a07_ref-8080058a_type-10_subtype-00.bin"
    metadata = metadata_path.read_bytes()
    assert digest(metadata) == "3746faaab904526000ab8b5c72df117e44e453b2d95387c61048592c1aa0b782"
    assert len(metadata) == 512
    interface, count, relative = struct.unpack_from(">3I", metadata, 8)
    assert (interface, count, relative) == (0x80800957, 29, 0x10)
    pairs = []
    for wrapper, offset, expected in [(0x291AA0, 0x48, 0x42AE44), (0x2920A8, 0x98, 0x42C530)]:
        index = (offset - 0x20 - 8) // 16
        assert 0 <= index < count and (offset - 0x20 - 8) % 16 == 0
        raw = relative + 0x20 + index * 16
        cls, ordinal, initial0, initial1 = struct.unpack_from(">4I", metadata, raw)
        assert cls == 0x80802B63 and initial0 == initial1 == 0
        table_row = 0x1366890 + ordinal * 16
        opd, adjustment = struct.unpack(">2I", read(table_row, 8))
        assert adjustment == 0 and word(opd) == expected
        pairs.append({
            "wrapper": f"{wrapper:08x}", "index": index,
            "raw_row_offset": raw, "configured_class": f"{cls:08x}",
            "ordinal": ordinal, "method_row": f"{table_row:08x}",
            "opd": f"{opd:08x}", "adjustment": adjustment,
            "callback": f"{word(opd):08x}",
        })

    # Concrete class/table linkage is separate from the generic metadata loader.
    words = {}
    for address, length in [
        (0x18F1714, 4), (0x137A530, 8), (0x10A9F90, 8),
        (0x11957E4, 32), (0x18C0090, 12), (0x18BFE14, 12),
    ]:
        words[f"{address:08x}"] = read(address, length).hex()

    # Pin the concrete registry base and prove it survives to this class store.
    assert read(0x971478, 4).hex() == "3ce0018c"
    assert read(0x97148C, 4).hex() == "3067fe14"
    stable = read(0x971490, 0x9717EC - 0x971490)
    for instruction in struct.unpack(f">{len(stable) // 4}I", stable):
        opcode, destination = instruction >> 26, (instruction >> 21) & 31
        assert opcode in (15, 32, 36)  # lis/lwz/stw: no branch or call.
        assert opcode == 36 or destination != 3
    assert read(0x9717C0, 4).hex() == "80e81714"
    assert read(0x9717DC, 4).hex() == "80870000"
    assert read(0x9717E8, 4).hex() == "9083027c"
    assert 0x18BFE14 + 0x27C == 0x18C0090

    entity = (PRIOR / "film-entity-extract-001/tags/80c3e01c_ref-80800734_type-10_subtype-00.bin").read_bytes()
    assert digest(entity) == "eebad3f5a5979cdc77433d5090b7a06915ca6fced536e66613c325f90af471f2"
    assert struct.unpack_from(">I", entity, 8)[0] == 0x80800906
    seed, capacity, hash_relative, _, export_relative, total = struct.unpack_from(">6I", entity, 0x28)
    guid = 0xED2196FF
    value = ((guid ^ seed) + (guid << 4)) & 0xFFFFFFFF
    value ^= value >> 10
    value = (value + (value << 7)) & 0xFFFFFFFF
    value ^= value >> 13
    bucket = value & (capacity - 1)
    found, packed = struct.unpack_from(">2I", entity, 0x28 + hash_relative + 0x18 + bucket * 8)
    assert found == guid and bucket == 3 and packed >> 16 == 193 and packed & 0x7FFF == 1
    export_offset = 0x28 + export_relative + 0x20 + (packed >> 16) * 28
    assert export_offset == 6812 and packed >> 16 < total
    export = struct.unpack_from(">7I", entity, export_offset)
    assert export == (0, 0, 0, 0x80802B63, 0x80C3E02E, 25440, 0x80AA9A07)
    component = (PRIOR / "film-receiver-extract-002/tags/80c3e02e_ref-80800861_type-10_subtype-00.bin").read_bytes()
    assert digest(component) == "206f282a6a640dc603e659149d58a87bd99c086adf4d8521361e6b73115712c0"
    assert struct.unpack_from(">I", component, 76)[0] == 0x80802B63
    assert struct.unpack_from(">I", component, 25360)[0] == 0x808028A1
    assert struct.unpack_from(">I", component, 25364 + 0x30)[0] == 0x99E41606

    print(json.dumps({
        "status": "source-only independent verification",
        "elf_sha256": digest(elf), "manifests": manifests,
        "checked_files": checked, "files_checked": len(checked),
        "instruction_words_matched": sum(r["pristine_instruction_words_matched"] for r in checked),
        "metadata_sha256": digest(metadata), "pairs": pairs,
        "class_registration_words": words,
        "registry_base_preservation": {
            "base": "018bfe14", "class_store": "009717e8",
            "range": ["00971490", "009717ec"],
            "bytes": len(stable), "sha256": digest(stable),
            "result": "Only lis/lwz/stw, no r3 assignment, branch or call; base+27c=018c0090.",
        },
        "placed_export": {
            "entity_sha256": digest(entity), "guid": "ed2196ff",
            "bucket": bucket, "export_index": 193,
            "raw_offset": export_offset, "words": [f"{w:08x}" for w in export],
            "component_sha256": digest(component),
            "serialized_runtime_payload_offset": 80,
            "serialized_definition_payload_offset": 25364,
            "definition_film_word": "99e41606", "runtime_receiver_offset": 0,
        },
        "runtime_actions": 0,
    }, indent=2))


if __name__ == "__main__":
    main()
