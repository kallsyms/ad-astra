#!/usr/bin/env python3
"""Create the owned stopped A runtime from the explicit closed495 handoff."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/policy-scope1628')
RAM = Path('/dev/shm/d1-presentation-policy1628-234')
RAM_B = Path('/dev/shm/d1-presentation-policy1628-234-B')
NETWORK = 'd1-visual-semantics-environment-reset234'


def inspect(value):
    return json.loads(subprocess.check_output(['docker','inspect',value]))[0]


def create(name, donor, mounts, address, command, gpu=False):
    argv=['docker','create','--name',name,'--hostname',name,'--network',NETWORK,'--ip',address,
          '--runtime',donor['HostConfig']['Runtime'],'--shm-size',str(donor['HostConfig']['ShmSize'])]
    if donor['HostConfig']['NanoCpus']:
        argv+=['--cpus',str(donor['HostConfig']['NanoCpus']/1e9)]
    for value in donor['Config']['Env']:
        argv+=['--env',value]
    for value in donor['HostConfig']['CapAdd'] or []:
        argv+=['--cap-add',value]
    for value in donor['HostConfig']['SecurityOpt'] or []:
        argv+=['--security-opt',value]
    if gpu:
        assert donor['HostConfig']['DeviceRequests'][0]['Count']==-1
        assert len(donor['HostConfig']['Devices'])==5
        argv+=['--gpus','all']
        for device in donor['HostConfig']['Devices']:
            argv+=['--device',device['PathOnHost']+':'+device['PathInContainer']+':'+device['CgroupPermissions']]
    for source,target,writable in mounts:
        assert Path(source).exists(),source
        argv+=['--mount','type=bind,src='+str(source)+',dst='+target+('' if writable else ',readonly')]
    argv+=['--entrypoint','/bin/bash',donor['Config']['Image'],command]
    done=subprocess.run(argv,check=True,capture_output=True,text=True)
    actual=inspect(done.stdout.strip())
    assert not actual['State']['Running'] and actual['State']['Pid']==0
    return dict(cid=actual['Id'],argv=argv,inspect=actual)


def main():
    assert not (ROOT/'staged1635.private.json').exists()
    # Root's current shared-host authorization supersedes the old planning
    # floor: at most150MiB additional SSD, with every bulk path on own RAM.
    assert shutil.disk_usage('/').free>=150*1024**2
    assert hashlib.sha256((RAM/'bin/server1630').read_bytes()).hexdigest()=='561c808e22306b4071502ac43527b9b0b852a83a352a18cdb8b0c19e8172d3cd'
    client=json.loads((ROOT/'private/donor-inspect562.json').read_text())
    server=inspect('d27287e6f7ecbb866041812383c43a4f378b53c6cfad1c2072383eb9ca4332b5')
    for donor in [client,server]:
        assert not donor['State']['Running'] and donor['State']['Pid']==0
    network=json.loads(subprocess.check_output(['docker','network','inspect',NETWORK]))[0]
    assert not network['Containers']
    for folder in ['private','evidence/client001','server-tmp']:
        (RAM/folder).mkdir(parents=True,exist_ok=True)
    # B's mutable profile is copied before any A login or profile/network edit.
    RAM_B.mkdir(exist_ok=False)
    for folder in ['client','cache']:
        shutil.copytree(RAM/folder,RAM_B/folder)
    for folder in ['tmp','state','.d1','glcache','evidence/client001','server-tmp']:
        (RAM_B/folder).mkdir(parents=True,exist_ok=True)
    address_helper=ROOT.parent/'sequence-arguments224-363/configure_addresses.py'
    assert hashlib.sha256(address_helper.read_bytes()).hexdigest()=='ab467a83e3e97a30dcccb812d266987187d74e46356dd44319f480360aa83561'
    shutil.copy2(address_helper,RAM/'configure_addresses.py')
    prepare='''#!/bin/bash
set -euo pipefail
mkdir -p /etc/vulkan/icd.d /run/tmp /tmp/runtime-root
chmod 700 /tmp/runtime-root
cp /run/nvidia_icd.json /etc/vulkan/icd.d/nvidia_icd.json
export XDG_RUNTIME_DIR=/tmp/runtime-root
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/xvfb.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/wm.log 2>&1 &
exec sleep infinity
'''
    start='''#!/bin/bash
set -euo pipefail
ulimit -s 65536 || exit
cd /run
export XDG_RUNTIME_DIR=/tmp/runtime-root
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/rpcs3 --fullscreen \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \\
 --wait-pine 30 --log /run/evidence/native-stdout.log
'''
    for ram in [RAM,RAM_B]:
        (ram/'prepare1635.sh').write_text(prepare)
        (ram/'start1635.sh').write_text(start)
        shutil.copy2(RAM/'nvidia_icd.json',ram/'nvidia_icd.json') if ram!=RAM else None
    for leg in ['A','B']:
        (ROOT/'evidence'/('server-'+leg)/'traces').mkdir(parents=True)
    (RAM/'start-server-A.sh').write_text('''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
export D1_P44_OWNER=scene D1_P44_STARTUP_TICKS=25
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server1630 serve -insecure-local-auth -seed none -db /run/server/working-A.sqlite \\
 -local-account-bindings /run/server/bindings.json -changelog-git-dir '' \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/server-evidence/traces -metrics '' >/run/server-evidence/stdout.log 2>&1
''')
    overrides={'/run':RAM,'/run/evidence':RAM/'evidence','/run/observer':RAM/'private',
        '/tmp':RAM/'tmp','/root/.cache/rpcs3':RAM/'cache','/run/evidence/client001':RAM/'evidence/client001',
        '/run/client/rpcs3/cache':RAM/'client/rpcs3/cache','/root/.cache/nvidia':RAM/'glcache',
        '/run/client/rpcs3/dev_hdd1':RAM/'client/rpcs3/dev_hdd1','/run/tools':RAM/'tools','/run/rpcs3':RAM/'rpcs3'}
    mounts=[]
    for entry in client['Mounts']:
        target=entry['Destination'];source=overrides.get(target,Path(entry['Source']))
        assert 'paired-public-inspect495' not in str(source) and 'd1-public-inspect495' not in str(source)
        mounts.append((source,target,entry['RW']))
    mounts += [(RAM/'private','/run/private',False),(ROOT/'evidence/server-A','/run/server-evidence',False)]
    receipts={}
    receipts['client']=create('d1-presentation-policy1635-A-client',client,mounts,'172.30.234.20','/run/prepare1635.sh',True)
    certs,=[entry for entry in server['Mounts'] if entry['Destination']=='/run/certs']
    server_mounts=[(RAM,'/run',True),(RAM/'bin','/run/bin',False),(ROOT/'server','/run/server',True),
        (ROOT/'evidence/server-A','/run/server-evidence',True),(RAM/'server-tmp','/tmp',True),
        (Path(certs['Source']),'/run/certs',False)]
    receipts['server']=create('d1-presentation-policy1635-A-server',server,server_mounts,'172.30.234.10','/run/start-server-A.sh')
    (ROOT/'staged1635.private.json').write_text(json.dumps(receipts,indent=2)+'\n')
    print(json.dumps(dict(status='stopped-created',cids={key:value['cid'] for key,value in receipts.items()},
                         root_free=shutil.disk_usage('/').free,ram_free=shutil.disk_usage('/dev/shm').free)))


if __name__=='__main__':
    main()
