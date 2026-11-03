"""Sole-controller journal for explicitly leased Source375 row1 only."""
import fcntl
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/object-source375')
RAM = Path('/dev/shm/d1-object-source375-252')
arguments = sys.argv[1:]
if not arguments or arguments[0] not in ('start', 'stop', 'status', 'discover', 'screenshot', 'pad', 'flow', 'script', 'network', 'memory', 'cursor'):
    raise RuntimeError('one owned standard rpcs3ctl action required')
with (ROOT / 'controller375.lock').open('a') as lock:
    fcntl.flock(lock, fcntl.LOCK_EX)
    record = dict(arguments=arguments, start_unix=time.time(), client='d1-object-source375-client')
    command = ['docker', 'exec', 'd1-object-source375-client', 'bash', '-c',
               'ulimit -s 65536 || exit; exec python3 /run/tools/rpcs3ctl.py "$@"', 'rpcs3ctl', *arguments]
    result = subprocess.run(command, text=True, capture_output=True)
    record.update(end_unix=time.time(), exit_code=result.returncode, stdout=result.stdout, stderr=result.stderr)
    output = RAM / 'observations' / ('control375-' + str(time.time_ns()) + '.json')
    output.write_text(json.dumps(record, indent=2) + '\n')
    with (ROOT / 'evidence/controller375.jsonl').open('a') as journal:
        journal.write(json.dumps(dict(arguments=arguments, start_unix=record['start_unix'], end_unix=record['end_unix'],
                                     exit_code=result.returncode, output=str(output))) + '\n')
    print(json.dumps(dict(exit_code=result.returncode, output=str(output), stdout=result.stdout[-5000:], stderr=result.stderr[-1500:])))
    raise SystemExit(result.returncode)
