from pathlib import Path
import datetime,gzip,hashlib,json
b=Path(__file__).resolve().parent
repo=b.parents[2]
pins=json.loads((b/'final-source-hashes.json').read_text())
archive=json.loads((b/'source-archive-verification.json').read_text())
manifest=json.loads(gzip.decompress((b/'final-source-manifest.json.gz').read_bytes()))
owned={f:h for f,h in pins['files'].items() if f!='v2/internal/bap/story_generation.go'}
for f,h in owned.items():
 assert hashlib.sha256((repo/f).read_bytes()).hexdigest()==h==manifest['files'][f],f

def events(name):
 return [json.loads(l) for l in gzip.open(b/(name+'.jsonl.gz'),'rt') if l.startswith('{')]
def result(name):
 rows=events(name);passed=[r for r in rows if r.get('Action')=='pass' and r.get('Test')]
 return {'artifact':name+'.jsonl.gz','tests_and_subtests':len(passed),'top_level':sum('/' not in r['Test'] for r in passed),'failures':[r.get('Test',r.get('Package')) for r in rows if r.get('Action')=='fail'],'packages':[r for r in rows if r.get('Action')=='pass' and not r.get('Test')]}
full=result('final-focused-v3');assert not full['failures']
outputs=''.join(r.get('Output','') for r in events('final-focused-v3'))
for line in outputs.splitlines():
 if 'D1_SHADOW_AUDIO_RUNTIME_JSON ' in line:
  assert json.loads(line.split('D1_SHADOW_AUDIO_RUNTIME_JSON ',1)[1])==json.loads((b/'runtime-after.json').read_text())
control=json.loads((b/'control-receipt.json').read_text());c03control=json.loads((b/'readmission-control-receipt.json').read_text())
assert all(r['returncode']==1 and r['semantic_failure_observed'] for r in control['controls']+c03control['controls'])
assert c03control['restored_sha256']==pins['files']['v2/internal/game/scripts/shadow_thief.js']
shared_log=gzip.decompress((b/'shared-final-regressions.log.gz').read_bytes()).decode()
assert len([l for l in shared_log.splitlines() if l.startswith('--- PASS: Test')])==4 and 'FAIL' not in shared_log
v={
 'format_version':1,'kind':'shadow-thief','ordinary_node':305,
 'validated_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),
 'host':'a3950x','source_root':pins['source_root'],
 'go_env':{'GOMAXPROCS':'2','GOTMPDIR':'/tmp/d1-strike-second-pass-20261022/shadow-thief/go-tmp','GOCACHE':'/home/nickgregory/.cache/go-build'},
 'intake_remote_verification':'intake-remote-verification.json',
 'final_focused':full,'actual_twice_c03':result('actual-c03-v3'),
 'focused_command':['go','test','./v2/internal/bap','./v2/internal/game','-run','TestShadowSecondPass|TestShadowThief|TestShadowWalker|TestOrdinaryStrike|TestMoonMarsSameScenarioAliases|TestClassifiedCheckpoint','-count=1','-timeout=90s','-json'],
 'controls':['control-receipt.json','readmission-control-receipt.json'],
 'shared_regressions':{'command':['go','test','./v2/internal/bap','-run','^Test(NormalEarnedPendingReconnectKeepsResultsAfterPlayerReadmission|NormalUnfinishedReconnectRetriesPlayerAdmission|MissionRewardEncodingMatchesHardware|EarnedDirectorCheckpointControlsInitialAdmission)$','-count=1','-v'],'top_level_passes':4,'tests_and_subtests':shared_log.count('--- PASS: Test'),'artifact':'shared-final-regressions.log.gz','uncompressed_sha256':hashlib.sha256(shared_log.encode()).hexdigest()},
 'plain_production_build':{'command':['go','build','-o','/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/shadow-thief/final-server-shared-successor','./v2/cmd/d1-v2-server'],'exit_code':0,'artifact':'final-build-shared-successor.log.gz'},
 'owned_source_sha256':owned,
 'shared_successor':{'path':'v2/internal/bap/story_generation.go','sha256':pins['files']['v2/internal/bap/story_generation.go'],'owner':'Coordinator-reviewed Nexus release; no other unfinished shared source imported.'},
 'archive':archive,
 'checks':{'owned_gofmt':'pass','owned_diff_check':'pass','local_owned_equals_tested_remote_and_archive':True,'final_audio_driver_equals_evaluated_candidate':True,'archive_verified':True},
 'audio':{'oracle':'progress_logs/2026-10-22-music-trigger-pass/shadow-thief/audio-ledger-reviewed.json.gz','coverage':'progress_logs/2026-10-22-music-trigger-pass/shadow-thief/coverage.json','oracle_and_coverage_unchanged':True,'steps':29,'f5_updates':12,'before_final_and_misordered_counts':{name:json.loads(gzip.decompress((b/f'feedback-{name}.json.gz').read_bytes()))['controller_output_counts'] for name in ['before','after','misordered']},'clock':'Synthetic and unregistered. No timing/audible acceptance.'},
 'preserved_failed_attempts':[
  {'artifact':'intake-tests.jsonl.gz','classification':'Test-only unused import compile failure, corrected before behavioral claims.'},
  {'artifact':'intake-reproducer-v2.jsonl.gz','classification':'Expected counterexample: native unavailable life cannot refight; living control passes.'},
  {'artifact':'intake-policy-control.jsonl.gz','classification':'Expected test failures preserved; first reporting parser failed on split Go JSON Output. Unique-v2 receipt corrects parser.'},
  {'artifact':'actual-c03-v1.jsonl.gz','classification':'Real deferred-producer failure: unchanged Current does not replay scene.ready.'},
  {'artifact':'actual-c03-v2.jsonl.gz','classification':'Unknown Current fixed to pending, but deferred emitter still unreachable. Reset-owned intent fixes it.'}],
 'fixture_warnings':'Synthetic main Sessions lack real login-session rows. Their unsuppressed persistence warnings remain in logs; asserted mission state, owner identity, terminal/reward paths pass.',
 'limits':['No RPCS3 or new native audible acceptance.','One2016 PS3-labelled recording, exact build/difficulty unknown; second recordings not acquired.','No source quota/full-clear time or source-video player-position registration; objective doorway is best-effort reconstruction.','Optional/transport recurrence, F40 tasks, native Wwise State/predicates and exact callbacks unresolved.','Same in-memory activity authority restoration covered; cold server/fresh-manager reconstruction not claimed.'],
 'cleanup':'No owned compiler/server/emulator remains. Archive verified on NAS; assigned source scratch retained pending coordinator acceptance.'
}
(b/'validation.json').write_text(json.dumps(v,indent=2)+'\n')
print(json.dumps({'cases':full['tests_and_subtests'],'top_level':full['top_level'],'controls':len(control['controls'])+len(c03control['controls']),'source_files':archive['source_files']}))
