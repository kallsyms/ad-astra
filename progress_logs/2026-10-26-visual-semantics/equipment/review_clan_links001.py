#!/usr/bin/env python3
"""Independent read-only review of actual Clan builder outputs."""
from pathlib import Path
import hashlib
import json
import sys

ROOT = Path('/tmp/d1-visual-semantics-20261026/identity-clan-links-overlay001')
ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


assert sha(ELF) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
rows = json.loads((ROOT / 'actual-builder-outputs.json').read_text())
assert len(rows) == 10
assert [row['mode'] for row in rows] == [mode for mode in ('empty', 'clan_name', 'empty', 'clan_tag', 'empty') for _ in (0, 1)]
reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
baselines = {}
reviewed = []
requests = []
for row in rows:
    request = row['request']
    assert request['account_id'] == 'local-account' and request['character_key'] == '200000000ef35ec8'
    assert request['baseline_id'] and request['mode'] == row['mode']
    requests.append(request['state_sha256'])
    body = bytes.fromhex(row['payload_hex'])
    parent, = parse_bap7b_payload({}, body)
    assert parent.parent_type in (0, 2) and parent.parent_type == row['parent']
    assert parent.parent_key == 0x4000000007bad13f and parent.flags == 1 and parent.child_count == 2
    link, companion = parent.children
    assert link.key == 0x4000000007bad13f and companion.key == 0x200000000ef35ec8
    assert link.token == {0: 0x1d7bb8f6, 2: 0x3e3ace74}[parent.parent_type]
    assert companion.token == {0: 0x30d274d2, 2: 0xe274e8af}[parent.parent_type]
    assert link.payload.hex() == row['link_hex'] and companion.payload.hex() == row['companion_hex']
    bits = Bits(link.payload)
    fields = reader.read(bits, {0: 0x80801921, 2: 0x808018b7}[parent.parent_type])
    assert [(value['offset'], value['present']) for value in fields] == [('0', True), ('8', True), ('10', True), ('46', True)]
    assert bits.pos == 644 and len(link.payload) == 81 and bits.u(4) == 0
    assert fields[0]['value'] == link.key and fields[1]['value'] == companion.key
    actual_arrays = [[entry[0]['value'] ^ 0x8000 for entry in value['value']] for value in fields[2:]]
    name = 'VISUAL AUDIT' if row['mode'] == 'clan_name' else ''
    tag = 'QZ7' if row['mode'] == 'clan_tag' else ''
    assert actual_arrays == [[ord(c) for c in name] + [0] * (27-len(name)),
                             [ord(c) for c in tag] + [0] * (5-len(tag))]
    if parent.parent_type not in baselines:
        baselines[parent.parent_type] = (row, parent, fields)
    original_row, original_parent, original_fields = baselines[parent.parent_type]
    assert {k:v for k,v in vars(parent).items() if k != 'children'} == {
        k:v for k,v in vars(original_parent).items() if k != 'children'}
    assert {k:v for k,v in vars(link).items() if k != 'payload'} == {
        k:v for k,v in vars(original_parent.children[0]).items() if k != 'payload'}
    assert vars(companion) == vars(original_parent.children[1])
    assert body.count(link.payload) == 1
    original_body = bytes.fromhex(original_row['payload_hex'])
    old_link = bytes.fromhex(original_row['link_hex'])
    assert original_body.count(old_link) == 1
    offset, original_offset = body.index(link.payload), original_body.index(old_link)
    assert offset == original_offset
    assert body[:offset] == original_body[:offset] and body[offset+81:] == original_body[offset+81:]
    differing_fields = [fields[index]['offset'] for index in range(4) if fields[index] != original_fields[index]]
    assert differing_fields == {'empty': [], 'clan_name': ['10'], 'clan_tag': ['46']}[row['mode']]
    if row['mode'] == 'empty':
        assert body == original_body
    reviewed.append(dict(mode=row['mode'], parent=parent.parent_type, schema={0:'80801921',2:'808018b7'}[parent.parent_type],
                         name=name, tag=tag, changed_native_fields=differing_fields,
                         link_sha256=hashlib.sha256(link.payload).hexdigest(), full_parent_sha256=hashlib.sha256(body).hexdigest()))
assert len(set(requests)) == 1
for index in range(0, 10, 2):
    assert rows[index]['link_hex'] == rows[index+1]['link_hex']
before = json.loads((ROOT / 'fixture-before.json').read_text())
after = json.loads((ROOT / 'fixture-after.json').read_text())
assert before['tables'] == after['tables'] and len(before['tables']) == 59
assert before['schema_sha256'] == after['schema_sha256'] and after['source_unchanged']
assert json.loads((ROOT / 'base-before.json').read_text()) == json.loads((ROOT / 'base-after.json').read_text())
build = json.loads((ROOT / 'build001.json').read_text())
assert build['exit_code'] == 0 and build['source_unchanged']
assert sha(Path(build['output'])) == build['binary_sha256']
print(json.dumps(dict(status='passed', records=reviewed, all_59_tables_schema_held=True,
                      frozen_base_unchanged=True, exact_array_terminator_and_padding=True,
                      full_parent_nonlink_bytes_held=True, independent_decoder_sha256=sha(Path(__file__)),
                      actual_outputs_sha256=sha(ROOT/'actual-builder-outputs.json'),
                      binary_sha256=build['binary_sha256'],
                      limit='Independent offline actual-builder/code review only. Network delivery, applied cache, UI and per-channel attribution remain live evidence gates.'), indent=2))
