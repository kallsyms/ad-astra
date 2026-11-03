"""Finite F16 Boolean-to-effective-map provenance; no runtime or native calls."""
import argparse
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import sys

from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / 'tools'))
from decode_bap_schema_bits import read_fields
from elf_ppc_refs import parse_sections
from resolve_bap7b_descriptors import ElfImageClient, read_schema_header

SHA = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
SPANS = [('parameter_map_loop', 0x3AD864, 0x3AD924),
         ('map_insert_or_replace', 0xE49934, 0xE49AB8),
         ('map_get_and_rebuild_methods', 0x57C174, 0x57C1B0)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    raw = args.elf.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == SHA
    sections = parse_sections(raw)

    def read(address, size):
        section = next(s for s in sections if s.addr <= address and address + size <= s.addr + s.size)
        offset = section.offset + address - section.addr
        return raw[offset:offset + size]

    def word(address):
        return int.from_bytes(read(address, 4), 'big')

    client = ElfImageClient(args.elf, 0x10000)
    schemas = []
    for handle in (0x808008A3, 0x8080533D, 0x8080522B, 0x80800D17, 0x80800004):
        _, root = client.schema_root_for_handle(handle)
        schemas.append(dict(handle=f'{handle:08x}', root=f'{root:08x}',
                            header=read_schema_header(client, root),
                            fields=[asdict(f) for f in read_fields(client, root)]))
    assert schemas[0]['fields'][6]['object_offset'] == 0x10
    assert schemas[0]['fields'][6]['nested_handle'] == 0x8080533D
    assert schemas[1]['fields'][0]['bit_width'] == 6
    assert schemas[1]['fields'][1]['nested_handle'] == 0x8080522B
    assert schemas[2]['header'][2] == 50 * 24
    assert schemas[2]['fields'][0]['object_offset'] == 24
    assert schemas[2]['fields'][0]['nested_handle'] == 0x80800D17
    assert [(f['object_offset'], f['type_id']) for f in schemas[3]['fields']] == [(0, 9), (4, 41)]
    assert schemas[4]['fields'][0]['type_id'] == 2
    assert word(0x3AD8CC) == 0x32F80118
    assert word(0x3AD8EC) == 0x80780118
    assert word(0x3AD910) == 0x30970004
    assert word(0x3AD914) == 0x4BED8AB1
    assert word(0x3AD918) == 0x32F70018
    assert word(0xC0F84C) == 0x80840060
    assert word(0xC0F890) == 0x80840028
    methods = []
    for offset, entry in ((0x20, 0x57C174), (0x28, 0x57C188)):
        opd = word(0x13ECA48 + offset)
        assert word(opd) == entry
        methods.append(dict(offset=offset, opd=f'{opd:08x}', entry=f'{entry:08x}'))
    disassembler = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    args.output.mkdir(exist_ok=True)
    spans = []
    for role, first, end in SPANS:
        data = read(first, end - first)
        instructions = list(disassembler.disasm(data, first))
        assert sum(i.size for i in instructions) == len(data)
        text = ''.join(f'{i.address:08x}: {i.bytes.hex()} {i.mnemonic} {i.op_str}\n' for i in instructions)
        (args.output / (role + '.txt')).write_text(text)
        spans.append(dict(role=role, first=f'{first:08x}', end_exclusive=f'{end:08x}',
                          raw_hex=data.hex(), sha256=hashlib.sha256(data).hexdigest(),
                          disassembly=role + '.txt'))
    result = dict(status='source-qualified candidate; no runtime or visual promotion',
                  case_id='ENV.FIELD.SensorParameter.Boolean', source_id='sym_660278b657ca2abdd20c9099',
                  original_elf_sha256=SHA, schemas=schemas, methods=methods, spans=spans,
                  callback_source='../lifetime-consumers049/native-source049.json',
                  consumer_source='../../infrastructure/phase-index-spawn001/native-proof001.json',
                  map_rebuild_source='../personal-respawn-source-007/native-source/effective-map-rebuild.txt',
                  ordering='F16 callback compares parameter block before copy, performs index+60 notification before changed-parameter+28 rebuild. Rebuild method57c188 calls3ad704. Thus Boolean staging and index change must be separate publications with actual effective-map qualification between them.',
                  provenance='F16 authority+10 counted50x24B typed map entries become component+118.3ad8ec reads count;3ad910 passes each entry+4 after count to2863c4→e49934. The insertion helper scans all matching keys and replaces the last full24B entry, or appends if absent. Exact Boolean80800004 supplies its payload byte at entry+8 to separately established3abdc8.',
                  precedence='Installed configuration and S01 entries precede F16 parameters; definition/modifier sources follow. Actual final effective-map false/true must be observed; staging success alone is not applicability.',
                  limits=['No retail name for6fe14f01, unconditional override precedence or generic Boolean semantics.',
                          'No runtime/native allocation/write/call or visible grade from this source proof.',
                          '113/123/124 remain already excluded typed-container/resource-identity cases; this is actual dynamic-eligible leaf125 only.',
                          'Prior026 supports PhaseIndex body recreation with installed true; it does not qualify F16 parameterBoolean.'])
    (args.output / 'source027.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output / 'source027.json'), spans=len(spans), runtime=False)))


if __name__ == '__main__':
    main()
