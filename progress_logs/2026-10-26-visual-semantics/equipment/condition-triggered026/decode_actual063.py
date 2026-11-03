"""Reproduce both complete native publications of the single ordinary claim."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import sqlite3

BASE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location('condition_oracle', BASE / 'decode_native003.py')
ORACLE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ORACLE)
CODEC = ORACLE.CODEC
CID = 'titan-light8'
BOUNTY = '6001e90000000004'
STRIKER = '60000019d42416a9'
PATH = '6001e90000000005'


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def metadata(row):
    return {key: row[key] for key in ('conn_index', 'frame_order', 'context', 'direction', 'id', 'frame_ts')}


def snapshot(path):
    db = sqlite3.connect(path.resolve().as_uri() + '?mode=ro', uri=True)
    db.row_factory = sqlite3.Row
    assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
    assert not db.execute('PRAGMA foreign_key_check').fetchall()
    char = dict(db.execute('SELECT level,light,progression_json FROM characters WHERE id=?', (CID,)).fetchone())
    assert [char['level'], char['light']] == [20, 1]
    char['progression'] = json.loads(char.pop('progression_json'))
    talents = json.loads(db.execute('SELECT state_json FROM item_talent_state WHERE item_id=?', (STRIKER,)).fetchone()[0])
    items = [dict(row) for row in db.execute('SELECT runtime_key_hex,raw_bap_kind,public_hash,name,container FROM items WHERE character_id=?', (CID,))]
    acquired = [dict(row) for row in db.execute('SELECT * FROM quest_acquisitions WHERE character_id=?', (CID,))]
    claims = [dict(row) for row in db.execute('SELECT * FROM bounty_claims WHERE character_id=?', (CID,))]
    db.close()
    return dict(character=char, talents=talents, items=items, acquisitions=acquired, claims=claims)


def decode(row, native, expected):
    records, targets, refs, empty, item_keys = [], [], [], [], []
    raw = bytes.fromhex(row['payload_hex'])
    for parent in CODEC.parse_bap7b_payload(row, raw):
        for child in parent.children:
            key = f'{child.key:016x}'
            record = {'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                      'token': f'{child.token:08x}', 'key': key, 'bytes': len(child.payload),
                      'sha256': sha(child.payload)}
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
            if schema == 0x80801732:
                item_keys.append(key)
                if key in (BOUNTY, STRIKER, PATH):
                    target = {'key': key, 'raw_kind': tree[3]['value'],
                              'root6': [x[0]['value'] - 0x80000000 for x in tree[6]['value']]}
                    if key == STRIKER:
                        t = tree[4]['value']
                        target.update(XP=[x['value'] - 0x80000000 for x in t[0]['value'][:3]],
                                      progression=t[0]['value'][3]['value'] - 0x8000,
                                      grid=t[2]['value'] - 0x8000, node20=t[3]['value'][20][0]['value'])
                    targets.append(target)
            if schema == 0x80801714:
                if tree[12]['present']:
                    values = [x[0]['value'] - 0x80000000 for x in tree[12]['value']]
                    assert len(values) == 1024 and values == expected
                    record.update(all1024_equal_phase_DB=True, source48=values[48])
                if tree[3]['present']:
                    for slot, entry in enumerate(tree[3]['value'][1]['value']):
                        v = entry[0]['value']
                        key = f"{v[1]['value']:016x}"
                        if key in (BOUNTY, STRIKER, PATH):
                            refs.append({'slot': slot, 'key': key, 'raw_kind': v[0]['value']})
    return {'message': metadata(row), 'bytes': len(raw), 'sha256': sha(raw),
            'records': records, 'targets': targets, 'references': refs,
            'empty_record_keys': empty, 'item_keys': item_keys}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--before-db', type=Path, required=True)
    parser.add_argument('--final-db', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    rows = [json.loads(line) for line in args.trace.read_text().splitlines()]
    requests = [r for r in rows if r.get('direction') == 'client_to_server' and r.get('id') == 10 and r.get('payload_hex', '').startswith('0192')]
    assert len(requests) == 1
    req = requests[0]
    assert req['payload_hex'] == '0192b000f480000000024b7f4000000080'
    publication = next(r for r in rows if r.get('frame_order') == req['frame_order'] + 1)
    success = next(r for r in rows if r.get('frame_order') == req['frame_order'] + 2)
    assert publication['id'] == 123 and publication['direction'] == 'server_to_client'
    assert success['id'] == 11 and success['context'] == req['context'] and success['payload_hex'] == '00c801921800000000'
    initial = next(r for r in rows if r.get('direction') == 'server_to_client' and r.get('id') == 123 and r['frame_order'] < req['frame_order'] and
                   any(child.key == int(BOUNTY, 16) and child.payload for parent in CODEC.parse_bap7b_payload(r, bytes.fromhex(r['payload_hex'])) for child in parent.children))
    before_db, after_db = snapshot(args.before_db), snapshot(args.final_db)
    before_values = before_db['character']['progression']['native_values']
    after_values = after_db['character']['progression']['native_values']
    assert [before_values[48], after_values[48]] == [0, 100]
    elf = CODEC.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = CODEC.NativeSchemaReader(CODEC.ElfImageClient(elf, 0x10000))
    before = decode(initial, native, before_values)
    after = decode(publication, native, after_values)
    a, b = ({t['key']: t for t in phase['targets']} for phase in (before, after))
    assert PATH not in a and b[PATH]['raw_kind'] == 38849 and b[PATH]['root6'] == [0] * 8
    assert a[BOUNTY]['raw_kind'] == 0x96fe and a[BOUNTY]['root6'] == [30] + [0] * 7
    assert BOUNTY in after['empty_record_keys']
    assert a[STRIKER]['XP'] == [9999, 0, 0] and b[STRIKER]['XP'] == [12499, 2500, 2500]
    assert a[STRIKER]['grid'] == b[STRIKER]['grid'] == 132
    assert a[STRIKER]['progression'] == b[STRIKER]['progression'] == 109
    assert a[STRIKER]['node20'] == b[STRIKER]['node20'] == 0
    assert before_db['talents'] | {'xp': after_db['talents']['xp']} == after_db['talents']
    assert any(r['key'] == PATH and r['raw_kind'] == 38849 for r in after['references'])
    assert not before_db['acquisitions'] and len(after_db['acquisitions']) == 1
    receipt = json.loads(after_db['acquisitions'][0]['receipt_json'])
    assert receipt['policy_id'] == 'available-super-path-38849' and receipt['runtime_key_hex'] == PATH and receipt['raw_kind'] == 38849
    assert len(after_db['claims']) == len(before_db['claims']) + 1
    before_keys = {i['runtime_key_hex'] for i in before_db['items']}
    after_keys = {i['runtime_key_hex'] for i in after_db['items']}
    assert before_keys - after_keys == {BOUNTY} and after_keys - before_keys == {PATH}
    differences = [{'slot': i, 'before': x, 'after': y} for i, (x, y) in enumerate(zip(before_values, after_values)) if x != y]
    result = {'id': 'condition-triggered026-actual-native063',
              'status': 'one_actual0192_full_native_new_Path_and_final_DB',
              'trace_sha256': sha(args.trace.read_bytes()), 'before_DB_sha256': sha(args.before_db.read_bytes()),
              'final_DB_sha256': sha(args.final_db.read_bytes()), 'decoder_ELF_sha256': sha(elf.read_bytes()),
              'request': metadata(req) | {'payload_hex': req['payload_hex']},
              'success': metadata(success) | {'payload_hex': success['payload_hex']},
              'phases': {'before': before, 'after': after},
              'total_records': len(before['records']) + len(after['records']),
              'complete_nonempty_bodies': sum(not r.get('tombstone') for p in (before, after) for r in p['records']),
              'all1024_phase_values_equal_DB': True, 'native_value_companions': differences,
              'new_acquisition_receipt': receipt, 'talent_state_held_except_normal_XP': True,
              'new_claim_count': 1, 'level_light_held': [20, 1],
              'item_set_delta': {'retired': [BOUNTY], 'added': [PATH]},
              'scope': 'Fixed ConditionTriggered=true preservation-server acquisition role. Synthetic initial XP/completed bounty; normal XP and reputation companions retained. No isolated Boolean/threshold/earnedcombat, talent purchase, Super use or sibling policy claim.'}
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'records': result['total_records'], 'bodies': result['complete_nonempty_bodies'],
                      'native_values': differences, 'sha256': sha(args.output.read_bytes())}))


if __name__ == '__main__':
    main()
