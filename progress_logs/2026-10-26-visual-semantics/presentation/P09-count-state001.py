#!/usr/bin/env python3
"""Read-only state/prefix collector for the owned Count instance."""
from pathlib import Path
import json
import re
import sqlite3
import subprocess
import sys
import time
ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001')
logs=subprocess.check_output(['docker','logs','d1-visual-semantics-objective-count001-server'],stderr=subprocess.STDOUT,text=True)
ids=re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-z0-9]+)',logs)
# Ordinary re-entry keeps prior closed instances in this same server log.
ids=ids[-1:]
result=dict(time=time.time(),instance_id=ids[0] if ids else None,event=None)
if ids:
 c=sqlite3.connect('file:'+str(ROOT/'server/server.sqlite')+'?mode=ro',uri=True)
 row=c.execute('select state_json from game_instances where id=?',(ids[0],)).fetchone();c.close()
 if row:result['event']=json.loads(row[0]).get('state',{}).get('public_events',{}).get('state',{}).get('8')
if len(sys.argv)>1:
 label=sys.argv[1];assert re.fullmatch(r'[a-z0-9-]{1,40}',label)
 out=ROOT/'evidence'/label;out.mkdir()
 trace=(ROOT/'evidence/server/traces/decrypted_bap.jsonl').read_bytes();trace=trace[:trace.rfind(b'\n')+1]
 (out/'prefix.jsonl').write_bytes(trace);(out/'server.log').write_text(logs);(out/'event.json').write_text(json.dumps(result)+'\n')
 result['output']=str(out)
print(json.dumps(result))
