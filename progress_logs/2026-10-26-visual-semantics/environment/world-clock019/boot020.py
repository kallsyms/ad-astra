#!/usr/bin/env python3
"""Boot only the qualified owned custom34/profile after all local gates."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import time
from runtime020 import ROOT, BUNDLE, VALUES, environment

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

assert json.loads((ROOT / 'setup/client-preflight020.json').read_text())['passed']
assert json.loads((ROOT / 'setup/server-preflight019.json').read_text())['passed']
profile = Path('/run/client/rpcs3')
assert digest(profile / 'config.yml') == 'a2619d4a7d1ef095c972aed2da553934beb7e3c4aa962a13d90b790f52325dcc'
assert digest(profile / 'rpcn.yml') == 'd3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51'
backup = Path('/run/world-clock019/profile-backup020')
backup.mkdir(mode=0o700)
for name in ('config.yml', 'rpcn.yml'):
    shutil.copy2(profile / name, backup / name)
    (backup / name).chmod(0o600)
boot = profile / 'dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf'
assert digest(boot) == '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
control = ['python3', str(BUNDLE / 'control020.py')]
status = subprocess.run(control + ['status'], env=environment(), check=True, capture_output=True, text=True)
before = json.loads(status.stdout)
assert before['processes'] == [] and before['tracked_pid'] is None
command = control + ['start', '--rpcs3', VALUES['RPCS3_BIN'], '--boot-path', str(boot), '--wait-pine', '20']
started = time.time()
result = subprocess.run(command, env=environment(), capture_output=True, text=True, timeout=40)
receipt = {'started_unix': started, 'finished_unix': time.time(), 'command': command,
           'returncode': result.returncode, 'stdout': result.stdout, 'stderr': result.stderr,
           'before': before, 'shared_runtime_environment': VALUES,
           'profile_backup_private': str(backup), 'no_field_actions': True}
(ROOT / 'setup/boot020.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
