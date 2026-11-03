"""Close only the owned weapon-pattern phase and preserve ordinary DB changes."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import subprocess
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment')
sys.path.insert(0, str(ROOT))
from prepare_world_weapon_pattern_trial import restore, table_hashes, SOURCE, SOURCE_SHA

CLIENT = 'd1-visual-semantics-equipment-20261026-client'
SERVER = 'd1-visual-semantics-equipment-20261026-server'

def record(path, value):
    with path.open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--phase', choices=('A', 'B', 'A2'), required=True)
    parser.add_argument('--original-video-reviewed', action='store_true', required=True)
    args = parser.parse_args()
    assert os.geteuid() == 0
    case = ROOT / 'evidence/cases/eq-world-weapon-pattern-001' / args.phase
    assert not (case / 'closed-state-receipt.json').exists()
    result = json.loads((case / 'measurement/result.json').read_text())
    assert result['status'] == 'one_pulse_recorded_pending_original_video_review'
    assert result['shot_pulses_submitted'] == 1
    assert result['injected_overlay_neutral_after_release']
    if args.phase in ('A', 'A2'):
        assert result['rounds_consumed'] == 1
    assert hashlib.sha256(SOURCE.read_bytes()).hexdigest() == SOURCE_SHA
    runtime_log = ROOT / 'client/rpcs3/RPCS3.log'
    prefix = runtime_log.read_bytes()
    with (case / 'RPCS3-live-log-prefix.log').open('xb') as stream:
        stream.write(prefix)
    record(case / 'runtime-log-prefix-receipt.json', {
        'bytes':len(prefix), 'sha256':hashlib.sha256(prefix).hexdigest(),
        'snapshot_before_owned_stop':True, 'full_closed_log_claimed':False,
        'backend_lines':[line for line in prefix.decode(errors='replace').splitlines()
                         if 'cellAudio initializing. Backend:' in line]})
    control = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client', CLIENT,
               'python3', '/run/tools/rpcs3ctl.py']
    with (case / 'stop-game.stdout').open('x') as stream:
        subprocess.run(control + ['stop'], stdout=stream, stderr=subprocess.STDOUT, check=True)
    with (case / 'stop-containers.stdout').open('x') as stream:
        subprocess.run(['docker', 'stop', CLIENT, SERVER], stdout=stream, stderr=subprocess.STDOUT, check=True)
    states = json.loads(subprocess.check_output(['docker', 'inspect', CLIENT, SERVER]))
    assert all(not row['State']['Running'] for row in states)
    record(case / 'closed-containers.json', states)
    env = dict(os.environ, PYTHONDONTWRITEBYTECODE='1', PYTHONPATH=':'.join((str(case.parent/'source'),str(ROOT),str(ROOT.parent/'shared/tools'))))
    with (case / 'native-final.stdout').open('x') as stream:
        subprocess.run(['python3',str(case.parent/'source/collect_native_inputs.py'),'--phase',args.phase,'--final'],
                       env=env, stdout=stream, stderr=subprocess.STDOUT, check=True)
    source = sqlite3.connect('file:'+str(SOURCE)+'?mode=ro&immutable=1', uri=True)
    final = sqlite3.connect('file:'+str(case/'server.sqlite')+'?mode=ro', uri=True)
    assert final.execute('PRAGMA integrity_check').fetchone() == ('ok',)
    snapshot = sqlite3.connect(case/'final.sqlite')
    final.backup(snapshot)
    assert table_hashes(snapshot) == table_hashes(final)
    snapshot.close()
    differences = {}
    for table in table_hashes(source):
        columns = [row[1] for row in source.execute('PRAGMA table_info("'+table+'")')]
        a = source.execute('SELECT * FROM "'+table+'"').fetchall()
        b = final.execute('SELECT * FROM "'+table+'"').fetchall()
        if sorted(map(repr,a)) != sorted(map(repr,b)):
            def values(rows):
                return [dict(zip(columns,[{'bytes_hex':v.hex()} if isinstance(v,bytes) else v for v in row])) for row in rows]
            differences[table] = {'source':values(a),'final':values(b)}
    record(case/'ordinary-db-differences.json', differences)
    before = table_hashes(source)
    after = table_hashes(final)
    source.close(); final.close()
    restore(case)
    native = json.loads((case/'native-final/receipt.json').read_text())
    record(case/'closed-state-receipt.json', {
        'phase':args.phase, 'closed_at':time.time(), 'native_response_qualified':bool(native['World'] and native['Marshal_item']),
        'positive_A_ordinary_one_round':args.phase=='A' and result['rounds_consumed']==1,
        'original_video_reviewed_by_executor':True, 'rounds_consumed':result['rounds_consumed'],
        'source_db_sha256':SOURCE_SHA, 'source_tables':before, 'final_tables':after,
        'changed_tables':[name for name in before if before[name]!=after[name]],
        'final_db_sha256':hashlib.sha256((case/'final.sqlite').read_bytes()).hexdigest(),
        'trace_sha256':hashlib.sha256((case/'traces/decrypted_bap.jsonl').read_bytes()).hexdigest(),
        'both_owned_containers_stopped':True, 'global_restoration_receipt':'restoration-receipt.json',
        'builder_journal_is_delivery_proof':False,
        'scope':'Actual original native input, ordinary one-pulse ammo/video and final ordinary DB changes; no enemy or damage claim.'})
    print(json.dumps({'phase':args.phase,'closed':True,'rounds_consumed':result['rounds_consumed']}))

if __name__ == '__main__':
    main()
