"""Bounded isolated removal controls; restore exact bytes in a finally block."""
from pathlib import Path
import hashlib
import json
import os
import subprocess

SOURCE=Path('/tmp/d1-story-av-20261022/dark-within/source')
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/dark-within')
path=SOURCE/'v2/internal/bap/story_effect_commands.go'
original=path.read_bytes()
digest=lambda b:hashlib.sha256(b).hexdigest()
env=dict(os.environ,GOMAXPROCS='4',GOCACHE='/home/nickgregory/.cache/go-build',GOTMPDIR='/tmp/d1-story-av-20261022/dark-within/go-tmp')
controls=[('ending-removed','results.prepare/dark_within','seq_d_o3_s05','Source:    nullSensorReference()}},','TestDarkWithinAVExistingResultsOwnerCompletesThroughActualWriters','actual writer lost cleanup'),('wave-removed','encounter.activate/dark_lunar_50','sq_hive_basement_troopers02','Restart: true},','TestDarkWithinAVOriginalPrivateFlowWritesWavesAndRetainsMusicAge','omitted a captured positive demand vector')]
receipts=[]
try:
 for label,effect,name,terminator,test,expected in controls:
  text=original.decode(); start=text.index('\tcase "'+effect+'":'); end=text.index('\n\tcase ',start+1); section=text[start:end]
  namepos=section.index('Name:     "'+name+'"') if 'Name:     "'+name+'"' in section else section.index('Name:         "'+name+'"') if 'Name:         "'+name+'"' in section else section.index('"'+name+'"')
  blockstart=section.rfind('\n\t\t\t{Role:',0,namepos);blockend=section.index(terminator,namepos)+len(terminator)
  assert blockstart>=0
  mutated=text[:start]+section[:blockstart]+section[blockend:]+text[end:]
  path.write_text(mutated)
  log=ROOT/(label+'-control.jsonl')
  command=['go','test','-json','./v2/internal/bap','-run','^'+test+'$','-count=1','-v','-timeout=90s']
  with log.open('w') as out:
   result=subprocess.run(command,cwd=SOURCE,env=env,stdout=out,stderr=subprocess.STDOUT)
  rows=[json.loads(line) for line in log.read_text().splitlines() if line.startswith('{')]
  output=''.join(row.get('Output','') for row in rows)
  receipt=dict(control=label,effect=effect,removed_producer=name,source_before_sha256=digest(original),mutant_sha256=digest(path.read_bytes()),command=command,exit_code=result.returncode,expected_failure=expected,expected_failure_observed=expected in output,log_sha256=digest(log.read_bytes()))
  receipts.append(receipt)
  assert result.returncode!=0 and receipt['expected_failure_observed'],receipt
  path.write_bytes(original)
finally:
 path.write_bytes(original)
 (ROOT/'producer-controls.json').write_text(json.dumps(dict(controls=receipts,source_restored_sha256=digest(path.read_bytes()),source_restored_exact=path.read_bytes()==original),indent=2)+'\n')
print(json.dumps(dict(controls=len(receipts),source_restored=True)))
