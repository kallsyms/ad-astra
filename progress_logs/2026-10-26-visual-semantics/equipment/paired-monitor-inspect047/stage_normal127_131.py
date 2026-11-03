"""Create fresh containers for the reviewed normal127 successor; do not boot."""

import hashlib
import json
from pathlib import Path
import shutil
import subprocess


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-inspect047')
RAM = Path('/run/user/1000/d1-monitor-inspect047-pair')
NETWORK = 'd1-equipment-monitor-inspect047'
BINARY_SHA = '5eb4ac8f80b82e279d2d2a187e3dda209e0864a7ca88f1bbbfbbc78be4689ca0'


def run(arguments):
    return subprocess.check_output(arguments, text=True)


def bind(arguments, source, target, writable):
    if not Path(source).exists():
        raise RuntimeError('missing exact mount source '+str(source))
    arguments.extend(['-v', str(source)+':'+target+('' if writable else ':ro')])


def main():
    holder = json.loads((ROOT/'setup/holder-renew128.json').read_text())
    assert int(Path('/proc/'+str(holder['pid'])+'/stat').read_text().split()[21]) == holder['start_ticks']
    assert (RAM/'holder-sentinel').read_text().strip() == 'monitor047-owned-holder'
    assert hashlib.sha256((RAM/'bin/server127').read_bytes()).hexdigest() == BINARY_SHA
    prior = json.loads((ROOT/'setup/closed566-inspect130.private.json').read_text())
    old = {entry['Name'].removeprefix('/d1-equipment-monitor047-'): entry for entry in prior}
    for entry in old.values():
        actual = json.loads(run(['docker', 'inspect', entry['Id']]))[0]
        assert actual['State']['Pid'] == 0 and not actual['State']['Running']
    names = {'server': 'd1-equipment-monitor047-server127',
             'leader': 'd1-equipment-monitor047-leader127',
             'follower': 'd1-equipment-monitor047-follower127'}
    existing = set(run(['docker', 'ps', '-a', '--format', '{{.Names}}']).splitlines())
    assert not existing.intersection(names.values())
    runtime = RAM/'server-runtime127'
    traces = RAM/'traces127'
    assert not runtime.exists() and not traces.exists()
    runtime.mkdir()
    traces.mkdir()
    shutil.copy2(RAM/'server-runtime/configure-addresses047.py', runtime/'configure-addresses047.py')
    start = (RAM/'server-runtime/start-server047.sh').read_text()
    assert '-shared-tower' in start and '172.30.186.10:30001' in start
    start = start.replace('/run/server566', '/run/server127').replace('stdout047.log', 'stdout127.log')
    (runtime/'start-server131.sh').write_text(start)
    for entry in old.values():
        if NETWORK in entry['NetworkSettings']['Networks']:
            # Only our already-closed leg loses its old endpoint reservation.
            result = subprocess.run(['docker', 'network', 'disconnect', '--force', NETWORK, entry['Id']],
                                    capture_output=True, text=True)
            if result.returncode and 'not connected' not in result.stderr:
                raise RuntimeError(result.stderr)
    network = json.loads(run(['docker', 'network', 'inspect', NETWORK]))[0]
    assert not network.get('Containers'), 'owned old namespace still has active endpoints'
    certificates = next(m['Source'] for m in old['server']['Mounts'] if m['Destination'] == '/run/certs')
    args = ['docker', 'create', '--name', names['server'], '--network', NETWORK,
            '--ip', '172.30.186.10', '--cap-add', 'NET_ADMIN',
            '--label', 'd1.owner=visual_equipment_resume', '--label', 'd1.leg=normal127',
            '--log-opt', 'max-size=4m', '--log-opt', 'max-file=2', '--entrypoint', '/bin/bash']
    for source, target, writable in [(runtime, '/run', True), (RAM/'bin/server127', '/run/server127', False),
                                     (ROOT/'server', '/run/server', True), (traces, '/run/active-traces', True),
                                     (certificates, '/run/certs', False)]:
        bind(args, source, target, writable)
    args.extend([old['server']['Image'], '/run/start-server131.sh'])
    created = {'server': run(args).strip()}
    for who, address in [('leader', '172.30.186.20'), ('follower', '172.30.186.21')]:
        donor = old[who]
        args = ['docker', 'create', '--name', names[who], '--network', NETWORK, '--ip', address,
                '--gpus', 'all', '--runtime', 'runc', '--memory', '12g', '--shm-size', '2g',
                '--cap-add', 'SYS_PTRACE', '--security-opt', 'seccomp=unconfined',
                '--label', 'd1.owner=visual_equipment_resume', '--label', 'd1.leg=normal127',
                '--log-opt', 'max-size=4m', '--log-opt', 'max-file=2', '--entrypoint', '/bin/bash']
        for variable in donor['Config']['Env']:
            args.extend(['-e', variable])
        for device in donor['HostConfig']['Devices']:
            args.extend(['--device', ':'.join([device['PathOnHost'], device['PathInContainer'], device['CgroupPermissions']])])
        for mount in donor['Mounts']:
            bind(args, mount['Source'], mount['Destination'], mount['RW'])
        args.extend([donor['Image'], '/run/prepare-client047.sh'])
        created[who] = run(args).strip()
        actual = json.loads(run(['docker', 'inspect', created[who]]))[0]
        assert actual['HostConfig']['DeviceRequests'] == donor['HostConfig']['DeviceRequests']
        assert len(actual['HostConfig']['Devices']) == 5
    receipt = dict(id='reviewed-normal127-staged131', containers=created, names=names,
                   source_review='root476', binary_sha256=BINARY_SHA, profile_reuse='owned closed serial reuse',
                   prior_cids={who: entry['Id'] for who, entry in old.items()}, no_native_started=True,
                   root_free=shutil.disk_usage(ROOT).free, ram_free=shutil.disk_usage(RAM).free)
    (ROOT/'setup/staged131.json').write_text(json.dumps(receipt, indent=2)+'\n')
    (ROOT/'setup/created-inspect131.private.json').write_text(run(['docker', 'inspect', *created.values()]))
    print(json.dumps(receipt, indent=2))


if __name__ == '__main__':
    main()
