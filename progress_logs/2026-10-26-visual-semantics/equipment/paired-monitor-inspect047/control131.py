"""Sole-controller journal for the two explicitly leased normal clients."""
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-inspect047')
RAM = Path('/run/user/1000/d1-monitor-inspect047-pair')
who, *arguments = sys.argv[1:]
if who not in ('leader', 'follower') or not arguments or arguments[0] not in ('start', 'stop', 'status', 'discover', 'screenshot', 'pad', 'flow', 'script', 'network', 'memory', 'cursor'):
    raise RuntimeError('one owned client and standard rpcs3ctl action required')
record = dict(client=who, arguments=arguments, start_unix=time.time())
with (ROOT/'setup/controller-actions131.jsonl').open('a') as journal:
    journal.write(json.dumps(record)+'\n')
command = ['docker', 'exec', 'd1-equipment-monitor047-'+who+'127', 'bash', '-c',
           'ulimit -s 65536 || exit; exec python3 /run/tools/rpcs3ctl.py "$@"', 'rpcs3ctl', *arguments]
result = subprocess.run(command, text=True, capture_output=True)
record.update(end_unix=time.time(), exit_code=result.returncode, stdout=result.stdout, stderr=result.stderr)
destination = RAM/who/'evidence'/('control131-'+str(time.time_ns())+'.json')
destination.write_text(json.dumps(record, indent=2)+'\n')
print(json.dumps(dict(client=who, exit_code=result.returncode, output=str(destination), stdout=result.stdout[-4000:], stderr=result.stderr[-1500:])))
raise SystemExit(result.returncode)
