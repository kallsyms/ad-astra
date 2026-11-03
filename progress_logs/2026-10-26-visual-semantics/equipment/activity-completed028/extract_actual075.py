#!/usr/bin/env python3
"""Extract non-auth wire records and closed SQLite facts for the 028 trial."""
import hashlib
import json
from pathlib import Path
import sqlite3


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/activity-completed028')
CHARACTER = 'generated-destination:titan-light8'
ORIGINAL = 'eye-of-a-gate-lord-028ecf862e30f91ada3cde08978ce14b'


def sha(data):
    return hashlib.sha256(data).hexdigest()


def digest(rows):
    return sha(json.dumps(rows, sort_keys=True, separators=(',', ':')).encode())


def rows(db, sql, args=()):
    return [dict(row) for row in db.execute(sql, args)]


def table(db, name):
    result = rows(db, 'SELECT * FROM "' + name + '"')
    return sorted(result, key=lambda row: json.dumps(row, sort_keys=True))


def snapshot(path):
    with sqlite3.connect('file:' + str(path) + '?mode=ro', uri=True) as db:
        db.row_factory = sqlite3.Row
        assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert db.execute('PRAGMA foreign_key_check').fetchall() == []
        character = rows(db, 'SELECT * FROM characters WHERE id=?', (CHARACTER,))[0]
        instances = rows(db, 'SELECT * FROM game_instances WHERE id=? OR id LIKE ?',
                         (ORIGINAL, 'key-awaits-%'))
        protected = {}
        for name in ('game_events', 'game_event_receipts', 'activity_awards',
                     'activity_pending_rewards', 'activity_pending_stack_awards'):
            selected = rows(db, 'SELECT * FROM ' + name + ' WHERE instance_id=?', (ORIGINAL,))
            protected[name] = {'count': len(selected), 'sha256': digest(selected)}
        tables = [row[0] for row in db.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")]
        return {
            'path': str(path), 'bytes': path.stat().st_size, 'sha256': sha(path.read_bytes()),
            'integrity': 'ok', 'foreign_keys': [], 'character': character,
            'items': rows(db, 'SELECT * FROM items WHERE character_id=? ORDER BY runtime_key_hex', (CHARACTER,)),
            'progress': rows(db, 'SELECT * FROM quest_progress WHERE character_id=? ORDER BY runtime_key_hex', (CHARACTER,)),
            'references': rows(db, 'SELECT * FROM selected_item_references WHERE character_id=?', (CHARACTER,)),
            'claims': rows(db, 'SELECT * FROM quest_reward_claims WHERE character_id=? ORDER BY step_hash', (CHARACTER,)),
            'native_results': rows(db, 'SELECT * FROM native_activity_results WHERE instance_id LIKE ?', ('key-awaits-%',)),
            'new_events': rows(db, 'SELECT * FROM game_events WHERE instance_id LIKE ? ORDER BY instance_id,revision', ('key-awaits-%',)),
            'instances': instances, 'protected_original190': protected,
            'reward_progressions_sha256': digest(table(db, 'reward_progressions')),
            'table_digests': {name: digest(table(db, name)) for name in tables},
        }


def main():
    out = ROOT / 'actual075'
    out.mkdir(exist_ok=False)
    trace = ROOT / 'evidence/server/traces038/decrypted_bap.jsonl'
    trace_rows = [json.loads(line) for line in trace.read_text().splitlines()]
    publications, lifecycle = [], []
    for row in trace_rows:
        msg = row.get('id')
        if msg == 123 and row.get('direction') == 'server_to_client':
            publications.append(row)
        if msg in (42, 43):
            lifecycle.append(row)
        if msg in (8, 9):
            body = bytes.fromhex(row['payload_hex'])
            if len(body) >= 17 and int.from_bytes(body[9:13], 'big') in (5, 6, 0x12, 0x15):
                lifecycle.append(row)
    for name, selected in [('actual-records075.jsonl', publications), ('actual-lifecycle075.jsonl', lifecycle)]:
        (out / name).write_text(''.join(json.dumps(row, sort_keys=True) + '\n' for row in selected))
    before = snapshot(ROOT / 'server/prepared190-current004.sqlite')
    after = snapshot(ROOT / 'server/final-closed073.sqlite')
    assert before['sha256'] == '5b86ea715712fbae2ae19024a79d5bc75763e34c599b73e3b962eff295c56a12'
    assert after['sha256'] == 'de7778b4f6f3501771f6086b85dd78c0eb16ddb57875bf97143c23f010f5457c'
    for phase in (before, after):
        old = next(row for row in phase['instances'] if row['id'] == ORIGINAL)
        assert old['revision'] == 7124
        assert sha(old['state_json'].encode()) == 'ffdf7777fcfc0649c91e2e65d6b5894fd8094e983f0e7d608e82e254e9b84c4c'
    assert before['protected_original190'] == after['protected_original190']
    assert before['reward_progressions_sha256'] == after['reward_progressions_sha256']
    a = json.loads(before['character']['progression_json'])
    b = json.loads(after['character']['progression_json'])
    changes = [{'slot': i, 'before': x, 'after': y}
               for i, (x, y) in enumerate(zip(a['native_values'], b['native_values'])) if x != y]
    assert len(a['native_values']) == len(b['native_values']) == 1024
    assert changes == [{'slot': 36, 'before': 100, 'after': 200},
                       {'slot': 48, 'before': 0, 'after': 100},
                       {'slot': 86, 'before': 600, 'after': 700}]
    initial_path = ROOT / 'initial-DB027.json'
    initial = json.loads(initial_path.read_text())
    initial_changes = [{'slot': i, 'before': x, 'after': y}
                       for i, (x, y) in enumerate(zip(initial['character']['native_values'], b['native_values']))
                       if x != y]
    assert initial_changes == [{'slot': 86, 'before': 600, 'after': 700}]
    result = {
        'id': 'activity-completed028-actual-DB075', 'before': before, 'after': after,
        'prepared_to_final_native_scalar_changes': changes,
        'observed_initial027_to_final_native_scalar_changes': initial_changes,
        'initial027': {'path': str(initial_path), 'sha256': sha(initial_path.read_bytes())},
        'baseline_scope': 'Prepared DB precedes normal initial companion quest reconciliation. Actual initial selected publication must independently match initial027; only then is the sole observed scalar86 transition established.',
        'other_progression_changes': {key: {'before': a.get(key), 'after': b.get(key)}
                                      for key in sorted(set(a) | set(b))
                                      if key != 'native_values' and a.get(key) != b.get(key)},
        'changed_tables': [key for key in before['table_digests']
                           if before['table_digests'][key] != after['table_digests'][key]],
        'raw_trace': {'path': str(trace), 'bytes': trace.stat().st_size, 'sha256': sha(trace.read_bytes())},
        'wire_files': [{'path': str(p), 'bytes': p.stat().st_size, 'sha256': sha(p.read_bytes())}
                       for p in sorted(out.glob('*.jsonl'))],
        'authentication_records_exported': False,
    }
    path = out / 'actual-DB075.json'
    path.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'path': str(path), 'sha256': sha(path.read_bytes()),
                      'publications': len(publications), 'lifecycle': len(lifecycle),
                      'native_scalar_changes': changes,
                      'other_progression_changes': result['other_progression_changes'],
                      'changed_tables': result['changed_tables']}))


if __name__ == '__main__':
    main()
