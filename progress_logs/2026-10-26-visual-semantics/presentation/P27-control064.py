"""Journal standard rpcs3ctl commands for the two isolated Name160 clients."""
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/name160-resource6-047')
role, *arguments = sys.argv[1:]
assert role in ('subject', 'observer') and arguments
assert arguments[0] in ('start', 'stop', 'status', 'screenshot', 'pad', 'flow', 'script', 'discover')
env = json.loads((ROOT / 'evidence/runtime-env060.json').read_text())['env']
prefix = ['docker', 'exec']
for key, value in env.items():
    prefix.extend(['-e', key + '=' + value])
prefix.extend(['d1-presentation-name160-047-' + role, 'bash', '-c',
               'ulimit -s 65536; exec python3 /run/tools/rpcs3ctl.py "$@"', 'rpcs3ctl'])
directory = ROOT / 'evidence' / role / 'client'
sequence = len(list(directory.glob('control064-*.json')))
output = directory / f'control064-{sequence:03d}.json'
record = {'role': role, 'argv': prefix + arguments, 'start_time_unix': time.time()}
with (directory / 'controller-actions064.jsonl').open('a') as stream:
    stream.write(json.dumps(record) + '\n')
result = subprocess.run(prefix + arguments, text=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
record.update(end_time_unix=time.time(), exit_code=result.returncode, stdout=result.stdout, stderr=result.stderr)
with output.open('x') as stream:
    json.dump(record, stream, indent=2)
    stream.write('\n')
print(json.dumps({'role': role, 'exit_code': result.returncode, 'output': str(output),
                  'stdout': json.loads(result.stdout) if arguments[0] == 'status' and result.returncode == 0 else None}))
raise SystemExit(result.returncode)
