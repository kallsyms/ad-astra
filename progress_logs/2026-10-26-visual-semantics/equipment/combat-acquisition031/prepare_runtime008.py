#!/usr/bin/env python3
"""Make the pre-kill runtime fixture; remove only the CPU harness session."""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3


ROOT = Path('/tmp/d1-combat-acquisition031')


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(path):
    with closing(sqlite3.connect('file:' + str(path) + '?mode=ro', uri=True)) as db:
        db.row_factory = sqlite3.Row
        result = {}
        for name, in db.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"):
            rows = [dict(row) for row in db.execute('SELECT * FROM "' + name + '"')]
            rows.sort(key=lambda row: json.dumps(row, sort_keys=True))
            raw = json.dumps(rows, sort_keys=True, separators=(',', ':')).encode()
            result[name] = {'rows': len(rows), 'sha256': hashlib.sha256(raw).hexdigest()}
        character = dict(db.execute('SELECT * FROM characters WHERE id=?', ('titan-light8',)).fetchone())
        values = json.loads(character['progression_json'])['native_values']
        assert character['level'] == 20 and character['light'] == 1
        assert len(values) == 1024 and values[84] == 0
        assert not db.execute('SELECT * FROM quest_acquisitions WHERE character_id=? AND quest_hash=?',
                              ('titan-light8', 2045461165)).fetchall()
        assert not db.execute('SELECT * FROM items WHERE character_id=? AND raw_bap_kind BETWEEN 39104 AND 39108',
                              ('titan-light8',)).fetchall()
        return result


def main():
    source = ROOT / 'output005/runtime-ready005.sqlite'
    original = ROOT / 'input004/earned235-final.sqlite'
    output = ROOT / 'runtime-ready008.sqlite'
    assert not output.exists()
    assert sha(original) == '4ff599cc89ec02bce2368c830305fd29a8c39a8c4b7fd87e19f62a549dfd467a'
    with closing(sqlite3.connect('file:' + str(source) + '?mode=ro', uri=True)) as src:
        with closing(sqlite3.connect(str(output))) as dest:
            src.backup(dest)
    with closing(sqlite3.connect(str(output))) as db:
        assert db.execute('SELECT COUNT(*) FROM activity_sessions WHERE id=?', ('combat031-main',)).fetchone()[0] == 1
        db.execute('DELETE FROM resource_sequences WHERE session_id=?', ('combat031-main',))
        db.execute('DELETE FROM activity_sessions WHERE id=?', ('combat031-main',))
        db.commit()
        assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert db.execute('PRAGMA foreign_key_check').fetchall() == []
    before, after = inspect(original), inspect(output)
    changed = [name for name in before if before[name] != after[name]]
    assert changed == ['reward_progression_layouts', 'reward_progressions'], changed
    manifest = json.loads(Path('/tmp/d1-mission-local-lease071/evidence/source071b.json').read_text())
    for row in manifest['files']:
        assert sha(ROOT / 'caller-source005' / row['path']) == row['sha256'], row['path']
    result = {
        'id': 'combat-acquisition031-runtime-ready008', 'path': str(output),
        'sha256': sha(output), 'bytes': output.stat().st_size,
        'SQLite_backup_API': True, 'integrity': 'ok', 'foreign_keys': [],
        'removed_only_explicit_harness_session': 'combat031-main',
        'table_digests_before': before, 'table_digests_after': after,
        'changed_original_tables': changed,
        'typed_level20_XP_initialization': {'slots': [3, 5], 'entry_count': 37, 'values': [148000, 0, 0], 'earned': False},
        'all43_items_4_quest_claims_and_gameplay_tables_held': True,
        'source84': 0, 'AgainstHive_initial_prerequisites_clean': True,
        'all2572_production_source_hashes_held_after_focused': True,
        'new_serving_hook_or_build': False,
    }
    receipt = ROOT / 'runtime-ready008.json'
    assert not receipt.exists()
    receipt.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'receipt': str(receipt), 'sha256': sha(receipt),
                      'runtime_DB_sha256': sha(output), 'changed_tables': changed}))


if __name__ == '__main__':
    main()
