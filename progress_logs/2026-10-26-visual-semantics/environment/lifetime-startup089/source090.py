"""Seal the bounded native lifetime-phase callback/getter consumer boundary."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / 'tools'))
from elf_ppc_refs import parse_sections, find_branch_hits, find_be32_hits, find_be64_hits

SPANS = [
    ('authority_callback', 0xC0F740, 0xC0F98C),
    ('signed_phase_getter', 0xC07E2C, 0xC07EF0),
    ('phase_change_wrapper', 0x57C360, 0x57C388),
    ('phase_change_consumer', 0x396128, 0x396190),
    ('phase7_notification', 0x573740, 0x573794),
    ('phase_getter_caller32db', 0x32DB10, 0x32DB90),
    ('phase_getter_callers336e', 0x336E98, 0x336EE8),
    ('phase_getter_caller3583', 0x3583E0, 0x3585E0),
    ('phase_getter_caller359b', 0x359B08, 0x359B20),
    ('phase_getter_caller3913', 0x3913DC, 0x391408),
    ('phase_getter_caller3a4f', 0x3A4FB4, 0x3A548C),
    ('phase_getter_caller7059', 0x7059D0, 0x7059F0),
    ('phase_getter_callers8171', 0x817130, 0x817164),
    ('phase_getter_caller84d4', 0x84D498, 0x84D8C0),
    ('phase_getter_caller86ec', 0x86ECBC, 0x86ED84),
    ('phase_getter_callerc081', 0xC08140, 0xC0816C),
]
CALLERS = [0x32DB10, 0x336E9C, 0x336ECC, 0x3583E0, 0x359B08, 0x3913DC,
           0x3A4FB4, 0x7059D0, 0x817130, 0x81713C, 0x817150, 0x84D498,
           0x86ECBC, 0xC08140]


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

    assert word(0xC0F804) == 0x7C19C000
    assert word(0xC0F818) == 0x80C50064
    assert word(0xC07ECC) == 0x88830108
    assert word(0xC07ED0) == 0x7C840774
    opd = word(0x13ECA48 + 0x64)
    assert opd == 0x185D5F0 and word(opd) == 0x57C360
    hits = find_branch_hits(data, sections, 0xC07E2C)
    assert sorted(hit[0] for hit in hits) == CALLERS
    assert not find_be32_hits(data, sections, 0xC07E2C)
    assert not find_be64_hits(data, sections, 0xC07E2C)
    md = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, start, stop in SPANS:
        raw = read(start, stop - start)
        instructions = list(md.disasm(raw, start))
        assert sum(i.size for i in instructions) == len(raw)
        spans.append(dict(role=role, start=f'{start:08x}', stop_exclusive=f'{stop:08x}',
            bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest(), raw_hex=raw.hex(),
            instructions=[dict(address=f'{i.address:08x}', word=i.bytes.hex(),
                               mnemonic=i.mnemonic, operands=i.op_str) for i in instructions]))
    value = dict(status='bounded unresolved numeric phase0/1 meaning; no positive grade',
        ELF_sha256=digest,
        patch_manifest='progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json',
        inherited_callback_proof='environment/lifetime-consumers049/native-source049.json',
        phase_change_join={'callback': 'C0f804 old/new inequality → interface+64',
            'vtable': '013eca48', 'opd': '0185d5f0', 'wrapper': '0057c360',
            'consumer': '00396128', 'arguments': 'old signed phase, new signed phase',
            'observed_numeric_tests': ['new9 at396160', 'new6 at39617c', 'new7 via573740'],
            'limit': 'A change notification is qualified; these branches do not establish distinct Initial0/Ready1 meanings.'},
        getter={'address': '00c07e2c', 'role': 'F16/slot0 resolve then signed component+108 phase; -1 fallback',
            'direct_callers': [f'{a:08x}' for a in CALLERS],
            'no_allocated_absolute_address_words': True,
            'caller_boundary': 'Fourteen exact direct callers and their saved-phase paths were inspected. Decisions found concern3/4/6/7/8/9 or invalid-1, not a qualified distinct0/1 role.'},
        decisions={'ActivityLifetimeInitial0': 'N retained', 'ActivityLifetimeReady1': 'N retained',
            'startup089': 'Exact original startup association remains useful source-only context.',
            'current_labels': 'Observed source-managed startup stages; distinct numeric client semantics remain unqualified.'},
        limits=['No unusedness, no-visible-effect or source-scope exclusion follows from this finite boundary.',
                'No claim that every inlined/indirect phase load has been found; direct getter references are an exact bounded set.',
                'No new runtime, PINE read, Go job, forced flags, arbitrary phase injection or Ghidra project open.',
                'New spans are pristine canonical PPC source; no new live callback observation or new boot-ELF span comparison is claimed.'],
        spans=spans)
    args.output.write_text(json.dumps(value, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(),
                         spans=len(spans), source_bytes=sum(s['bytes'] for s in spans), direct_getter_callers=len(hits))))


if __name__ == '__main__':
    main()
