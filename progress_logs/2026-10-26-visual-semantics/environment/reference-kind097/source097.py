"""Seal the native Kind predicate and its retail publication label."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / 'tools'))
from elf_ppc_refs import parse_sections, sign_extend

SPANS = [
    ('indexed_installed_record_lookup', 0x337364, 0x337484),
    ('nonzero_record_byte_predicate', 0x3374C8, 0x33750C),
    ('retail_label_publication_callback', 0x2FD014, 0x2FD0D0),
    ('pending_reference_Kind_assignment', 0x352294, 0x3522DC),
    ('reference_index_scalar_copy', 0xE8BF0, 0xE8BF8),
    ('current_requested_swap', 0x3557E4, 0x355828),
    ('native_C15_reference_snapshot', 0x33C054, 0x33C124),
    ('world_state_view', 0x3509D8, 0x3509FC),
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    data = args.elf.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    assert digest == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    sections = parse_sections(data)

    def read(address, count):
        section = next(section for section in sections
                       if section.addr <= address and address + count <= section.addr + section.size)
        offset = section.offset + address - section.addr
        return data[offset:offset + count]

    def word(address):
        return int.from_bytes(read(address, 4), 'big')

    def branch(address, target):
        value = word(address)
        assert value & 0xFC000003 == 0x48000001
        assert address + sign_extend(value & 0x03FFFFFC, 26) == target

    branch(0x3374D4, 0x337364)
    branch(0x2FD034, 0x3374C8)
    branch(0x2FD09C, 0x3374C8)
    branch(0x3522C4, 0x3374C8)
    assert word(0x3374E8) == 0x88840000
    assert word(0x3374F8) == 0x38600001
    assert word(0x3522A8) == 0x909D0138
    assert word(0xE8BF0) == 0x90830000
    assert word(0x3522D8) == 0x98FD013C
    assert word(0x33C07C) == 0x8883000C
    assert word(0x33C10C) == 0x8AA300AC
    strings = []
    for role, address, expected in [('name', 0x12F3180, 'in-public-bubble'),
                                    ('true', 0x12DC990, 'true'),
                                    ('false', 0x12F31A0, 'false')]:
        raw = read(address, len(expected) + 1)
        assert raw == expected.encode() + b'\0'
        strings.append(dict(role=role, address=f'{address:08x}', value=expected,
                            raw_hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest()))
    disassembler = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, start, stop in SPANS:
        raw = read(start, stop - start)
        instructions = list(disassembler.disasm(raw, start))
        assert sum(instruction.size for instruction in instructions) == len(raw)
        spans.append(dict(role=role, start=f'{start:08x}', stop_exclusive=f'{stop:08x}',
            bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest(), raw_hex=raw.hex(),
            instructions=[dict(address=f'{instruction.address:08x}', word=instruction.bytes.hex(),
                               mnemonic=instruction.mnemonic, operands=instruction.op_str)
                          for instruction in instructions]))
    result = dict(scope='Normal native reference builder Kind0/1 retains a source-labeled in-public-bubble predicate; no other code meaning.',
        ELF_sha256=digest,
        patch_manifest='progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json',
        flow=['3374c8 resolves the supplied reference index through337364 and returns whether the installed record first byte is nonzero; missing record returns0.',
              '2fd014 invokes exactly3374c8 and publishes its true/false result under actual retail literal in-public-bubble. This is direct source labeling, not an FNV preimage guess.',
              '3522a8 stores the normalized reference index at pending+138; the scalar copye8bf0 preserves that value for3374c8. The builder stores normalized0/1 at pending+13c, the reference+0c Kind position.',
              '3557e4 swaps the a0-byte Current+90 and Requested+130 records.33c07c/33c10c snapshot their respective Kind bytes from world-view+0c/+ac into native C15.'],
        limits=['Normal builder and publication path only. No claim every constructor, override or received reference Kind uses this predicate.',
                'Values-1/2 and Mode semantics remain unresolved. The generic Go Kind name is retained.',
                'No social-space, account visibility, join privacy or independent public-world gameplay behavior is established.',
                'No general Ordinal/Index equality, native callback observation or new live read/intervention.'],
        strings=strings, spans=spans)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), spans=len(spans), strings=len(strings))))


if __name__ == '__main__':
    main()
