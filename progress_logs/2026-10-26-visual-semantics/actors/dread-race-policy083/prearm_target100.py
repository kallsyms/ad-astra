#!/usr/bin/env python3
"""Bounded ordinary scene-ready wait, then the unchanged094 contact caller."""
import json
from pathlib import Path
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/dread-race-policy083')
CLIENT = '48824e8b17880dfaddca5a50b6ba3f94130a97fb1ad3878a56070a025e7f382c'
DATABASE = ROOT / 'server/working-target20B100.sqlite'
INSTANCE = 'dread-patrol-c26771dedb6ecb4b5e69e2190eca030f'
JOURNAL = ROOT / 'evidence/prearmed100.jsonl'


def main():
    assert not JOURNAL.exists()
    deadline = time.monotonic() + 140
    while True:
        with sqlite3.connect('file:' + str(DATABASE) + '?mode=ro', uri=True) as db:
            revision, raw = db.execute('SELECT revision,state_json FROM game_instances WHERE id=?', (INSTANCE,)).fetchone()
        snapshot = json.loads(raw)
        assert snapshot['instance_id'] == INSTANCE
        assert snapshot['owner'] == 'generated-destination/generated-destination:titan-light8'
        assert snapshot['activity_hash'] == 2084307227
        state = snapshot['state']
        row = {'unix': time.time(), 'revision': revision, 'scene': state['scene'],
               'phase': state['phase'], 'needsRestore': state['needsRestore']}
        with JOURNAL.open('a') as stream:
            stream.write(json.dumps(row) + '\n')
        print(json.dumps(row), flush=True)
        if revision > 68 and state['scene'] == 'mausoleum' and state['phase'] == 'plant1' and state['needsRestore'] is False:
            break
        if time.monotonic() >= deadline:
            raise RuntimeError('ordinary scene-ready deadline expired; no contact caller ran')
        time.sleep(4)
    argv = ['docker', 'exec', CLIENT, 'env', 'XDG_RUNTIME_DIR=/tmp/runtime-root',
            'python3', '/run/run_one_contact094.py', '--pid', '33482', '--leg', 'target20',
            '--database', '/run/server/working-target20B100.sqlite',
            '--trace', '/run/active-traces100/decrypted_bap.jsonl']
    result = subprocess.run(argv)
    with JOURNAL.open('a') as stream:
        stream.write(json.dumps({'unix': time.time(), 'caller_returncode': result.returncode}) + '\n')
    raise SystemExit(result.returncode)


if __name__ == '__main__':
    main()
