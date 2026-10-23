#!/usr/bin/env python3
"""Run the restored Will candidate and plain production build in its leased lane."""
import hashlib
import json
import os
from pathlib import Path
import subprocess

source=Path('/tmp/d1-strike-second-pass-20261022/will-of-crota/source')
out=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/will-of-crota')
env=dict(os.environ,GOMAXPROCS='2',GOTMPDIR='/tmp/d1-strike-second-pass-20261022/will-of-crota/go-tmp',GOCACHE='/home/nickgregory/.cache/go-build')
regex='Will|OrdinaryStrikePresentationSourceAndColdRegistration|AuthoredStrikeCheckpointScenesMatchAdapter|OrdinaryStrikeArrivals|AuthoredStrike.*Trigger|MissionCinematicReadmission|MissionPlayer|NormalEarnedPendingReconnectKeepsResultsAfterPlayerReadmission|NormalUnfinishedReconnectRetriesPlayerAdmission|MissionRewardEncodingMatchesHardware|EarnedDirectorCheckpointControlsInitialAdmission'
commands=[('final-checks',['go','test','./v2/internal/bap','./v2/internal/game','-run',regex,'-count=1','-v']),
          ('production-build-final',['go','build','-o',str(out/'d1-v2-server-final'),'./v2/cmd/d1-v2-server'])]
rows=[]
for name,command in commands:
    with (out/(name+'.log')).open('wb') as log:
        result=subprocess.run(command,cwd=source,env=env,stdout=log,stderr=subprocess.STDOUT)
    row=dict(name=name,command=command,returncode=result.returncode,log=name+'.log')
    rows.append(row)
    print(json.dumps(row),flush=True)
    if result.returncode:
        break
(out/'final-checks-receipt.json').write_text(json.dumps(dict(commands=rows),indent=2)+'\n')
if any(row['returncode'] for row in rows):
    raise SystemExit(1)
print(json.dumps({'binary_sha256':hashlib.sha256((out/'d1-v2-server-final').read_bytes()).hexdigest()}),flush=True)
