"""Decode complete native publications for the one ordinary level-40 claim."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import sqlite3


BASE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location('level_oracle', BASE / 'decode_native002.py')
ORACLE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ORACLE)
CID = 'pair-leader:generated-destination:titan-light8'
CHARACTER_KEY = 0x2000000021f35ec8
QUEST_KEY = '60000021f000c024'
BOUNTY_KEY = '60000021f000c025'
SUCCESSOR_KEY = '60000021f000c027'
OLD_ZAVALA_KEY = '60000019d757b340'
TARGETS = {QUEST_KEY, BOUNTY_KEY, SUCCESSOR_KEY, OLD_ZAVALA_KEY}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def metadata(row):
    return {key: row[key] for key in ('frame_order', 'context', 'direction', 'id', 'frame_ts')}


def decode(row, native):
    raw = bytes.fromhex(row['payload_hex'])
    result = {'message': metadata(row), 'bytes': len(raw), 'sha256': sha(raw),
              'records': [], 'target_items': [], 'selected_references': [],
              'progressions': [], 'native_values': None}
    for parent in ORACLE.parse_bap7b_payload(row, raw):
        for child in parent.children:
            key = f'{child.key:016x}'
            record = {'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                      'token': f'{child.token:08x}', 'key': key, 'bytes': len(child.payload),
                      'sha256': sha(child.payload)}
            result['records'].append(record)
            if not child.payload:
                record['tombstone'] = True
                continue
            schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
            if schema is None:
                schema = native.client.schema_handle_for_token(child.token)[0]
            bits = ORACLE.Reader(child.payload)
            tree = native.read(bits, schema)
            consumed, padding = bits.nbit, bits.remaining()
            assert 0 <= padding < 8 and bits.u(padding) == 0
            record.update({'schema': f'{schema:08x}', 'consumed_bits': consumed,
                           'zero_padding_bits': padding})
            if schema == 0x80801732 and key in TARGETS:
                result['target_items'].append({
                    'key': key, 'raw_kind': tree[3]['value'],
                    'root6': [entry[0]['value'] - 0x80000000 for entry in tree[6]['value']],
                })
            if schema != 0x80801714 or child.key != CHARACTER_KEY:
                continue
            if tree[3]['present']:
                for slot, entry in enumerate(tree[3]['value'][1]['value']):
                    value = entry[0]['value']
                    result['selected_references'].append({
                        'slot': slot, 'key': f"{value[1]['value']:016x}",
                        'raw_kind': value[0]['value'],
                    })
            if tree[8]['present']:
                entries = tree[8]['value'][1]['value']
                for slot in (3, 5):
                    entry = entries[slot][0]['value']
                    result['progressions'].append({
                        'source_slot': slot, 'values': [x['value'] - 0x80000000 for x in entry[:3]],
                        'raw_definition_index': entry[3]['value'],
                    })
            if tree[12]['present']:
                result['native_values'] = [x[0]['value'] - 0x80000000 for x in tree[12]['value']]
                assert len(result['native_values']) == 1024
    return result


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--db', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    rows = [json.loads(line) for line in args.trace.read_text().splitlines()]
    claims = [row for row in rows if row.get('id') == 10 and
              row.get('direction') == 'client_to_server' and
              bytes.fromhex(row['payload_hex'])[:2] == b'\x01\x92']
    assert len(claims) == 1
    request = claims[0]
    assert request['payload_hex'] == '0192b0000010f8006012cb7f4000000080'
    publication = next(row for row in rows if row.get('frame_order') == request['frame_order'] + 1)
    status = next(row for row in rows if row.get('frame_order') == request['frame_order'] + 2)
    assert publication['id'] == 0x7b and publication['direction'] == 'server_to_client'
    assert status['id'] == 0x0b and status['context'] == request['context']
    # Generated status: successful 200 result plus the original 0192 token,
    # generated sequence and empty remainder, rather than a bare status word.
    assert status['payload_hex'] == '00c801921800000000'
    initial = next(row for row in rows if row.get('id') == 0x7b and
                   row.get('direction') == 'server_to_client' and row['frame_order'] < request['frame_order'] and
                   any(child.key == int(QUEST_KEY, 16) for parent in ORACLE.parse_bap7b_payload(
                       row, bytes.fromhex(row['payload_hex'])) for child in parent.children))
    elf = ORACLE.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = ORACLE.NativeSchemaReader(ORACLE.ElfImageClient(elf, 0x10000))
    before, after = [decode(row, native) for row in (initial, publication)]
    initial_items = {item['key']: item for item in before['target_items']}
    assert initial_items[QUEST_KEY]['raw_kind'] == 0x977e and initial_items[QUEST_KEY]['root6'][0] == 0
    assert initial_items[BOUNTY_KEY]['raw_kind'] == 0x96fe and initial_items[BOUNTY_KEY]['root6'][0] == 30
    assert initial_items[OLD_ZAVALA_KEY]['raw_kind'] == 0x9774
    tombstones = {record['key'] for record in after['records'] if record.get('tombstone')}
    assert {QUEST_KEY, BOUNTY_KEY}.issubset(tombstones)
    successor = next(item for item in after['target_items'] if item['key'] == SUCCESSOR_KEY)
    assert successor['raw_kind'] == 0x977f
    refs = {row['key']: row for row in after['selected_references']}
    assert refs[SUCCESSOR_KEY]['raw_kind'] == 0x977f
    assert refs[OLD_ZAVALA_KEY]['raw_kind'] == 0x9774
    assert QUEST_KEY not in refs and BOUNTY_KEY not in refs
    assert [row['values'] for row in before['progressions']] == [[344750, 0, 0]] * 2
    assert [row['values'] for row in after['progressions']] == [[347250, 2500, 2500]] * 2
    db = sqlite3.connect('file:' + str(args.db) + '?mode=ro', uri=True)
    db.row_factory = sqlite3.Row
    assert db.execute('pragma integrity_check').fetchone()[0] == 'ok'
    assert not db.execute('pragma foreign_key_check').fetchall()
    character = dict(db.execute('select level,light,progression_json from characters where id=?', (CID,)).fetchone())
    assert [character['level'], character['light']] == [40, 269]
    committed_values = json.loads(character.pop('progression_json'))['native_values']
    assert after['native_values'] == committed_values
    assert after['native_values'][37] == 200 and before['native_values'][37] == 100
    final_items = [dict(row) for row in db.execute(
        'select runtime_key_hex,raw_bap_kind,public_hash,name,container from items where runtime_key_hex in (?,?,?,?)',
        (QUEST_KEY, BOUNTY_KEY, SUCCESSOR_KEY, OLD_ZAVALA_KEY))]
    assert {row['runtime_key_hex'] for row in final_items} == {SUCCESSOR_KEY, OLD_ZAVALA_KEY}
    receipt = json.loads(db.execute('select receipt_json from quest_reward_claims where character_id=? and step_hash=?',
                                    (CID, 124359893)).fetchone()[0])
    assert receipt['runtime_key_hex'] == QUEST_KEY and receipt['successor_key'] == SUCCESSOR_KEY
    assert receipt['retired_keys'] == [QUEST_KEY]
    assert receipt['completed_progress']['values'][0] == 1
    assert receipt['completed_progress']['definition']['objectives'][0]['hash'] == 140002297
    assert json.loads(receipt['completion_request'])['event_id'].startswith('quest-current-conditions/')
    final_refs = [dict(row) for row in db.execute(
        'select runtime_key_hex,raw_bap_kind,slot from selected_item_references where character_id=? and runtime_key_hex in (?,?)',
        (CID, SUCCESSOR_KEY, OLD_ZAVALA_KEY))]
    for row in final_refs:
        assert refs[row['runtime_key_hex']]['slot'] == row['slot']
        assert refs[row['runtime_key_hex']]['raw_kind'] == row['raw_bap_kind']
    db.close()
    result = {
        'id': 'character-level024-actual-native033',
        'status': 'one_real_authenticated_claim_complete_native_bodies_and_final_DB_match',
        'trace_sha256': sha(args.trace.read_bytes()), 'final_DB_sha256': sha(args.db.read_bytes()),
        'request': metadata(request) | {'payload_hex': request['payload_hex']},
        'success': metadata(status) | {'payload_hex': status['payload_hex']},
        'phases': {'before': before, 'after': after},
        'complete_records': len(before['records']) + len(after['records']),
        'nonempty_records': sum(not row.get('tombstone') for phase in (before, after) for row in phase['records']),
        'final_character': character, 'final_target_items': final_items, 'final_target_refs': final_refs,
        'exact_condition_receipt': receipt,
        'all1024_after_native_values_equal_final_DB': True,
        'preexisting_second_LegendTitan': {'key': OLD_ZAVALA_KEY, 'raw_kind': '9774',
                                         'distinct_new_key': SUCCESSOR_KEY, 'new_raw_kind': '977f',
                                         'old_item_preserved_not_confused_with_successor': True},
        'scope': 'Fixed authored character-level condition role, normal rank39-to40 XP reconciliation; no EventKind/Threshold intervention.',
    }
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'records': result['complete_records'], 'nonempty': result['nonempty_records'],
                      'sha256': sha(args.output.read_bytes()), 'new_key': SUCCESSOR_KEY}))


if __name__ == '__main__':
    main()
