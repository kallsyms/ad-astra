"""One caller-selection→actual failed-batch restore control; CPU only."""
from pathlib import Path
import importlib.util
import json
import shutil
import subprocess
import sys
import types

# Only import the real caller selector; any native main-loop call would fail.
def no_native(*args, **kwargs):
    raise AssertionError("CPU selector control must not enter native operations")
ctl=types.ModuleType("rpcs3ctl");ctl.PineClient=no_native
assist=types.ModuleType("rpcs3_assist_probe");assist.process_identity=no_native;assist.player_snapshot=no_native
sys.modules["rpcs3ctl"]=ctl;sys.modules["rpcs3_assist_probe"]=assist

root=Path('/out')
spec=importlib.util.spec_from_file_location('caller1012','/new/P12-health-dual-block1012.py')
caller=importlib.util.module_from_spec(spec);spec.loader.exec_module(caller)
paths=[]
for source,name in [('prepared','A-prepare'),('observedA','A-observe'),('partial_first_B','B')]:
 path=root/(name+'.json');shutil.copyfile(Path('/old')/(source+'.json'),path);paths.append(path)
errors=[]
selected=caller.latest_write_receipt(paths,errors)
assert selected==paths[-1] and not errors
failure=json.loads(selected.read_text())
assert failure['status']=='refused_or_incomplete' and failure['write_attempted']
assert failure['journal_created'] and 'inside the proposed batch' in failure['error']
argv=[sys.executable,'/new/P12-health-dual-controls1008.py','--wrapper-controls','/p12/P12-wrapper-cli-preflight193.py','--reader','/p12/P12-direct-wrapper-read192.py','--writer','/new/P12-health-dual1006.py','--definition','/p12/static248/80a6a11f_ref-80800861_type-10_subtype-00.bin','--mode','restore-partial-first','--phase','restore','--receipt',str(selected),'--output',str(root/'restored.json')]
z=subprocess.run(argv,capture_output=True,text=True,timeout=15)
assert z.returncode==0,(z.stdout,z.stderr)
restored=json.loads((root/'restored.json').read_text())
assert restored['before']['limits']==[65,65,17000,8500]
assert restored['partial_restore_authority']['phase']=='health-B'
assert restored['after']['limits']==[65,65,85,85]
assert restored['after']['scalars'][:2]==restored['after']['recovery_fractions'][:2]==[1,1]
assert restored['cache_samples'][-1]['values']==[85,85,65,65]
(root/'result1016.json').write_text(json.dumps({'id':'P12-caller-latest-partial1016','status':'PASS','selected':str(selected),'preserved_real_CLI_failure':str(paths[-1]),'restore_argv':argv,'restore_returncode':z.returncode,'actual_partial_limits':restored['before']['limits'],'restored_limits':restored['after']['limits'],'restored_both_fractions':True,'native_GPU_network':False},indent=2)+'\n')
print('PASS latest failedB receipt → actual mixed-limit original restoration')
