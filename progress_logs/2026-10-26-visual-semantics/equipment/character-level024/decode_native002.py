"""Completely decode the offline actual-handler level boundary output."""
import hashlib
import json
from pathlib import Path
import struct
import sys

BASE = Path(__file__).resolve().parent
REPO = BASE.parents[3]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    source = BASE / 'producer001.json'
    data = json.loads(source.read_text())
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    wanted = {int(data[name], 16) for name in ('level_quest_key', 'bounty_key', 'successor_key')}
    phases = []
    initial = [{'id': 0x7b, 'payload_hex': data['initial_publication_hex']}]
    for name, messages in [('before', initial), ('after', data['messages'])]:
        records, items, tombstones, refs, progressions, world = [], [], [], [], [], []
        expected_scalars = json.loads(data[name]['character']['progression_json'])['native_values']
        for message in messages:
            if message['id'] != 0x7b:
                continue
            raw = bytes.fromhex(message['payload_hex'])
            for parent in parse_bap7b_payload(message, raw):
                for child in parent.children:
                    record = {'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                              'token': f'{child.token:08x}', 'key': f'{child.key:016x}',
                              'bytes': len(child.payload), 'sha256': sha(child.payload)}
                    records.append(record)
                    if not child.payload:
                        record['tombstone'] = True
                        tombstones.append(record['key'])
                        continue
                    schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                    if schema is None:
                        schema = native.client.schema_handle_for_token(child.token)[0]
                    bits = Reader(child.payload)
                    tree = native.read(bits, schema)
                    used, padding = bits.nbit, bits.remaining()
                    assert 0 <= padding < 8 and bits.u(padding) == 0
                    record.update({'schema': f'{schema:08x}', 'consumed_bits': used, 'zero_padding_bits': padding})
                    if schema == 0x80801732 and child.key in wanted:
                        item = {'key': record['key'], 'raw_kind': tree[3]['value']}
                        if tree[6]['present']:
                            item['root6_counters'] = [x[0]['value'] - 0x80000000 for x in tree[6]['value']]
                        items.append(item)
                    if schema == 0x808017fd and tree[3]['present']:
                        build = tree[3]['value']
                        world.append({'schema_path': '808017fd.root3/80801855.field1',
                                      'value': struct.unpack('>f', struct.pack('>I', build[1]['value']))[0]})
                    if schema != 0x80801714:
                        continue
                    if tree[8]['present']:
                        entries = tree[8]['value'][1]['value']
                        for slot in (3, 5):
                            entry = entries[slot][0]['value']
                            values = [x['value'] - 0x80000000 for x in entry[:3]]
                            expected = next(x['values'] for x in data[name]['reward_progressions'] if x['slot'] == slot)
                            assert values == expected
                            progressions.append({'source_slot': slot, 'values': values,
                                                 'raw_definition_index': entry[3]['value']})
                    if tree[12]['present']:
                        values = [x[0]['value'] - 0x80000000 for x in tree[12]['value']]
                        assert len(values) == 1024 and values == expected_scalars
                        record['all1024_native_scalars_equal_committed_snapshot'] = True
                    if tree[3]['present']:
                        for slot, entry in enumerate(tree[3]['value'][1]['value']):
                            value = entry[0]['value']
                            if value[1]['value'] in wanted:
                                refs.append({'slot': slot, 'key': f"{value[1]['value']:016x}",
                                             'raw_kind': value[0]['value']})
        phases.append({'phase': name, 'records': records, 'items': items, 'tombstones': tombstones,
                       'selected_references': refs, 'progressions': progressions, 'world_display': world})
    before, after = phases
    quest = next(x for x in before['items'] if x['key'] == data['level_quest_key'])
    assert quest['raw_kind'] == 0x977e and quest['root6_counters'][0] == 0
    bounty = next(x for x in before['items'] if x['key'] == data['bounty_key'])
    assert bounty['raw_kind'] == 0x96fe and bounty['root6_counters'][0] == 30
    assert {data['level_quest_key'], data['bounty_key']}.issubset(after['tombstones'])
    assert next(x for x in after['items'] if x['key'] == data['successor_key'])['raw_kind'] == 0x977f
    assert any(x['key'] == data['successor_key'] for x in after['selected_references'])
    assert next(x for x in before['progressions'] if x['source_slot'] == 5)['values'] == [344750, 0, 0]
    assert next(x for x in after['progressions'] if x['source_slot'] == 5)['values'] == [347250, 2500, 2500]
    assert after['world_display'] == [{'schema_path': '808017fd.root3/80801855.field1', 'value': 40.0}]
    output = {'status': 'all_complete_offline_handler_native_bodies_consumed',
              'producer_sha256': sha(source.read_bytes()), 'decoder_ELF_sha256': sha(elf.read_bytes()),
              'phases': phases, 'record_count': sum(len(p['records']) for p in phases),
              'nonempty_record_count': sum(not r.get('tombstone') for p in phases for r in p['records']),
              'exact_character_level_boundary': [39, 40],
              'limits': ['Offline ordinary handler with harness acknowledgement, not native UI or earned combat.',
                         'All normal XP/subclass/other quest companions retained; no isolated threshold/event-string scalar causality.',
                         'World display schema path is distinct from F12 player effective-rank metric.']}
    path = BASE / 'native-proof002.json'
    assert not path.exists()
    path.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps({'records': output['record_count'], 'nonempty': output['nonempty_record_count'],
                      'sha256': sha(path.read_bytes())}))


if __name__ == '__main__':
    main()
