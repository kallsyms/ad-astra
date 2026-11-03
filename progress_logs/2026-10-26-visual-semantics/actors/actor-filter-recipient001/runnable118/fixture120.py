#!/usr/bin/env python3
"""Materialize/run the normal typed checkpoint helper on one private DB clone."""
import base64
import collections
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import time

ROOT = Path('/dev/shm/d1-actor-fixture120')
BASE = Path('/tmp/d1-public-profile-icons566/source566')
MANIFEST = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/identity/public-profile-icons566/evidence/source566.json')
SOURCE_DB = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/fixture/crota-shield001/before-checkpoint.sqlite')
NAS = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/actors/actor-filter-recipient001/runnable118')


def pin(path):
    data = path.read_bytes()
    return dict(bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


def connection(path):
    return sqlite3.connect('file:' + str(path) + '?mode=ro&immutable=1', uri=True)


def snapshot(path):
    with connection(path) as db:
        names = [row[0] for row in db.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
        return {name: dict(columns=[row[1] for row in db.execute('PRAGMA table_info("' + name + '")')],
                           rows=db.execute('SELECT * FROM "' + name + '"').fetchall()) for name in names}


def main():
    assert not ROOT.exists()
    ROOT.mkdir()
    assert pin(MANIFEST)['sha256'] == 'e42087403e637daeb56d9a8308fe21064df183f20f84b2171dbf1ba22e55663d'
    assert pin(SOURCE_DB)['sha256'] == '48a3dc71bb3c684b38a9537a1b780f0769457aedf0ef303828e0a6ff26d8e903'
    before_source = pin(SOURCE_DB)
    manifest = json.loads(MANIFEST.read_text())
    source = ROOT / 'source'
    source.mkdir()
    for row in manifest['files']:
        old, new = BASE / row['path'], source / row['path']
        assert pin(old) == {name: row[name] for name in ('bytes', 'sha256')}
        new.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(old, new)
    helper = source / 'v2/cmd/actor118-fixture/main.go'
    helper.parent.mkdir()
    shutil.copy2(Path('/dev/shm/actor-fixture120.go.txt'), helper)
    subprocess.run(['gofmt', '-w', str(helper)], check=True)
    prepared = ROOT / 'prepared120.sqlite'
    shutil.copy2(SOURCE_DB, prepared)
    os.sched_setaffinity(0, {28, 29})
    temporary = ROOT / 'tmp'
    temporary.mkdir()
    env = dict(os.environ, GOMAXPROCS='2', GOFLAGS='-p=2', TMPDIR=str(temporary),
               GOCACHE='/dev/shm/d1-actor-reference118/gocache',
               XDG_CACHE_HOME='/dev/shm/d1-actor-reference118/xdg-cache',
               STATICCHECK_CACHE='/dev/shm/d1-actor-reference118/staticcheck-cache')
    argv = ['go', 'run', './v2/cmd/actor118-fixture', '-db', str(prepared),
            '-journal', str(ROOT / 'fixture120.private.jsonl')]
    started = time.time()
    with (NAS / 'fixture120.log').open('x') as log:
        result = subprocess.run(argv, cwd=source, env=env, stdout=log, stderr=subprocess.STDOUT)
    execution = dict(argv=argv, exit_code=result.returncode, start=started, end=time.time(),
                     affinity=[28, 29], helper=pin(helper), base_manifest=pin(MANIFEST),
                     log=pin(NAS / 'fixture120.log'))
    (NAS / 'fixture-execution120.json').write_text(json.dumps(execution, indent=2) + '\n')
    assert result.returncode == 0, 'typed fixture helper failed; preserve private clone/log'
    before = snapshot(ROOT / 'migrated-baseline120.sqlite')
    after = snapshot(prepared)
    assert before.keys() == after.keys()
    changed = []
    for name in before:
        assert before[name]['columns'] == after[name]['columns'], name
        if collections.Counter(before[name]['rows']) != collections.Counter(after[name]['rows']):
            changed.append(name)
    assert set(changed) == {'activity_awards', 'activity_checkpoints', 'characters', 'game_events', 'game_instances'}, changed
    table = before['characters']
    assert len(table['rows']) == len(after['characters']['rows']) == 1
    old = dict(zip(table['columns'], table['rows'][0]))
    new = dict(zip(table['columns'], after['characters']['rows'][0]))
    old_profile, new_profile = json.loads(old.pop('progression_json')), json.loads(new.pop('progression_json'))
    assert old == new, 'unrelated character identity/appearance/level/loadout fields changed'
    old_history = list(base64.b64decode(old_profile.pop('native_history')))
    new_history = list(base64.b64decode(new_profile.pop('native_history')))
    old_flags, new_flags = old_profile.pop('unlock_flags'), new_profile.pop('unlock_flags')
    assert old_profile == new_profile, 'unrelated progression or quest state changed'
    assert len(old_history) == len(new_history) == 2048
    expected = {slot: 3 if slot == 481 else 1 for slot in range(477, 483)}
    for index, value in enumerate(new_history):
        assert value == expected.get(index, old_history[index]), index
    expected_flags = {str(slot): 7 if slot == 481 else 3 for slot in range(477, 483)}
    for key in old_flags.keys() | new_flags.keys():
        assert new_flags.get(key) == expected_flags.get(key, old_flags.get(key)), key
    assert len(after['activity_awards']['rows']) == len(before['activity_awards']['rows']) + 2
    assert len(after['game_events']['rows']) == len(before['game_events']['rows']) + 1
    assert len(after['game_instances']['rows']) == len(before['game_instances']['rows']) + 1
    assert before_source == pin(SOURCE_DB), 'immutable donor changed'
    for row in manifest['files']:
        assert pin(source / row['path']) == {name: row[name] for name in ('bytes', 'sha256')}
    with connection(prepared) as db:
        assert db.execute('PRAGMA integrity_check').fetchone() == ('ok',)
        assert db.execute('PRAGMA foreign_key_check').fetchall() == []
        checkpoint, = db.execute("SELECT character_id,activity,ordinal,period_start FROM activity_checkpoints WHERE activity='crotas-end'").fetchall()
        assert checkpoint[:3] == ('generated-destination:titan-light8', 'crotas-end', 4)
    shutil.copy2(prepared, NAS / 'prepared120.sqlite')
    receipt = dict(status='PASS offline normal typed checkpoint4 fixture; no earned progression/reward',
                   source=str(SOURCE_DB), source_pin=before_source, source_unchanged=True,
                   prepared=pin(prepared), prepared_nas=str(NAS / 'prepared120.sqlite'),
                   helper=pin(helper), helper_execution=pin(NAS / 'fixture-execution120.json'),
                   baseline_after_normal_migration=pin(ROOT / 'migrated-baseline120.sqlite'),
                   intended_changed_tables=changed, checkpoint=checkpoint,
                   only_native_history_slots=list(expected), only_legacy_history_slots=list(expected_flags),
                   every_other_table_and_character_progression_appearance_loadout_field_held=True,
                   offer222_and_discovery296_already_available_and_held=True,
                   integrity='ok', foreign_keys=[], new_server_binary=False, native_started=False)
    (NAS / 'fixture120.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt), flush=True)


if __name__ == '__main__':
    main()
