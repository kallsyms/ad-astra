#!/usr/bin/env python3
"""Run the existing bare/loaded clock sampler; close only this short helper/video."""
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime/evidence')
OUT = ROOT / 'probe/ownerteam-clock-preflight007'
CLIENT = 'd1-visual-semantics-actors-20261026-client'
DOCKER = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
          '-e', 'PYTHONPATH=/run/evidence/tools:/run/tools', CLIENT]


def call(label, command, timeout=30):
    began = time.time()
    result = subprocess.run(command, capture_output=True, text=True, timeout=timeout)
    with (OUT / 'clock-pair-commands.jsonl').open('a') as stream:
        stream.write(json.dumps(dict(label=label, begin=began, end=time.time(),
            command=command, returncode=result.returncode, stdout=result.stdout, stderr=result.stderr)) + '\n')
    result.check_returncode()
    return result


def main():
    process = json.loads((OUT / 'process.json').read_text())
    assert not (OUT / 'clock-A-no-helper-no-recorder.json').exists()
    guest = '/run/evidence/probe/ownerteam-clock-preflight007'
    sampler = DOCKER + ['python3', '/run/evidence/tools/sample_moon_clock_preflight006.py',
        '--pid', str(process['pid']), '--start-ticks', str(process['start_ticks']),
        '--character', '0x200000000ef35ec8', '--output']
    call('bare-native-clock', sampler + [guest + '/clock-A-no-helper-no-recorder.json'])
    helper = None
    record = OUT / 'recording-B.json'
    try:
        code = """from pathlib import Path
import subprocess,json
out=Path(%r);out.mkdir()
argv=['python3','/run/tools/rpcs3_vitality_assist.py','--combined-seconds','60','--output',str(out/'combined-B.jsonl')]
log=(out/'combined-B.log').open('x');p=subprocess.Popen(argv,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
start=int(Path('/proc/'+str(p.pid)+'/stat').read_text().rsplit(')',1)[1].split()[19])
print(json.dumps(dict(pid=p.pid,start_ticks=start,argv=argv)))
""" % (guest + '/native')
        helper = json.loads(call('cached-combined-start', DOCKER + ['python3', '-c', code]).stdout)
        (OUT / 'combined-B-handle.json').write_text(json.dumps(helper, indent=2) + '\n')
        call('record-B-start', ['python3', str(ROOT / 'tools/record_local_docker.py'), 'start',
            '--metadata', str(record), '--host', 'a7950x', '--container', CLIENT])
        call('loaded-native-clock', sampler + [guest + '/clock-B-cached-helper-recorder.json'])
    finally:
        if helper is not None:
            code = """from pathlib import Path
import os,json,time,signal
h=%r;p=Path('/proc')/str(h['pid'])
def state():
 if not p.exists():return 'exited'
 fields=(p/'stat').read_text().rsplit(')',1)[1].split()
 if int(fields[19])!=h['start_ticks']:raise RuntimeError('owned helper PID lifetime changed')
 if fields[0]=='Z':return 'Z'
 if 'rpcs3_vitality_assist.py' not in (p/'cmdline').read_bytes().decode().replace(chr(0),' '):raise RuntimeError('owned helper command changed')
 return fields[0]
before=state()
if before not in ('exited','Z'):os.kill(h['pid'],signal.SIGTERM)
deadline=time.monotonic()+3
while state() not in ('exited','Z') and time.monotonic()<deadline:time.sleep(.05)
after=state();print(json.dumps(dict(before=before,after=after,handle=h)))
assert after in ('exited','Z')
""" % helper
            call('cached-combined-stop', DOCKER + ['python3', '-c', code])
        if record.exists() and json.loads(record.read_text())['status'] == 'recording':
            call('record-B-finish', ['python3', str(ROOT / 'tools/record_local_docker.py'), 'finish',
                '--metadata', str(record), '--output', str(ROOT / 'client/ownerteam-clock-preflight007-B-original.mp4')])
    a = json.loads((OUT / 'clock-A-no-helper-no-recorder.json').read_text())
    b = json.loads((OUT / 'clock-B-cached-helper-recorder.json').read_text())
    print(json.dumps(dict(bare=a['native_per_wall'], loaded=b['native_per_wall'],
        comfortably_fast=min(a['native_per_wall'], b['native_per_wall']) >= .85)))


if __name__ == '__main__':
    main()
