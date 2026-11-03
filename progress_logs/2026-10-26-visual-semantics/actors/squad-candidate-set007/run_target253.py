import json,time,subprocess,hashlib
from pathlib import Path
p=Path('/dev/shm/d1-candidate-guard253')
argv=['docker','run','--rm','--network','none','--cpus','1','--memory','512m','--entrypoint','python3','-e','PYTHONDONTWRITEBYTECODE=1','-e','CANDIDATE_NATIVE_ELF=/native.elf','-e','PYTHONPATH=/run/tools:/run/observers/actors/squad-candidate-set007','--mount','type=bind,src=/run/user/1000/d1-crota-candidate203-252/tools,dst=/run/tools,readonly','--mount','type=bind,src='+str(p)+',dst=/run/observers,readonly','--mount','type=bind,src=/run/user/1000/d1-crota-candidate203-252/native/EBOOT.1.24.ca.elf,dst=/native.elf,readonly','sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328','/run/observers/actors/squad-candidate-set007/target_runner253.py']
a=time.time()
r=subprocess.run(argv,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
(p/'target253.log').write_bytes(r.stdout)
result=dict(status='PASS' if r.returncode==0 else 'FAIL',exit=r.returncode,argv=argv,start_unix=a,end_unix=time.time(),network='none',GPU=False,profile_mounts=False,log_sha256=hashlib.sha256(r.stdout).hexdigest(),control_count=37,fixture_limits='80 exported identity substages with pool resolver excluded; actual203 rejected tuples test initial guard only; explicit fault injections are not ordered positive PINE replay')
(p/'target253.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result))
