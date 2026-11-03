#!/usr/bin/env python3
"""Consume the complete private caller output using installed native schemas."""
import hashlib
import importlib.util
import json
from pathlib import Path


BASE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('native_codec031', BASE.parent / 'character-level024/decode_native002.py')
codec = importlib.util.module_from_spec(spec)
spec.loader.exec_module(codec)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def main():
    data = json.loads((BASE / 'producer037.json').read_text())
    rows = [json.loads(line) for line in (BASE / 'writer037.jsonl').read_text().splitlines()]
    publications = [row for row in rows if row.get('id') == 123 and row.get('direction') == 'server_to_client']
    initial = next(row for row in publications if row['payload_hex'] == data['initial_publication_hex'])
    expected = {phase: json.loads(data[phase]['character']['progression_json'])['native_values'] for phase in ('before', 'after')}
    elf = codec.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = codec.NativeSchemaReader(codec.ElfImageClient(elf, 0x10000))
    phases = []
    for phase, messages in [('before', [initial]), ('after', [row for row in publications if row['frame_order'] > initial['frame_order']])]:
        records, targets, references = [], [], []
        for message in messages:
            for parent in codec.parse_bap7b_payload(message, bytes.fromhex(message['payload_hex'])):
                for child in parent.children:
                    record = {'frame': message['frame_order'], 'parent_type': parent.parent_type,
                              'parent_key': f'{parent.parent_key:016x}', 'token': f'{child.token:08x}',
                              'key': f'{child.key:016x}', 'bytes': len(child.payload), 'sha256': sha(child.payload)}
                    records.append(record)
                    if not child.payload:
                        record['tombstone'] = True
                        continue
                    schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                    if schema is None:
                        schema = native.client.schema_handle_for_token(child.token)[0]
                    bits = codec.Reader(child.payload)
                    tree = native.read(bits, schema)
                    consumed, padding = bits.nbit, bits.remaining()
                    assert 0 <= padding < 8 and bits.u(padding) == 0
                    record.update(schema=f'{schema:08x}', consumed_bits=consumed, zero_padding_bits=padding)
                    if schema == 0x80801732 and record['key'] == data['acquired_key']:
                        target = {'frame': message['frame_order'], 'key': record['key'], 'raw_kind': tree[3]['value'],
                                  'root6': [value[0]['value'] - 0x80000000 for value in tree[6]['value']]}
                        assert target['raw_kind'] == 39104 and target['root6'] == [0] * 8
                        targets.append(target)
                    if schema != 0x80801714:
                        continue
                    if tree[12]['present']:
                        values = [value[0]['value'] - 0x80000000 for value in tree[12]['value']]
                        assert len(values) == 1024 and values == expected[phase]
                        record.update(all1024_equal_snapshot=True, source84=values[84])
                    if tree[3]['present']:
                        for slot, entry in enumerate(tree[3]['value'][1]['value']):
                            value = entry[0]['value']
                            if f"{value[1]['value']:016x}" == data['acquired_key']:
                                references.append({'frame': message['frame_order'], 'slot': slot,
                                                   'key': data['acquired_key'], 'raw_kind': value[0]['value']})
        assert any(record.get('all1024_equal_snapshot') for record in records)
        phases.append({'phase': phase, 'messages': [row['frame_order'] for row in messages],
                       'records': records, 'target_items': targets, 'target_references': references})
    before, after = phases
    assert not before['target_items'] and not before['target_references']
    assert after['target_items'] and after['target_references']
    before_items = {row['runtime_key_hex']: row for row in data['before']['items']}
    after_items = {row['runtime_key_hex']: row for row in data['after']['items']}
    assert not set(before_items) - set(after_items)
    assert set(after_items) - set(before_items) == {data['acquired_key']}
    assert data['before']['claims'] == data['after']['claims']
    assert data['before']['character']['level'] == data['after']['character']['level'] == 20
    assert data['before']['character']['light'] == data['after']['character']['light'] == 1
    diff = [{'slot': i, 'before': x, 'after': y}
            for i, (x, y) in enumerate(zip(expected['before'], expected['after'])) if x != y]
    assert diff == [{'slot': 84, 'before': 0, 'after': 100}]
    out = {'id': 'combat-acquisition031-patrol-native039', 'status': 'offline_current_full_caller_output_consumed',
           'producer': {'path': str(BASE / 'producer037.json'), 'sha256': sha((BASE / 'producer037.json').read_bytes())},
           'writer': {'path': str(BASE / 'writer037.jsonl'), 'sha256': sha((BASE / 'writer037.jsonl').read_bytes())},
           'ELF_sha256': sha(elf.read_bytes()), 'phases': phases,
           'records': sum(len(phase['records']) for phase in phases),
           'complete_bodies': sum(not row.get('tombstone') for phase in phases for row in phase['records']),
           'native_scalar_changes': diff, 'one_new_39104_key': data['acquired_key'],
           'no_old_item_removed': True, 'old_quest_claims_held': True, 'zero8_initial_counters': True,
           'level_and_Light_held': [20, 1], 'XP_progressions_held': data['before']['reward_progressions'] == data['after']['reward_progressions'],
           'identical_occurrence_retry_persisted_state_equal': data['retry_state_equal'],
           'limits': data['limits'] + ['CPU captured-input replay and synthetic readiness/ACK fixture; actual native enemy death, current admission and visible AgainstTheHive card remain required.']}
    path = BASE / 'patrol-native-proof039.json'
    assert not path.exists()
    path.write_text(json.dumps(out, indent=2) + '\n')
    print(json.dumps({'path': str(path), 'sha256': sha(path.read_bytes()), 'records': out['records'],
                      'bodies': out['complete_bodies'], 'native_scalar_changes': diff}))


if __name__ == '__main__':
    main()
