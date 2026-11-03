#!/usr/bin/env python3
"""One owned retry: wait for loaded first person, qualified route, then short batch."""
import json
from pathlib import Path
import subprocess
import time
ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
OUT = ROOT / 'probe/b8-shank-retirement002'
CLIENT = 'd1-visual-semantics-actors-20261026-client'
QUERY = """import sys,json
sys.path.insert(0,'/run/tools')
from rpcs3ctl import PineClient
from rpcs3_assist_probe import player_snapshot,process_identity
if process_identity() != (281714,465178751):raise RuntimeError('wrong owned process')
c=PineClient(28012);p,o=player_snapshot(c);a=c.read('read32',0x01abc8ac)
print(json.dumps(dict(pid=281714,start_ticks=465178751,guardian=o,current=c.read('read32',a+0x90),position=p['position'])))
"""
for index in range(45):
    result = subprocess.run(['docker','exec','-e','RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',
        '-e','XDG_CONFIG_HOME=/run/client',CLIENT,'python3','-c',QUERY],capture_output=True,text=True)
    with (OUT / f'world-ready-{index:02d}.txt').open('x') as stream:
        stream.write(result.stdout + result.stderr)
    if result.returncode == 0:
        context=json.loads(result.stdout)
        if context['current'] != 160:raise RuntimeError('unexpected loaded scene; no route')
        break
    if 'wrong owned process' in result.stderr:raise RuntimeError('process changed')
    time.sleep(2)
else:
    raise RuntimeError('bounded world readiness expired')
(OUT/'entry-context.json').write_text(json.dumps(context,indent=2)+'\n')
# This measured route crosses ordinary trigger/bubble boundaries and retains its
# independent player/physics guards. No encounter earning claim is made.
subprocess.run(['python3',str(ROOT/'tools/route_local_docker.py'),'replay',
    str(ROOT/'tools/retirement-lair-entry.json'),'--host','a3950x','--container',CLIENT,
    '--display',':99','--control','/run/tools/rpcs3ctl.py',
    '--trace',str(ROOT/'server/traces-build8-retirement002/decrypted_bap.jsonl'),
    '--output-dir',str(ROOT/'routes/retirement002-entry')],check=True)
subprocess.run(['python3',str(ROOT/'tools/run_shank_retirement_retry.py'),'prepare',
    '--pid',str(context['pid']),'--start-ticks',str(context['start_ticks']),
    '--guardian',str(context['guardian']),'--session','activity-30afe803-81ef-4b32-8e12-dc5bcb94582f'],check=True)
