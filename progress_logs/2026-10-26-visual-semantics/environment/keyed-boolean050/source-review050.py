"""Read the exact installed Boolean key and its bounded native decision edge."""

import argparse
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import sys

from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "tools"))
from decode_bap_schema_bits import ElfImageClient, read_fields
from elf_ppc_refs import parse_sections

SPANS = [
    ("exact_key_initializer", 0x28EE90, 0x28EED4),
    ("typed_boolean_conversion", 0x213ABC, 0x213B10),
    ("effective_key_lookup", 0x213E58, 0x213E9C),
    ("effective_map_interface", 0x57C174, 0x57C184),
    ("last_matching_map_entry", 0x286404, 0x286470),
    ("selected_boolean_decision", 0x3AB80C, 0x3AB8E0),
    ("lifetime_phase_getter", 0xC07EF0, 0xC07FBC),
    ("personal_counter_initializer", 0x71C020, 0x71C1B0),
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--boot-elf", type=Path, required=True)
    parser.add_argument("--asset", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    original, boot, asset = args.elf.read_bytes(), args.boot_elf.read_bytes(), args.asset.read_bytes()
    assert hashlib.sha256(original).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert hashlib.sha256(boot).hexdigest() == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    assert hashlib.sha256(asset).hexdigest() == "f34c3749d4ff9622e9c2aaedd0e49663c2f1bc3f4199369aa513d215e4e8b3ec"
    sections = parse_sections(original)

    def read(address, size):
        section = next(s for s in sections if s.addr <= address and address + size <= s.addr + s.size)
        offset = section.offset + address - section.addr
        return offset, original[offset:offset + size]

    key = 0x7005EBAE
    hash_value = 0x811C9DC5
    for char in b"join_in_progress_dead":
        hash_value = ((hash_value * 0x01000193) ^ char) & 0xFFFFFFFF
    assert hash_value == key
    positions = []
    cursor = 0
    while (cursor := asset.find(key.to_bytes(4, "big"), cursor)) >= 0:
        assert asset[cursor - 4:cursor] == bytes.fromhex("808007cb")
        assert asset[cursor + 4:cursor + 8] == bytes.fromhex("01000000")
        positions.append(dict(key_offset=cursor, raw_typed_assignment=asset[cursor - 4:cursor + 8].hex()))
        cursor += 4
    assert len(positions) == 4

    client = ElfImageClient(args.elf, 0x10000)
    _, schema_root = client.schema_root_for_handle(0x80800004)
    fields = read_fields(client, schema_root)
    assert len(fields) == 1 and fields[0].type_id == 2 and fields[0].object_offset == 0
    # Selected decision loads the precise key slot, checks the Boolean type,
    # reads its byte, and calls the existing counter initializer conditionally.
    for address, expected in [(0x3AB830, "8084949c"), (0x3AB850, "80840b70"),
                              (0x3AB868, "8b030008"), (0x3AB8B8, "4bfe5cbd"),
                              (0x3AB8D8, "48370749"), (0x71C138, "93bf0030")]:
        assert read(address, 4)[1].hex() == expected

    args.output_dir.mkdir(parents=True, exist_ok=True)
    decoder = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, start, stop in SPANS:
        offset, raw = read(start, stop - start)
        assert boot[offset:offset + len(raw)] == raw
        instructions = list(decoder.disasm(raw, start))
        assert sum(i.size for i in instructions) == len(raw), role
        disassembly = "\n".join(f"{i.address:08x}: {i.bytes.hex()} {i.mnemonic} {i.op_str}".rstrip() for i in instructions) + "\n"
        name = role + ".txt"
        (args.output_dir / name).write_text(disassembly)
        spans.append(dict(role=role, start=f"{start:08x}", stop_exclusive=f"{stop:08x}", bytes=len(raw), raw_hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest(), boot_equal=True, disassembly=name, disassembly_sha256=hashlib.sha256(disassembly.encode()).hexdigest()))
    result = dict(
        status="bounded installed-key Boolean consumer proof; no runtime",
        key=f"{key:08x}",
        fnv1_preimage="join_in_progress_dead",
        preimage_is_not_retail_literal_proof=True,
        elf=dict(
            original_sha256=hashlib.sha256(original).hexdigest(),
            boot_sha256=hashlib.sha256(boot).hexdigest(),
            patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
        ),
        asset=dict(
            tag="80b1a06d",
            reference="80802951",
            bytes=len(asset),
            sha256=hashlib.sha256(asset).hexdigest(),
            archive="epyc2:/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-source-007/raw-002/80b1a06d_ref-80802951_type-10_subtype-00.bin",
            exact_typed_occurrences=positions,
        ),
        wire_boolean=dict(
            schema="80800004",
            root=f"{schema_root:08x}",
            fields=[asdict(f) for f in fields],
        ),
        spans=spans,
    )
    (args.output_dir / "native-source050.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], spans=len(spans), native_bytes=sum(s["bytes"] for s in spans), installed_typed_occurrences=len(positions)), indent=2))


if __name__ == "__main__":
    main()
