from pathlib import Path
import hashlib,json,os,subprocess
source=Path('/tmp/d1-strike-second-pass-20261022/shadow-thief/source')
base=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/shadow-thief')
path=source/'v2/internal/game/scripts/shadow_thief.js';final=path.read_bytes();rows=[]
env=dict(os.environ,GOMAXPROCS='2',GOTMPDIR='/tmp/d1-strike-second-pass-20261022/shadow-thief/go-tmp',GOCACHE='/home/nickgregory/.cache/go-build')
def run(name,body,pattern,reason):
 path.write_bytes(body);log=base/(name+'.jsonl')
 cmd=['go','test','./v2/internal/bap','-run',pattern,'-count=1','-timeout=90s','-json']
 with log.open('w') as out:p=subprocess.run(cmd,cwd=source,env=env,stdout=out,stderr=subprocess.STDOUT)
 outputs=''
 for line in log.read_text().splitlines():
  try:outputs+=json.loads(line).get('Output','')
  except ValueError:pass
 row={'id':name,'command':cmd,'returncode':p.returncode,'source_sha256':hashlib.sha256(body).hexdigest(),'semantic_failure_observed':reason in outputs,'expected_reason':reason,'log_sha256':hashlib.sha256(log.read_bytes()).hexdigest()};rows.append(row);print(json.dumps(row),flush=True)
 if p.returncode!=1 or reason not in outputs:raise RuntimeError('Unexpected control: '+name)
try:
 start=final.index(b'    ctx.on("strike.observation.restarted"');end=final.index(b'    ctx.on("strike.checkpoint.retry"',start)
 region=final[start:end];assert region.count(b'        recoverUnavailableActor();')==1
 wrong=final[:start]+region.replace(b'        recoverUnavailableActor();',b'        // Control: defer recovery until a scene callback.')+final[end:]
 run('deferred-c03-control-v3',wrong,'TestShadowSecondPassRecoveryWaitsForActualTwiceC03Started','Started replacement did not renew one unavailable Walker')
 wrong=final.replace(b'        rememberUnavailableActor();',b'        // Control: discard unavailable-life proof.')
 assert wrong!=final
 run('recovery-removal-control-v3',wrong,'TestShadowSecondPassUnpairedNativeWalkerRetirementRecovery','original unavailable life was neither refightable nor safely unearned')
finally:
 path.write_bytes(final)
 (base/'readmission-control-receipt.json').write_text(json.dumps({'controls':rows,'restored_sha256':hashlib.sha256(path.read_bytes()).hexdigest(),'final_sha256':hashlib.sha256(final).hexdigest()},indent=2)+'\n')
