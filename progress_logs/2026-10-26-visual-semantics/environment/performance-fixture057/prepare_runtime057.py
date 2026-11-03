"""Offline clone of the released233 recipe. Does not create/start a container."""

import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

OLD = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/crota-toggle001')
ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-performance057')
WORK = Path('/tmp/d1-env-performance057')
CLIENT = 'd1-visual-semantics-crota-toggle005-client'
SERVER = 'd1-visual-semantics-crota-toggle007-server'
DB = 'd87aaaa28a47f3ebda2b60d6d00ef089643f119f69d530f300168e0b63aaa93b'
BINARY = 'f40f31ec6dba7c822c86777d8ea5ea3d7dfdf89308155a67abe592ef2512640b'
IMAGE = 'd1-env-performance057-client:quiet008'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(name):
    return json.loads(subprocess.check_output(['docker', 'inspect', name], text=True))[0]


def main():
    closed = [inspect(name) for name in (CLIENT, SERVER)]
    assert all(not value['State']['Running'] and value['State']['Pid'] == 0 for value in closed)
    assert not ROOT.exists()
    assert shutil.disk_usage(ROOT.parent).free > 10_000_000_000
    original = OLD / 'server/frozen-name-aligned007.sqlite'
    assert sha(original) == DB
    binary = WORK / 'd1-v2-server-performance057-008'
    assert sha(binary) == BINARY
    for name in ('bin', 'server', 'client', 'cache', 'probe', 'evidence/setup057', 'evidence/client057', 'evidence/server057', 'evidence/tools'):
        (ROOT / name).mkdir(parents=True)
    # Exclude old media/logs/state. Console-private files remain only on EPYC.
    omitted = shutil.ignore_patterns('cache', 'RPCS3.log*', 'RPCS3.buf', 'TTY.log', 'captures', 'savestates', 'shaderlog')
    shutil.copytree(OLD / 'client/rpcs3', ROOT / 'client/rpcs3', ignore=omitted, symlinks=True)
    shutil.copytree(OLD / 'client/rpcs3/cache', ROOT / 'client/rpcs3/cache', symlinks=True)
    shutil.copytree(OLD / 'tools', ROOT / 'tools', ignore=shutil.ignore_patterns('__pycache__'), symlinks=True)
    shutil.copy2(OLD / 'evidence/tools/fixed_actor_snapshot.py', ROOT / 'evidence/tools/fixed_actor_snapshot.py')
    shutil.copy2(OLD / 'configure_addresses.py', ROOT / 'configure_addresses.py')
    shutil.copy2(OLD / 'runtime-environment001.json', ROOT / 'runtime057.json')
    shutil.copy2(binary, ROOT / 'bin/d1-v2-server-performance057-008')
    assert sha(ROOT / 'bin/d1-v2-server-performance057-008') == BINARY
    source = sqlite3.connect('file:' + str(original) + '?mode=ro', uri=True)
    target = sqlite3.connect(ROOT / 'server/server057.sqlite')
    source.backup(target)
    assert target.execute('pragma integrity_check').fetchone()[0] == 'ok'
    assert target.execute('select id,account_id,runtime_key_hex,level,light from characters').fetchall() == [
        ('pair-leader:generated-destination:titan-light8', 'pair-leader', '2000000021f35ec8', 40, 300)]
    target.close(); source.close()
    assert sha(original) == DB
    (ROOT / 'server/bindings.json').write_text(json.dumps({'172.30.233.20': 'pair-leader'}, indent=2) + '\n')
    # Snapshot the stopped client's dependency layer (PIL/yaml/ffmpeg). This is
    # image preparation only; inherited Cmd is overridden by the new recipe.
    assert subprocess.run(['docker', 'image', 'inspect', IMAGE], capture_output=True).returncode != 0
    image = subprocess.check_output(['docker', 'commit', '--pause=false', CLIENT, IMAGE], text=True).strip()
    (ROOT / 'prepare-client057.sh').write_text('''#!/bin/bash
set -euo pipefail
ulimit -s 65536
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/client057/xvfb.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/client057/wm.log 2>&1 &
python3 -c 'import PIL,yaml'
python3 /run/tools/rpcs3ctl.py enable-ipc >/run/evidence/setup057/ipc.json
python3 /run/tools/rpcs3ctl.py network --d1-server-ip 172.30.233.10 --d1-stun-ip 172.30.233.11 >/run/evidence/setup057/network.json
python3 /run/tools/rpcs3ctl.py discover >/run/evidence/setup057/discover.json
python3 /run/tools/rpcs3ctl.py status >/run/evidence/setup057/preboot-status.json
vulkaninfo --summary >/run/evidence/setup057/vulkaninfo.txt 2>&1
exec sleep infinity
''')
    (ROOT / 'start-server057.sh').write_text('''#!/bin/bash
set -euo pipefail
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
exec /run/bin/d1-v2-server-performance057-008 serve -insecure-local-auth -seed none -db /run/server/server057.sqlite -local-account-bindings /run/server/bindings.json -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir /run/evidence/server057/traces -metrics "" -changelog-git-dir ""
''')
    pins = []
    for folder in ('tools', 'evidence/tools'):
        for path in sorted((ROOT / folder).rglob('*.py')):
            pins.append(dict(path=str(path), bytes=path.stat().st_size, digest=sha(path)))
    receipt = dict(status='offline prepared; no container created or started', root=str(ROOT),
                   source_database_sha256=DB, database_copy_sha256=sha(ROOT / 'server/server057.sqlite'),
                   disclosed_fixture='40/300 with unrelated synthetic Crota eligibility; no earned claim',
                   private_scene='synthetic215/Current192/Map24; no F40 sent',
                   image=image, image_tag=IMAGE, binary_sha256=BINARY, tool_pins=pins,
                   old_containers=[dict(name=value['Name'], id=value['Id'], pid=value['State']['Pid']) for value in closed])
    (ROOT / 'evidence/setup057/offline-preparation057.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps({key: value for key, value in receipt.items() if key != 'tool_pins'}))


if __name__ == '__main__':
    main()
