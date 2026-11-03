"""Bounded common F16 hash → actor snapshot → generated outbound context path."""
import argparse
import hashlib
import json
from pathlib import Path
import sys
from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / 'tools'))
from elf_ppc_refs import parse_sections, find_branch_hits

SHA = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
SPANS = [('snapshot_hash_fill', 0x372448, 0x37250C),
         ('send_parent_setup', 0x3729F0, 0x372A8C),
         ('snapshot_hash_forward_send', 0x373D78, 0x373DF4),
         ('first_parent_alias_and_completion', 0x373F90, 0x373FD4),
         ('second_parent_alias_and_completion', 0x375EC0, 0x375F04),
         ('sample_probability_and_fill', 0x373EF8, 0x373F60),
         ('generated_message_encode_and_send', 0x274A70, 0x274C58)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    raw = args.elf.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == SHA
    sections = parse_sections(raw)

    def read(first, size):
        section = next(s for s in sections if s.addr <= first and first + size <= s.addr + s.size)
        offset = section.offset + first - section.addr
        return raw[offset:offset + size]

    def word(address): return int.from_bytes(read(address, 4), 'big')
    assert word(0x3724E8) == 0x6063B1B8
    assert word(0x373FA4) == 0x307D0008
    assert word(0x375ED4) == 0x307E0008
    assert word(0x373DA4) == 0x6084B1B0
    assert word(0x373DC8) == 0x7CD5202E
    assert word(0x373DD0) == 0x7CD4212E
    assert word(0x274BF0) == 0x38A00025
    assert word(0x274BFC) == 0x812A0018
    disassembler = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    args.output.mkdir(exist_ok=True)
    spans = []
    for role, first, end in SPANS:
        data = read(first, end - first)
        lines = []
        for address in range(first, end, 4):
            opcode = data[address - first:address - first + 4]
            decoded = list(disassembler.disasm(opcode, address))
            assert len(decoded) == 1, f'unsupported source word at{address:x}'
            i = decoded[0]
            lines.append(f'{address:08x}: {opcode.hex()} {i.mnemonic} {i.op_str}')
        (args.output / (role + '.txt')).write_text('\n'.join(lines) + '\n')
        spans.append(dict(role=role, first=f'{first:08x}', end_exclusive=f'{end:08x}',
                          bytes=len(data), raw_hex=data.hex(), sha256=hashlib.sha256(data).hexdigest(),
                          disassembly=role + '.txt'))
    refs = {f'{target:08x}': [f'{x[0]:08x}' for x in find_branch_hits(raw, sections, target)]
            for target in (0x372448, 0x3729F0)}
    result = dict(case_id='ENV.FIELD.ActivityLifetimeState.PhaseHash', source_id='sym_5a750d33d5acfdb07d265819',
                  status='source-only reporting-context qualification; native visual N held',
                  pristine_elf_sha256=SHA, prior_getter_source='../lifetime-phase-selectors030/source-only030.json',
                  spans=spans, direct_refs=refs,
                  chain='Common F16+110 getter00c07fbc→adapter002e3544→00372448 actor snapshot+b1b8. Both dispatch parents pass snapshot+8 to003729f0, so exact word is relative+b1b0;00373dc8/d0 copies it unchanged into outbound object, then00274a70 encodes that object and sends kind0x25 via qualified connection interface+18.',
                  sampling='00373ef8..3f5c samples PRNG and compares configuration+1c before filling snapshot; other caller375e88 has matching probability gate. Snapshot receipt is not unconditional on every actor/frame.',
                  exact_transport_boundary='Source observes generated kind selector0x25 and connection virtual send. No actual packet/body/retail label or reporting schedule is claimed here.',
                  classification_proposal='supporting-reporting-context',
                  retained_name='PhaseHash retained as current lifetime hash identifier; no phase setter/phase-array or renderer meaning.',
                  limits=['No runtime, field writes, captured report or visible acceptance.',
                          'No inheritance from accepted PhaseIndex body-recreation result403; hash was held there.',
                          'Only this exact direct getter/copy/send route; not a global absence claim for every indirect use.',
                          'No extra authored phase selection or numeric label inferred from carrying the hash.',
                          'Actual reflection singleton pointers are runtime-initialized; no fabricated8080 schema/tag mapping for the outbound object.'])
    (args.output / 'source028.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output / 'source028.json'), spans=len(spans), runtime=False)))


if __name__ == '__main__':
    main()
