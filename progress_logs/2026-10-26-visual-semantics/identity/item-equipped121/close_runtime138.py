#!/usr/bin/env python3
"""Close only the two exact containers created for Equip121."""
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/identity/item-equipped121')


def inspect(cid):
    return json.loads(subprocess.check_output(['docker', 'inspect', cid]))[0]


def main():
    output = ROOT / 'evidence/closure138.json'
    if output.exists():
        raise FileExistsError(output)
    package = json.loads((ROOT / 'runtime-package137.json').read_text())
    rows = {row['name']: row for row in package['containers']}
    for row in rows.values():
        current = inspect(row['id'])
        assert current['Name'] == '/' + row['name']
        assert current['Config']['Labels']['d1.visual.owner'] == 'identity-item-equipped121'
        assert current['Config']['Labels']['d1.visual.root'] == str(ROOT)
    commands = []
    client = rows['d1-identity-item-equipped121-client']
    if inspect(client['id'])['State']['Running']:
        for label, arguments in [
                ('native-stop138', ['stop']), ('native-closed-status138', ['status'])]:
            argv = ['python3', str(ROOT / 'local-tools/guest_command122.py'),
                    '--label', label, '--timeout', '45', '--',
                    'python3', '/run/tools/rpcs3ctl.py', *arguments]
            result = subprocess.run(argv, capture_output=True, text=True, timeout=50)
            commands.append(dict(argv=argv, returncode=result.returncode,
                                 stdout=result.stdout, stderr=result.stderr))
    for name in ['d1-identity-item-equipped121-client', 'd1-identity-item-equipped121-server']:
        row = rows[name]
        if inspect(row['id'])['State']['Running']:
            result = subprocess.run(['docker', 'stop', '--time', '10', row['id']],
                                    capture_output=True, text=True, timeout=25)
            commands.append(dict(container=row['id'], operation='stop',
                                 returncode=result.returncode, stdout=result.stdout,
                                 stderr=result.stderr))
    states = []
    for row in rows.values():
        current = inspect(row['id'])
        assert not current['State']['Running'] and current['State']['Pid'] == 0
        states.append(dict(id=row['id'], name=current['Name'], state=current['State']))
    output.write_text(json.dumps(dict(closed_unix=time.time(), containers=states,
                                     commands=commands), indent=2) + '\n')
    print(json.dumps(dict(output=str(output), containers_PID0=True)))


if __name__ == '__main__':
    main()
