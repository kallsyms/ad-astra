"""Stop only the pinned bounded player assist and restore its exact receipt."""
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import time

ROOT = Path('/run')
OUT = ROOT / 'evidence/native013/assist-closure.json'


def main():
    assert not OUT.exists(), 'assist cleanup already recorded; no second restore'
    record = json.loads((ROOT / 'evidence/native013/assist-process.json').read_text())
    sys.path.insert(0, '/run/tools')
    from rpcs3_assist_probe import process_identity
    from rpcs3_vitality_assist import inspect
    from rpcs3ctl import PineClient
    assert process_identity() == (record['native_pid'], record['native_start_ticks'])
    process = Path('/proc') / str(record['pid'])
    if process.exists():
        stat = (process / 'stat').read_text().split(') ', 1)[1].split()
        if stat[0] != 'Z':
            assert int(stat[19]) == record['start_ticks'], 'assist process lifetime changed'
            actual = (process / 'cmdline').read_bytes().split(b'\0')[:-1]
            assert [x.decode() for x in actual] == record['cmdline'], 'assist process command changed'
            os.kill(record['pid'], signal.SIGTERM)
            deadline = time.monotonic() + 5
            while process.exists() and time.monotonic() < deadline:
                if (process / 'stat').read_text().split(') ', 1)[1].split()[0] == 'Z':
                    break
                time.sleep(.05)
            assert not process.exists() or (process / 'stat').read_text().split(') ', 1)[1].split()[0] == 'Z'
    receipt = json.loads((ROOT / 'evidence/native013/vitality-applied.json').read_text())
    state = inspect(PineClient(28012))
    assert state['pid'] == receipt['pid'] and state['owner'] == receipt['owner'] and state['uuid'] == receipt['uuid']
    if state['limits'] == receipt['requested']:
        subprocess.run(['python3', '/run/tools/rpcs3_vitality_assist.py', '--restore',
                        '/run/evidence/native013/vitality-applied.json', '--output',
                        '/run/evidence/native013/vitality-restored.json'], check=True, timeout=15)
        result = 'receipt restored'
    else:
        assert state['limits'] == receipt['limits'], 'unexpected limits; no guessed restore'
        result = 'already at original baseline; no restore write'
    with OUT.open('x') as stream:
        json.dump(dict(status='closed', assist_process_stopped=True, restore=result, owner=state['owner']), stream, indent=2)
        stream.write('\n')


if __name__ == '__main__':
    main()
