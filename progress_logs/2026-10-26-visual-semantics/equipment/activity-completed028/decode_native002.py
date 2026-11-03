"""Independently consume both complete selected/inventory publications."""
import hashlib
import importlib.util
import json
from pathlib import Path

BASE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location('condition_codec', BASE.parent / 'condition-triggered026/decode_native003.py')
ORACLE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ORACLE)
CODEC = ORACLE.CODEC


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    data = json.loads((BASE / 'producer001.json').read_text())
    rows = [json.loads(line) for line in (BASE / 'writer001.jsonl').read_text().splitlines()]
    pubs = [row for row in rows if row.get('direction') == 'server_to_client' and row.get('id') == 123]
    initial = next(row for row in pubs if row['payload_hex'] == data['initial_publication_hex'])
    final = pubs[-1]
    assert final['frame_order'] > initial['frame_order']
    assert data['before'] == data['after_failed_write']
    elf = CODEC.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = CODEC.NativeSchemaReader(CODEC.ElfImageClient(elf, 0x10000))
    phases = []
    for phase, row in [('before', initial), ('after', final)]:
        expected = json.loads(data[phase]['character']['progression_json'])['native_values']
        records, targets, refs, empty = [], [], [], []
        for parent in CODEC.parse_bap7b_payload(row, bytes.fromhex(row['payload_hex'])):
            for child in parent.children:
                key = f'{child.key:016x}'
                record = {'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                          'token': f'{child.token:08x}', 'key': key, 'bytes': len(child.payload), 'sha256': sha(child.payload)}
                records.append(record)
                if not child.payload:
                    record['tombstone'] = True
                    empty.append(key)
                    continue
                schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                if schema is None:
                    schema = native.client.schema_handle_for_token(child.token)[0]
                bits = CODEC.Reader(child.payload)
                tree = native.read(bits, schema)
                consumed, padding = bits.nbit, bits.remaining()
                assert 0 <= padding < 8 and bits.u(padding) == 0
                record.update(schema=f'{schema:08x}', consumed_bits=consumed, zero_padding_bits=padding)
                if schema == 0x80801732 and key in (data['quest_key'], data['successor_key']):
                    targets.append({'key': key, 'raw_kind': tree[3]['value'],
                                    'root6': [entry[0]['value'] - 0x80000000 for entry in tree[6]['value']]})
                if schema == 0x80801714:
                    if tree[12]['present']:
                        values = [entry[0]['value'] - 0x80000000 for entry in tree[12]['value']]
                        assert len(values) == 1024 and values == expected
                        record.update(all1024_equal_snapshot=True, source86=values[86])
                    if tree[3]['present']:
                        for slot, entry in enumerate(tree[3]['value'][1]['value']):
                            value = entry[0]['value']
                            key = f"{value[1]['value']:016x}"
                            if key in (data['quest_key'], data['successor_key']):
                                refs.append({'slot': slot, 'key': key, 'raw_kind': value[0]['value']})
        phases.append({'phase': phase, 'frame_order': row['frame_order'], 'payload_sha256': sha(bytes.fromhex(row['payload_hex'])),
                       'records': records, 'target_items': targets, 'references': refs, 'tombstones': empty})
    before, after = phases
    assert before['target_items'] == [{'key': data['quest_key'], 'raw_kind': 39137, 'root6': [0] * 8}]
    assert after['target_items'] == [{'key': data['successor_key'], 'raw_kind': 39138, 'root6': [0] * 8}]
    assert data['quest_key'] in after['tombstones']
    assert any(r['key'] == data['successor_key'] and r['raw_kind'] == 39138 for r in after['references'])
    assert any(r.get('source86') == 600 for r in before['records'])
    assert any(r.get('source86') == 700 for r in after['records'])
    a = json.loads(data['before']['character']['progression_json'])['native_values']
    b = json.loads(data['after']['character']['progression_json'])['native_values']
    diff = [{'slot': i, 'before': x, 'after': y} for i, (x, y) in enumerate(zip(a, b)) if x != y]
    result = {'id': 'activity-completed028-native002', 'status': 'offline_full_native_original39137_to39138_pass',
              'producer_sha256': sha((BASE / 'producer001.json').read_bytes()),
              'writer_sha256': sha((BASE / 'writer001.jsonl').read_bytes()), 'decoder_ELF_sha256': sha(elf.read_bytes()),
              'phases': phases, 'total_records': sum(len(p['records']) for p in phases),
              'complete_nonempty_bodies': sum(not r.get('tombstone') for p in phases for r in p['records']),
              'failed_write_owned_state_byte_equal': True, 'frozen_retry_byte_equal': data['frozen_retry_byte_equal'],
              'native_scalar_changes': diff, 'fixed_binding': data['source_binding'],
              'quest_key': data['quest_key'], 'successor_key': data['successor_key'],
              'limits': data['limits'] + ['Harness character1/Light0 is distinct from future retained190 donor; no whole fixture equivalence.',
                                        'Film retired with game completed=false; this is typed native cinematic result, not a gameplay completion or XP award.']}
    out = BASE / 'native-proof002.json'
    assert not out.exists()
    out.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'records': result['total_records'], 'bodies': result['complete_nonempty_bodies'], 'native_scalar_changes': diff, 'sha256': sha(out.read_bytes())}))


if __name__ == '__main__':
    main()
