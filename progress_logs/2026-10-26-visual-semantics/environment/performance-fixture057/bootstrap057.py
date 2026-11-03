"""Approved057 bootstrap: own containers and image/tool canary, no native boot."""
import hashlib
import json
from pathlib import Path
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-performance057')
NETWORK = 'd1-visual-semantics-identity-hair-rsx001'
CLIENT, SERVER = 'd1-env-performance057-client', 'd1-env-performance057-server'


def run(argv):
    return subprocess.check_output(argv, text=True).strip()


def main():
    prep = json.loads((ROOT / 'evidence/setup057/offline-preparation057.json').read_text())
    image = prep['image']
    for name in (CLIENT, SERVER):
        assert subprocess.run(['docker', 'inspect', name], capture_output=True).returncode != 0
    environment = json.loads((ROOT / 'runtime057.json').read_text())
    common = ['docker', 'create', '--label', 'd1.trial=environment-performance057', '--network', NETWORK,
              '-v', f'{ROOT}:/run', '--entrypoint', '/bin/bash']
    client = common + ['--name', CLIENT, '--ip', '172.30.233.20', '--device', '/dev/dri',
                       '--cap-add', 'SYS_PTRACE', '--shm-size', '2g']
    mounts = [
        ('/home/nickgregory/d1-strikes-20261008/game/dev_flash', '/run/client/rpcs3/dev_flash', 'ro'),
        ('/home/nickgregory/d1-strikes-20261008/game/dev_hdd0/game/NPUB31202', '/run/client/rpcs3/dev_hdd0/game/NPUB31202', 'ro'),
        ('/home/nickgregory/d1-presentation-pass-20261017/strikes/native-nexus/client/profile/dev_hdd0/home/00000001/exdata', '/run/client/rpcs3/dev_hdd0/home/00000001/exdata', 'ro'),
        ('/home/nickgregory/d1-visual-semantics-20261026/environment/bin/rpcn34/rpcs3', '/run/bin/rpcn34/rpcs3', 'ro'),
        (str(ROOT / 'cache'), '/root/.cache/rpcs3', 'rw'),
    ]
    for source, destination, mode in mounts:
        assert Path(source).exists()
        client += ['-v', f'{source}:{destination}:{mode}']
    for key, value in environment.items():
        client += ['-e', f'{key}={value}']
    client += [image, '-lc', 'exec sleep infinity']
    server = common + ['--name', SERVER, '--ip', '172.30.233.10', '--cap-add', 'NET_ADMIN',
                        '-v', '/home/nickgregory/d1-presentation-pass-20261017/strikes/native-nexus/certs:/run/certs:ro',
                        image, '/run/start-server057.sh']
    cid = run(client)
    run(['docker', 'start', cid])
    canary = run(['docker', 'exec', cid, 'python3', '-c',
                  'import PIL,yaml,sys;sys.path.insert(0,"/run/tools");'
                  'import rpcs3ctl,rpcs3_memory,rpcs3_assist_probe;print("image imports pass")'])
    run(['docker', 'exec', cid, 'ffmpeg', '-version'])
    # The dependency image contains an old stopped Xvfb layer. Remove only its
    # exact dead :99 lock/socket after checking no Xvfb exists in this container.
    recovery = '''import pathlib,json
active=[]
for p in pathlib.Path('/proc').iterdir():
 if p.name.isdigit():
  try:
   if (p/'comm').read_text().strip()=='Xvfb':active.append(int(p.name))
  except (FileNotFoundError,ProcessLookupError):pass
assert not active,active
old={}
for name in ['/tmp/.X99-lock','/tmp/.X11-unix/X99']:
 p=pathlib.Path(name)
 if p.exists():
  old[name]='removed dead copied lock/socket';p.unlink()
print(json.dumps(dict(active_before=active,removed=old)))
'''
    recovered = json.loads(run(['docker', 'exec', cid, 'python3', '-c', recovery]))
    run(['docker', 'exec', '-d', cid, '/bin/bash', '/run/prepare-client057.sh'])
    sid = run(server)
    run(['docker', 'start', sid])
    receipt = dict(status='owned containers bootstrapped; no native game started', client_id=cid, server_id=sid,
                   image=image, canary=canary, dead_xvfb_recovery=recovered,
                   argv=dict(client=client, server=server),
                   reader_sha256=hashlib.sha256((ROOT / 'evidence/tools/read_performance057.py').read_bytes()).hexdigest())
    (ROOT / 'evidence/setup057/bootstrap057.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps({k: v for k, v in receipt.items() if k != 'argv'}))


if __name__ == '__main__':
    main()
