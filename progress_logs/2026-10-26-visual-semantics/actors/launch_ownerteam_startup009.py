#!/usr/bin/env python3
"""One checked startup boundary; never run beside an existing start receipt."""
import json
from pathlib import Path
import subprocess
import time

OUT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime/evidence/probe/ownerteam-ordinary009')
CLIENT = 'd1-visual-semantics-actors-20261026-client'

PREFLIGHT = """import hashlib,pathlib
sha=lambda p:hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
assert sha('/run/bin/rpcn34/rpcs3')=='fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a'
assert sha('/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')=='81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
"""


def launch(out=OUT, run=subprocess.run):
    receipt = out / 'native-start-execution.json'
    if receipt.exists():
        raise RuntimeError('existing startup receipt; inspect current owned runtime instead of duplicating')
    checks = []
    try:
        result = run(['docker', 'exec', '-i', CLIENT, 'python3', '-'], input=PREFLIGHT,
                     capture_output=True, text=True, timeout=30)
        checks.append(dict(stage='actual-container-path-preflight', code=result.returncode,
                           stdout=result.stdout, stderr=result.stderr))
        result.check_returncode()  # Mandatory boundary: no fallthrough to launch.
        result = run(['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
                      '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT,
                      '/bin/bash', '/run/start-game.sh'], capture_output=True, text=True, timeout=75)
        checks.append(dict(stage='known-owned-launcher', code=result.returncode,
                           stdout=result.stdout, stderr=result.stderr))
        result.check_returncode()
    finally:
        receipt.write_text(json.dumps(dict(time=time.time(), checks=checks), indent=2) + '\n')


if __name__ == '__main__':
    launch()
