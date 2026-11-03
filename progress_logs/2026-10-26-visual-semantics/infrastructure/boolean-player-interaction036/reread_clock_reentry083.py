"""Bounded identical rereads for a transient clock-ready coherence refusal."""
from pathlib import Path
import fcntl
import json
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083')
sys.path[:0] = [str(ROOT), str(ROOT / 'input')]
import control083
from rpcs3_inactivity_probe import changes

out = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083/runtime-B/evidence/client/reentry1/client')
rows = [json.loads(line) for line in (ROOT / 'runtime-B/controller083.jsonl').read_text().splitlines()]
assert 'clock_ready' in rows[-1]['stderr'] and rows[-1]['exit'] == 1
assert 'inspect(PineClient' in rows[-1]['command'][-1]
before_row = next(row for row in reversed(rows[:-1]) if row['exit'] == 0 and
                  row['command'][0] == 'env' and 'inspect(PineClient' in row['command'][-1])
before = json.loads(before_row['stdout'])
attempts = []
with (ROOT / 'controller083.lock').open('a') as lock:
    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    for index in range(3):
        try:
            after = json.loads(control083.execute('B', before_row['command']))
            delta = changes(before, after)
            assert all(delta[key] for key in ('digital_advanced', 'analog_advanced', 'combined_advanced'))
        except Exception as error:
            attempts.append(dict(index=index, error=str(error)))
            time.sleep(.1)
        else:
            with (out / 'input-clocks083.json').open('x') as output:
                output.write(json.dumps(dict(before=before, after=after, changes=delta,
                    prior_refusals=attempts, scope='Same probe and policy/source guards; fresh full read, no guard relaxation'), indent=2) + '\n')
            break
    else:
        raise RuntimeError('bounded exact clock rereads did not qualify')
