#!/usr/bin/env python3
"""Stage isolated matched Bounty Hunter lifetimes from stopped owned donors."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/bounty-rank006')
DONOR = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/gear-registry021')
NETWORK = 'd1-visual-semantics-environment-reset234'


def inspect(name):
    return json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]


def create(name, donor, mounts, ip, command, extra_env=()):
    argv = ['docker', 'create', '--name', name, '--network', NETWORK, '--ip', ip,
            '--shm-size', str(donor['HostConfig']['ShmSize'])]
    requests = donor['HostConfig'].get('DeviceRequests') or []
    if requests:
        assert len(requests) == 1 and requests[0]['Count'] == -1
        assert requests[0]['Capabilities'] == [['gpu']]
        argv += ['--gpus', 'all']
    for env in [*donor['Config']['Env'], *extra_env]:
        argv += ['--env', env]
    for cap in donor['HostConfig'].get('CapAdd') or []:
        argv += ['--cap-add', cap]
    for option in donor['HostConfig'].get('SecurityOpt') or []:
        argv += ['--security-opt', option]
    for device in donor['HostConfig'].get('Devices') or []:
        argv += ['--device', ':'.join([device['PathOnHost'], device['PathInContainer'],
                                      device['CgroupPermissions']])]
    for source, destination, rw in mounts:
        argv += ['--mount', f'type=bind,src={source},dst={destination}' + ('' if rw else ',readonly')]
    argv += ['--entrypoint', '/bin/bash', donor['Config']['Image'], command]
    result = subprocess.run(argv, check=True, capture_output=True, text=True)
    return {'name': name, 'id': result.stdout.strip(), 'ip': ip}


client = inspect('d1-equipment-gear021-client')
server = inspect('d1-equipment-dye027-server')
assert not client['State']['Running'] and client['State']['Pid'] == 0
assert not server['State']['Running'] and server['State']['Pid'] == 0
assert not (ROOT / 'staged006.json').exists(), 'Do not duplicate staging'
assert hashlib.sha256((ROOT / 'bin/server006').read_bytes()).hexdigest() == \
    'a2368af0c9b5839ccb623a119e41ce1b21f0bec82b938036497f4a67d92e2130'

shutil.copytree(DONOR / 'client/rpcs3', ROOT / 'client/rpcs3', symlinks=True,
                ignore=shutil.ignore_patterns('cache', 'RPCS3.log*', '*.log.gz',
                                             'TTY.log', 'captures', 'screenshots'))
(ROOT / 'evidence/setup').mkdir(parents=True)
(ROOT / 'evidence/client').mkdir(parents=True)
(ROOT / 'shots').mkdir()
(ROOT / 'prepare-client006.sh').write_text('''#!/bin/bash
set -euo pipefail
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
export XDG_RUNTIME_DIR=/tmp/runtime-root
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb006.log 2>&1 &
exec sleep infinity
''')
(ROOT / 'start-client006.sh').write_text('''#!/bin/bash
set -euo pipefail
ulimit -s 65536
cd /run
python3 /run/tools/rpcs3ctl.py status
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --wait-pine 30 --log /run/evidence/client/stdout006.log
''')
mounts = []
for mount in client['Mounts']:
    destination = mount['Destination']
    if destination == '/run/reader':
        continue
    source = mount['Source']
    if destination == '/run':
        source = str(ROOT)
    elif destination == '/run/evidence':
        source = str(ROOT / 'evidence')
    elif destination == '/run/tools':
        source = str(ROOT / 'tools')
    mounts.append((source, destination, mount['RW']))
created = [create('d1-equipment-bounty006-client', client, mounts, '172.30.234.20',
                  '/run/prepare-client006.sh',
                  ['XDG_RUNTIME_DIR=/tmp/runtime-root', 'PYTHONPATH=/run/tools'])]
for phase in ['A', 'B', 'A2']:
    run = ROOT / phase
    (run / 'server').mkdir(parents=True)
    (run / 'evidence/server/traces').mkdir(parents=True)
    shutil.copy2(ROOT / f'fixtures/{phase}.sqlite', run / 'server/server.sqlite')
    shutil.copy2(Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/dye-roster027/configure_addresses.py'),
                 run / 'configure_addresses.py')
    script = '''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server006 serve -insecure-local-auth -changelog-git-dir '' \\
 -db /run/server/server.sqlite -seed none -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' \\
 >/run/evidence/server/stdout006.log 2>&1
'''
    (run / 'start-server006.sh').write_text(script)
    mounts = [(str(run), '/run', True), (str(run / 'evidence'), '/run/evidence', True),
              (str(run / 'server'), '/run/server', True),
              (str(ROOT / 'bin/server006'), '/run/bin/server006', False)]
    mounts += [(m['Source'], m['Destination'], m['RW']) for m in server['Mounts']
               if m['Destination'] == '/run/certs']
    created.append(create(f'd1-equipment-bounty006-{phase.lower()}-server', server,
                          mounts, '172.30.234.10', '/run/start-server006.sh'))
(ROOT / 'staged006.json').write_text(json.dumps({
    'status': 'created_stopped_no_native_boot', 'containers': created,
    'profile_source': str(DONOR / 'client/rpcs3'),
    'known_fixture': 'closed Dye027 40/269; disclosed typed rank-layout preparation',
    'treatment': 'slot5 Values[0] 10000/16000/10000; all other game state held',
    'source': 'pure plain006; no private serving hook',
}, indent=2) + '\n')
print(json.dumps({'created': created, 'available_bytes': shutil.disk_usage(ROOT).free}))
