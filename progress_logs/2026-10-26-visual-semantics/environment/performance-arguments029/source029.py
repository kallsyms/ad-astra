"""Bounded F40 hash-pair container → AI policy input84 queue source proof."""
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
SPANS = [('argument_pair_emission', 0x21E664, 0x21E6CC),
         ('policy_input_initialization', 0x25383C, 0x253878),
         ('policy_input_queue_append', 0x253D54, 0x253E18),
         ('policy_input_size_lookup', 0x198A34, 0x198A58)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    raw = args.elf.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == SHA
    sections = parse_sections(raw)

    def read(first, size):
        s = next(s for s in sections if s.addr <= first and first + size <= s.addr + s.size)
        offset = s.offset + first - s.addr
        return raw[offset:offset + size]

    def word(address): return int.from_bytes(read(address, 4), 'big')
    assert word(0x21E688) == 0x38800054
    assert word(0x21E6B4) == 0x90830008 and word(0x21E6BC) == 0x9083000C
    assert word(0x253D7C) == 0x809E0808 and word(0x253D80) == 0x80BE0804
    assert word(0x253E04) == 0x907E0804 and word(0x253E08) == 0x909E0800
    client = ElfImageClient(args.elf, 0x10000)
    schemas = []
    for handle in (0x80800556, 0x8080412D, 0x8080432E, 0x808003A1):
        _, root = client.schema_root_for_handle(handle)
        schemas.append(dict(handle=f'{handle:08x}', root=f'{root:08x}',
                            header=read_schema_header(client, root),
                            fields=[asdict(f) for f in read_fields(client, root)]))
    assert schemas[0]['fields'][1]['nested_handle'] == 0x8080412D
    assert schemas[0]['fields'][1]['has_presence']
    assert schemas[1]['fields'][0]['bit_width'] == 3
    assert schemas[1]['fields'][1]['nested_handle'] == 0x8080432E
    assert schemas[2]['header'][2] == 4 * 8 and schemas[2]['fields'][0]['nested_handle'] == 0x808003A1
    assert schemas[3]['header'][2] == 2 * 4 and schemas[3]['fields'][0]['bit_width'] == 32
    args.output.mkdir(exist_ok=True)
    cs = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, first, end in SPANS:
        data = read(first, end - first)
        instructions = list(cs.disasm(data, first))
        assert sum(i.size for i in instructions) == len(data)
        content = ''.join(f'{i.address:08x}: {i.bytes.hex()} {i.mnemonic} {i.op_str}\n' for i in instructions)
        (args.output / (role + '.txt')).write_text(content)
        spans.append(dict(role=role, first=f'{first:08x}', end_exclusive=f'{end:08x}',
                          raw_hex=data.hex(), sha256=hashlib.sha256(data).hexdigest(), disassembly=role + '.txt'))
    result = dict(case_id='ENV.FIELD.PerformanceSensorState.Arguments', source_id='sym_1507d2c889e7fffc9c99a0e2',
        status='finite source-only typed input container; no native visual acceptance',
        original_elf_sha256=SHA, schemas=schemas, spans=spans,
        prior_source='../performance-receiver054/native-source054.json:Task_and_Arguments_emission',
        role='Optional F40 list of atmost4 two-hash pairs. Each pair is copied unchanged into AI policy input84 payload+8/+c under the existing performance category. This emission is outside the Generation-newer branch.253d54 appends a typed input to the bounded AI queue using+800count/+804cursor/+808header size, refusing queue capacity overflow.',
        field_names={'container':'PerformanceSensorState.Arguments', 'leaves':[{'name':'PerformanceArgument.Unknown00','source_id':'sym_8f8228b327d0196ccc7f261d','status':'excluded-no-semantic-name held'},{'name':'PerformanceArgument.Unknown04','source_id':'sym_59161eefbb280f0ec3cb0cfc','status':'excluded-no-semantic-name held'}]},
        classification_proposal='supporting-typed-container',
        unknown_semantics='Individual pair hashes, final graph handler/consumer and native rendered effect remain unresolved. The Guardian lights-* command labels are server policy/capture correlations, not an isolated light/animation setter.',
        limits=['No runtime, arbitrarypair publication, native pass or globalabsence claim.',
                'No F2 ActorRoute.Arguments alias; that field carries different named numeric data through a direct scalar path.',
                'No inherited Task370/Command371/Generation016/State predicate proof for pair-value effects.',
                'Empty/nil distinctions are wire/server-merge contracts; no new live clearing or task/visual behavior is claimed.'])
    (args.output / 'source029.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output / 'source029.json'), spans=len(spans), runtime=False)))


if __name__ == '__main__':
    main()
