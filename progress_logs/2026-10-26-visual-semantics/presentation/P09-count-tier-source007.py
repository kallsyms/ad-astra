#!/usr/bin/env python3
"""Read only the source-qualified Count row selector's retained local table."""
from pathlib import Path
import hashlib
import importlib.util
import json
import struct
import sys

BASE = Path('.d1/runlogs/P09-objective-count007/count-source006/P10-objective-count006')
OUTPUT = Path('progress_logs/2026-10-26-visual-semantics/presentation/P09-count-runtime007/static-tier-proof007.json')
spec = importlib.util.spec_from_file_location('sealed_count_cui', BASE / 'inspect_cui_program.py')
inspector = importlib.util.module_from_spec(spec)
spec.loader.exec_module(inspector)
path = BASE / 'programs/80aaa3ac-r2/80aaa3ac_ref-80802dd5_type-10_subtype-00.bin'
blob = path.read_bytes()
assert hashlib.sha256(blob).hexdigest() == '6b9ad61701f16a29e9c1fc4b584c14b8244b3bca67f9af82abac1f55c7c55f5d'
program = inspector.Program(blob)
parsed = program.inspect()

def word(offset):
    return struct.unpack_from('>I', blob, offset)[0]

def span(offset, size):
    program.require_span(offset, size, 'Count source proof')
    return dict(offset=offset, bytes=size, raw_hex=blob[offset:offset + size].hex())

def literal(entry):
    return entry + 8 + struct.unpack_from('>i', blob, entry + 8)[0]

_, refs = program.array(0x74, 0x80805bb5, 2)
_, integers = program.array(0x3c, 0x80804d93, 4)
_, identifiers = program.array(0x44, 0x80804f1b, 8)
assert literal(11040) in refs and struct.unpack_from('>H', blob, literal(11040))[0] == 212
table_uid_offset = literal(20784)
assert table_uid_offset in identifiers
table_uid = int.from_bytes(blob[table_uid_offset:table_uid_offset + 8], 'big')
assert table_uid == 0xece61a7ac127e8c0
assert literal(10224) in integers and word(literal(10224)) == 1

_, tables = program.array(0xa4, 0x80802be6, 24)
matches = [row for row in tables if int.from_bytes(blob[row:row + 8], 'big') == table_uid]
assert len(matches) == 1
table = matches[0]
columns_at, columns = program.array(table + 8, 0x80802aca, 24)
rows_at, rows = program.array(table + 16, 0x80802a3e, 56)
assert len(columns) == len(rows) == 4
text_column = columns[1]
column_uid = blob[text_column + 4:text_column + 12].hex()
assert column_uid == 'ca31b2591a3f0ab1'
column_key = int(column_uid[:8], 16)
values = []
for ordinal, row in enumerate(rows):
    _, numeric = program.array(row, 0x80804e90, 32)
    _, strings = program.array(row + 32, 0x80804dd9, 32)
    assert len(numeric) == 1 and len(strings) == 3
    assert word(numeric[0] + 24) == ordinal
    cells = [cell for cell in strings if word(cell + 12) == column_key]
    assert len(cells) == 1
    cell = cells[0]
    values.append(dict(count=ordinal, string_hash=f'{word(cell + 24):08x}',
                       numeric_cell=span(numeric[0], 32), string_cell=span(cell, 32),
                       row_descriptor=span(row, 56),
                       string_allocation=span(strings[0] - 20, 20 + 32 * len(strings))))

sys.path.insert(0, 'tools')
from client_error_catalog import decode_bank, decode_text, table as bank_table, word as bank_word

