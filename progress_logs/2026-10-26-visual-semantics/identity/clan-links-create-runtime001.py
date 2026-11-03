#!/usr/bin/env python3
"""Create only the authorized identity231 solo namespace on a7950x."""
from pathlib import Path
import hashlib
import ipaddress
import json
import os
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/identity/clan-links001')
OLD = Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/lifetime-map001/runtime001')
NETWORK = 'd1-visual-semantics-identity-clan001'
IMAGE = 'sha256:31551adaf068c1fc45797ad85a9f79e3343d13aea7401546c7d5458ba7008be7'
CLIENT = 'd1-visual-semantics-identity-clan001-client'
SERVER = 'd1-visual-semantics-identity-clan001-server'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(args):
    return subprocess.check_output(args, text=True).strip()


assert sha(ROOT / 'bin/d1-v2-server-clan-links001') == 'd47f1d2e45122f5205db38cf547d7e96fe04831322a8ea6a344e98737ea926e9'
assert sha(ROOT / 'server/server.sqlite') == 'e63e8f21a3e5baee7105a9b1bd6a24a1550707147ae5281ce611e91c8e3c91a9'
assert not (ROOT / 'experiment/account-clan.json').exists()
for entry in Path('/proc').iterdir():
    if entry.name.isdigit():
        try:
            if (entry / 'comm').read_text().strip() == 'rpcs3':
                assert (entry / 'stat').read_text().split(') ', 1)[1][0] == 'Z', entry.name
        except FileNotFoundError:
            pass
networks = json.loads(run(['docker', 'network', 'inspect', *run(['docker', 'network', 'ls', '-q']).splitlines()]))
target = ipaddress.ip_network('172.30.231.0/24')
for network in networks:
    assert network['Name'] != NETWORK
    for config in network['IPAM']['Config'] or []:
        if config.get('Subnet'):
            subnet = ipaddress.ip_network(config['Subnet'])
            assert subnet.version != 4 or not subnet.overlaps(target), network['Name']
names = run(['docker', 'ps', '-a', '--format', '{{.Names}}']).splitlines()
assert CLIENT not in names and SERVER not in names
assert run(['docker', 'image', 'inspect', '--format', '{{.Id}}', IMAGE]) == IMAGE
os.chmod(ROOT / 'bin/d1-v2-server-clan-links001', 0o755)

prepare = (OLD / 'prepare-client.sh').read_text()
prepare = prepare.replace("if ! python3 -c 'import PIL,yaml'; then", "if ! python3 -c 'import PIL,yaml' || ! command -v matchbox-window-manager >/dev/null || ! command -v xdotool >/dev/null || ! command -v ffmpeg >/dev/null; then")
prepare = prepare.replace('install -y python3-pil python3-yaml', 'install -y python3-pil python3-yaml matchbox-window-manager xdotool ffmpeg x11-apps')
(ROOT / 'prepare-client.sh').write_text(prepare)
(ROOT / 'start-game.sh').write_text('''#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client DISPLAY=:99 RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
test ! -e /run/evidence/client/stdout.log
python3 /run/tools/rpcs3ctl.py status
python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 30 --log /run/evidence/client/stdout.log
''')
(ROOT / 'start-server.sh').write_text('''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
from pathlib import Path
import hashlib,json,os,time
expected={'/run/server/server.sqlite':'e63e8f21a3e5baee7105a9b1bd6a24a1550707147ae5281ce611e91c8e3c91a9','/run/bin/d1-v2-server-clan-links001':'d47f1d2e45122f5205db38cf547d7e96fe04831322a8ea6a344e98737ea926e9'}
for name,digest in expected.items():assert hashlib.sha256(Path(name).read_bytes()).hexdigest()==digest,name
for name in ['/run/evidence/server-append-canary','/run/experiment/request-canary']:
 with open(name,'x') as stream:stream.write('owned canary');stream.flush();os.fsync(stream.fileno())
 Path(name).unlink()
Path('/run/setup/server-execution-preflight.json').write_text(json.dumps(dict(uid=os.geteuid(),gid=os.getegid(),time=time.time(),hashes_match=True,append_write_fsync_unlink=True))+'\\n')
CHECK
mkdir /run/evidence/traces
python3 /run/configure_addresses.py 172.30.231.11 172.30.231.12
cd /run/server
exec /run/bin/d1-v2-server-clan-links001 serve -insecure-local-auth -db /run/server/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.231.10:10000 -bap-activity 172.30.231.10:30001 -stun 172.30.231.11:3478,172.30.231.11:3074 -stun-alternate-ip 172.30.231.12 -world-udp 172.30.231.10:3074 -content-base-url http://172.30.231.10:8080/retail/v1 -trace-dir /run/evidence/traces -seed none -metrics "" -changelog-git-dir "" >/run/evidence/server-stdout.log 2>&1
''')
for name in ['prepare-client.sh', 'start-server.sh', 'start-game.sh']:
    os.chmod(ROOT / name, 0o755)

recipe = json.loads((OLD / 'evidence/case001/create-recipe002.json').read_bytes())
for role in ['server', 'client']:
    values = []
    for value in recipe[role]:
        value = value.replace(str(OLD / 'game-view001'), str(ROOT / 'game-view'))
        value = value.replace(str(OLD), str(ROOT))
        value = value.replace('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/lifetime-map001/bin', str(ROOT / 'bin'))
        value = value.replace('/home/nickgregory/d1-visual-semantics-20261026/equipment/client/rpcs3/cache', str(ROOT / 'profile-cache'))
        value = value.replace('/home/nickgregory/d1-visual-semantics-20261026/equipment/cache', str(ROOT / 'cache'))
        value = value.replace('d1-visual-semantics-infrastructure-map001-server', SERVER).replace('d1-visual-semantics-infrastructure-map001-client', CLIENT)
        value = value.replace('d1-visual-semantics-equipment-20261026', NETWORK).replace('172.30.233.', '172.30.231.')
        values.append(value)
    recipe[role] = values
    assert str(OLD) not in ' '.join(values)
run(['docker', 'network', 'create', '--subnet', str(target), NETWORK])
for role in ['server', 'client']:
    recipe[role + '_container_id'] = run(recipe[role])
(ROOT / 'setup/create-recipe001.json').write_text(json.dumps(recipe, indent=2)+'\n')
print(json.dumps(dict(created=[SERVER,CLIENT],network=NETWORK,native_started=False)))
