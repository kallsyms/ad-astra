"""Existing bounded player assist, guarded source70, then existing once caller."""
import hashlib
import argparse
import json
from pathlib import Path
import shlex
import subprocess
import time

ROOT = '/home/nickgregory/d1-visual-semantics-20261026/environment-performance057'
TRACE = '.d1/performance057/live-decrypted_bap013.jsonl'
PINE_PORT = 28012
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--prepare-only', action='store_true',
                    help='Apply bounded assistance, then return for ordinary camera-only recipient qualification.')
args = parser.parse_args()


def remote(args, **kwargs):
    return subprocess.run(['ssh', '-T', 'epyc2', shlex.join(args)], check=True, **kwargs)


def ctl(*args):
    return remote(['python3', ROOT + '/ctl057.py', *args], capture_output=True, text=True)


identity = json.loads(remote(['cat', ROOT + '/evidence/setup057/native-identity013.json'], capture_output=True, text=True).stdout)
pid, start = identity['pid'], identity['start_ticks']
context = ('import sys,json;sys.path.insert(0,"/run/tools");'
           'from rpcs3ctl import PineClient;from rpcs3_assist_probe import process_identity,player_snapshot;'
           f'c=PineClient({PINE_PORT});assert process_identity()==({pid},{start});'
           'o=c.read("read32",0x01abc8ac);assert c.read("read32",o+0x90)==192;'
           'p,g=player_snapshot(c);print(json.dumps(dict(guardian=g,position=p["position"])))')
try:
    deadline = time.monotonic() + 180
    while True:
        try:
            cold = json.loads(remote(['docker', 'exec', 'd1-env-performance057-client', 'python3', '-c', context],
                                     capture_output=True, text=True).stdout)
            break
        except subprocess.CalledProcessError:
            if time.monotonic() >= deadline:
                raise
            time.sleep(1)
    world = time.monotonic()
    # The initial normal player/physics must qualify before the existing assist.
    physics = json.loads(ctl('memory', 'actor', '--physics-component', 'auto', '--ipc-port', str(PINE_PORT)).stdout)
    assert physics['physics']['owner'] == cold['guardian']
    code = ('from pathlib import Path;'
            'p=Path("/run/evidence/native013");assert p.is_dir()')
    remote(['docker', 'exec', 'd1-env-performance057-client', 'python3', '-c', code])
    remote(['docker', 'exec', 'd1-env-performance057-client', 'python3', '/run/tools/rpcs3_vitality_assist.py',
            '--scale', '100', '--output', '/run/evidence/native013/vitality-applied.json'])
    applied = json.loads(remote(['cat', ROOT + '/evidence/native013/vitality-applied.json'], capture_output=True, text=True).stdout)
    assert applied['pid'] == pid and applied['owner'] == cold['guardian']
    code = ('import subprocess,json,time;from pathlib import Path;'
            'out=Path("/run/evidence/native013/assist.log").open("xb");'
            'args=["python3","/run/tools/rpcs3_vitality_assist.py","--combined-seconds","90","--output","/run/evidence/native013/vitality-combined.jsonl"];'
            'p=subprocess.Popen(args,stdout=out,stderr=subprocess.STDOUT,start_new_session=True);time.sleep(.05);'
            's=Path("/proc/"+str(p.pid));stat=(s/"stat").read_text().split(") ",1)[1].split();'
            f'r=dict(pid=p.pid,start_ticks=int(stat[19]),cmdline=[x.decode() for x in (s/"cmdline").read_bytes().split(b"\\0")[:-1]],native_pid={pid},native_start_ticks={start});'
            'Path("/run/evidence/native013/assist-process.json").write_text(json.dumps(r))')
    remote(['docker', 'exec', 'd1-env-performance057-client', 'python3', '-c', code])
    # Parent authorizes the actual normal spawn; no hop, view search or movement.
    proof = dict(status='normal admitted cold192 owned physical observation; target may remain occluded',
                 cold=cold, cold_physics=physics, wall_seconds_since_world=time.monotonic() - world,
                 placement='normal admitted cold spawn; no player pose write', assistance='existing100x limits and bounded90s combined player-only refresh')
    blob = (json.dumps(proof, indent=2) + '\n').encode()
    code = ('from pathlib import Path;import sys;'
            'p=Path("' + ROOT + '/evidence/native013/standing-response013.json");'
            'assert not p.exists();p.write_bytes(sys.stdin.buffer.read())')
    remote(['python3', '-c', code], input=blob)
    if args.prepare_only:
        print('owned Current192 assistance ready; qualify visible recipient before invoking freeze_run013', flush=True)
    else:
        remote(['python3', ROOT + '/evidence/tools/freeze_run013.py'])
except BaseException:
    # Preserve every failure and restore only the exact owned assist receipt.
    code = ('from pathlib import Path;import subprocess;'
            'p=Path("/run/evidence/native013");'
            'subprocess.run(["python3","/run/evidence/tools/cleanup_assist013.py"],check=True) if (p/"assist-process.json").exists() and not (p/"assist-closure.json").exists() else None')
    try:
        remote(['docker', 'exec', 'd1-env-performance057-client', 'python3', '-c', code])
    finally:
        try:
            ctl('stop')
        finally:
            remote(['docker', 'stop', '--time', '5', 'd1-env-performance057-server', 'd1-env-performance057-client'])
    raise
