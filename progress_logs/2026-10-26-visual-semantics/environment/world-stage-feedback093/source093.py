"""Seal the native world-stage producer and C15 snapshot, without stage labels."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / 'tools'))
from elf_ppc_refs import parse_sections

SPANS = [
    ('manager_global_getter', 0x340230, 0x34024C),
    ('world_state_view', 0x3509D8, 0x3509FC),
    ('native_C15_snapshot', 0x33C044, 0x33C17C),
    ('pending_reference_and_report_stage', 0x352138, 0x3525EC),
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

    assert word(0x3509E8) == 0x30630090  # manager+90 is world-state base.
    assert word(0x33C168) == 0x88630142  # reported byte world-state+142.
    assert word(0x33C170) == 0x9861026A
    assert word(0x3523E0) == 0x3BE00004
    assert word(0x352468) == 0x3BE00002
    assert word(0x352470) == 0x3BE00003
    assert word(0x352514) == 0x88BD01D2
    assert word(0x352574) == 0x9BFD01D2
    assert word(0x352588) == 0x889D0089  # independent internal transition state.
    assert word(0x3525D8) == 0x38600001
    assert word(0x3525DC) == 0x987D01D2
    assert 0x90 + 0x142 == 0x1D2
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
    value = dict(scope='Native-produced optional world-stage/report byte; distinct from internal transition state.',
        ELF_sha256=digest,
        patch_manifest='progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json',
        exact_role={'base': '3509d8 returns manager+90',
            'snapshot': '33c168 reads view+142 and33c170 writes outgoing snapshot+26a; 90+142=1d2.',
            'producer': '352138 transition/reference path computes literal report2/3/4, compares old manager+1d2, conditionally notifies346e78, then stores+1d2. Its fallback reports/stores1.',
            'separation': 'The same path independently reads manager+89 internal transition state. It is not the wire State field.',
            'meaning_limit': 'No numeric stage labels, general readiness ordering, render or received-control effect are recovered by this bounded source.'},
        limits=['Canonical source spans only; no new live native callback observation or boot-ELF span comparison.',
                'No claim all writers/readers of this byte or all numeric states have been found.',
                'No cross-state-machine phase/reset/slice-transition or member Ready equivalence.'],
        spans=spans)
    args.output.write_text(json.dumps(value, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), spans=len(spans))))


if __name__ == '__main__':
    main()
