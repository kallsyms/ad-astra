"""Stage the assigned minimal Monitor pair from exact closed184 inputs."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-restart190')
RAM = Path('/dev/shm/d1-monitor-restart190-pair')
OLD_RAM = '/run/user/1000/d1-monitor-inspect047-pair'
OLD_ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-inspect047')
NETWORK = 'd1-equipment-monitor-inspect047'
BINARY_SHA = '5eb4ac8f80b82e279d2d2a187e3dda209e0864a7ca88f1bbbfbbc78be4689ca0'
DB_SHA = '557a201979b7805a8d9c3dba1274f7e0abe90cfdd15bb8a4e946e52625c6b38d'


def run(args):
    return subprocess.check_output(args, text=True)


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def bind(args, source, target, writable):
    assert Path(source).exists(), 'missing exact mount source '+str(source)
    args.extend(['-v', str(source)+':'+target+('' if writable else ':ro')])


def main():
    manifest = json.loads((RAM/'restore190.private.json').read_text())
    for row in manifest['members']:
        name = row['name'].removeprefix('ram/')
        if row['name'].startswith('persistent/'):
            name = '_source/closed-inspect184.private.json'
        assert digest(RAM/name) == row['sha256'], 'restored source hash differs'
    assert digest(RAM/'bin/server127') == BINARY_SHA
    prior = json.loads((RAM/'_source/closed-inspect184.private.json').read_text())
    old = {r['Name'].removeprefix('/d1-equipment-monitor047-').removesuffix('127'): r for r in prior}
    assert set(old) == {'server', 'leader', 'follower'}
    for row in old.values():
        actual = json.loads(run(['docker','inspect',row['Id']]))[0]
        assert actual['State']['Pid'] == 0 and not actual['State']['Running']
    source = OLD_ROOT/'server/final184.sqlite'
    assert digest(source) == DB_SHA
    destination = ROOT/'server/working.sqlite'
    assert not destination.exists()
    src = sqlite3.connect('file:'+str(source)+'?mode=ro', uri=True)
    dst = sqlite3.connect(destination)
    try:
        src.backup(dst)
        assert dst.execute('pragma integrity_check').fetchall() == [('ok',)]
        assert not dst.execute('pragma foreign_key_check').fetchall()
        assert list(src.iterdump()) == list(dst.iterdump()), 'backup gameplay/schema content differs'
        tables = {r[0]: dst.execute('select count(*) from "'+r[0].replace('"','""')+'"').fetchone()[0]
                  for r in dst.execute("select name from sqlite_master where type='table' order by name")}
    finally:
        dst.close()
        src.close()
    assert digest(source) == DB_SHA
    shutil.copy2(OLD_ROOT/'server/bindings.json', ROOT/'server/bindings.json')
    (ROOT/'setup/backup190.json').write_text(json.dumps(dict(
        source_sha256=DB_SHA, method='SQLite backup API, both connections explicitly closed',
        complete_SQL_dump_equal=True, integrity='ok', foreign_keys=[], tables=tables),indent=2)+'\n')
    shutil.copy2(RAM/'_source/closed-inspect184.private.json',ROOT/'setup/source-inspect184.private.json')
    for who in ('leader','follower'):
        for suffix in ('evidence','.d1','observations','helpers'):
            (RAM/who/suffix).mkdir(exist_ok=True)
        for suffix in ('cache/xdg','cache/nvidia','client/rpcs3/cache','client/rpcs3/dev_hdd1'):
            (RAM/who/suffix).mkdir(parents=True,exist_ok=True)
        for path in (RAM/'helpers').iterdir():
            if path.is_file():
                shutil.copy2(path,RAM/who/'helpers'/path.name)
    (RAM/'traces190').mkdir()
    runtime = RAM/'server-runtime127'
    start = (runtime/'start-server131.sh').read_text()
    assert '-shared-tower' in start and '172.30.186.10:30001' in start
    (runtime/'start-server190.sh').write_text(start.replace('stdout127.log','stdout190.log'))
    names = {who:'d1-equipment-monitor190-'+who for who in ('server','leader','follower')}
    assert not set(names.values()).intersection(run(['docker','ps','-a','--format','{{.Names}}']).splitlines())
    network = json.loads(run(['docker','network','inspect',NETWORK]))[0]
    for cid in list((network.get('Containers') or {})):
        endpoint = json.loads(run(['docker','inspect',cid]))[0]
        assert endpoint['Name'].startswith('/d1-equipment-monitor047-')
        assert endpoint['State']['Pid'] == 0 and not endpoint['State']['Running']
        run(['docker','network','disconnect','--force',NETWORK,cid])
    assert not json.loads(run(['docker','network','inspect',NETWORK]))[0].get('Containers')
    certs = next(m['Source'] for m in old['server']['Mounts'] if m['Destination']=='/run/certs')
    args = ['docker','create','--name',names['server'],'--network',NETWORK,'--ip','172.30.186.10',
            '--cap-add','NET_ADMIN','--label','d1.owner=visual_equipment_resume',
            '--log-opt','max-size=4m','--log-opt','max-file=2','--entrypoint','/bin/bash']
    for source,target,writable in ((runtime,'/run',True),(RAM/'bin/server127','/run/server127',False),
                                  (ROOT/'server','/run/server',True),(RAM/'traces190','/run/active-traces',True),
                                  (certs,'/run/certs',False)):
        bind(args,source,target,writable)
    args.extend([old['server']['Image'],'/run/start-server190.sh'])
    created = {'server':run(args).strip()}
    for who,address in (('leader','172.30.186.20'),('follower','172.30.186.21')):
        donor = old[who]
        args = ['docker','create','--name',names[who],'--network',NETWORK,'--ip',address,
                '--gpus','all','--runtime','runc','--memory','12g','--shm-size','2g',
                '--cap-add','SYS_PTRACE','--security-opt','seccomp=unconfined',
                '--label','d1.owner=visual_equipment_resume','--log-opt','max-size=4m','--log-opt','max-file=2',
                '--entrypoint','/bin/bash']
        for variable in donor['Config']['Env']:
            args.extend(['-e',variable])
        for device in donor['HostConfig']['Devices']:
            args.extend(['--device',':'.join([device['PathOnHost'],device['PathInContainer'],device['CgroupPermissions']])])
        for mount in donor['Mounts']:
            source = mount['Source']
            if source.startswith(OLD_RAM+'/'):
                source = str(RAM)+source[len(OLD_RAM):]
            bind(args,source,mount['Destination'],mount['RW'])
        args.extend([donor['Image'],'/run/prepare-client047.sh'])
        created[who] = run(args).strip()
        actual = json.loads(run(['docker','inspect',created[who]]))[0]
        assert actual['HostConfig']['DeviceRequests'] == donor['HostConfig']['DeviceRequests']
        assert len(actual['HostConfig']['Devices']) == 5
    receipt = dict(kind='monitor190-staged',containers=created,names=names,
        root=str(ROOT),ram=str(RAM),network=NETWORK,normal_binary_sha256=BINARY_SHA,
        source_runtime_files=manifest['files'],source_runtime_bytes=manifest['bytes'],
        database_backup='backup190.json',no_native_started=True,
        disk_free=shutil.disk_usage(ROOT).free,ram_free=shutil.disk_usage(RAM).free)
    (ROOT/'setup/staged190.json').write_text(json.dumps(receipt,indent=2)+'\n')
    (ROOT/'setup/created-inspect190.private.json').write_text(run(['docker','inspect',*created.values()]))
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
