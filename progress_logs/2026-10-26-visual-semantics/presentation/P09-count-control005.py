#!/usr/bin/env python3
"""One owned controller, unchanged rpcs3ctl commands, append-only timing journal."""
from pathlib import Path
import json
import subprocess
import sys
import time

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001')
CLIENT='d1-visual-semantics-objective-count001-client'
environment=json.loads((ROOT/'tools/P09-count-client-env005.json').read_text())
command=['docker','exec']
for key,value in environment.items():
 command += ['-e',key+'='+value]
command += [CLIENT,'python3','/run/tools/rpcs3ctl.py',*sys.argv[1:]]
start=time.time()
reply=subprocess.run(command,capture_output=True,text=True,timeout=60)
row=dict(start=start,end=time.time(),arguments=sys.argv[1:],exit=reply.returncode,
         stdout=reply.stdout,stderr=reply.stderr)
with (ROOT/'evidence/client/controller-actions001.jsonl').open('a') as stream:stream.write(json.dumps(row)+'\n')
sys.stdout.write(reply.stdout);sys.stderr.write(reply.stderr);raise SystemExit(reply.returncode)
