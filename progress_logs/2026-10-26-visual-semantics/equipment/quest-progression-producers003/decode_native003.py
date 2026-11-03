#!/usr/bin/env python3
"""Check complete actual producer bodies with pristine native descriptors."""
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
    field = next(row for row in fields if row['offset'] == offset)
    return field['value'] if field['present'] else None


def references(rows):
    result = {}
    for index, row in enumerate(rows):
        fields = row[0]['value']
        values = [field['value'] for field in fields]
        if values[1]:
            result[f'{values[1]:016x}'] = {
                'slot': index, 'kind': values[0],
                'count': values[2] - 0x80000000,
                'order': values[3] - 0x80000000,
                'flags': values[4] - 0x80000000,
            }
    return result


def main():
    native = NativeSchemaReader(ElfImageClient(REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf', 0x10000))
    expected = {row['case']: row for row in json.loads((OWN / 'db-records003.json').read_text())}
    records = [json.loads(line) for line in (OWN / 'native-records003.jsonl').read_text().splitlines()]
    summaries = {}
    complete_bodies = 0
    tombstones = 0
    definitions = json.loads((REPO / 'v2/internal/investment/import_progressions.json').read_text())['progressions']
    definitions_by_slot = {row['slot']: row for row in definitions}
    for record in records:
        summary = {'case': record['case'], 'references': {}, 'progressions': {}, 'items': {}, 'tombstones': [], 'bodies': []}
        for child in record['children']:
            handle = {'eb4b8439': 0x80801714, 'b5df2907': 0x808018c7, '0eb6ac38': 0x80801732}[child['token']]
            body = bytes.fromhex(child['body_hex'])
            assert child['parent_type'] == 4
            if not body:
                assert child['token'] == '0eb6ac38'
                summary['tombstones'].append(child['key'])
                tombstones += 1
                continue
            reader = Reader(body)
            fields = native.read(reader, handle)
            consumed = reader.nbit
            padding = len(body) * 8 - consumed
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            summary['bodies'].append({
                'schema': f'{handle:08x}', 'key': child['key'], 'token': child['token'],
                'parent_key': child['parent_key'], 'sequence': child['sequence'],
                'bytes': len(body), 'sha256': hashlib.sha256(body).hexdigest(),
                'consumed_bits': consumed, 'zero_padding_bits': padding,
            })
            complete_bodies += 1
            if child['token'] == 'eb4b8439':
                assert fields[0]['value'] == int(expected[record['case']]['character_key'], 16)
                if fields[3]['present']:
                    summary['references'].update(references(fields[3]['value'][1]['value']))
                if fields[8]['present']:
                    for index, row in enumerate(fields[8]['value'][1]['value']):
                        values = row[0]['value']
                        summary['progressions'][str(index)] = {
                            'values': [value(values, offset) - 0x80000000 for offset in ['0', '4', '8']],
                            'definition_index': value(values, 'c') - 0x8000,
                        }
            elif child['token'] == '0eb6ac38':
                assert fields[0]['value'] == int(child['key'], 16)
                talents = value(fields, '28')
                xp = value(talents, '0')
                summary['items'][child['key']] = {
                    'kind': value(fields, '24'),
                    'grid': value(talents, '20') - 0x8000,
                    'progression': value(xp, 'c') - 0x8000,
                    'xp': [value(xp, offset) - 0x80000000 for offset in ['0', '4', '8']],
                    'objectives': [row[0]['value'] - 0x80000000 for row in fields[6]['value']] if fields[6]['present'] else None,
                }
        baseline = expected[record['case']]
        for item in baseline['items']:
            assert summary['references'][item['key']]['kind'] == item['kind']
            assert summary['items'][item['key']]['kind'] == item['kind']
        for row in baseline['progressions']:
            assert summary['progressions'][str(row['slot'])]['values'] == row['values']
        for slot, row in summary['progressions'].items():
            assert row['definition_index'] == definitions_by_slot[int(slot)]['runtime']
        summaries[record['case']] = summary

    assert len(summaries) == len(expected) == 12
    for xp in [3210, 5000]:
        row = summaries[f'provider-xp-{xp}']
        assert len(row['items']) == 1
        item = next(iter(row['items'].values()))
        assert (item['kind'], item['grid'], item['progression'], item['xp']) == (0x82c6, 132, 109, [xp, 0, 0])
        assert row['progressions']['17'] == {'values': [120, 23, 45], 'definition_index': 130}
        assert expected[f'provider-xp-{xp}']['detail']['completed_parent']
        assert not expected[f'provider-xp-{xp}']['detail']['incomplete_parent']
    assert summaries['award-before']['progressions']['17']['values'] == [10, 100, 1000]
    assert summaries['award-after']['progressions']['17']['values'] == [45, 135, 1035]
    before = summaries['qp003-combat-wrong-activity']['references']
    assert summaries['qp003-combat-wrong-destination']['references'] == before
    assert summaries['qp003-combat-wrong-actor']['references'] == before
    matched = summaries['qp003-combat-matched']
    acquired = set(matched['references']) - set(before)
    assert len(acquired) == 1
    key = acquired.pop()
    assert matched['references'][key]['kind'] == 39104
    assert matched['items'][key]['objectives'] == [0] * 8
    quest = '6001ff0000000312'
    assert summaries['vendor-fact-before']['items'][quest]['objectives'] == [0] * 8
    assert summaries['vendor-fact-after']['items'][quest]['objectives'] == [1, 0, 0, 0, 0, 0, 0, 0]
    receipt = expected['purchase-after']['detail']['receipt']
    old, new = receipt['consumed_key'], receipt['granted_key']
    assert old in summaries['purchase-before']['references']
    assert old not in summaries['purchase-after']['references']
    assert summaries['purchase-after']['tombstones'] == [old]
    assert summaries['purchase-after']['references'][new]['kind'] == receipt['granted_kind']
    result = {
        'id': 'quest-progression-native-decode003',
        'reader': 'Pristine ELF native descriptors; no server codec reused for the independent decode.',
        'pristine_elf_sha256_existing_pin': 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8',
        'complete_bodies': complete_bodies, 'tombstones': tombstones, 'records': list(summaries.values()),
        'limits': [
            'Provider Striker XP endpoints are distinct owned characters; no whole-payload equality claim.',
            'Daily/weekly names remain provider/source accumulation roles, without native daily/weekly UI qualification.',
            'Combat and reward inputs are disclosed synthetic trusted-source fixtures, not actual earned gameplay.',
            'Character progression, imported parent completion and quest acquisition are separate namespaces from native history and item XP.',
        ],
    }
    (OWN / 'native-decode003.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'records': len(summaries), 'complete_bodies': complete_bodies, 'tombstones': tombstones, 'assertions': 'pass'}))


if __name__ == '__main__':
    main()
