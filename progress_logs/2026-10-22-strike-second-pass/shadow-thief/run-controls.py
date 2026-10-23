from pathlib import Path
import subprocess,os,json,hashlib
source=Path('/tmp/d1-strike-second-pass-20261022/shadow-thief/source')
base=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/shadow-thief')
script=source/'v2/internal/game/scripts/shadow_thief.js'
final=script.read_bytes()
env=dict(os.environ,GOMAXPROCS='2',GOTMPDIR='/tmp/d1-strike-second-pass-20261022/shadow-thief/go-tmp',GOCACHE='/home/nickgregory/.cache/go-build')
rows=[]
def run(name,body,pattern,reason,want):
 script.write_bytes(body)
 cmd=['go','test','./v2/internal/bap','-run',pattern,'-count=1','-timeout=90s','-json']
 name += '-v2'
 log=base/(name+'.jsonl')
 with log.open('w') as stream:result=subprocess.run(cmd,cwd=source,env=env,stdout=stream,stderr=subprocess.STDOUT)
 events=[]
 for l in log.read_text().splitlines():
  try:events.append(json.loads(l))
  except ValueError:pass
 outputs=''.join(x.get('Output','') for x in events)
 rows.append({'id':name,'command':cmd,'source_sha256':hashlib.sha256(body).hexdigest(),'returncode':result.returncode,'expected_exit':want,'semantic_failure_observed':reason in outputs,'expected_reason':reason,'log_sha256':hashlib.sha256(log.read_bytes()).hexdigest()})
 for out in outputs.splitlines():
  if 'D1_SHADOW_AUDIO_RUNTIME_JSON ' in out:
   data=json.loads(out.split('D1_SHADOW_AUDIO_RUNTIME_JSON ',1)[1]);(base/(name+'-runtime.json')).write_text(json.dumps(data,indent=2)+'\n')
 print(json.dumps(rows[-1]),flush=True)
 if result.returncode!=want or reason not in outputs:raise RuntimeError('Unexpected control result: '+name)
try:
 old=(base/'intake-shadow_thief.js.txt').read_bytes()
 run('intake-policy-control',old,'TestShadowThiefAudioFullRuntimeFeedback|TestShadowSecondPassUnpairedNativeWalkerRetirementRecovery|TestShadowSecondPassEarnedEyeDoesNotBankEarlyDoorway','original unavailable life was neither refightable nor safely unearned',1)
 changed=final.replace(b'        rememberUnavailableActor();',b'        // Control: required-life proof is discarded.')
 assert changed!=final
 run('recovery-removal-control',changed,'TestShadowSecondPassUnpairedNativeWalkerRetirementRecovery','original unavailable life was neither refightable nor safely unearned',1)
 changed=final.replace(b'startPhase("walker", "walker", "pretank");',b'startPhase("walker", "walker", "walker");')
 assert changed!=final
 run('immediate-objective-control',changed,'TestShadowSecondPassEarnedEyeDoesNotBankEarlyDoorway','Eye skipped pretank or banked an earlier doorway',1)
 needle=b'        effect(encounter);\n        objective(target);'
 assert final.count(needle)==1
 changed=final.replace(needle,b'        effect(encounter);\n        if (phase === "warrens-taniks") present("challenge");\n        objective(target);')
 run('challenge-misorder-control',changed,'TestShadowThiefAudioFullRuntimeFeedback|TestShadowThiefAudioActualProjectorNeedsOwnedVolumeAndRetainsAge','scene or earned retreat started narration before the source volume',1)
finally:
 script.write_bytes(final)
 (base/'control-receipt-v2.json').write_text(json.dumps({'controls':rows,'restored_source_sha256':hashlib.sha256(script.read_bytes()).hexdigest(),'final_source_sha256':hashlib.sha256(final).hexdigest(),'limits':'Controls change only owned Shadow JavaScript; no oracle, coverage or decoder edits.'},indent=2)+'\n')
