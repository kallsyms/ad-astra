#!/usr/bin/env python3
"""Stage only this actor's thin row-five trial; never start a container."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

import yaml

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime')
SHARED = Path('/home/nickgregory/d1-visual-semantics-20261026/shared/tools')
EQUIPMENT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/passive277001/runtime002')
NETWORK = 'd1-visual-semantics-actors-ownerteam249'
CLIENT = 'd1-visual-semantics-actors-20261026-client'
SERVER = 'd1-visual-semantics-actors-20261026-server'
IMAGE = 'sha256:31551adaf068c1fc45797ad85a9f79e3343d13aea7401546c7d5458ba7008be7'
TOOLS = ROOT / 'evidence/tools'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def write(name, text):
    path = ROOT / name
    if path.exists():
        raise RuntimeError(f'refusing to replace staged file {path}')
    path.write_text(text)
    path.chmod(0o755)


def main():
    receipt = ROOT / 'evidence/preflight/staging007.json'
    assert not receipt.exists()
    assert sha(ROOT / 'bin/d1-v2-server-actor-probe-build20') == '74af5dc6b325979b5bfed14585de67bef08069f296fdf763a09fd2896e85c3b0'
    assert sha(ROOT / 'server/server.sqlite') == '380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab'
    (ROOT / 'bin/d1-v2-server-actor-probe-build20').chmod(0o755)
    shutil.copy2(ROOT / 'server/server.sqlite', ROOT / 'server/actor-ownerteam007.sqlite')
    profile = ROOT / 'client/rpcs3'
    config = profile / 'config.yml'
    before = config.read_text()
    (ROOT / 'evidence/preflight/config-before007.yml').write_text(before)
    data = yaml.safe_load(before)
    old = json.loads(json.dumps(data))
    data['Audio']['Renderer'] = 'Null'
    data['Video']['Vulkan']['Adapter'] = 'NVIDIA GeForce RTX 3060 Ti'
    for key in ('DNS address', 'IP swap list'):
        data['Net'][key] = data['Net'][key].replace('172.30.232.', '172.30.249.')
    config.write_text(yaml.safe_dump(data, sort_keys=False))
    (profile / 'rpcn.yml').chmod(0o600)
    for name in ('nvidia_icd.json', 'configure_addresses.py', 'prepare-client.sh'):
        shutil.copy2(EQUIPMENT / name, ROOT / name)
    write('start-game.sh', '''#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client DISPLAY=:99 RPCS3_BIN=/run/bin/rpcn34/rpcs3 RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
python3 /run/tools/rpcs3ctl.py status
python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 30 --log /run/evidence/client/client-stdout.log
''')
    write('start-server.sh', '''#!/bin/bash
set -euo pipefail
python3 /run/configure_addresses.py 172.30.249.11 172.30.249.12
cd /run/server
TRACE_DIR=/run/evidence/server/traces-ownerteam007
mkdir -- "$TRACE_DIR"
exec /run/bin/d1-v2-server-actor-probe-build20 serve -insecure-local-auth -db /run/server/actor-ownerteam007.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.249.10:10000 -bap-activity 172.30.249.10:30001 -stun 172.30.249.11:3478,172.30.249.11:3074 -stun-alternate-ip 172.30.249.12 -world-udp 172.30.249.10:3074 -content-base-url http://172.30.249.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed none -metrics "" -changelog-git-dir ""
''')
    # These are namespace-only copies. Closed source and evidence stay intact.
    old_root = '/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001'
    changed = []
    for name in ('admit_moon_clock_preflight006.py', 'launch_ownerteam_clock_startup006.py',
                 'record_local_docker.py', 'owned_display_preflight_clock006.py'):
        path = TOOLS / name
        text = path.read_text()
        rewritten = text.replace(old_root, str(ROOT / 'evidence')).replace(
            '/tmp/d1-visual-semantics-20261026/source/tools', str(SHARED)).replace(
            'ownerteam-clock-preflight006', 'ownerteam-clock-preflight007')
        path.write_text(rewritten)
        changed.append({'file': name, 'before': hashlib.sha256(text.encode()).hexdigest(), 'after': sha(path)})
    (ROOT / 'evidence/probe/ownerteam-clock-preflight007').mkdir()
    common = ['docker', 'create', '--network', NETWORK, '--entrypoint', '/bin/bash', '--shm-size', '2g']
    mounts = [
        f'{ROOT}:/run', f'{SHARED}:/run/tools:ro', f'{ROOT}/bin:/run/bin:ro',
        '/home/nickgregory/d1-visual-semantics-20261026/equipment/bin/rpcn34:/run/bin/rpcn34:ro',
        '/home/nickgregory/d1-strikes-20261008/certs:/run/certs:ro',
    ]
    for mount in mounts:
        common += ['-v', mount]
    client = common + ['--name', CLIENT, '--ip', '172.30.249.20', '--gpus', 'all',
        '--cap-add', 'SYS_PTRACE', '--security-opt', 'seccomp=unconfined']
    for value in ('NVIDIA_DRIVER_CAPABILITIES=all', 'XDG_CONFIG_HOME=/run/client', 'DISPLAY=:99',
                  'RPCS3_BIN=/run/bin/rpcn34/rpcs3', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log'):
        client += ['-e', value]
    for mount in (
        f'{profile}:/run/client/rpcs3',
        '/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-position015/game-view015/NPUB31202:/run/client/rpcs3/dev_hdd0/game/NPUB31202:ro',
        '/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202:/run/game-source:ro',
        '/home/nickgregory/d1c/rpcs3-config/dev_flash:/run/client/rpcs3/dev_flash:ro',
        '/home/nickgregory/d1c/rpcs3-config/dev_hdd0/home/00000001/exdata:/run/client/rpcs3/dev_hdd0/home/00000001/exdata:ro',
        '/home/nickgregory/d1-visual-semantics-20261026/equipment/client/rpcs3/cache:/run/client/rpcs3/cache',
        '/home/nickgregory/d1-visual-semantics-20261026/equipment/cache:/root/.cache/rpcs3',
    ):
        client += ['-v', mount]
    client += [IMAGE, '/run/prepare-client.sh']
    server = common + ['--name', SERVER, '--ip', '172.30.249.10', '--cap-add', 'NET_ADMIN', IMAGE, '/run/start-server.sh']
    recipe = dict(client=client, server=server, scope='create only; GPU/native start waits equipment explicit handback')
    (ROOT / 'evidence/preflight/create-recipe.json').write_text(json.dumps(recipe, indent=2) + '\n')
    created = []
    for command in (client, server):
        result = subprocess.run(command, capture_output=True, text=True, check=True)
        created.append(result.stdout.strip())
    result = dict(root=str(ROOT), created_stopped=created, config_before=hashlib.sha256(before.encode()).hexdigest(),
        config_after=sha(config), deliberate_changes=['Audio Renderer Cubeb→Null', 'GPU adapter2060Super→3060Ti', 'own network232→249'],
        server_sha256=sha(ROOT / 'bin/d1-v2-server-actor-probe-build20'), fixture_sha256=sha(ROOT / 'server/server.sqlite'),
        portable_scripts=changed, profile_rpcn_sha256=sha(profile / 'rpcn.yml'),
        limits='No game/cache copies, no container start, no emulator, no deadline/progress/rate mutation. Effective Vulkan must still be proved from actual startup log.')
    receipt.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
