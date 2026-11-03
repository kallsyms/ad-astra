#!/usr/bin/env python3
"""Join the original personal kill, durable decision and complete publications."""
import copy
from contextlib import closing
import hashlib
import importlib.util
import json
from pathlib import Path
import sqlite3
import sys


BASE = Path(__file__).resolve().parent
REPO = BASE.parents[3]
INPUT = REPO / '.d1/runlogs/combat031-patrol041'
sys.path.insert(0, str(REPO / 'tools'))
from analyze_collection_trial import incident
from audit_combat_checkpoint import read_complete, combat_identity

spec = importlib.util.spec_from_file_location('combat031_codec', BASE.parent / 'character-level024/decode_native002.py')
codec = importlib.util.module_from_spec(spec)
spec.loader.exec_module(codec)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def overlay(previous, delta):
    """Merge decoded presence records; fixed arrays retain absent entries."""
    if isinstance(delta, list) and isinstance(previous, list):
        assert len(previous) == len(delta)
        return [overlay(a, b) for a, b in zip(previous, delta)]
    if isinstance(delta, dict) and 'present' in delta:
        assert previous['offset'] == delta['offset']
        if not delta['present']:
            return copy.deepcopy(previous)
        value = overlay(previous['value'], delta['value']) if previous['present'] else copy.deepcopy(delta['value'])
        return dict(delta, value=value)
    return copy.deepcopy(delta)


def reference_rows(tree):
    result = []
    for slot, row in enumerate(tree[3]['value'][1]['value']):
        values = row[0]['value']
        result.append({'slot': slot, 'kind': values[0]['value'],
                       'key': f"{values[1]['value']:016x}",
                       'metadata': [entry['value'] for entry in values[2:]]})
    return result


