#!/usr/bin/env python3
"""Reproduce the exact S01 checksum representation and native validation sink."""
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import sys

from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from decode_bap_schema_bits import ElfImageClient, read_fields
from elf_ppc_refs import parse_sections


def main():
    original_path = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    boot_path = Path.home() / "Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
    original, boot = original_path.read_bytes(), boot_path.read_bytes()
    original_hash, boot_hash = hashlib.sha256(original).hexdigest(), hashlib.sha256(boot).hexdigest()
    assert original_hash == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert boot_hash == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    sections = parse_sections(original)

    def read(address, size):
        section = next(s for s in sections if s.addr <= address and address + size <= s.addr + s.size)
        offset = section.offset + address - section.addr
        raw = original[offset:offset + size]
        assert len(raw) == size and raw == boot[offset:offset + size]
        return raw

    def word(address):
        return int.from_bytes(read(address, 4), "big")

    client = ElfImageClient(original_path, 0x10000)
    label, schema_root = client.schema_root_for_handle(0x80800B8F)
    field = next(f for f in read_fields(client, schema_root) if f.object_offset == 0x5C)
    assert field.type_id == 9 and field.bit_width == 32 and not field.has_presence
    assert word(0x272AD8) == 0x8063005C
    assert word(0x272AF8) == 0x80FC0010
    assert word(0x272B00) == 0x54E7103A
    assert word(0x272B18) == 0x80840008
    assert word(0x272B1C) == 0x7C032000
    diagnostic = read(0x12E4350, 28).split(b"\0")[0].decode("ascii")
    assert diagnostic == "activity checksum mismatch"
    cs = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, start, stop, code in [
        ("persistent_S01_getter", 0x1DA240, 0x1DA248, True),
        ("resource_checksum_validation", 0x272A78, 0x272B60, True),
        ("commit_validation_before_bubble_reconciliation", 0x335F70, 0x335FCC, True),
        ("second_validation_before_bubble_reconciliation", 0x33C924, 0x33C97C, True),
        ("checksum_diagnostic", 0x12E4350, 0x12E436C, False),
    ]:
        raw = read(start, stop - start)
        span = dict(role=role, start=f"{start:08x}", stop_exclusive=f"{stop:08x}",
            bytes=len(raw), raw_hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest(), boot_equal=True)
        if code:
            instructions = list(cs.disasm(raw, start))
            assert sum(i.size for i in instructions) == len(raw)
            span["disassembly"] = "\n".join(f"{i.address:08x}: {i.mnemonic} {i.op_str}".rstrip() for i in instructions)
        spans.append(span)
    result = dict(id="resource-checksum-native-source001", source_id="sym_fa1105ba60a0ac7114adf52d",
        original_elf_sha256=original_hash, boot_elf_sha256=boot_hash,
        patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
        schema=dict(handle="80800b8f", root=f"{schema_root:08x}", label=label, field=asdict(field)),
        diagnostic=diagnostic, spans=spans, no_production_edit_or_runtime=True)
    output = Path(__file__).with_name("native-proof001.json")
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(path=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
        spans=len(spans), bytes=sum(s["bytes"] for s in spans))))


if __name__ == "__main__":
    main()
