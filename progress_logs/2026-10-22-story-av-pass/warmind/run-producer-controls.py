"""One candidate removal and one existing-wave control; exact restoration."""
from pathlib import Path
import hashlib,json,os,subprocess
SOURCE=Path('/tmp/d1-story-av-20261022/warmind/source')
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
path=SOURCE/'v2/internal/bap/story_effect_commands.go';original=path.read_bytes()
digest=lambda b:hashlib.sha256(b).hexdigest()
env=dict(os.environ,GOMAXPROCS='4',GOCACHE='/home/nickgregory/.cache/go-build',GOTMPDIR='/tmp/d1-story-av-20261022/warmind/go-tmp')
receipts=[]
try:
 for label,effect,test,expected in [('arming-removed','encounter.activate/warmind_guards_room','TestWarmindAVUpperGuardEntryArmsEmptyMusicBeforeTerminal','retail controller transition count'),('wave-removed','encounter.activate/warmind_wave_2','TestWarmindAVPrivateFlowCurrentGenerationProbesReachActualTapCompletion','wave has no actually written allocation')]:
  text=original.decode();a=text.index('\tcase "'+effect+'":');b=text.index('\n\tcase ',a+1);section=text[a:b]
  if label=='arming-removed':
   line='\n\t\t\tprimarySequenceCommand(0x82945a01, "seq_m_cue2", 0, 1),'
   assert section.count(line)==1;section=section.replace(line,'')
  else:
   name=section.index('"sq_fallen_wave02c"');start=section.rfind('\n\t\t\t{Role:',0,name);end=section.index('Restart: true},',name)+len('Restart: true},');assert start>=0;section=section[:start]+section[end:]
  path.write_text(text[:a]+section+text[b:]);log=ROOT/(label+'-control-v3.jsonl')
  command=['go','test','-json','./v2/internal/bap','-run','^'+test+'$','-count=1','-v','-timeout=90s']
  with log.open('w') as stream:result=subprocess.run(command,cwd=SOURCE,env=env,stdout=stream,stderr=subprocess.STDOUT)
  rows=[json.loads(x) for x in log.read_text().splitlines() if x.startswith('{')];output=''.join(x.get('Output','') for x in rows)
  receipt=dict(control=label,effect=effect,source_before_sha256=digest(original),mutant_sha256=digest(path.read_bytes()),command=command,exit_code=result.returncode,expected_failure=expected,expected_failure_observed=expected in output,log_sha256=digest(log.read_bytes()))
  receipts.append(receipt)
  assert result.returncode!=0 and receipt['expected_failure_observed'],receipt
  if label=='arming-removed':
   baseline_command=['go','test','-json','./v2/internal/bap','-run','^TestWarmindAVPrivateFlowCurrentGenerationProbesReachActualTapCompletion$','-count=1','-v','-timeout=90s']
   baseline_log=ROOT/'prior-producer-runtime.jsonl'
   with baseline_log.open('w') as stream:baseline=subprocess.run(baseline_command,cwd=SOURCE,env=env,stdout=stream,stderr=subprocess.STDOUT)
   receipt['prior_producer_runtime']=dict(command=baseline_command,exit_code=baseline.returncode,log_sha256=digest(baseline_log.read_bytes()))
   assert baseline.returncode==0
  path.write_bytes(original)
finally:
 path.write_bytes(original)
 (ROOT/'producer-controls-final.json').write_text(json.dumps(dict(controls=receipts,source_restored_sha256=digest(path.read_bytes()),source_restored_exact=path.read_bytes()==original),indent=2)+'\n')
print(json.dumps(dict(controls=len(receipts),source_restored=True)))
