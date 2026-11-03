#!/usr/bin/env python3
"""Read one owned pre/post-kill snapshot and make an explicitly closed backup."""
import argparse
import base64
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/combat-acquisition031')


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--phase', required=True)
    parser.add_argument('--source84', type=int, required=True)
    args = parser.parse_args()
    output = ROOT / 'evidence' / args.phase
    output.mkdir(exist_ok=False)
    backup = output / 'snapshot.sqlite'
    with closing(sqlite3.connect('file:' + str(ROOT / 'server-patrol041/working.sqlite') + '?mode=ro', uri=True)) as src:
        with closing(sqlite3.connect(str(backup))) as dest:
            src.backup(dest)
    with closing(sqlite3.connect('file:' + str(backup) + '?mode=ro', uri=True)) as db:
        db.row_factory = sqlite3.Row
        assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert not db.execute('PRAGMA foreign_key_check').fetchall()
        def rows(sql, values=()):
            return [dict(row) for row in db.execute(sql, values)]
        character = rows('SELECT * FROM characters WHERE id=? AND account_id=?', ('titan-light8', 'local-account'))[0]
        assert character['runtime_key_hex'] == '200000000ef35ec8'
        progression = json.loads(character['progression_json'])
        assert len(progression['native_values']) == 1024 and progression['native_values'][84] == args.source84
        assert base64.b64decode(progression['native_history'])[615] == 3
        items = rows('SELECT * FROM items WHERE character_id=? ORDER BY runtime_key_hex', ('titan-light8',))
        acquisitions = rows('SELECT * FROM quest_acquisitions WHERE character_id=? ORDER BY quest_hash', ('titan-light8',))
        hive = [row for row in items if 39104 <= row['raw_bap_kind'] <= 39108]
        receipt = [row for row in acquisitions if row['quest_hash'] == 2045461165]
        assert (len(hive), len(receipt)) == ((0, 0) if args.source84 == 0 else (1, 1))
        result = {'phase': args.phase, 'character': character, 'items': items,
                  'progress': rows('SELECT * FROM quest_progress WHERE character_id=? ORDER BY runtime_key_hex', ('titan-light8',)),
                  'acquisitions': acquisitions,
                  'claims': rows('SELECT * FROM quest_reward_claims WHERE character_id=? ORDER BY step_hash', ('titan-light8',)),
                  'references': rows('SELECT * FROM selected_item_references WHERE character_id=?', ('titan-light8',)),
                  'reward_progressions': rows('SELECT * FROM reward_progressions WHERE character_id=? ORDER BY slot', ('titan-light8',)),
                  'game_instances': rows('SELECT * FROM game_instances WHERE id LIKE ?', ('dark-within-%',)),
                  'facts': rows('SELECT * FROM quest_fact_receipts WHERE character_id=?', ('titan-light8',)),
                  'source84': args.source84, 'source615': 3,
                  'backup': {'path': str(backup), 'bytes': backup.stat().st_size,
                             'sha256': hashlib.sha256(backup.read_bytes()).hexdigest(), 'SQLite_backup_API_and_explicit_close': True}}
    path = output / 'DB.json'
    path.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'path': str(path), 'sha256': hashlib.sha256(path.read_bytes()).hexdigest(),
                      'source84': args.source84, 'hive_items': [(row['runtime_key_hex'], row['raw_bap_kind']) for row in hive]}))


if __name__ == '__main__':
    main()
