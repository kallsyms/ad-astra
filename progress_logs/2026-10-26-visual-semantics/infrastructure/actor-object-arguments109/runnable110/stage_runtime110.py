#!/usr/bin/env python3
"""Clone the explicitly closed P44E row3 donor into a stopped110 runtime.

All bulk files live in owned RAM. This script never starts a container/client.
"""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/device-channels110')
RAM=Path('/dev/shm/d1-device-channels110-234')
DONOR=Path('/dev/shm/d1-presentation-policy1707-234-E')
SHARED=Path('/dev/shm/d1-presentation-policy1628-234')
P44=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/policy-scope1628')
NETWORK='d1-visual-semantics-environment-reset234'
IMAGE='sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a'


def command(argv):return subprocess.check_output(argv,text=True).strip()


def pin(path):
    path=Path(path)
    digest=hashlib.sha256()
    with path.open('rb') as stream:
        for block in iter(lambda:stream.read(1<<20),b''):digest.update(block)
    return dict(bytes=path.stat().st_size,sha256=digest.hexdigest())


def files(root):
    return {str(path.relative_to(root)):pin(path) for path in sorted(root.rglob('*')) if path.is_file() and not path.is_symlink()}


def clone(source,target,ignore=None):
    if source.is_file():
        shutil.copy2(source,target);assert pin(source)==pin(target)
        return dict(source=str(source),destination=str(target),file=pin(target))
    shutil.copytree(source,target,symlinks=True,ignore=ignore)
    copied=files(target)
    assert all(pin(source/name)==value for name,value in copied.items())
    return dict(source=str(source),destination=str(target),files=copied)


