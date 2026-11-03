#!/usr/bin/env python3
"""Exact prearmed ground -> guarded travel -> owner scope -> A, no model boundary."""
import json
from pathlib import Path
import shlex
import subprocess
import time

HOST='nickgregory@a7950x';RE='nickgregory@epyc2'
ROOT='/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001'
REMOTE='/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P09-count-scope002'
TOOLS='/tmp/d1-visual-semantics-20261026/presentation-objective-count-stage001'
LOG=Path('.d1/runlogs/P09-objective-count001/prearmed-chain002.jsonl');assert not LOG.exists()
def run(args,timeout=60):
 started=time.time();p=subprocess.run(args,capture_output=True,text=True,timeout=timeout)
 with LOG.open('a') as f:f.write(json.dumps(dict(command=args,start=started,end=time.time(),exit=p.returncode,stdout=p.stdout,stderr=p.stderr))+'\n')
 if p.returncode:raise RuntimeError(dict(command=args,exit=p.returncode,stdout=p.stdout[-1800:],stderr=p.stderr[-1800:],policy='No automatic teardown or retry; classify known field writes and restore under original guards.'))
 return p.stdout

def ssh(host,*args,timeout=60):return run(['ssh','-o','BatchMode=yes',host,shlex.join(args)],timeout)
ssh(RE,'mkdir',REMOTE)
ssh(HOST,'python3',ROOT+'/tools/P09-count-wait-ground001.py','--label','grounding002',timeout=250)
status=json.loads(ssh(HOST,'python3',ROOT+'/tools/P09-count-state001.py'))
assert status['event']['phase']=='deploy' and status['event']['deadline']-status['time']*1000>=40000,('safe ground left insufficient unchanged capture margin',status)
ssh(HOST,'python3',ROOT+'/tools/P09-count-local-route001.py','replay',ROOT+'/tools/moon_patrol_warsat_approach.json',
 '--host','owned-local-docker','--container','d1-visual-semantics-objective-count001-client','--control','/run/tools/rpcs3ctl.py',
 '--trace',ROOT+'/evidence/server/traces/decrypted_bap.jsonl','--output-dir',ROOT+'/evidence/client/count-route002',timeout=60)
ssh(HOST,'python3',ROOT+'/control-count001.py','screenshot','/run/evidence/client/020-contact-arrival.png','--full-screen')
ssh(HOST,'python3',ROOT+'/tools/P09-count-state001.py','scope002')
for name in ['prefix.jsonl','server.log','event.json']:
 run(['scp','-q','-3',HOST+':'+ROOT+'/evidence/scope002/'+name,RE+':'+REMOTE+'/'+name])
ssh(RE,'python3',TOOLS+'/P09-count-scope001.py','--input',REMOTE,'--output',REMOTE+'/context.json')
run(['scp','-q','-3',RE+':'+REMOTE+'/context.json',HOST+':'+ROOT+'/server/visual-probe-objective-count/context.json'])
ssh(HOST,'python3',ROOT+'/server/visual-probe-objective-count/P09-count-batch001.py','A',timeout=45)
print(json.dumps(dict(status='A_ready_for_actual_visual_review',time=time.time(),source=ROOT+'/evidence/client/A-settled.png')))