def analyze():
    trace = INPUT / 'actual-closed104.jsonl'
    before_path, after_path = INPUT / 'prekill096.json', INPUT / 'acquired099.json'
    before, after = json.loads(before_path.read_text()), json.loads(after_path.read_text())
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    facts = [row for row in after['facts'] if row not in before['facts']]
    assert len(facts) == 2
    requests = [json.loads(row['request_json']) for row in facts]
    assert requests[0] == requests[1]
    request = requests[0]
    assert request['destination'] == 'cosmodrome' and request['combatant_hash'] == 0x7f0881b5
    assert request['source_character'] == 0x200000000ef35ec8
    assert request['source_serial'] == 1693363781
    source = [row for row in rows if row.get('id') == 8 and row.get('direction') == 'client_to_server'
              and sha(bytes.fromhex(row['payload_hex'])[21:]) == request['payload_sha256']]
    assert len(source) == 1
    source = source[0]
    raw_request = bytes.fromhex(source['payload_hex'])
    assert source['frame_order'] == 5183 and source['conn_index'] == 5
    assert int.from_bytes(raw_request[9:13], 'big') == 0x12
    event = incident(raw_request[21:])
    assert 1484 in event['events'] and 1893 in event['events'] and 1662 not in event['events']
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = codec.NativeSchemaReader(codec.ElfImageClient(elf, 0x10000))
    payload = bytes.fromhex(event['payload_hex'])
    fields, incident_bits = read_complete(native, payload, 0x80803021)
    identity = combat_identity(fields)
    assert identity['subject'] == '200000000ef35ec8'
    assert identity['actors'][0]['player_key'] == identity['subject']
    assert identity['actors'][1]['unknown04'] == '7f0881b5'
    assert identity['actors'][1]['player_key'] == '0000000000000000'
    try:
        read_complete(native, payload, 0x80803023)
    except (ValueError, IndexError) as error:
        alternate = str(error)
    else:
        raise AssertionError('unexpected second compatible combat schema')
    old_items = {row['runtime_key_hex']: row for row in before['items']}
    new_items = {row['runtime_key_hex']: row for row in after['items']}
    target = '6001e90000000004'
    assert len(old_items) == 43 and set(new_items) - set(old_items) == {target}
    assert all(new_items[key] == value for key, value in old_items.items())
    assert before['claims'] == after['claims'] and len(before['claims']) == 4
    acquisitions = [row for row in after['acquisitions'] if row not in before['acquisitions']]
    assert len(acquisitions) == 1 and acquisitions[0]['policy_id'] == 'cosmodrome-hive-personal-kill'
    acquisition = json.loads(acquisitions[0]['receipt_json'])
    assert acquisition['runtime_key_hex'] == target and acquisition['raw_kind'] == 39104
    progress = next(row for row in after['progress'] if row['runtime_key_hex'] == target)
    assert json.loads(progress['values_json']) == [0] * 8 and progress['revision'] == 1
    expected = {name: json.loads(value['character']['progression_json'])['native_values']
                for name, value in [('before', before), ('after', after)]}
    scalar_changes = [{'source_slot': i, 'before': a, 'after': b}
                      for i, (a, b) in enumerate(zip(expected['before'], expected['after'])) if a != b]
    assert scalar_changes == [{'source_slot': 84, 'before': 0, 'after': 100}]
    selected_before = account_before = None
    selected_after = account_after = None
    baseline_bodies, baseline_items = {}, {}
    records, target_records, striker_companions = [], [], []
    selected_frames = (11, 33, 5185, 5186)
    for frame in selected_frames:
        row = next(row for row in rows if row.get('frame_order') == frame)
        assert row['direction'] == 'server_to_client' and row['conn_index'] == 0 and row['id'] == 123
        for parent in codec.parse_bap7b_payload(row, bytes.fromhex(row['payload_hex'])):
            for ordinal, child in enumerate(parent.children):
                assert child.payload
                schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732,
                          0xb5df2907: 0x808018c7}.get(child.token)
                if schema is None:
                    schema = native.client.schema_handle_for_token(child.token)[0]
                bits = codec.Reader(child.payload)
                tree = native.read(bits, schema)
                consumed, padding = bits.nbit, bits.remaining()
                assert 0 <= padding < 8 and bits.u(padding) == 0
                record = {'frame': frame, 'ordinal_in_parent': ordinal,
                          'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                          'token': f'{child.token:08x}', 'key': f'{child.key:016x}',
                          'schema': f'{schema:08x}', 'bytes': len(child.payload),
                          'sha256': sha(child.payload), 'consumed_bits': consumed,
                          'zero_padding_bits': padding}
                records.append(record)
                if schema == 0x80801732:
                    key = f'{child.key:016x}'
                    if frame == 33:
                        baseline_bodies[key] = child.payload
                        baseline_items[key] = copy.deepcopy(tree)
                    elif frame > 5183 and key != target:
                        if key == '60000019d42416a9':
                            original = baseline_items[key]
                            assert tree[3]['value'] == 33478
                            old_xp = original[4]['value'][0]['value']
                            new_xp = tree[4]['value'][0]['value']
                            assert [x['value'] - 0x80000000 for x in old_xp[:3]] == [5000, 0, 0]
                            assert [x['value'] - 0x80000000 for x in new_xp[:3]] == [5015, 15, 15]
                            assert old_xp[3] == new_xp[3]
                            normalized = copy.deepcopy(tree)
                            normalized[4]['value'][0] = original[4]['value'][0]
                            assert normalized == original
                            striker_companions.append({'frame': frame, 'key': key,
                                                       'path': '80801732.root4.field0',
                                                       'values_before': [5000, 0, 0],
                                                       'values_after': [5015, 15, 15],
                                                       'definition_index_held': old_xp[3]['value'] - 0x8000})
                        else:
                            assert child.payload == baseline_bodies[key]
                            record['old_item_body_byte_equal'] = True
                    elif key == target:
                        counters = [entry[0]['value'] - 0x80000000 for entry in tree[6]['value']]
                        assert tree[3]['value'] == 39104 and counters == [0] * 8
                        target_records.append(dict(record, raw_kind=39104, root6=counters))
                elif schema == 0x80801714:
                    assert child.key == 0x200000000ef35ec8
                    if frame == 33:
                        selected_before = copy.deepcopy(tree)
                        selected_after = copy.deepcopy(tree)
                    else:
                        selected_after = overlay(selected_after, tree)
                    if tree[12]['present']:
                        values = [entry[0]['value'] - 0x80000000 for entry in tree[12]['value']]
                        assert values == expected['before' if frame == 33 else 'after'] and len(values) == 1024
                        record['all1024_match_committed_snapshot'] = True
                elif schema == 0x808018c7:
                    if frame == 11:
                        account_before = copy.deepcopy(tree)
                        account_after = copy.deepcopy(tree)
                    else:
                        account_after = overlay(account_after, tree)
                        if frame == 33:
                            account_before = copy.deepcopy(account_after)
    assert len(records) == 153 and len(target_records) == 2 and len(striker_companions) == 2
    assert len(baseline_bodies) == 43
    assert [i for i, (a, b) in enumerate(zip(selected_before, selected_after)) if a != b] == [3, 8, 12]
    assert account_before == account_after
    references_before, references_after = reference_rows(selected_before), reference_rows(selected_after)
    reference_changes = [{'before': a, 'after': b} for a, b in zip(references_before, references_after) if a != b]
    assert len(reference_changes) == 1 and reference_changes[0]['after']['key'] == target
    assert reference_changes[0]['after']['kind'] == 39104
    xp_changes = []
    before_xp, after_xp = selected_before[8]['value'][1]['value'], selected_after[8]['value'][1]['value']
    for slot, (a, b) in enumerate(zip(before_xp, after_xp)):
        if a == b:
            continue
        old, new = a[0]['value'], b[0]['value']
        assert old[3] == new[3]
        xp_changes.append({'slot': slot, 'before': [x['value'] - 0x80000000 for x in old[:3]],
                           'after': [x['value'] - 0x80000000 for x in new[:3]],
                           'definition_index_held': old[3]['value'] - 0x8000})
    assert [x['slot'] for x in xp_changes] == [3, 5]
    assert all(x['before'] == [148000, 0, 0] and x['after'] == [148015, 15, 15] for x in xp_changes)
    final_path = INPUT / 'final-closed103.sqlite'
    with closing(sqlite3.connect(final_path.as_uri() + '?mode=ro', uri=True)) as db:
        assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert db.execute('PRAGMA foreign_key_check').fetchall() == []
        level, light, raw = db.execute('SELECT level,light,progression_json FROM characters WHERE id=?', ('titan-light8',)).fetchone()
        assert (level, light) == (20, 1) and json.loads(raw)['native_values'] == expected['after']
        assert db.execute('SELECT COUNT(*) FROM quest_reward_claims WHERE character_id=?', ('titan-light8',)).fetchone()[0] == 4
    snapshot = json.loads(after['game_instances'][0]['state_json'])
    return {'id': 'combat031-actual-native105',
            'inputs': [{'path': str(path.relative_to(REPO)), 'bytes': path.stat().st_size, 'sha256': sha(path.read_bytes())}
                       for path in (trace, before_path, after_path, final_path)],
            'ELF_sha256': sha(elf.read_bytes()),
            'actual_personal_incident': {'frame': 5183, 'connection': 5, 'selected_request_kind': '0012',
                                         'events': event['events'], 'body_sha256': request['payload_sha256'],
                                         'schema': '80803021', 'consumed_bits': incident_bits,
                                         'zero_padding_bits': len(payload) * 8 - incident_bits,
                                         'identity': identity, 'alternate80803023_refusal': alternate},
            'committed_source': request, 'idempotency_alias_rows': 2, 'unique_native_occurrences': 1,
            'acquisition': acquisition, 'actual_main_publications': [5185, 5186],
            'records': records, 'complete_bodies': len(records), 'target_bodies': target_records,
            'old42_item_bodies_byte_equal_in_both_publications': True,
            'ordinary_Striker_XP_companions': striker_companions,
            'all_account_fields_republished_by_kill_held': True,
            'selected_changed_root_fields': [3, 8, 12],
            'selected_reference_changes': reference_changes, 'XP_changes': xp_changes,
            'native_scalar_changes': scalar_changes, 'all_other1023_scalars_held': True,
            'all_old43_DB_items_4_claims_held': True, 'target_initial_zero8': True,
            'final_all1024_equal_actual_wire_and_postkill_snapshot': True,
            'final_level_Light': [20, 1],
            'mission_snapshot_phase': snapshot['state']['phase'],
            'limits': ['Fixed actual CombatBindings input-role observation; no isolated binding mutation or general predicate causality.',
                       'Initial source43-only synthetic access and typed level20 XP preparation are disclosed separately.',
                       '153 complete bodies include cold account11/selected33 and both compacted kill publications5185/5186. Repeated same-key children merge in wire order.',
                       'Two durable idempotency aliases refer to one exact personal kill, not two kills.',
                       'Snapshot remains deploy_ghost: no Ghost/encounter phase, quest completion, claim, activity award or mission-pass claim.',
                       'One failed Patrol navigation/death, ordinary respawn, guarded travel and finite20x player assistance are separate from the successful DarkWithin kill.']}


def main():
    result = analyze()
    raw = (json.dumps(result, indent=2) + '\n').encode()
    path = BASE / 'actual-native-proof105.json'
    if '--no-write' not in sys.argv:
        assert not path.exists()
        path.write_bytes(raw)
    print(json.dumps({'path': str(path), 'sha256': sha(raw), 'complete_bodies': result['complete_bodies'],
                      'source_frame': result['actual_personal_incident']['frame'],
                      'native_scalar_changes': result['native_scalar_changes']}))


if __name__ == '__main__':
    main()
