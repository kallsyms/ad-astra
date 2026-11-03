"""Consume the complete ordinary-reward oracle without inferring a UI result."""
import hashlib
import importlib.util
import json
from pathlib import Path


BASE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location(
    'native_codec', BASE.parent / 'character-level024/decode_native002.py')
CODEC = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(CODEC)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    source = BASE / 'producer001.json'
    data = json.loads(source.read_text())
    elf = CODEC.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = CODEC.NativeSchemaReader(CODEC.ElfImageClient(elf, 0x10000))
    wanted = {data[name] for name in ('bounty_key', 'subclass_key', 'new_path_key')}
    phases = []
    for phase, messages in (
        ('before', [{'id': 123, 'payload_hex': data['initial_publication_hex']}]),
        ('after', data['messages']),
    ):
        records, targets, references, tombstones = [], [], [], []
        expected = json.loads(data[phase]['character']['progression_json'])['native_values']
        for message in messages:
            if message['id'] != 123:
                continue
            for parent in CODEC.parse_bap7b_payload(message, bytes.fromhex(message['payload_hex'])):
                for child in parent.children:
                    key = f'{child.key:016x}'
                    record = {'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                              'token': f'{child.token:08x}', 'key': key, 'bytes': len(child.payload),
                              'sha256': sha(child.payload)}
                    records.append(record)
                    if not child.payload:
                        record['tombstone'] = True
                        tombstones.append(key)
                        continue
                    schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                    if schema is None:
                        schema = native.client.schema_handle_for_token(child.token)[0]
                    bits = CODEC.Reader(child.payload)
                    tree = native.read(bits, schema)
                    consumed, padding = bits.nbit, bits.remaining()
                    assert 0 <= padding < 8 and bits.u(padding) == 0
                    record.update({'schema': f'{schema:08x}', 'consumed_bits': consumed,
                                   'zero_padding_bits': padding})
                    if schema == 0x80801732 and key in wanted:
                        item = {'key': key, 'raw_kind': tree[3]['value'],
                                'root6': [x[0]['value'] - 0x80000000 for x in tree[6]['value']]}
                        if key == data['subclass_key']:
                            talents = tree[4]['value']
                            item.update({'XP': [x['value'] - 0x80000000 for x in talents[0]['value'][:3]],
                                         'progression': talents[0]['value'][3]['value'] - 0x8000,
                                         'grid': talents[2]['value'] - 0x8000,
                                         'node20': talents[3]['value'][20][0]['value']})
                        targets.append(item)
                    if schema != 0x80801714:
                        continue
                    if tree[12]['present']:
                        values = [x[0]['value'] - 0x80000000 for x in tree[12]['value']]
                        assert len(values) == 1024 and values == expected
                        record.update({'all1024_equal_snapshot': True, 'source48': values[48]})
                    if tree[3]['present']:
                        for slot, entry in enumerate(tree[3]['value'][1]['value']):
                            value = entry[0]['value']
                            key = f"{value[1]['value']:016x}"
                            if key in wanted:
                                references.append({'slot': slot, 'key': key, 'raw_kind': value[0]['value']})
        phases.append({'phase': phase, 'records': records, 'target_items': targets,
                       'target_references': references, 'tombstones': tombstones})
    before, after = phases
    initial = {x['key']: x for x in before['target_items']}
    final = {x['key']: x for x in after['target_items']}
    assert data['new_path_key'] not in initial
    assert initial[data['bounty_key']]['raw_kind'] == 0x96fe
    assert initial[data['bounty_key']]['root6'][0] == 30
    assert data['bounty_key'] in after['tombstones']
    assert final[data['new_path_key']]['raw_kind'] == 38849
    assert final[data['new_path_key']]['root6'] == [0] * 8
    assert initial[data['subclass_key']]['XP'] == [9999, 0, 0]
    assert final[data['subclass_key']]['XP'] == [12499, 2500, 2500]
    for phase in (initial, final):
        item = phase[data['subclass_key']]
        assert [item['grid'], item['progression'], item['node20']] == [132, 109, 0]
    assert any(x['key'] == data['new_path_key'] for x in after['target_references'])
    assert any(x.get('source48') == 0 for x in before['records'])
    assert any(x.get('source48') == 100 for x in after['records'])
    result = {'id': 'condition-triggered026-native003',
              'status': 'all_offline_bodies_consumed_new_Path_distinct_from_talent_purchase',
              'producer_sha256': sha(source.read_bytes()), 'decoder_ELF_sha256': sha(elf.read_bytes()),
              'phases': phases, 'record_count': sum(len(x['records']) for x in phases),
              'nonempty_record_count': sum(not r.get('tombstone') for x in phases for r in x['records']),
              'fixed_ConditionTriggered': True, 'new_Path_raw_kind': 38849,
              'XP_boundary': [[9999, 0, 0], [12499, 2500, 2500]],
              'node20_held_unpurchased': True, 'character_level_light_held': [20, 1],
              'limits': ['Offline actual ordinary0192 handler/harnessACK, no actual UI yet.',
                         'Synthetic initial XP/completed bounty; normal XP/reputation companions retained.',
                         'Fixed true input role only, no independent Boolean/availability threshold or purchased-Super causality.']}
    output = BASE / 'native-proof003.json'
    assert not output.exists()
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'records': result['record_count'], 'nonempty': result['nonempty_record_count'],
                      'sha256': sha(output.read_bytes())}))


if __name__ == '__main__':
    main()
