"""Create only the explicitly leased, isolated normal566 pair; do not boot."""

import hashlib
import json
from pathlib import Path
import shutil
import subprocess


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-inspect047')
RAM = Path('/run/user/1000/d1-monitor-inspect047-pair')
NETWORK = 'd1-equipment-monitor-inspect047'
SUBNET = '172.30.186.0/24'
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'
SERVER = 'd1-equipment-monitor047-server'
CLIENTS = {who: 'd1-equipment-monitor047-'+who for who in ('leader', 'follower')}


def run(arguments):
    return subprocess.check_output(arguments, text=True)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def bind(arguments, source, target, writable=True):
    if not Path(source).exists():
        raise RuntimeError('missing exact mount source '+str(source))
    arguments.extend(['-v', str(source)+':'+target+('' if writable else ':ro')])


def main():
    if not Path('/proc/2441515').is_dir() or (RAM/'holder-sentinel').read_text().strip() != 'monitor047-owned-holder':
        raise RuntimeError('owned RAM lifetime absent')
    if digest(RAM/'bin/server566') != 'f4fe58f4009028605bff4b112b319b2b5a586c5246fdb935469add93eb843072':
        raise RuntimeError('normal production binary differs')
    donors = {}
    for who, filename in [('leader', 'row1-client-stopped-inspect.private.json'), ('follower', 'row2-client-stopped-inspect.private.json')]:
        donor = json.loads((ROOT/'setup'/filename).read_text())
        donor = donor[0] if isinstance(donor, list) else donor
        actual = json.loads(run(['docker', 'inspect', donor['Id']]))[0]
        if actual['State']['Pid'] != 0 or actual['State']['Running'] or actual['Image'] != IMAGE:
            raise RuntimeError('donor is active or incompatible')
        donors[who] = donor
    for network in json.loads(run(['docker', 'network', 'inspect', *run(['docker', 'network', 'ls', '-q']).split()])):
        if any(ipam.get('Subnet') == SUBNET for ipam in (network['IPAM'].get('Config') or [])):
            raise RuntimeError('chosen subnet is already assigned')
    names = run(['docker', 'ps', '-a', '--format', '{{.Names}}']).splitlines()
    if any(name in names for name in [SERVER, *CLIENTS.values()]):
        raise RuntimeError('never overwrite an earlier trial container')
    (RAM/'server-runtime').mkdir()
    (RAM/'traces').mkdir()
    server_runtime = RAM/'server-runtime'
    aliases = (RAM/'bundle/configure-addresses495.py').read_text().replace('172.31.195', '172.30.186').replace('new495', 'monitor047')
    (server_runtime/'configure-addresses047.py').write_text(aliases)
    start = '''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure-addresses047.py
test -x /run/server566
exec /run/server566 serve -insecure-local-auth -shared-tower \\
 -local-account-bindings /run/server/bindings.json -seed none -db /run/server/working.sqlite \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.186.10:10000 -bap-activity 172.30.186.10:30001 \\
 -stun 172.30.186.11:3478,172.30.186.11:3074 -stun-alternate-ip 172.30.186.12 \\
 -world-udp 172.30.186.10:3074 -content-base-url http://172.30.186.10:8080/retail/v1 \\
 -trace-dir /run/active-traces -metrics '' -changelog-git-dir '' -log-level debug \\
 > /run/stdout047.log 2>&1
'''
    (server_runtime/'start-server047.sh').write_text(start)
    server_donor = json.loads(run(['docker', 'inspect', '5ede4b47ec9c30336e0a8874f95166234c508a1c8b81357056beb4efcd4babd2']))[0]
    certificates = next(m['Source'] for m in server_donor['Mounts'] if m['Destination'] == '/run/certs')
    run(['docker', 'network', 'create', '--subnet', SUBNET, '--label', 'd1.owner=visual_equipment_resume', NETWORK])
    args = ['docker', 'create', '--name', SERVER, '--network', NETWORK, '--ip', '172.30.186.10', '--cap-add', 'NET_ADMIN', '--log-opt', 'max-size=4m', '--log-opt', 'max-file=2', '--entrypoint', '/bin/bash']
    for source, target, writable in [(server_runtime, '/run', True), (RAM/'bin/server566', '/run/server566', False), (ROOT/'server', '/run/server', True), (RAM/'traces', '/run/active-traces', True), (certificates, '/run/certs', False)]:
        bind(args, source, target, writable)
    args.extend([server_donor['Image'], '/run/start-server047.sh'])
    created = {'server': run(args).strip()}
    environment = dict(DISPLAY=':99', XDG_CONFIG_HOME='/run/client', XDG_RUNTIME_DIR='/tmp/runtime-root', QT_QPA_PLATFORM_PLUGIN_PATH='/usr/plugins/platforms', RPCS3_BIN='/run/rpcs3', RPCS3_RUNTIME_LOG='/run/client/rpcs3/RPCS3.log', NVIDIA_DRIVER_CAPABILITIES='all')
    for who, address in [('leader', '172.30.186.20'), ('follower', '172.30.186.21')]:
        own = RAM/who
        for folder in ['evidence', '.d1', 'observations']:
            (own/folder).mkdir()
        # Independent state_dir; shared scripts are mounted read-only below.
        (own/'runtime-env.json').write_text(json.dumps(environment, indent=2)+'\n')
        shutil.copy2('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible203/nvidia_icd.json', own/'nvidia_icd.json')
        prepare = '''#!/bin/bash
set -euo pipefail
mkdir -p /etc/vulkan/icd.d /tmp/runtime-root
chmod 700 /tmp/runtime-root
cp /run/nvidia_icd.json /etc/vulkan/icd.d/nvidia_icd.json
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/xvfb.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/wm.log 2>&1 &
exec sleep infinity
'''
        (own/'prepare-client047.sh').write_text(prepare)
        donor = donors[who]
        args = ['docker', 'create', '--name', CLIENTS[who], '--network', NETWORK, '--ip', address, '--gpus', 'all', '--runtime', 'runc', '--memory', '12g', '--shm-size', '2g', '--cap-add', 'SYS_PTRACE', '--security-opt', 'seccomp=unconfined', '--log-opt', 'max-size=4m', '--log-opt', 'max-file=2', '--entrypoint', '/bin/bash']
        for key, value in environment.items():
            args.extend(['-e', key+'='+value])
        for device in donor['HostConfig']['Devices']:
            args.extend(['--device', ':'.join([device['PathOnHost'], device['PathInContainer'], device['CgroupPermissions']])])
        for source, target, writable in [(own, '/run', True), (RAM/'tools', '/run/tools', False), (RAM/'bundle', '/run/bundle', False), (RAM/'monitor', '/run/monitor', False), (own/'client', '/run/client', True), (own/'client/rpcs3/cache', '/run/client/rpcs3/cache', True), (own/'client/rpcs3/dev_hdd1', '/run/client/rpcs3/dev_hdd1', True), (own/'cache/xdg', '/root/.cache/rpcs3', True), (own/'cache/nvidia', '/root/.cache/nvidia', True)]:
            bind(args, source, target, writable)
        for target in ['/run/rpcs3', '/run/client/rpcs3/dev_flash', '/run/client/rpcs3/dev_hdd0/game/NPUB31202', '/run/client/rpcs3/dev_hdd0/home/00000001/exdata']:
            dep = next(m for m in donor['Mounts'] if m['Destination'] == target)
            if dep['RW']:
                raise RuntimeError('expected immutable asset is writable')
            bind(args, dep['Source'], target, False)
        args.extend([IMAGE, '/run/prepare-client047.sh'])
        created[who] = run(args).strip()
        actual = json.loads(run(['docker', 'inspect', created[who]]))[0]
        if actual['HostConfig']['DeviceRequests'] != donor['HostConfig']['DeviceRequests'] or len(actual['HostConfig']['Devices']) != 5:
            raise RuntimeError('actual five-node/DeviceRequests contract differs')
    receipt = dict(id='combined-pair047-staged', containers=created, subnet=SUBNET, bindings={'172.30.186.20':'pair-leader','172.30.186.21':'pair-follower'}, normal_binary_sha256=digest(RAM/'bin/server566'), no_private_hooks=True, no_native_started=True, own_root=str(ROOT), own_ram=str(RAM), root_free=shutil.disk_usage(ROOT).free, ram_free=shutil.disk_usage(RAM).free, persistent_budget=200*1024*1024)
    (ROOT/'setup/staged047.json').write_text(json.dumps(receipt,indent=2)+'\n')
    (ROOT/'setup/created-inspect047.private.json').write_text(run(['docker','inspect',*created.values()]))
    print(json.dumps(receipt,indent=2))


if __name__ == '__main__':
    main()
