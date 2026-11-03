#!/usr/bin/env python3
"""Reuse root218's unchanged offline typed helper on a new disposable copy."""
import base64
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/filter-program062')
SOURCE = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/server/server.sqlite')
HELPER = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/bin/volume-checkpoint-fixture001')
SOURCE_SHA = '380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab'
HELPER_SHA = '71a0a40bddab7510dc65323799cb79d0e754732e5242c976484aabe63b63ff3f'
LOGICAL = '/home/nickgregory/d1-visual-semantics-20261026/actors/server'
IMAGE = 'e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def snapshot(path):
    with sqlite3.connect('file:' + str(path) + '?mode=ro&immutable=1', uri=True) as connection:
        connection.row_factory = sqlite3.Row
        result = {}
        for row in connection.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name"):
            table = row[0]
            quoted = '"' + table.replace('"', '""') + '"'
            records = []
            for record in connection.execute('SELECT * FROM ' + quoted):
                records.append({key: {'blob': value.hex()} if isinstance(value, bytes) else value
                                for key, value in dict(record).items()})
            records.sort(key=lambda value: json.dumps(value, sort_keys=True))
            result[table] = dict(columns=[dict(value) for value in connection.execute('PRAGMA table_info(' + quoted + ')')],
                                 rows=records)
        assert connection.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert not connection.execute('PRAGMA foreign_key_check').fetchall()
        return result


def main():
    assert sha(SOURCE) == SOURCE_SHA and sha(HELPER) == HELPER_SHA
    assert not Path(str(SOURCE) + '-journal').exists()
    assert not Path(str(SOURCE) + '-wal').exists() or Path(str(SOURCE) + '-wal').stat().st_size == 0
    server, evidence = ROOT / 'fixture062', ROOT / 'evidence/fixture062'
    server.mkdir(parents=True, exist_ok=False)
    evidence.mkdir(parents=True, exist_ok=False)
    target = server / 'actor-volume-inside001.sqlite'
    with target.open('xb') as output:
        output.write(SOURCE.read_bytes())
        output.flush()
        os.fsync(output.fileno())
    assert sha(target) == SOURCE_SHA
    before = snapshot(SOURCE)
    argv = ['docker', 'run', '--rm', '--network', 'none', '--cpus', '2', '--memory', '1g',
            '--user', f'{os.getuid()}:{os.getgid()}',
            '-v', str(HELPER) + ':/fixture-helper:ro',
            '-v', str(server) + ':' + LOGICAL,
            '-v', str(evidence) + ':/evidence', IMAGE,
            '/fixture-helper', '--db', LOGICAL + '/actor-volume-inside001.sqlite',
            '--journal', '/evidence/checkpoint-journal062.jsonl']
    process = subprocess.run(argv, capture_output=True, text=True, timeout=60)
    execution = dict(command=argv, exit_code=process.returncode, stdout=process.stdout, stderr=process.stderr)
    (evidence / 'execution062.json').write_text(json.dumps(execution, indent=2) + '\n')
    assert process.returncode == 0, 'typed helper refused; preserve target/journal and do not repeat'
    assert not Path(str(target) + '-wal').exists() or Path(str(target) + '-wal').stat().st_size == 0
    after = snapshot(target)
    assert before.keys() == after.keys()
    changed = {key: dict(before=before[key], after=after[key]) for key in before if before[key] != after[key]}
    assert set(changed) == {'account_offers', 'characters', 'game_instances', 'game_events', 'activity_awards', 'activity_checkpoints'}
    for table in before:
        assert before[table]['columns'] == after[table]['columns'], table
    for table in ('items', 'item_talent_state', 'character_equipment', 'reward_progressions', 'accounts'):
        assert before[table] == after[table], table
    old_characters = {value['id']: value for value in before['characters']['rows']}
    new_characters = {value['id']: value for value in after['characters']['rows']}
    assert old_characters.keys() == new_characters.keys()
    history_delta = {}
    for key, old in old_characters.items():
        new = new_characters[key]
        assert all(old[name] == new[name] for name in old if name not in ('progression_json', 'updated_at'))
        old_profile, new_profile = json.loads(old['progression_json']), json.loads(new['progression_json'])
        assert old_profile.keys() == new_profile.keys()
        assert all(old_profile[name] == new_profile[name] for name in old_profile if name not in ('native_history', 'unlock_flags'))
        assert old_profile['unlock_flags'] == {}
        assert new_profile['unlock_flags'] == {'477': 3, '478': 7, '479': 3, '480': 3, '481': 3, '482': 3}
        old_history = base64.b64decode(old_profile['native_history'])
        new_history = base64.b64decode(new_profile['native_history'])
        assert len(old_history) == len(new_history)
        changes = {str(index): [a, b] for index, (a, b) in enumerate(zip(old_history, new_history)) if a != b}
        assert changes == {'296': [1, 3], '478': [1, 3]}
        history_delta[key] = changes
    old_offer = bytes.fromhex(before['account_offers']['rows'][0]['state_hex'])
    new_offer = bytes.fromhex(after['account_offers']['rows'][0]['state_hex'])
    assert len(old_offer) == len(new_offer)
    offer_delta = {str(index): [a, b] for index, (a, b) in enumerate(zip(old_offer, new_offer)) if a != b}
    assert offer_delta == {'222': [2, 3]}
    assert sha(SOURCE) == SOURCE_SHA
    full_diff = evidence / 'full-table-diff062.json'
    full_diff.write_text(json.dumps(changed, indent=2) + '\n')
    receipt = dict(status='prepared offline synthetic access/checkpoint fixture; no earned progression',
                   source=str(SOURCE), source_sha256=SOURCE_SHA, source_unchanged=True,
                   helper=str(HELPER), helper_sha256=HELPER_SHA,
                   logical_path=LOGICAL + '/actor-volume-inside001.sqlite', physical_target=str(target),
                   target_sha256=sha(target), changed_tables=sorted(changed),
                   history_delta=history_delta, offer_delta=offer_delta,
                   checkpoint=after['activity_checkpoints']['rows'],
                   all_other_tables_and_character_fields_held=True, inventory_gear_accounts_held=True,
                   integrity='ok', foreign_key_issues=0, serving_runtime_started=False,
                   private_full_table_diff=dict(path=str(full_diff), sha256=sha(full_diff)))
    (evidence / 'fixture062.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt, indent=2))


if __name__ == '__main__':
    main()
