#!/usr/bin/env python3
"""Decode every complete body of the bounded talent hash import witness."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / 'tools'))
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def value(fields, offset):
    row = next(field for field in fields if field['offset'] == offset)
    return row['value'] if row['present'] else None


def references(rows):
    output = {}
    for index, entry in enumerate(rows):
        fields = entry[0]['value']
        if fields[1]['value']:
            output[f'{fields[1]["value"]:016x}'] = {
                'slot': index, 'kind': fields[0]['value'],
                'count': fields[2]['value'] - 0x80000000,
            }
    return output


def main():
    source = OWN / 'producer-output001.json'
    document = json.loads(source.read_text())
    record = next(row for row in document['records'] if row['case'] == 'matching_hashes')
    native = NativeSchemaReader(ElfImageClient(REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf', 0x10000))
    target = record['stored_item']['runtime_key_hex']
    handles = {'eb4b8439': 0x80801714, '0eb6ac38': 0x80801732, 'b5df2907': 0x808018c7}
    results, target_references, target_talents = [], [], []
    for child in record['children']:
        raw = bytes.fromhex(child['body_hex'])
        reader = Reader(raw)
        fields = native.read(reader, handles[child['token']])
        consumed = reader.nbit
        padding = len(raw) * 8 - consumed
        assert 0 <= padding <= 7 and reader.read_uint(padding) == 0
        assert child['parent_type'] == 4 and child['sequence'] == 913
        results.append({'token': child['token'], 'key': child['key'],
                        'schema': f'{handles[child["token"]]:08x}', 'bytes': len(raw),
                        'sha256': hashlib.sha256(raw).hexdigest(),
                        'consumed_bits': consumed, 'zero_padding_bits': padding})
        if child['token'] == 'eb4b8439' and fields[3]['present']:
            table = references(fields[3]['value'][1]['value'])
            if target in table:
                target_references.append(table[target])
        if child['token'] == '0eb6ac38' and child['key'] == target:
            talents = value(fields, '28')
            xp = value(talents, '0')
            target_talents.append({'kind': value(fields, '24'),
                                   'grid': value(talents, '20') - 0x8000,
                                   'progression': value(xp, 'c') - 0x8000,
                                   'xp': [value(xp, offset) - 0x80000000 for offset in ['0', '4', '8']],
                                   'nodes': [row[0]['value'] for row in value(talents, '22')]})
    assert target_references == [{'slot': 40, 'kind': 33478, 'count': 1}]
    assert len(target_talents) == 1
    assert target_talents[0]['kind'] == 33478
    assert target_talents[0]['grid'] == 132 and target_talents[0]['progression'] == 109
    prior = json.loads((OWN.parents[1] / 'equipment/eq-talent-Lift-fresh-002-result.json').read_text())
    context = prior['context']
    assert target_talents[0]['grid'] == context['grid'] == 132
    assert target_talents[0]['progression'] == context['progression'] == 109
    assert target_talents[0]['xp'] == context['xp'] == [5000, 0, 0]
    assert len(document['records']) == 3
    for row in document['records'][1:]:
        assert row['import_result']['importedItems'] == 0 and row['stored_items'] in [[], None]
        assert any(row['expected_skip_warning'] in warning for warning in row['import_result']['warnings'])
    output = {'id': 'talent-grid-hash-native-decode001', 'source': source.name,
              'source_sha256': hashlib.sha256(source.read_bytes()).hexdigest(),
              'qualified_pristine_elf_sha256_from_prior_pin': 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8',
              'complete_bodies': results, 'actual_target_key': target,
              'target_reference': target_references, 'target_talents': target_talents,
              'retained_endpoint': 'equipment/eq-talent-Lift-fresh-002-result.json#context',
              'scope': 'Current real item import accepts public grid4027063972 and progressionHash1235322459 with nonzero itemXP5000, emits native grid132/progression109/XP[5000,0,0]. Same exact selector/XP tuple as the existing qualified Lift recipient; no whole-payload or node-history equivalence.',
              'limits': ['The two wrong-hash controls skip only the item with their exact expected warning; the character import succeeds.',
                         'XP5000 is disclosed preparation, not earned. This is source binding only, not a new purchase, curve effect, required-XP threshold or all-grid/hash-domain claim.',
                         'Existing Lift acquisition/selection and native grid/curve meanings retain their own prior scopes.']}
    (OWN / 'native-decode001.json').write_text(json.dumps(output, indent=2) + '\n')
    print('PASS: four complete native bodies; grid132/progression109/XP5000; two specific item-skip negatives')


if __name__ == '__main__':
    main()
