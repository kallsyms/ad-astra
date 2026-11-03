"""Seal the finite unresolved normal reference-Mode producer boundary."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / 'tools'))
from elf_ppc_refs import parse_sections, find_branch_hits

CALLERS = [0x3522E4, 0x35998C, 0x359B24, 0x35EB78, 0x3A98C8, 0x8D5344]
SPANS = [
    ('reference_Mode_producer', 0x3522DC, 0x352308),
    ('context_code_getter', 0x359F44, 0x359F98),
    ('caller3599', 0x359970, 0x3599E0),
    ('caller359b', 0x359B18, 0x359B84),
    ('caller35eb', 0x35EB60, 0x35EBD0),
    ('caller3a98', 0x3A98B0, 0x3A9920),
    ('caller8d53', 0x8D5328, 0x8D5390),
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
    callers = find_branch_hits(data, sections, 0x359F44)
    assert sorted(row[0] for row in callers) == CALLERS

    def read(address, count):
        section = next(section for section in sections
                       if section.addr <= address and address + count <= section.addr + section.size)
        offset = section.offset + address - section.addr
        return data[offset:offset + count]

    def word(address):
        return int.from_bytes(read(address, 4), 'big')

    assert word(0x3522E8) == 0x2C030002
    assert word(0x3522F8) == 0x987D013D
    assert word(0x352304) == 0x987D013D
    assert word(0x359F74) == 0x807F1F2C
    assert word(0x359F78) == 0x2C030002
    assert word(0x359F80) == 0x809F1F34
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
    result = dict(status='bounded unresolved Mode meaning; native N retained',
        target=dict(case_id='environment::ENV.FIELD.bubbleReference.Mode',
                    source_id='sym_723b06e4692384f207cf1ead', owner_row=55),
        ELF_sha256=digest,
        patch_manifest='progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json',
        known_producer='Normal builder stores Mode1 only when359f44 returns numeric2, else0. The generic Mode name and full wire domain remain unchanged.',
        getter='Under332614(3) and context object01abd4b8+1f2c==2, getter returns signed+1f34; otherwise-1. The enum meaning of that code remains unqualified.',
        finite_boundary=dict(direct_getter_callers=[f'{address:08x}' for address in CALLERS],
            inspected='Six exact direct callers plus the getter and reference-byte store. These show context-code0/1/2 comparisons, not a recovered source label for Mode.'),
        decisions=['Keep row55 N/pending; no role grade, unknown-scope exclusion, semantic rename or source-only exemption.',
                   'The current Kind/Mode comment already states this unresolved boundary. No further production edit is needed.',
                   'A future claim requires the actual reference Mode recipient/condition or a grounded meaning of this context code, not another repeat of the same getter callers.'],
        limits=['No inference that Mode is social/privacy/public-room policy from nearby Kind literals or code2 alone.',
                'No claim all inlined/indirect context reads were found or that the field is unused/has no visible effect.',
                'No new native/Go/Ghidra/runtime work, field intervention, arbitrary values, inventory change or experiment.'],
        spans=spans)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), spans=len(spans), callers=len(callers))))


if __name__ == '__main__':
    main()
