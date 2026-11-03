"""Run the standard control surface in the one owned client with shared env."""
import json
from pathlib import Path
import subprocess
import sys

root = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-cinematic-revision048')
command = ['docker', 'exec']
for key, value in sorted(json.loads((root / 'runtime048.json').read_text()).items()):
    command += ['-e', f'{key}={value}']
command += ['d1-env-revision048-client', 'python3', '/run/tools/rpcs3ctl.py', *sys.argv[1:]]
raise SystemExit(subprocess.run(command).returncode)
