"""Reproduce the complete native result of the single actual Cryptarch action."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import sqlite3


BASE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location('vendor_codec', BASE / 'decode_native003.py')
ORACLE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ORACLE)
CODEC = ORACLE.CODEC
KEY = '60000021f000c125'
CID = 'pair-leader:generated-destination:titan-light8'


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def metadata(row):
    return {key: row[key] for key in ('conn_index', 'frame_order', 'context', 'direction', 'id', 'frame_ts')}


def decode(row, native, expected_values):
    records, items, target, refs = [], {}, None, []
    raw = bytes.fromhex(row['payload_hex'])
    for parent in CODEC.parse_bap7b_payload(row, raw):
        for child in parent.children:
            assert child.payload, 'partial visit must not retire an item'
            key = f'{child.key:016x}'
            schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
            if schema is None:
                schema = native.client.schema_handle_for_token(child.token)[0]
            bits = CODEC.Reader(child.payload)
            tree = native.read(bits, schema)
            consumed, padding = bits.nbit, bits.remaining()
            assert 0 <= padding < 8 and bits.u(padding) == 0
            record = {'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                      'token': f'{child.token:08x}', 'key': key, 'bytes': len(child.payload),
                      'sha256': sha(child.payload), 'schema': f'{schema:08x}',
                      'consumed_bits': consumed, 'zero_padding_bits': padding}
            records.append(record)
            if schema == 0x80801732:
                items[key] = child.payload
                if key == KEY:
                    target = tree
            if schema == 0x80801714:
                if tree[12]['present']:
                    values = [entry[0]['value'] - 0x80000000 for entry in tree[12]['value']]
                    assert len(values) == 1024 and values == expected_values
                    record['all1024_scalars_equal_final_DB'] = True
                if tree[3]['present']:
                    for slot, entry in enumerate(tree[3]['value'][1]['value']):
                        value = entry[0]['value']
                        if value[1]['value'] == int(KEY, 16):
                            refs.append({'slot': slot, 'key': KEY, 'raw_kind': value[0]['value']})
    assert target is not None and target[3]['value'] == 0x98c8
    counters = [entry[0]['value'] - 0x80000000 for entry in target[6]['value']]
    summary = {'message': metadata(row), 'bytes': len(raw), 'sha256': sha(raw),
               'records': records, 'target_root6': counters, 'target_references': refs}
    return summary, target, items


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--db', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    rows = [json.loads(line) for line in args.trace.read_text().splitlines()]
    requests = [row for row in rows if row.get('direction') == 'client_to_server' and
                row.get('id') == 10 and row.get('payload_hex', '').startswith('0388')]
    assert len(requests) == 1
    request = requests[0]
    assert request['payload_hex'] == '0388a5800080007fffffff00'
    publication = next(row for row in rows if row.get('frame_order') == request['frame_order'] + 1)
    success = next(row for row in rows if row.get('frame_order') == request['frame_order'] + 2)
    assert publication['id'] == 123 and publication['direction'] == 'server_to_client'
    assert success['id'] == 11 and success['context'] == request['context']
    assert success['payload_hex'] == '00c803881800000000'
    initial = next(row for row in rows if row.get('id') == 123 and row['frame_order'] < request['frame_order'] and
                   any(child.key == int(KEY, 16) for parent in CODEC.parse_bap7b_payload(
                       row, bytes.fromhex(row['payload_hex'])) for child in parent.children))
    db = sqlite3.connect('file:' + str(args.db) + '?mode=ro', uri=True)
    db.row_factory = sqlite3.Row
    assert db.execute('pragma integrity_check').fetchone()[0] == 'ok'
    assert not db.execute('pragma foreign_key_check').fetchall()
    character = dict(db.execute('select level,light,progression_json from characters where id=?', (CID,)).fetchone())
    assert [character['level'], character['light']] == [40, 269]
    values = json.loads(character.pop('progression_json'))['native_values']
    assert len(values) == 1024 and values[85] == 100
    elf = CODEC.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = CODEC.NativeSchemaReader(CODEC.ElfImageClient(elf, 0x10000))
    before, left, before_items = decode(initial, native, values)
    after, right, after_items = decode(publication, native, values)
    assert before['target_root6'] == [0] * 8
    assert after['target_root6'] == [0, 1, 0, 0, 0, 0, 0, 0]
    assert left[:6] + left[7:] == right[:6] + right[7:]
    assert set(before_items) == set(after_items)
    assert [key for key in before_items if before_items[key] != after_items[key]] == [KEY]
    a, b = before_items[KEY], after_items[KEY]
    assert len(a) == len(b)
    differing_bits = [i * 8 + bit for i, (x, y) in enumerate(zip(a, b))
                      for bit in range(8) if (x ^ y) & (1 << (7 - bit))]
    assert differing_bits == [1045]
    assert before['target_references'] == after['target_references']
    progress = dict(db.execute('select * from quest_progress where runtime_key_hex=?', (KEY,)).fetchone())
    assert json.loads(progress['values_json']) == after['target_root6']
    definition = json.loads(progress['definition_json'])
    assert definition['objectives'][1]['hash'] == 2710688367
    item = dict(db.execute('select runtime_key_hex,raw_bap_kind,public_hash,name from items where runtime_key_hex=?', (KEY,)).fetchone())
    assert item['raw_bap_kind'] == 39112 and item['public_hash'] == 3276383360
    fact_rows = [dict(row) for row in db.execute('select * from quest_fact_receipts where character_id=?', (CID,))]
    visits = [row for row in fact_rows if json.loads(row['request_json']).get('kind') == 'vendor-visited']
    assert len(visits) == 1
    fact = json.loads(visits[0]['request_json'])
    assert fact['vendor_index'] == 37 and fact.get('event', 0) == 0 and fact.get('action', 0) == 0 and fact['sale'] == -1
    assert not db.execute('select 1 from quest_reward_claims where runtime_key_hex=?', (KEY,)).fetchall()
    db.close()
    result = {'id': 'vendor-visit025-actual-native049',
              'status': 'one_authenticated_native0388_complete_publication_and_final_DB',
              'trace_sha256': sha(args.trace.read_bytes()), 'final_DB_sha256': sha(args.db.read_bytes()),
              'request': metadata(request) | {'payload_hex': request['payload_hex']},
              'success': metadata(success) | {'payload_hex': success['payload_hex']},
              'phases': {'before': before, 'after': after},
              'complete_nonempty_records': len(before['records']) + len(after['records']),
              'sole_changed_item': KEY, 'item_body_differing_bits': differing_bits,
              'other_item_bodies_exactly_held': len(before_items) - 1,
              'target_tree_held_except_root6': True, 'target_ref_held': True,
              'all1024_initial_scalars_equal_final_DB': True, 'source85_stage_held': 100,
              'final_character': character, 'final_item': item, 'final_progress': progress,
              'actual_vendor_fact': visits[0], 'zero_target_reward_claims': True,
              'scope': 'Fixed vendor-visited name and exact MasterIves37/0/0/-1 action, not opening/proximity or independently varied string/binding.'}
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'records': result['complete_nonempty_records'], 'item_body_bits': differing_bits,
                      'sha256': sha(args.output.read_bytes())}))


if __name__ == '__main__':
    main()
