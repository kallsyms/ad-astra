"""Create only the new owned234 Revision048 pair from the closed040 recipes."""
from pathlib import Path
import hashlib
import json
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-cinematic-revision048')
OLD = ROOT.with_name('environment-cinematic-source042')
CLIENT, SERVER = 'd1-env-revision048-client', 'd1-env-revision048-server'


def docker(*args):
    return subprocess.check_output(['docker', *args], text=True)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    originals = [json.loads(docker('inspect', name))[0] for name in ('d1-env-source042-client', 'd1-env-source042-server')]
    assert all(x['State']['Pid'] == 0 and not x['State']['Running'] for x in originals)
    assert not docker('ps', '-q', '--filter', 'name=^d1-env-revision048-').strip()
    assert not subprocess.check_output(['nvidia-smi', '--query-compute-apps=pid', '--format=csv,noheader'], text=True).strip()
    ROOT.mkdir(exist_ok=True)
    for sub in ('entry', 'client/rpcs3/input_configs/global', 'server', 'bin/rpcn34', 'setup',
                'evidence/setup', 'evidence/server', 'evidence/native', 'evidence/client',
                'evidence/environment-live-v3/server', 'evidence/block048/requests',
                'evidence/block048/client', 'evidence/block048/native'):
        (ROOT/sub).mkdir(parents=True, exist_ok=True)
    (ROOT/'evidence/environment-live-v3/server/probe.jsonl').touch(exist_ok=False)
    source_db = OLD/'server/source042.sqlite'
    output_db = ROOT/'server/revision048.sqlite'
    source = sqlite3.connect('file:'+str(source_db)+'?mode=ro', uri=True)
    output = sqlite3.connect(output_db)
    def logical_hash(connection):
        state = hashlib.sha256()
        for line in connection.iterdump():
            state.update(line.encode())
            state.update(b'\n')
        return state.hexdigest()
    if output_db.stat().st_size == 0:
        source.backup(output)
    assert logical_hash(source)==logical_hash(output), 'disposable clone differs logically from stopped source'
    output.close()
    source.close()
    # Copy only own row3 profile identity/config/input. Keep all old evidence,
    # profile directories and caches untouched; standard50 tools remain read-only.
    for relative in ('config.yml', 'rpcn.yml', 'input_configs/global/Default.yml'):
        source_path = OLD/'client/rpcs3'/relative
        target = ROOT/'client/rpcs3'/relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source_path, target)
    shutil.copy2(OLD/'server/bindings042.json', ROOT/'server/bindings048.json')
    shutil.copy2(OLD/'configure_addresses.py', ROOT/'configure_addresses.py')
    shutil.copy2(OLD/'runtime042.json', ROOT/'runtime048.json')
    for name in (CLIENT, SERVER):
        if subprocess.run(['docker', 'inspect', name], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0:
            raise RuntimeError('new owned container name already exists')
    specs = []
    for old, name, ip, script in zip(originals, (CLIENT, SERVER), ('172.30.234.20', '172.30.234.10'), ('prepare-client048.sh', 'start-server048.sh')):
        argv = ['docker', 'create', '--name', name, '--network', 'd1-visual-semantics-environment-reset234', '--ip', ip,
                '--entrypoint', '/bin/bash']
        if name == CLIENT:
            argv += ['--gpus', 'all', '--ipc', 'private', '--shm-size', '2g', '--cap-add', 'SYS_PTRACE',
                     '--tmpfs', '/var/lib/apt/lists:rw,size=512m', '--tmpfs', '/var/cache/apt:rw,size=128m']
            for device in old['HostConfig']['Devices']:
                assert Path(device['PathOnHost']).is_char_device()
                argv += ['--device', device['PathOnHost']+':'+device['PathInContainer']+':rwm']
            for item in old['Config']['Env']:
                argv += ['-e', item]
        else:
            argv += ['--cap-add', 'NET_ADMIN']
        for mount in old['Mounts']:
            assert mount['Type'] == 'bind'
            src = mount['Source']
            if mount['Destination'] != '/run/tools' and (src == str(OLD) or src.startswith(str(OLD)+'/')):
                src = str(ROOT)+src[len(str(OLD)):]
            assert Path(src).exists()
            argv += ['-v', src+':'+mount['Destination']+('' if mount['RW'] else ':ro')]
        argv += [old['Image'], '/run/'+script]
        container = subprocess.check_output(argv, text=True).strip()
        specs.append(dict(name=name, container=container, image=old['Image'], argv=argv))
    receipt = dict(status='new owned pair created; neither started', namespace=234, RPCN_row=3,
        source_db_sha256=digest(source_db), copy_db_sha256=digest(output_db), copied_profile_files=3,
        no_cache_copy=True, no_earned_checkpoint=True, normal_field_access_879_already_true=True, specs=specs)
    (ROOT/'setup/staging048.json').write_text(json.dumps(receipt, indent=2)+'\n')
    print(json.dumps(dict(status=receipt['status'], containers=[x['name'] for x in specs], no_native=True)))


if __name__ == '__main__':
    main()
