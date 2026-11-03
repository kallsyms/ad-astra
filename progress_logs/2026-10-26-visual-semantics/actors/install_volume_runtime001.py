#!/usr/bin/env python3
"""Install only actors B's prepared launchers after explicit GPU handback."""
from pathlib import Path
import hashlib
import json
import subprocess
import time

HOST = Path('/home/nickgregory/d1-visual-semantics-20261026/actors')
ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
OUT = ROOT / 'probe/volume-inside001'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    # The coordinator must already have explicit ENV→identity→actors handback.
    receipt = json.loads((OUT / 'gpu-handback.json').read_text())
    if receipt.get('owner') != 'actors B' or not receipt.get('identity_explicitly_stopped'):
        raise RuntimeError('explicit final GPU handback receipt required')
    states = subprocess.check_output(['docker', 'inspect', '-f', '{{.State.Status}} {{.State.Pid}}',
        'd1-visual-semantics-actors-20261026-client', 'd1-visual-semantics-actors-20261026-server'], text=True).splitlines()
    if states != ['exited 0', 'exited 0']:
        raise RuntimeError('actors containers must both be stopped')
    processes = subprocess.check_output(['ps', '-eo', 'pid,stat,comm'], text=True)
    rows = [line.split() for line in processes.splitlines()[1:]]
    emulators = [row for row in rows if len(row) == 3 and row[2] == 'rpcs3']
    (OUT / 'startup-process-preflight.json').write_text(json.dumps(dict(
        previous_refusal='pgrep included historical defunct zombies; no launcher was installed.',
        actual_rows=emulators, live=[row for row in emulators if not row[1].startswith('Z')]), indent=2) + '\n')
    if any(not row[1].startswith('Z') for row in emulators):
        raise RuntimeError('another emulator remains on the shared host; no install/start')
    fixture = json.loads((OUT / 'fixture-launcher.json').read_text())
    if fixture['installed'] or sha(Path(fixture['fixture']['fixture'])) != fixture['fixture']['fixture_sha256']:
        raise RuntimeError('fixture already installed or changed')
    if sha(HOST / 'server/server.sqlite') != fixture['fixture']['source_sha256']:
        raise RuntimeError('original source DB changed')
    if sha(HOST / 'bin/d1-v2-server-actor-probe-build15') != fixture['source_binary_sha256']:
        raise RuntimeError('private binary changed')
    for name, expected in fixture['launchers'].items():
        if sha(HOST / name) != expected['before'] or sha(OUT / (name + '.candidate')) != expected['after']:
            raise RuntimeError('baseline/candidate launcher changed')
    request = ROOT / 'probe/request.json'
    if request.exists():
        previous = OUT / 'previous-control-request.json'
        if previous.exists():
            raise RuntimeError('previous control archival path exists')
        request.replace(previous)
        fixture['previous_control_request_sha256'] = sha(previous)
    for name in fixture['launchers']:
        (HOST / name).write_bytes((OUT / (name + '.candidate')).read_bytes())
    fixture.update(installed=True, installed_at=time.time(), runtime_started=False)
    (OUT / 'fixture-launcher.json').write_text(json.dumps(fixture, indent=2) + '\n')
    print(json.dumps(dict(installed=True, binary=fixture['source_binary_sha256'], seed='none', runtime_started=False)))


if __name__ == '__main__':
    main()
