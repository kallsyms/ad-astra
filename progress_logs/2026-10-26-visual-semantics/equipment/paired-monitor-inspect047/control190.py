"""Sole-controller journal bound to the exact staged190 client CIDs."""
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-restart190')
RAM = Path('/dev/shm/d1-monitor-restart190-pair')
who, *arguments = sys.argv[1:]
assert who in ('leader','follower') and arguments
assert arguments[0] in ('start','stop','status','discover','screenshot','pad','flow','script','network','memory','cursor')
stage = json.loads((ROOT/'setup/staged190.json').read_text())
cid = stage['containers'][who]
actual = json.loads(subprocess.check_output(['docker','inspect',cid],text=True))[0]
assert actual['Id']==cid and actual['State']['Running']
record = dict(client=who,cid=cid,arguments=arguments,start_unix=time.time())
command = ['docker','exec',cid,'bash','-c',
           'ulimit -s 65536 || exit; exec python3 /run/tools/rpcs3ctl.py "$@"','rpcs3ctl',*arguments]
result = subprocess.run(command,text=True,capture_output=True)
record.update(end_unix=time.time(),exit_code=result.returncode,stdout=result.stdout,stderr=result.stderr)
destination = RAM/who/'evidence'/('control190-'+str(time.time_ns())+'.json')
destination.write_text(json.dumps(record,indent=2)+'\n')
with (ROOT/'setup/controller-actions190.jsonl').open('a') as stream:
    stream.write(json.dumps(dict(client=who,cid=cid,arguments=arguments,
        start_unix=record['start_unix'],end_unix=record['end_unix'],output=str(destination),
        exit_code=result.returncode))+'\n')
print(json.dumps(dict(client=who,exit_code=result.returncode,output=str(destination),
    stdout=result.stdout[-3000:],stderr=result.stderr[-1500:])))
raise SystemExit(result.returncode)
