"""Journal standard rpcs3ctl actions for the isolated Council client."""
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment/spawn-selection017')
OUT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/spawn-selection017/evidence')
arguments = sys.argv[1:]
assert arguments and arguments[0] in ('start', 'stop', 'status', 'screenshot', 'pad', 'flow', 'script', 'discover')
env = json.loads((ROOT / 'client/runtime-env.json').read_text())
prefix = ['docker', 'exec']
for key, value in env.items():
    prefix.extend(['-e', key + '=' + value])
prefix.extend(['d1-environment-spawn-selection017-client', 'bash', '-c',
               'ulimit -s 65536; exec python3 /run/tools/rpcs3ctl.py "$@"', 'rpcs3ctl'])
record = dict(start_unix=time.time(), arguments=arguments)
with (OUT / 'client/controller-actions.jsonl').open('a') as stream:
    stream.write(json.dumps(record) + '\n')
result = subprocess.run(prefix + arguments, text=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
record.update(end_unix=time.time(), exit_code=result.returncode, stdout=result.stdout, stderr=result.stderr)
output = OUT / 'client' / ('control-' + str(time.time_ns()) + '.json')
output.write_text(json.dumps(record, indent=2) + '\n')
print(json.dumps(dict(exit_code=result.returncode, output=str(output),
                     stdout=json.loads(result.stdout) if arguments[0] in ('status', 'discover') and result.returncode == 0 else result.stdout[-1000:],
                     stderr=result.stderr[-500:])))
raise SystemExit(result.returncode)
