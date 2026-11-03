#!/usr/bin/env python3
"""Check actual private builder outputs against both pristine link schemas."""
from pathlib import Path
import hashlib
import json
import sys

ROOT = Path('/tmp/d1-visual-semantics-20261026/identity-clan-links-overlay001')
TOOLS = Path('/tmp/d1-visual-semantics-20261026/source/tools')
ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
sys.path.insert(0, str(TOOLS))
from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
rows = json.loads((ROOT / 'actual-builder-outputs.json').read_bytes())
assert len(rows) == 10
reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
baseline = {}
decoded = []
for index, row in enumerate(rows):
    parents = parse_bap7b_payload({}, bytes.fromhex(row['payload_hex']))
    parent, = parents
    assert parent.parent_type == row['parent'] and parent.parent_key == 0x4000000007bad13f
    assert len(parent.children) == 2
    assert parent.children[0].payload.hex() == row['link_hex']
    assert parent.children[1].payload.hex() == row['companion_hex']
    raw = bytes.fromhex(row['link_hex'])
    bits = Bits(raw)
    schema = 0x808018B7 if row['parent'] == 2 else 0x80801921
    fields = reader.read(bits, schema)
    assert bits.pos == 644 and len(raw) == 81 and bits.u(4) == 0
    assert [(f['offset'], f['present']) for f in fields] == [('0', True), ('8', True), ('10', True), ('46', True)]
    assert fields[0]['value'] == 0x4000000007bad13f and fields[1]['value'] == 0x200000000ef35ec8
    arrays = [[entry[0]['value'] ^ 0x8000 for entry in field['value']] for field in fields[2:]]
    name, tag = [''.join(chr(value) for value in array).rstrip('\0') for array in arrays]
    assert len(arrays[0]) == 27 and len(arrays[1]) == 5 and arrays[0][-1] == arrays[1][-1] == 0
    expected = {'empty': ('', ''), 'clan_name': ('VISUAL AUDIT', ''), 'clan_tag': ('', 'QZ7')}[row['mode']]
    assert (name, tag) == expected
    if row['parent'] not in baseline:
        baseline[row['parent']] = row
    first = baseline[row['parent']]
    assert row['companion_hex'] == first['companion_hex']
    differences = [bit for bit in range(648)
                   if ((raw[bit // 8] ^ bytes.fromhex(first['link_hex'])[bit // 8]) >> (7-bit % 8)) & 1]
    if row['mode'] == 'empty':
        assert not differences and row['payload_hex'] == first['payload_hex']
    elif row['mode'] == 'clan_name':
        assert differences and all(131 <= bit < 563 for bit in differences)
    else:
        assert differences and all(564 <= bit < 644 for bit in differences)
    decoded.append(dict(index=index, mode=row['mode'], parent=row['parent'], schema=f'{schema:08x}',
                        bytes=len(raw), bits=644, name=name, tag=tag, changed_bits=differences,
                        child_tokens=[f'{child.token:08x}' for child in parent.children],
                        child_keys=[f'{child.key:016x}' for child in parent.children],
                        companion_sha256=hashlib.sha256(bytes.fromhex(row['companion_hex'])).hexdigest()))
result = dict(status='all10actual-builder-parent-sets-native-decode-and-restore',
              elf_sha256=hashlib.sha256(ELF.read_bytes()).hexdigest(), records=decoded,
              scope='Builder+ordinary complete ResourceList codec outputs from exclusive typed DB fixture; no queue/transport/native cache/UI application claimed.')
with (ROOT / 'native-output-review001.json').open('x') as output:
    json.dump(result, output, indent=2)
    output.write('\n')
print(json.dumps(dict(status='passed', records=len(decoded), schemas=['808018b7', '80801921'], bits=644)))
