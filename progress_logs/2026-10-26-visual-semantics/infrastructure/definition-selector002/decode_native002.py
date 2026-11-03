#!/usr/bin/env python3
"""Decode every complete body of the bounded definition selector witness."""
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
    source = OWN / 'producer-record002.json'
    record = json.loads(source.read_text())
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
        assert child['parent_type'] == 4 and child['sequence'] == 912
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
                                   'nodes': [row[0]['value'] for row in value(talents, '22')]})
    assert target_references == [{'slot': 40, 'kind': 33478, 'count': 1}]
    assert len(target_talents) == 1
    assert target_talents[0]['kind'] == 33478
    assert target_talents[0]['grid'] == 132 and target_talents[0]['progression'] == 109
    prior = json.loads((OWN.parents[1] / 'equipment/inventory-producer-forwarding002/native-decode002.json').read_text())
    endpoint = next(row for row in prior['records'] if row['case'] == 'native_node_before')
    retained = endpoint['runtime_items']['6001000000000000']
    assert target_talents[0]['grid'] == retained['grid']
    assert target_talents[0]['progression'] == retained['progression']
    output = {'id': 'definition-selector-native-decode002', 'source': source.name,
              'source_sha256': hashlib.sha256(source.read_bytes()).hexdigest(),
              'qualified_pristine_elf_sha256_from_prior_pin': 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8',
              'complete_bodies': results, 'actual_target_key': target,
              'target_reference': target_references, 'target_talents': target_talents,
              'retained_endpoint': 'equipment/inventory-producer-forwarding002/native-decode002.json#native_node_before',
              'scope': 'Actual import fallback definition3284755031→subclass/reference40 and grid4027063972→native132/progression109. No identity-normalized whole-payload equivalence or new visible trial.',
              'limits': ['One Striker item and definition-default hash fallback; no foreign grid or all-item/class domain.',
                         'The retained279 node witness has disclosed XP10000; this source witness does not claim equal XP, acquired-node history, entity identity or whole payload.',
                         'RuntimeItem.ObjectiveSelectors and all render children remain separate.']}
    (OWN / 'native-decode002.json').write_text(json.dumps(output, indent=2) + '\n')
    print('PASS: four complete native bodies, target reference40 and grid132/progression109')


if __name__ == '__main__':
    main()
