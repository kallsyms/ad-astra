#!/usr/bin/env python3
"""One owned controller, unchanged rpcs3ctl commands, append-only timing journal."""
from pathlib import Path
import json
import subprocess
import sys
import time

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001')
CLIENT='d1-visual-semantics-objective-count001-client'
command=['docker','exec','-e','DISPLAY=:99','-e','XDG_CONFIG_HOME=/run/client',
         '-e','RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log','-e','PYTHONPATH=/run/tools',
         CLIENT,'python3','/run/tools/rpcs3ctl.py',*sys.argv[1:]]
start=time.time()
reply=subprocess.run(command,capture_output=True,text=True,timeout=60)
row=dict(start=start,end=time.time(),arguments=sys.argv[1:],exit=reply.returncode,
         stdout=reply.stdout,stderr=reply.stderr)
with (ROOT/'evidence/client/controller-actions001.jsonl').open('a') as stream:stream.write(json.dumps(row)+'\n')
sys.stdout.write(reply.stdout);sys.stderr.write(reply.stderr);raise SystemExit(reply.returncode)
