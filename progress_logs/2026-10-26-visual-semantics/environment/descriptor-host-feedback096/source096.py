"""Seal the bounded native descriptor-to-host-request metadata path."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / 'tools'))
from elf_ppc_refs import parse_sections, sign_extend

SPANS = [
    ('constructor_arguments', 0x27383C, 0x273868),
    ('copy_descriptor_into_host_request', 0x273974, 0x2739E4),
    ('submit_internal_kind8', 0x273A78, 0x273AA4),
    ('route_internal_kind8', 0x48E800, 0x48E830),
    ('serialize_host_request_and_send', 0x48E71C, 0x48E7F0),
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

    assert word(0x273858) == 0x60BA0000  # descriptor argument r5 saved inr26.
    assert word(0x27397C) == 0x3B600014  #20 loop iterations, two bytes each.
    assert word(0x273980) == 0x30DA0005
    assert word(0x2739D0) == 0x80DA0030
    assert word(0x2739E0) == 0x90C100B4
    assert word(0x273A84) == 0x38A00008
    assert word(0x48E808) == 0x2C1C0008
    call = word(0x48E828)
    assert 0x48E828 + sign_extend(call & 0x03FFFFFC, 26) == 0x48E5BC
    assert word(0x48E724) == 0x309B0204
    assert word(0x48E72C) == 0x38A00C00
    assert word(0x48E78C) == 0xB0BB0202
    assert word(0x48E7DC) == 0x38E0100F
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
    result = dict(scope='Exact native descriptor metadata forwarding into request_activity_host; no nonempty resolution or hash algorithm.',
        ELF_sha256=digest,
        patch_manifest='progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json',
        flow=['27382c saves descriptor argumentr5 inr26; copies its40 bytes+5..2c into host request+11..38 and its+30 hash into request+3c.',
              'The descriptor starts at request+0c. Constructor submits this host request as internal kind8.',
              '48e7f0 explicitly routes kind8 to48e5bc, separately from generic selected-account C08.',
              '48e5bc serializes the registered host request to bounded capacityc00 at common-block+204, records length+202, and sends the fixed100f-byte service-select form.'],
        limits=['This is metadata transport, not an activity-string resolver or independently recovered hash algorithm.',
                'No C03 profile/identity alias. The observed wire counterpart is ordinary BAP0006 request_activity_host.',
                'No new live callback/global-cell observation or received S01 counterfactual is claimed.'],
        spans=spans)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), spans=len(spans))))


if __name__ == '__main__':
    main()