def main():
    assert ROOT.exists() and RAM.exists() # Earlier explicit small transfer setup.
    assert not (ROOT/'staged110.private.json').exists()
    assert shutil.disk_usage(ROOT).free > 150*1024*1024+64*1024*1024
    assert pin(RAM/'bin/server110')['sha256']=='e4849e7db5ceba5db375f1e76c11354b163c9c6ae284b846fe55cf4e0d12c49b'
    assert pin(ROOT/'server/prepared110.sqlite')['sha256']=='b48185cd3f9b1b5a83c91493a36ab094ad54abccedea1bdb0f13137572a51dd6'
    receipt=json.load(open(P44/'evidence/closure-E1718.private.json'))
    status=json.loads(receipt['status']['stdout'])
    assert receipt['status']['returncode']==0 and status['processes']==[] and status['tracked_pid'] is None
    old={}
    for label,cid in [('client','db0b1e681ba0a90490a179453d3b81e083e43fd282bb83c00588a00128cf5622'),
                      ('server','a18a61a0a2a96230fedfb62703bfe46a0212e3f561571c64808d7b7ed58b8cd7')]:
        item=json.loads(command(['docker','inspect',cid]))[0]
        assert item['Image']==IMAGE and not item['State']['Running'] and item['State']['Pid']==0 and not item['State']['OOMKilled']
        old[label]=item
    assert not json.loads(command(['docker','network','inspect',NETWORK]))[0]['Containers']
    ignore=shutil.ignore_patterns('RPCS3.log*','TTY.log*','screenshots','*.sock','*.pid','*.lock','dev_flash','game','exdata')
    clones=[clone(DONOR/'client/rpcs3',RAM/'client/rpcs3',ignore),
            clone(DONOR/'cache',RAM/'cache'),clone(DONOR/'glcache',RAM/'glcache'),
            clone(SHARED/'tools',RAM/'tools',shutil.ignore_patterns('__pycache__')),
            clone(SHARED/'rpcs3',RAM/'rpcs3')]
    for path in RAM.rglob('*'):
        if path.is_symlink():
            target=os.readlink(path)
            if target.startswith(str(DONOR)):
                path.unlink();path.symlink_to(str(RAM)+target[len(str(DONOR)):])
            elif target.startswith(str(SHARED)):
                path.unlink();path.symlink_to(str(RAM)+target[len(str(SHARED)):])
    for part in ('tmp','server-tmp','evidence/client001','local-tools','probe','.d1'):
        (RAM/part).mkdir(parents=True,exist_ok=True)
    for name in ('prepare1635.sh','start1635.sh','configure_addresses.py','nvidia_icd.json'):
        shutil.copy2(DONOR/name,RAM/name)
    shutil.copy2(ROOT/'server/prepared110.sqlite',ROOT/'server/working110.sqlite')
    (ROOT/'server/bindings.json').write_text(json.dumps({'172.30.234.20':'generated-destination'})+'\n')
    (RAM/'probe/request.json').write_text('{}\n')
    start=(DONOR/'start-server-E.sh').read_text()
    start=start.replace('export D1_P44_OWNER=activity D1_P44_STARTUP_TICKS=200\n','')
    start=start.replace('/run/bin/server1678','/run/bin/server110').replace('working-E.sqlite','working110.sqlite')
    assert 'D1_P44' not in start and 'server1678' not in start
    (RAM/'start-server110.sh').write_text(start)
    client_env={key:value for key,value in (row.split('=',1) for row in old['client']['Config']['Env'])}
    client_env['PYTHONPATH']='/run/tools:/run/local-tools'
    (ROOT/'runtime-environment110.private.json').write_text(json.dumps(client_env,indent=2)+'\n')
    mappings={str(DONOR):str(RAM),str(SHARED/'tools'):str(RAM/'tools'),str(SHARED/'rpcs3'):str(RAM/'rpcs3'),
              str(P44/'server'):str(ROOT/'server'),str(P44/'evidence/server-E'):str(RAM/'evidence/server'),
              '/dev/shm/d1-presentation-policy1680-234-C/bin':str(RAM/'bin')}
    def mapped(source):
        for before,after in sorted(mappings.items(),key=lambda row:-len(row[0])):
            if source==before or source.startswith(before+'/'):return after+source[len(before):]
        return source
    result={}
    for label in ('client','server'):
        item=old[label]
        name='d1-device-channels110-'+label
        argv=['docker','create','--name',name,'--runtime','runc','--network',NETWORK,
              '--ip','172.30.234.20' if label=='client' else '172.30.234.10',
              '--memory',str(item['HostConfig']['Memory']),'--shm-size',str(item['HostConfig']['ShmSize'])]
        for capability in item['HostConfig'].get('CapAdd') or []:
            argv+=['--cap-add',capability]
        if label=='client':
            argv+=['--gpus','all','--security-opt','label=disable']
            for device in item['HostConfig']['Devices']:
                argv+=['--device',device['PathOnHost']+':'+device['PathInContainer']+':'+device['CgroupPermissions']]
        for destination in ('/run/evidence/server','/run/local-tools'):
            (RAM/destination.removeprefix('/run/')).mkdir(parents=True,exist_ok=True)
        for mount in item['Mounts']:
            destination=mount['Destination']
            if destination in ('/run/private','/run/observer'):continue
            source=mapped(mount['Source'])
            assert Path(source).exists(),(source,destination)
            arg='type=bind,src='+source+',dst='+destination
            if not mount['RW']:arg+=',readonly'
            argv+=['--mount',arg]
        if label=='client':argv+=['--mount','type=bind,src='+str(RAM/'local-tools')+',dst=/run/local-tools,readonly']
        env=client_env if label=='client' else {key:value for key,value in (row.split('=',1) for row in item['Config']['Env'])}
        for key,value in env.items():argv+=['-e',key+'='+value]
        argv += [IMAGE,'/run/prepare1635.sh' if label=='client' else '/run/start-server110.sh']
        cid=command(argv)
        inspect=json.loads(command(['docker','inspect',cid]))[0]
        assert inspect['State']['Pid']==0 and not inspect['State']['Running']
        result[label]=dict(cid=cid,argv=argv,inspect=inspect)
    result.update(clones=clones,created_unix=time.time(),ssd_additional_budget_bytes=150*1024*1024,
                  persistent_bytes=sum(row['bytes'] for row in files(ROOT).values()),
                  ram_bytes=sum(row['bytes'] for row in files(RAM).values()),root_free=shutil.disk_usage(ROOT).free,
                  no_start=True)
    (ROOT/'staged110.private.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(client=result['client']['cid'],server=result['server']['cid'],persistent_bytes=result['persistent_bytes'],root_free=result['root_free'],no_start=True)))


if __name__=='__main__':main()
