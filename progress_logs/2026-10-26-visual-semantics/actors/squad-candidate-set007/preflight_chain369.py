"""Check the frozen chain's real CLI imports in a read-only, isolated image."""
import hashlib
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate353')
RAM = Path('/dev/shm/d1-candidate353-252')
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'

GUEST = r'''
import hashlib,json,subprocess,sys
from pathlib import Path
base='/run/observers/actors/squad-candidate-set007'
ai='/run/observers/actors/ai-objective-reference003'
commands=[
 ('sampler',['python3',base+'/sample_candidate247.py','--binding','/run/evidence/native-binding011.json','--output','/run/observations/candidate-actual366/samples-0.jsonl','--seconds','74','--help']),
 ('fresh_reader',['python3',base+'/read_candidate246.py','--pid','43','--character','2000000021f35ec8','--binding','/run/evidence/native-binding011.json','--output','/run/observations/candidate-actual366/resume-0.json','--help']),
 ('camera',['python3','/run/tools/rpcs3ctl.py','memory','actor','--expect-angles','0','0','--angles','1','0','--output','/run/observations/candidate-actual366/camera-1.json','--help']),
 ('known_floor',['python3','/run/tools/rpcs3ctl.py','memory','actor','--physics-component','auto','--expect','-686.636474609375','806.1567993164062','-1134.5277099609375','--expect-angles','0','0','--position','-671.6680297851562','825.4554443359375','-1134.1439208984375','--output','/run/observations/candidate-actual366/floor-B-left-entry.json','--help']),
 ('original',['python3','/run/tools/rpcs3ctl.py','screenshot','/run/observations/candidate-actual366/A-selection-810964df-at-1-original.png','--full-screen','--help']),
 ('ready',['python3',base+'/enter_ready155.py','--output','/run/observations/ready331','--seconds','180','--help']),
 ('cleanup',['python3',base+'/cleanup_assist158.py','--ready','/run/observations/ready331','--output','/run/observations/cleanup.json','--help']),
 ('scale',['python3','/run/tools/rpcs3_vitality_assist.py','--scale','100','--output','/run/observations/scale.json','--help']),
 ('refresh',['python3','/run/tools/rpcs3_vitality_assist.py','--combined-seconds','180','--output','/run/observations/refresh.jsonl','--help']),
 ('restore',['python3','/run/tools/rpcs3_vitality_assist.py','--restore','/run/observations/scale.json','--output','/run/observations/restored.json','--help']),
 ('ffmpeg',['ffmpeg','-hide_banner','-h','encoder=libx264']),
]
records=[]
for label,argv in commands:
 p=subprocess.run(argv,cwd=base,capture_output=True,text=True,timeout=10)
 records.append(dict(label=label,argv=argv,returncode=p.returncode,stdout=p.stdout,stderr=p.stderr))
 if p.returncode:print(json.dumps({'status':'FAIL','checks':records}));raise SystemExit(1)
import bounded_recording077 as recorder
from call_reference009 import SAMPLER_STOP_SCRIPT
anonymous={'recorder_start':recorder.START_SCRIPT,'recorder_stop':recorder.STOP_SCRIPT,
 'sampler_stop':SAMPLER_STOP_SCRIPT.replace('sample_reference005.py','sample_candidate247.py')}
for label,source in anonymous.items():
 compile(source,label,'exec')
 records.append(dict(label=label,status='exact_script_imports_and_syntax_compile_only',sha256=hashlib.sha256(source.encode()).hexdigest()))
print(json.dumps({'status':'PASS','checks':records,'limits':'--help imports/argparse and recorder encoder/syntax only; no PINE/native read, display, input, memory writes, requests, profiles, game files or network supplied'}))
'''


def main():
    environment = json.loads((ROOT / 'runtime-env.json').read_text())
    environment['PYTHONPATH'] = '/run/tools:/run/observers/actors/squad-candidate-set007:/run/observers/actors/ai-objective-reference003'
    command = ['docker', 'run', '--rm', '--name', 'd1-candidate-chain369-cpu', '--network', 'none',
               '--read-only', '--cap-drop', 'ALL', '--memory', '512m', '--cpus', '1',
               '--tmpfs', '/tmp:rw,nosuid,nodev,size=32m', '--workdir',
               '/run/observers/actors/squad-candidate-set007']
    for key, value in sorted(environment.items()):
        command += ['-e', key + '=' + value]
    for source, target in [(RAM / 'tools', '/run/tools'), (RAM / 'observers', '/run/observers')]:
        command += ['--mount', f'type=bind,src={source},dst={target},readonly']
    command += [IMAGE, 'python3', '-c', GUEST]
    started = time.time()
    result = subprocess.run(command, capture_output=True, text=True, timeout=60)
    receipt = dict(command=command, start_unix=started, finished_unix=time.time(),
                   returncode=result.returncode, stderr=result.stderr,
                   result=json.loads(result.stdout) if result.stdout.strip() else None,
                   source_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest())
    output = ROOT / 'evidence/chain369.json'
    output.write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(dict(status='PASS' if not result.returncode else 'FAIL', receipt=str(output),
                          sha256=hashlib.sha256(output.read_bytes()).hexdigest())))
    raise SystemExit(result.returncode)


if __name__ == '__main__':
    main()
