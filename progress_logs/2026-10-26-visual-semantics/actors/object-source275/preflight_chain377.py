"""Source375's exact code paths: isolated CLI/import checks before native boot."""
import hashlib
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/object-source375')
RAM = Path('/dev/shm/d1-object-source375-252')
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'

GUEST = r'''
import hashlib,json,subprocess
base='/run/observers/actors/object-source275'
commands=[
 ('reader',['python3',base+'/read_source284.py','prepare','--tools','/run/tools','--pid','43','--start','1','--guardian','1','--character','2000000021f35ec8','--binding','/run/observations/binding289.json','--output','/run/observations/prepare289.json','--help']),
 ('journal_replay',['python3',base+'/replay_source286.py','--tools','/run/tools','--sample','/run/observations/prepare289.json','--binding','/run/observations/binding289.json','--output','/run/observations/replay289.json','--help']),
 ('sampler',['python3',base+'/sample_source287.py','--binding','/run/observations/binding289.json','--output','/run/observations/source-actualsource377/samples.jsonl','--seconds','88','--help']),
 ('view',['python3',base+'/capture_view291.py','--proof','/run/observations/proof289.json','--label','own','--help']),
 ('caller',['python3',base+'/call_source288.py','--root','/run/host-root','--proof','/run/observations/proof289.json','--views','/run/observations/reviewed-views.json','--tools','/run/tools','--run-id','actualsource377','--help']),
 ('camera',['python3','/run/tools/rpcs3ctl.py','memory','actor','--expect-angles','0','0','--angles','1','0','--output','/run/observations/camera.json','--help']),
 ('known_floor',['python3','/run/tools/rpcs3ctl.py','memory','actor','--physics-component','auto','--expect','-686.636474609375','806.1567993164062','-1134.5277099609375','--expect-angles','0','0','--position','-608.0421752929688','788.9767456054688','-1132.689453125','--output','/run/observations/floor.json','--help']),
 ('ordinary_digital',['python3','/run/tools/rpcs3ctl.py','pad','press','triangle','--duration','.12','--help']),
 ('ordinary_analog',['python3','/run/tools/rpcs3ctl.py','pad','stick','right','--x','.08','--y','0','--duration','.12','--help']),
 ('original',['python3','/run/tools/rpcs3ctl.py','screenshot','/run/observations/source-original.png','--full-screen','--help']),
 ('recorder_encoder',['ffmpeg','-hide_banner','-h','encoder=libx264']),
]
records=[]
for label,argv in commands:
 result=subprocess.run(argv,cwd=base,capture_output=True,text=True,timeout=10)
 records.append(dict(label=label,command=argv,returncode=result.returncode,stdout=result.stdout,stderr=result.stderr))
 if result.returncode:
  print(json.dumps(dict(status='FAIL',checks=records)))
  raise SystemExit(1)
import bounded_recording077 as recorder
from call_source288 import STOP_SAMPLER
for label,source in [('recorder_start',recorder.START_SCRIPT),('recorder_stop',recorder.STOP_SCRIPT),('sampler_stop',STOP_SAMPLER)]:
 compile(source,label,'exec')
 records.append(dict(label=label,status='compile_only_no_execution',sha256=hashlib.sha256(source.encode()).hexdigest()))
from decode_source285 import RecordDecoder
RecordDecoder('/run/native.elf')
records.append(dict(label='actual_namespace_native_decoder',status='canonical_ELF_preload_PASS'))
print(json.dumps(dict(status='PASS',checks=records,limits='CLI/import/encoder/syntax/ELF only; no profile/game/display/PINE/network/GPU/request supplied. PID/start/guardian placeholders exercise syntax only; fresh actual values are required later.')))
'''


def main():
    environment = json.loads((ROOT / 'runtime-env.json').read_text())
    environment['PYTHONPATH'] = '/run/tools:/run/observers/actors/object-source275'
    command = ['docker', 'run', '--rm', '--name', 'd1-source-chain377-cpu', '--network', 'none',
               '--read-only', '--cap-drop', 'ALL', '--memory', '512m', '--cpus', '1',
               '--tmpfs', '/tmp:rw,nosuid,nodev,size=32m', '--workdir',
               '/run/observers/actors/object-source275']
    for key, value in sorted(environment.items()):
        command += ['-e', key + '=' + value]
    for source, target in [(RAM / 'tools', '/run/tools'), (RAM / 'observers', '/run/observers'),
                           (RAM / 'native/EBOOT.1.24.ca.elf', '/run/native.elf')]:
        command += ['--mount', f'type=bind,src={source},dst={target},readonly']
    command += [IMAGE, 'python3', '-c', GUEST]
    started = time.time()
    result = subprocess.run(command, capture_output=True, text=True, timeout=60)
    receipt = dict(command=command, started_unix=started, finished_unix=time.time(),
                   returncode=result.returncode, stderr=result.stderr,
                   result=json.loads(result.stdout) if result.stdout.strip() else None,
                   source_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest())
    output = ROOT / 'evidence/chain377.json'
    output.write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(dict(status='PASS' if not result.returncode else 'FAIL', receipt=str(output),
                          sha256=hashlib.sha256(output.read_bytes()).hexdigest())))
    raise SystemExit(result.returncode)


if __name__ == '__main__':
    main()
