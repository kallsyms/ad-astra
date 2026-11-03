#!/usr/bin/env python3
"""Boot the unchanged custom runtime only after the actual fresh run gates."""
import hashlib
import json
from pathlib import Path
import subprocess
import time
from runtime020 import ROOT, BUNDLE, VALUES, environment

for name in ('client-preflight023.json', 'server-preflight023.json'):
    assert json.loads((ROOT / 'setup' / name).read_text())['passed']
profile = Path('/run/client/rpcs3')
assert hashlib.sha256((profile / 'rpcn.yml').read_bytes()).hexdigest() == 'd3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51'
boot = profile / 'dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf'
assert hashlib.sha256(boot.read_bytes()).hexdigest() == '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
control = ['python3', str(BUNDLE / 'control020.py')]
before = subprocess.run(control + ['status'], env=environment(), capture_output=True, text=True, check=True)
status = json.loads(before.stdout)
assert status['processes'] == [] and status['tracked_pid'] is None
command = control + ['start', '--rpcs3', VALUES['RPCS3_BIN'], '--boot-path', str(boot), '--wait-pine', '20']
started = time.time()
result = subprocess.run(command, env=environment(), capture_output=True, text=True, timeout=40)
receipt = {'started_unix': started, 'finished_unix': time.time(), 'returncode': result.returncode,
           'stdout': result.stdout, 'stderr': result.stderr, 'command': command,
           'profile_config_sha256': hashlib.sha256((profile / 'config.yml').read_bytes()).hexdigest(),
           'shared_runtime_environment': VALUES, 'no_field_actions': True}
(ROOT / 'setup/boot-nvidia023.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
