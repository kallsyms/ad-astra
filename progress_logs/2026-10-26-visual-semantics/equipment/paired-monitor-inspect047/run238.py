"""Prearmed entry, five ordinary phases, restoration and owned closure."""
import json
from pathlib import Path
import sqlite3
import subprocess
import time
from bounded_shutdown186 import close_owned

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-restart190')
RAM = Path('/dev/shm/d1-monitor-restart190-pair')
runtime = json.loads((ROOT/'setup/runtime190.json').read_text())
outcome = dict(began=time.time(),entry=None,measure=None,restores=[])
try:
    for label,mode,value in [('entry238','--await-launch',None),('measure239','--entry-label','entry238')]:
        args = ['python3',str(ROOT/'entry190.py'),'--runtime',str(ROOT/'setup/runtime190.json'),'--label',label,mode]
        if value:
            args.append(value)
        result = subprocess.run(args,capture_output=True,text=True)
        (ROOT/'setup'/(label+'.stdout')).write_text(result.stdout)
        (ROOT/'setup'/(label+'.stderr')).write_text(result.stderr)
        outcome['entry' if label=='entry238' else 'measure'] = result.returncode
        if result.returncode:
            break
finally:
    for who,row in runtime['clients'].items():
        actual = json.loads(subprocess.check_output(['docker','inspect',row['cid']],text=True))[0]
        assert actual['Id'] == row['cid']
        receipt = RAM/who/'evidence/window-entry238/vitality-scale.json'
        if actual['State']['Running'] and receipt.exists():
            result = subprocess.run(['docker','exec',row['cid'],'python3','/run/tools/rpcs3_vitality_assist.py',
                '--restore','/run/evidence/window-entry238/vitality-scale.json',
                '--output','/run/evidence/vitality-restore240.json'],capture_output=True,text=True,timeout=8)
            outcome['restores'].append(dict(who=who,code=result.returncode,stdout=result.stdout,stderr=result.stderr))
    actual = json.loads(subprocess.check_output(['docker','inspect',
        *[r['cid'] for r in runtime['clients'].values()],runtime['server']['cid']],text=True))
    if any(r['State']['Running'] for r in actual):
        outcome['closure'] = close_owned(runtime,time.monotonic())
    else:
        outcome['closure'] = dict(already_automatically_closed=True,
            limit='Use the original automatic-close186 receipt for its actual elapsed/guards.')
    source = sqlite3.connect('file:'+str(ROOT/'server/working.sqlite')+'?mode=ro',uri=True)
    destination = sqlite3.connect(ROOT/'server/final240.sqlite')
    try:
        source.backup(destination)
        outcome['database'] = dict(integrity=destination.execute('pragma integrity_check').fetchall(),
            foreign_keys=destination.execute('pragma foreign_key_check').fetchall())
    finally:
        destination.close()
        source.close()
    outcome['finished'] = time.time()
    (ROOT/'setup/run238-closed240.json').write_text(json.dumps(outcome,indent=2)+'\n')
    print(json.dumps(dict(entry=outcome['entry'],measure=outcome['measure'],
        closure=outcome['closure'],database=outcome['database'])),flush=True)
