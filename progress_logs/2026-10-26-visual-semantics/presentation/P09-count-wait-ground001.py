#!/usr/bin/env python3
"""Prearmed read-only world/landing check; returns before any travel or Count write."""
from pathlib import Path
import json
import argparse
import subprocess
import time
ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001')
CLIENT='d1-visual-semantics-objective-count001-client'
EXEC=['docker','exec','-e','DISPLAY=:99','-e','XDG_CONFIG_HOME=/run/client','-e','RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',CLIENT]
parser=argparse.ArgumentParser();parser.add_argument('--label',default='grounding001');args=parser.parse_args();assert args.label.isalnum()
OUT=ROOT/'evidence/client'/args.label;OUT.mkdir()
start=time.time();i=0
while True:
 p=subprocess.run(EXEC+['python3','/run/tools/rpcs3ctl.py','memory','actor','--physics-component','auto'],capture_output=True,text=True,timeout=15)
 (OUT/f'world-{i:03d}.json').write_text(json.dumps(dict(start=time.time(),exit=p.returncode,stdout=p.stdout,stderr=p.stderr))+'\n');i+=1
 if p.returncode==0:
  pose=json.loads(p.stdout)
  if pose['camera']['camera_mode']==4:break
 if time.time()-start>180:raise RuntimeError('readiness timeout, preserve healthy native for classification; zero Count request')
 time.sleep(1)
print(json.dumps(dict(stage='first_person_world',time=time.time(),pose=pose)),flush=True)
status=json.loads(subprocess.check_output(EXEC+['python3','/run/tools/rpcs3ctl.py','status'],text=True))
pid=status['tracked_pid'];assert len(status['processes'])==1 and status['processes'][0]['pid']==pid
command=EXEC+['python3','/run/tools/rpcs3_interaction_target.py','--key','25211add','--index','41','--expected-config','0x80d5e3bc','--pid',str(pid)]
first=None
while True:
 stamp=time.time();p=subprocess.run(command,capture_output=True,text=True,timeout=15)
 (OUT/f'target-{i:03d}.json').write_text(json.dumps(dict(start=stamp,end=time.time(),exit=p.returncode,stdout=p.stdout,stderr=p.stderr))+'\n');i+=1
 if p.returncode==0:
  row=json.loads(p.stdout)
  grounded=row['sensed_has_live_entity'] and all(abs(a-b)<.0001 for a,b in zip(row['position'],[-297.29290771484375,-359.6213073730469,-.5]))
  if grounded:
   if first and all(row[k]==first[k] for k in ['entity_handle','entity_address','sensed_generation','position']):
    (OUT/'ground-pair.json').write_text(json.dumps(dict(first=first,second=row,time=time.time(),native_pid=pid),indent=2)+'\n')
    print(json.dumps(dict(stage='two_coherent_ground_pose_reads',time=time.time(),pid=pid,position=row['position'])),flush=True);break
   first=row
  else:first=None
 elif 'interaction has no entity' not in p.stderr:
  raise RuntimeError(dict(stage='target_read_refused',stdout=p.stdout,stderr=p.stderr))
 if time.time()-start>240:raise RuntimeError('grounding not qualified; no travel/Count write')
 time.sleep(.4)
