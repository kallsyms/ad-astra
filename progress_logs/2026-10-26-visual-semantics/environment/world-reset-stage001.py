#!/usr/bin/env python3
"""Create only the owned thin 7950/234 fixture from the released row1 recipe."""
from pathlib import Path
import hashlib
import json
import shutil
import subprocess
import time

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026')
ROOT = BASE / 'environment/world-reset001'
# This host has no mounted srv share. Keep this thin closed trial locally and
# archive to the qualified3950 NAS path after owned closure.
NAS = ROOT
PREVIOUS = BASE / 'presentation/ordinary-subclass-switch001'
SOURCE = BASE / 'equipment/passive277001/runtime002/client/rpcs3'
NETWORK = 'd1-visual-semantics-environment-reset234'
CLIENT = NETWORK + '-client'
SERVER = NETWORK + '-server'


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(argv):
    return subprocess.run(argv, check=True, capture_output=True, text=True).stdout


def main():
    assert ROOT.exists() and sorted(p.name for p in ROOT.iterdir()) == ['bin', 'fixtures', 'server']
    assert not (ROOT / 'client').exists() and not any((ROOT / 'server').iterdir())
    assert digest(ROOT / 'bin/d1-v2-server') == 'b742a082ef237b651ba70f407040b03b0f84c484802cdeecd93bdbda932567ac'
    recipe = json.loads((PREVIOUS / 'evidence/preflight/create-recipe001.json').read_text())
    files = recipe['source_profile_before']
    for row in files:
        path = Path(row['path'])
        assert not path.is_absolute() and '..' not in path.parts
        original = SOURCE / path
        assert original.is_file() and not original.is_symlink()
        assert digest(original) == row['sha256'] and original.stat().st_size == row['bytes']
    networks = json.loads(run(['docker', 'network', 'inspect', *run(['docker', 'network', 'ls', '-q']).split()]))
    assert all(c.get('Subnet') != '172.30.234.0/24' for n in networks for c in (n['IPAM']['Config'] or []))
    for name in (CLIENT, SERVER):
        assert subprocess.run(['docker', 'inspect', name], capture_output=True).returncode != 0
    for part in ('client/case001', 'server', 'preflight', 'probe'):
        (NAS / 'evidence' / part).mkdir(parents=True, exist_ok=True)
    profile = ROOT / 'client/rpcs3'
    for row in files:
        original = SOURCE / row['path']
        target = profile / row['path']
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(original, target)
        assert digest(target) == row['sha256']
        assert original.stat().st_ino != target.stat().st_ino and target.stat().st_nlink == 1
    config = profile / 'config.yml'
    before = config.read_bytes()
    assert b'172.30.238.' in before and b'172.30.234.' not in before
    config.write_bytes(before.replace(b'172.30.238.', b'172.30.234.'))
    master = NAS / 'fixtures/lair-row1-name-master.sqlite'
    assert digest(master) == 'fc6b04239733f668f58a389164eb5718b36cb9b035b9ed73bfb73f066971eab9'
    assert all(not Path(str(master) + suffix).exists() for suffix in ('-wal', '-shm', '-journal'))
    shutil.copyfile(master, ROOT / 'server/server.sqlite')
    assert digest(ROOT / 'server/server.sqlite') == digest(master)
    scripts = PREVIOUS / 'continuation002'
    for name in ('prepare-client.sh', 'start-game.sh', 'start-server.sh', 'configure_addresses.py', 'nvidia_icd.json'):
        data = (scripts / name).read_bytes()
        if name == 'start-server.sh':
            data = data.replace(b'172.30.239.', b'172.30.234.').replace(
                b'e4608d8da0b52db3a6971c4273cfaf110b5f781563409941969dd1b0e90e95b4',
                b'b742a082ef237b651ba70f407040b03b0f84c484802cdeecd93bdbda932567ac')
        (ROOT / name).write_bytes(data)
    commands = {}
    for role, name in (('client', CLIENT), ('server', SERVER)):
        argv = []
        for value in recipe['commands'][role]:
            value = value.replace(str(PREVIOUS), str(ROOT)).replace(recipe['network'], NETWORK).replace('172.30.239.', '172.30.234.')
            argv.append(value)
        insert = argv.index(recipe['commands'][role][-2])
        argv[insert:insert] = ['-v', str(NAS / 'bin') + ':/run/bin:ro', '-v', str(NAS / 'evidence') + ':/run/evidence']
        commands[role] = argv
    run(['docker', 'network', 'create', '--subnet', '172.30.234.0/24', NETWORK])
    for role in ('server', 'client'):
        run(commands[role])
    for row in files:
        assert digest(SOURCE / row['path']) == row['sha256']
    out = dict(time=time.time(), root=str(ROOT), nas=str(NAS), client=CLIENT, server=SERVER,
               network=NETWORK, commands=commands, source_profile_before=files,
               source_profile_unchanged=True, private_probe=False, native_started=False,
               config_adaptation='Only exact textual238→234 IP prefix; all other config bytes retained.',
               server_binary_sha256=digest(NAS / 'bin/d1-v2-server'), fixture_sha256=digest(master))
    (NAS / 'evidence/preflight/create-recipe001.json').write_text(json.dumps(out, indent=2) + '\n')
    print(json.dumps({k:out[k] for k in ('root', 'client', 'server', 'source_profile_unchanged', 'native_started')}))


if __name__ == '__main__':
    main()
