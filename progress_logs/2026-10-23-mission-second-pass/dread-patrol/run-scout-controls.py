import os,pathlib,subprocess,time,json,hashlib
root=pathlib.Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/dread-patrol')
source=pathlib.Path('/tmp/d1-mission-second-pass-20261023/dread-patrol/source')
baseline=pathlib.Path('/tmp/d1-strike-second-pass-20261022/integration-final/source')
paths=['v2/internal/game/scripts/dread_patrol.js','v2/internal/game/dread_patrol_definition.go','v2/internal/bap/dread_patrol_presentation.go','v2/internal/bap/dread_patrol_scout.go']
candidate={p:(source/p).read_bytes()for p in paths}
env=dict(os.environ,GOMAXPROCS='2',GOCACHE='/home/nickgregory/.cache/go-build',GOTMPDIR='/tmp/d1-mission-second-pass-20261023/dread-patrol/go-tmp',D1_TEST_POSTGRES='')
results=[]
def restore():
 for p,b in candidate.items():(source/p).write_bytes(b)
def run(label):
 directory=root/label
 command=['go','test','./v2/internal/bap','-run','^TestDreadPatrolSecondPassScoutExport$','-count=1','-json']
 log=root/(label+'.log');start=time.monotonic()
 with log.open('w')as f:r=subprocess.run(command,cwd=source,env=dict(env,D1_DREAD_SECOND_EXPORT_DIR=str(directory)),stdout=f,stderr=f)
 result={'label':label,'command':command,'exit_code':r.returncode,'elapsed_seconds':round(time.monotonic()-start,3),'log_sha256':hashlib.sha256(log.read_bytes()).hexdigest()}
 if r.returncode:raise RuntimeError(result)
 x=json.loads((directory/'scout-occurrence.json').read_text())
 result.update(completed_scout=x['completed_scout'],started_survey=any(v['marker']!=255 for v in (x['survey_writer'] or [])),settled_after_empty=next(v for v in x['steps']if v['id']=='empty-after-earned37percent')['settled_elapsed'])
 results.append(result);print(json.dumps(result),flush=True)
try:
 for p in paths:(source/p).write_bytes((baseline/p).read_bytes())
 run('frozen-before-scout')
 restore()
 p=source/paths[0];s=p.read_text();needle='scoutElapsed() + event.atUnixMilli - ctx.state.scoutStartedAt';assert s.count(needle)==1;p.write_text(s.replace(needle,'0'));run('old-reset-control')
 restore()
 p=source/paths[0];s=p.read_text();needle='        ctx.emit("encounter.activate", {id:"scout-survey"});';assert s.count(needle)==2;p.write_text(s.replace(needle,'        // Omission control: no owned survey projection.',1));run('omitted-survey-control')
 restore();run('final-scout')
 assert results[0]['completed_scout'] is False and results[0]['started_survey'] is False
 assert results[1]['completed_scout'] is False and results[1]['started_survey'] is True
 assert results[2]['completed_scout'] is True and results[2]['started_survey'] is False
 assert results[3]['completed_scout'] is True and results[3]['started_survey'] is True and results[3]['settled_after_empty']==3700
finally:
 restore()
 (root/'scout-controls.json').write_text(json.dumps({'runs':results,'candidate_source_restored':all((source/p).read_bytes()==b for p,b in candidate.items()),'candidate_hashes':{p:hashlib.sha256(b).hexdigest()for p,b in candidate.items()},'limits':['The new driver/test fixture is identical for all runs; baseline production bytes are restored from the immutable source.','Controls mutate only the named mission policy; independent source/audio/frame oracles remain frozen.']},indent=2)+'\n')
