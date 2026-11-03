"""Reproduce the bounded F16 index/reference consumer join without a runtime."""

import argparse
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

ORIGINAL_SHA = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
BOOT_SHA = "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
SPANS = [
    ("F16_authority_callback", 0xC0F740, 0xC0F98C),
    ("F16_component_reference_getter", 0xC07DE0, 0xC07E2C),
    ("F16_hash_getter", 0xC07FBC, 0xC08078),
    ("module_interface_registration", 0x3AD424, 0x3AD440),
    ("module_interface_install", 0x3ADDF0, 0x3ADE44),
    ("singleton_setter_and_getter", 0x156150, 0x156178),
    ("reference_set_clear_wrappers", 0x57C288, 0x57C2EC),
    ("phase_index_change_wrapper", 0x57C340, 0x57C360),
    ("phase_index_change_consumer", 0x3960D8, 0x396108),
    ("reference_setter", 0x39BFD0, 0x39C008),
    ("reference_clear", 0x39BAB8, 0x39BB30),
    ("reference_update", 0x39BCE8, 0x39BFD0),
    ("reference_membership", 0x217760, 0x21785C),
    ("local_player_unit_getter", 0x13809C, 0x13810C),
    ("map_packer", 0x158D9C, 0x158DA8),
    ("queued_load_writer", 0x35097C, 0x3509D8),
    ("phase_change_player_action", 0x3ABDC8, 0x3ABEE8),
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--boot-elf", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    original, boot = args.elf.read_bytes(), args.boot_elf.read_bytes()
    assert hashlib.sha256(original).hexdigest() == ORIGINAL_SHA
    assert hashlib.sha256(boot).hexdigest() == BOOT_SHA
    sections = parse_sections(original)

    def read(address, size):
        section = next(s for s in sections if s.addr <= address and address + size <= s.addr + s.size)
        offset = section.offset + address - section.addr
        return original[offset:offset + size]

    def word(address):
        return int.from_bytes(read(address, 4), "big")

    # Original integer loads/branches, rather than decompiler field names.
    assert word(0xC0F784) == 0x839E010C  # old component+10c
    assert word(0xC0F7FC) == 0x38A00504  # complete received F16 extent
    assert word(0xC0F830) == 0x2C1CFFFF  # prior index != -1
    assert word(0xC0F838) == 0x807E010C  # new component+10c
    assert word(0xC0F83C) == 0x7C1C1800  # old/new inequality
    assert word(0xC0F84C) == 0x80840060
    assert word(0xC0F924) == 0x807E05E0  # separate target index
    assert word(0xC0F93C) == 0x809E05EC  # separate key
    assert word(0xC0F944) == 0x30DE05E4  # nested SensorReference
    assert word(0xC0F958) == 0x80E70040

    client = ElfImageClient(args.elf, 0x10000)
    label, schema_root = client.schema_root_for_handle(0x808008A3)
    fields = read_fields(client, schema_root)
    assert [f.object_offset for f in fields] == [0, 1, 2, 4, 8, 12, 16, 0x4C4, 0x4C8, 0x4CC, 0x4D0, 0x4D4, 0x4D8, 0x4DC, 0x4E4, 0x4E8]
    assert fields[13].nested_handle == 0x808004B1
    assert word(schema_root + 4) == 0x504

    table = []
    for offset, expected in [(0x40, 0x57C288), (0x44, 0x57C2C8), (0x60, 0x57C340)]:
        opd = word(0x13ECA48 + offset)
        target = word(opd)
        assert target == expected
        table.append(dict(offset=f"{offset:x}", opd=f"{opd:08x}", target=f"{target:08x}", raw_opd=read(opd, 8).hex()))

    args.output_dir.mkdir(parents=True, exist_ok=True)
    disassembler = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, start, stop in SPANS:
        raw = read(start, stop - start)
        section = next(s for s in sections if s.addr <= start < s.addr + s.size)
        offset = section.offset + start - section.addr
        assert boot[offset:offset + len(raw)] == raw
        instructions = list(disassembler.disasm(raw, start))
        assert sum(i.size for i in instructions) == len(raw), role
        content = "\n".join(f"{i.address:08x}: {i.bytes.hex()} {i.mnemonic} {i.op_str}".rstrip() for i in instructions) + "\n"
        name = role + ".txt"
        (args.output_dir / name).write_text(content)
        spans.append(dict(role=role, start=f"{start:08x}", stop_exclusive=f"{stop:08x}", bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest(), raw_hex=raw.hex(), boot_equal=True, disassembly=name, disassembly_sha256=hashlib.sha256(content.encode()).hexdigest()))

    result = dict(status="bounded pristine-source consumer join; no runtime or promotion", original_elf_sha256=ORIGINAL_SHA, boot_elf_sha256=BOOT_SHA, patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json", schema=dict(handle="808008a3", root=f"{schema_root:08x}", label=label, native_bytes=0x504, fields=[asdict(f) for f in fields]), interface=dict(module="01acc25c", subobject_offset="c", singleton="01897c80", vtable="013eca48", selected_methods=table), spans=spans)
    (args.output_dir / "native-source049.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], spans=len(spans), native_bytes=sum(s["bytes"] for s in spans), output=str(args.output_dir / "native-source049.json")), indent=2))


if __name__ == "__main__":
    main()