banks = []
for tag in ('80aa27a1', '80aad070'):
    container_path = Path('.d1/runlogs/client-error-catalog-20260914/string-banks') / (tag + '_container.bin')
    container = container_path.read_bytes()
    english_path = container_path.parent / f'{bank_word(container, 12):08x}_english.bin'
    english = english_path.read_bytes()
    decoded = decode_bank(container, english)
    count, hashes = bank_table(container, 4, 4)
    combinations, start = bank_table(english, 36, 8)
    assert count == combinations
    selected = []
    for value in values:
        key = int(value['string_hash'], 16)
        indices = [i for i in range(count) if bank_word(container, hashes + i * 4) == key]
        assert len(indices) == 1
        index = indices[0]
        pos = start + index * 8
        parts = pos + bank_word(english, pos, '>i')
        components = []
        for j in range(bank_word(english, pos + 4)):
            part = parts + j * 20
            begin = part + 4 + bank_word(english, part + 4, '>i')
            length = bank_word(english, part + 12, '>H')
            shift = bank_word(english, part + 16, '>H')
            encoded = english[begin:begin + length]
            components.append(dict(part_offset=part, part_raw_hex=english[part:part + 20].hex(),
                                   bytes_offset=begin, encoded_hex=encoded.hex(), shift=shift,
                                   decoded=decode_text(encoded, shift)))
        selected.append(dict(count=value['count'], string_hash=value['string_hash'],
                             text=decoded[key], hash_offset=hashes + index * 4,
                             hash_raw_hex=container[hashes + index * 4:hashes + index * 4 + 4].hex(),
                             combination_offset=pos, combination_raw_hex=english[pos:pos + 8].hex(),
                             parts=components))
    banks.append(dict(container=tag, english=english_path.stem, container_sha256=hashlib.sha256(container).hexdigest(),
                      english_sha256=hashlib.sha256(english).hexdigest(), selected=selected))
assert [x['text'] for x in banks[0]['selected']] == ['', 'Bronze Tier', 'Silver Tier', 'Gold Tier']
assert banks[0]['selected'] and [x['text'] for x in banks[0]['selected']] == [x['text'] for x in banks[1]['selected']]

result = dict(id='P09-count-tier-source007', source_id='sym_087d009e7fe49471c96da1e0',
              canonical='presentation::PlayerObjectiveState.ObjectiveCount',
              status='exact retained static table/text mapping; no new gameplay outcome',
              program='80aaa3ac', program_sha256=hashlib.sha256(blob).hexdigest(),
              source_manifest='presentation/P10-objective-count-source006-sealed/manifest006.json',
              bindings=[x for x in parsed['bindings'] if x['index'] in (27, 34, 35)],
              source_spans=[span(0xa4, 8), span(tables[0] - 20, 20 + len(tables) * 24),
                            span(11040, 12), span(20784, 12), span(66940, 38), span(65800, 8),
                            span(columns_at - 20, 20 + len(columns) * 24), span(rows_at - 20, 20 + len(rows) * 56)],
              bridge=dict(row_selector_component=110, reference_property='0201', component_ref_literal=212,
                          component_ref_offset=66966, provider_component=212,
                          provider_class_uid='00000000f6215a33', provider_class='c_static_data_local_component',
                          provider_property='0400', table_uid_offset=65800,
                          table_uid=f'{table_uid:016x}', table_descriptor_offset=table,
                          text_component=111, text_binding='110:0a01 ->111:0405',
                          text_column_uid=column_uid, text_column_type_uid=blob[text_column + 16:text_column + 24].hex(),
                          native_ref_proof='provider-native-source007.json:0082a5d8',
                          native_provider_proof='provider-native-source007.json:018e8310/01037358/00878450'),
              rows=values, localization=banks,
              animation=dict(component=101, count_property='0606', change_policy_property='0607',
                             authored_policy=1, literal_entry=span(10224, 12),
                             native_policy_member='+a4', policy='new signed value greater than previous signed value',
                             previous_member='+a0', current_member='+9c',
                             source='P10-objective-count005/count-animation-update009.json and provider-native-source007.json',
                             limit='3->1 is not an animation retrigger control; no live widget latch sampled'),
              limits=['Category1 Moon consumer only; other categories unknown.',
                      'Count1/Bronze has an actual visible association. Values2/3 are source-only.',
                      'Active localization-container selector was not sampled; both retained UI banks independently agree.',
                      'B/A2 lacked visible tier labels; no visual A/B/A pass, no unusedness or global field rename.'])
with OUTPUT.open('x') as stream:
    json.dump(result, stream, indent=2)
print(json.dumps(dict(path=str(OUTPUT), rows=[(x['count'], x['string_hash']) for x in values],
                      text=[x['text'] for x in banks[0]['selected']])))
