#!/usr/bin/env python3
"""Independently decode complete inventory bodies emitted by the batch witness."""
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


def sha(data):
    return hashlib.sha256(data).hexdigest()


def value(fields, offset):
    row = next(field for field in fields if field['offset'] == offset)
    return row['value'] if row['present'] else None


def reference_table(rows):
    result = {}
    for index, row in enumerate(rows):
        fields = row[0]['value']
        values = [field['value'] for field in fields]
        if values[1]:
            result[f'{values[1]:016x}'] = {
                'slot': index, 'kind': values[0], 'count': values[2] - 0x80000000,
                'order': values[3] - 0x80000000, 'flags': values[4] - 0x80000000,
            }
    return result


def main():
    native = NativeSchemaReader(ElfImageClient(REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf', 0x10000))
    sources = ['debugapi-records002.jsonl', 'destinyapi-records002.jsonl', 'bap-records002.jsonl']
    summaries = []
    actual = {}
    body_count = 0
    for source in sources:
        for index, record in enumerate(map(json.loads, (OWN / source).read_text().splitlines())):
            summary = {'case': record['case'], 'source': source, 'row_index': index,
                       'references': {}, 'vault': {}, 'equipment': {}, 'runtime_items': {}, 'bodies': []}
            for child in record['children']:
                handle = {'eb4b8439': 0x80801714, 'b5df2907': 0x808018c7, '0eb6ac38': 0x80801732}[child['token']]
                body = bytes.fromhex(child['body_hex'])
                reader = Reader(body)
                fields = native.read(reader, handle)
                consumed = reader.nbit
                padding = len(body) * 8 - consumed
                assert 0 <= padding <= 7 and reader.u(padding) == 0
                assert child['parent_type'] == 4
                summary['bodies'].append({'schema': f'{handle:08x}', 'key': child['key'],
                                          'token': child['token'], 'parent_key': child['parent_key'],
                                          'sequence': child['sequence'], 'bytes': len(body),
                                          'sha256': sha(body), 'consumed_bits': consumed,
                                          'zero_padding_bits': padding})
                body_count += 1
                if child['token'] == 'eb4b8439':
                    if fields[3]['present']:
                        summary['references'].update(reference_table(fields[3]['value'][1]['value']))
                    if fields[5]['present']:
                        summary['equipment'].update({str(i): f'{row[0]["value"]:016x}'
                                                     for i, row in enumerate(fields[5]['value']) if row[0]['value']})
                elif child['token'] == 'b5df2907' and fields[6]['present']:
                    summary['vault'].update(reference_table(fields[6]['value'][1]['value']))
                elif child['token'] == '0eb6ac38':
                    talents = value(fields, '28')
                    xp = value(talents, '0')
                    abilities = value(talents, '10')
                    summary['runtime_items'][child['key']] = {
                        'kind': value(fields, '24'),
                        'item_level': value(value(fields, '18'), '0') - 0x80000000,
                        'grid': value(talents, '20') - 0x8000,
                        'progression': value(xp, 'c') - 0x8000,
                        'xp': [value(xp, offset) - 0x80000000 for offset in ['0', '4', '8']],
                        'nodes': [row[0]['value'] for row in value(talents, '22')],
                        'abilities': [[row[0]['value'][0]['value'][0][0]['value'] - 128,
                                       row[0]['value'][0]['value'][1][0]['value'] - 128,
                                       row[0]['value'][1]['value'] - 128] for row in abilities],
                    }
            if record['children']:
                summaries.append(summary)
                actual[record['case']] = (record, summary)
    assert body_count == 125
    demo, demo_native = actual['demo_constructor']
    for item in demo['input']:
        ref = demo_native['references'][item['key']]
        assert [ref['slot'], ref['kind'], ref['count'], ref['order']] == [item['slot'], item['kind'], item['count'], item['order']]
        assert demo_native['runtime_items'][item['key']]['kind'] == item['kind']
        assert (item['key'] in demo_native['equipment'].values()) == item['equipped']
    material = '600000000000b211'
    assert actual['received_material_locked'][1]['references'][material] == {'slot': 3, 'kind': 34372, 'count': 2, 'order': 33, 'flags': 1}
    assert actual['received_material_unlocked'][1]['references'][material] == {'slot': 3, 'kind': 34372, 'count': 2, 'order': 33, 'flags': 0}
    quest = '600000000000b221'
    alias_hashes = []
    for i in range(6):
        record, decoded = actual[f'quest_alias_{i}']
        assert decoded['references'][quest] == {'slot': 279, 'kind': 38747, 'count': 1, 'order': 41, 'flags': 0}
        alias_hashes.append(record['payload_sha256'])
    assert len(set(alias_hashes)) == 1
    assert quest not in actual['quest_terminal_step'][1]['references']
    assert '600000000000b222' not in actual['quest_terminal_step'][1]['references']
    successor = actual['quest_declared_successor'][1]['references']
    assert '600000000000b223' not in successor
    assert successor['600000000000b224']['kind'] == 0x98ba
    weapon = '600000000000b231'
    assert actual['debug_equip'][1]['equipment']['6'] == weapon
    assert weapon not in actual['debug_vault'][1]['references']
    assert actual['debug_vault'][1]['vault'][weapon]['slot'] == 200
    assert weapon in actual['debug_backpack'][1]['references']
    assert weapon not in actual['debug_backpack'][1]['vault']
    bounty = '600000000000b241'
    assert bounty in actual['bounty_before_remove'][1]['references']
    assert bounty not in actual['bounty_removed'][1]['references']
    committed, decoded = actual['committed_identity_replacement']
    assert committed['runtime_tombstones'] == [weapon]
    assert weapon not in decoded['references']
    assert '600000000000b232' in decoded['references']
    api_key = '600000000000b251'
    assert actual['api_lock'][1]['references'][api_key]['flags'] == 1
    assert actual['api_unlock'][1]['references'][api_key]['flags'] == 0
    assert api_key not in actual['api_store'][1]['references']
    assert actual['api_store'][1]['vault'][api_key]['slot'] == 128
    assert actual['api_store'][1]['vault'][api_key]['count'] == 5
    assert api_key in actual['api_take'][1]['references']
    assert api_key not in actual['api_take'][1]['vault']
    before_node, before_native = actual['native_node_before']
    after_node, after_native = actual['native_node_after']
    key = before_node['target_key']
    assert before_native['runtime_items'][key]['nodes'][15] == 0
    assert after_native['runtime_items'][key]['nodes'][15] == 1
    assert after_native['runtime_items'][key]['abilities'][0] == [15, 0, 0]
    request_record = next(json.loads(line) for line in (OWN / 'bap-records002.jsonl').read_text().splitlines() if 'raw_generated_request' in json.loads(line))
    assert request_record['raw_generated_request'][20:22] == '8f'
    for power in [100, 200]:
        record, decoded = actual[f'provider_primary_{power}']
        item = record['items'][0]
        grid = record['input']['grid']
        runtime = decoded['runtime_items'][item['key']]
        assert item['power'] == power and runtime['item_level'] == 48
        assert runtime['grid'] == grid['index'] == 326
        assert runtime['progression'] == grid['progression'] == 228
    first, first_native = actual['provider_primary_100']
    second, second_native = actual['provider_primary_200']
    assert len(first['children']) == len(second['children']) == 4
    assert all(a['body_hex'] == b['body_hex'] for a, b in zip(first['children'], second['children']))
    assert all(a['parent_key'] != b['parent_key'] for a, b in zip(first['children'], second['children']))
    assert first['children'][-1]['key'] != second['children'][-1]['key']
    result = {
        'id': 'inventory-producer-forwarding-native-decode002',
        'source': 'Independent pristine native descriptor reader; no server item or reference decoder.',
        'pristine_elf_sha256_from_existing_pin': 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8',
        'complete_bodies': body_count, 'records_with_native_bodies': len(summaries),
        'findings': [
            'All20 actual demo items preserve their exact seed key/kind/slot/count/order and equipped-membership role.',
            'Valid selected_slot3 and Locked true/false reach native reference3 flags1/0.',
            'Six known quest selectors produce byte-identical ordinary native output at279; ItemOrder41 survives.',
            'Quest request Meta0=4 normalizes to granted stack1; Meta2=1 persists as stored reference metadata but canonical Locked=false publishes flags0. Neither is qualified as a native override.',
            'Terminal next_step removes the final step and does not consume NewRuntimeKeyHex; the separate declared98b9→98ba step does consume the new instance key.',
            'Actual debug equip/move and authenticated API Store/Take retain exact instance identity and move membership between selected and account Vault tables.',
            'The committed old instance gets its exact empty runtime-child tombstone; the replacement key appears in current membership.',
            'Actual generated0321 node15 request changes Nodes[15]0→1 and selects ability15/0/0.',
            'Imported PrimaryStat100/200 persists as API PowerLevel100/200. The four complete retained native child bodies are byte-identical, with native ItemLevel48,Grid326,Progression228 held. These are separate owned identities: parent headers and account child key differ, so no whole-payload invariance or PrimaryStat→native Attack claim.',
        ],
        'records': summaries,
        'raw_record_pins': {name: sha((OWN/name).read_bytes()) for name in sources},
        'limits': ['No new live client/controller/image or gameplay experiment.',
                   'No NextItemOrder, Tracked, Dye or provider ObjectiveSelectors transport acceptance.',
                   'No all-kind/all-slot/all-operation or split-stack behavior claim.',
                   'Source-only metadata/format findings must not become native visual acceptance.'],
    }
    output = OWN / 'native-decode002.json'
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'path': str(output.relative_to(REPO)), 'sha256': sha(output.read_bytes()),
                      'complete_bodies': body_count, 'native_records': len(summaries)}, indent=2))


if __name__ == '__main__':
    main()
