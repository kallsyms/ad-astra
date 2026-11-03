"""Standard control surface in the exact owned057 client with its shared env."""
import json
from pathlib import Path
import subprocess
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-performance057')
receipt = json.loads((ROOT / 'evidence/setup057/bootstrap057.json').read_text())
value = json.loads(subprocess.check_output(['docker', 'inspect', receipt['client_id']], text=True))[0]
assert value['State']['Running'] and value['Config']['Labels']['d1.trial'] == 'environment-performance057'
assert any(row['Source'] == str(ROOT) and row['Destination'] == '/run' for row in value['Mounts'])
command = ['docker', 'exec']
for key, item in sorted(json.loads((ROOT / 'runtime057.json').read_text()).items()):
    command += ['-e', f'{key}={item}']
command += [receipt['client_id'], 'python3', '/run/tools/rpcs3ctl.py', *sys.argv[1:]]
raise SystemExit(subprocess.run(command).returncode)
