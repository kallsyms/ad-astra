from pathlib import Path
import hashlib,json,subprocess,shutil,time,collections
root=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
probe=root/'probe/hash-filter001';case=probe/'case001';source=root/'source/hash-filter-token001'
bundle=root/'bundles/f33-hash-filter001-final001'
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
def load(p):return json.loads(p.read_text())
def save(p,value):
 with p.open('x') as f:json.dump(value,f,indent=2);f.write('\n')
closure=load(probe/'automatic-closure.json');cleanup=load(case/'authority-cleanup.json')
assert closure['status']=='completed' and [x['code'] for x in closure['teardown']]==[0,0,0,0]
assert cleanup['wrote'] and cleanup['native_original_ready'] and cleanup['original_restored']
for container in ['d1-visual-semantics-actors-20261026-client','d1-visual-semantics-actors-20261026-server']:
 state=json.loads(subprocess.check_output(['docker','inspect',container]))[0]['State'];assert state['Status']=='exited' and state['Pid']==0
host=Path('/home/nickgregory/d1-visual-semantics-20261026/actors')
assert sha(host/'server/server.sqlite')=='380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab'
fixture=load(probe/'fixture-launcher.json')
for name,item in fixture['launchers'].items():assert sha(host/name)==item['before']
folders=sorted(case.glob('native-*'));assert len(folders)==22
held=None;fixed_cache=None;hashes=collections.Counter();ready=collections.Counter();poses=[];summaries=[]
for directory in folders:
 v=load(directory/'observation.json');assert all(x['qualified'] for x in v.values())
 c,p,f=v['console'],v['tokens'],v['filter'];n=f['native']
 value=dict(controller=c['controller'],component=c['component_handle'],reference=c['native_filter'],player=p['native'],candidates=n['player'],selectors=n['selectors'],referenced_player=n['reference'])
 if held is None:held=value
 assert held==value
 assert p['native']['tokens']==[0x1c450a3d]
 for snap in [f['before']['filter'],f['after']['filter']]:
  raw=snap['cache_words'];assert raw[0]==1 and raw[9] in [0,0x1c450a3d]
  masked=list(raw);masked[9]=0
  if fixed_cache is None:fixed_cache=masked
  assert masked==fixed_cache
  hashes[str(raw[9])]+=1
 for value in [c['player'],c['player_after'],p['player'],p['player_after']]:
  poses.append({key:value[key] for key in ['address','position','angles','quaternion']})
 ready[str(f['ready'])]+=1
 summaries.append(dict(path=str(directory.relative_to(root)),ready=f['ready'],hash=n['filter'].get('hash'),pending=n['filter']['pending']))
assert all(p==poses[0] for p in poses)
summary=dict(status='passed',observations=22,raw_pose_brackets=len(poses),all_poses_identical=True,held_source_owner_controller_F4_F12_provider=True,held_tokens=[0x1c450a3d],zero_absent=True,only_filter_cache_word_changed=9,hash_snapshot_counts=dict(hashes),ready_counts=dict(ready),sets=summaries,limit='Exact received/cache and ownership observations. Actual prompt and original wire remain independent evidence.')
save(probe/'native-summary.json',summary)
wire=load(probe/'native-original-s05-decode.json');counts=collections.Counter(x['record']['variant'] for x in wire['records'])
trace=root/'server/traces-hash-filter001/decrypted_bap.jsonl';assert sha(trace)==wire['trace_sha256']
clocks=load(probe/'native-f15-companions.json');assert len(clocks['records'])==4
for record in clocks['records']:
 present=[x for x in record['authority'] if x['present']];assert len(present)==1 and present[0]['offset']=='4460'
 children=present[0]['value'];assert [x['offset'] for x in children if x['present']]==['0'] and record['record']['bits']==41
clocks['clock_only']=True;clocks['checks']='Only native ClockReference.Ticks is present; WorldID is absent/retained. These ordinary clock companions do not change the selected Hash scope.'
(probe/'native-f15-companions.json').write_text(json.dumps(clocks,indent=2)+'\n')
images=[]
for label in ['A-authored-control','B-zero-hash','C-authored-restored']:
 image=case/label/'original.png';images.append(dict(label=label,path=str(image.relative_to(root)),sha256=sha(image),brackets=str((image.parent/'brackets.json').relative_to(root))))
receipts=[]
for label in ['capture-original','A-authored-control','B-zero-hash','C-authored-restored','cleanup-authored-original']:
 path=case/(label+'-receipt.json');r=load(path);assert r['status'] in ['observed','written'];receipts.append(dict(path=str(path.relative_to(root)),sha256=sha(path),case_id=r['case_id'],status=r['status']))
selected={x['case_id'] for x in receipts};journal=root/'probe/receipts.jsonl';lines=[s for s in journal.read_text().splitlines() if json.loads(s).get('case_id') in selected]
with (probe/'original-probe-receipts.jsonl').open('x') as f:f.write('\n'.join(lines)+'\n')
shutil.copy2('/tmp/d1-visual-semantics-20261026/hash-filter-api-metadata-overlay_test.go',source/'test-metadata-overlay002.go.txt')
result=dict(status='completed; awaiting independent root review',canonical_case='actors::go.bap.HashFilterPredicate.Hash',source_id='sym_564dd18d95e3c665e411a3bf',runtime_case='actors::runtime.f33.hash_token_console_prompt',proposed_strength='scoped causal',claim='With the full owned token list [1c450a3d] held, the authored Hash control retains Deploy Ghost; changing only Hash to absent scalar 0 removes the prompt, and exact original restoration restores it.',context=closure['result']['identity'],recipient=dict(console='4c63792c:4:66',filter='4c63792c:33:67',config='80cb9304',entity='80ccb628',predicate='80800952',operation=0,require_external=1),held='One original Hash predicate; complete F4/F12, owner/source/provider tokens, Current152 and measured pose held. No Square input.',images=images,wire=dict(trace=str(trace.relative_to(root)),sha256=sha(trace),decode='probe/hash-filter001/native-original-s05-decode.json',schema='80800750',predicate_schema='80800952',target_record_counts=dict(counts),measured_joins=wire['measured_joins'],changed_bits=wire['changed_measured_bits'],record_bits=73,reset=True,sense_schema=None,measured_F4_F12_publications=0,clock_companions='probe/hash-filter001/native-f15-companions.json'),native=dict(summary='probe/hash-filter001/native-summary.json',sets=22,all_full_pose_brackets_identical=True,zero_absent=True),receipts=receipts,cleanup=dict(path='probe/hash-filter001/case001/authority-cleanup.json',full_authored_restoration=True,native_acknowledged=True,closure='probe/hash-filter001/automatic-closure.json',teardown_codes=[0,0,0,0],source_DB_sha256=closure['baseline_DB_sha256']),video='client/hash-filter001-original.mp4',fixture=dict(source_DB_sha256=fixture['source_DB_sha256'],initial_copy_sha256=fixture['copy_DB_sha256'],seed='none',binary=load(source/'private-build-receipt-014.json')['binary_sha256'],disclosure='Exact immutable380c disposable copy with existing opaque40/335 diagnostic loadout and access. Guarded travel is disclosed setup; no item normalization, new gun, enemy/health writes, assists or mission earning.'),setup_limits=['Initial menu timing script missed Set Destination; ordinary same-session correction used. A cursor detector tracked ship texture and was stopped; no field request from those setup actions.','The standard character flow completed its input but failed a Linux screenshot without --full-screen; actual Orbit and subsequent full-screen launch were independently observed.','First route invocation used a nonexistent input trace path and refused before any pose write; corrected actual new trace passed the known route in the same life.'],limits=['This is one exact Hash membership/prompt effect, not wildcard, generic token meaning, operation/enum, multiplayer permission, acceptance or completion.','Hash 0 is an ordinary scalar absent from the exact native provider list; no universal null/empty meaning is assigned.','Bright rendering artifacts in A/B, normal background in C and changing tutorial icon are excluded from field causality.','Same reset=true whole-authority framing is held; it is not claimed absent. Full original cleanup is separate.'])
save(probe/'result.json',result)
bundle.mkdir(exist_ok=False)
paths=set()
for directory in [probe,source]:
 paths.update(x for x in directory.rglob('*') if x.is_file() and '__pycache__' not in x.parts)
paths.add(trace);paths.add(root/'client/hash-filter001-original.mp4')
for record in receipts:paths.add(root/'probe/requests'/(record['case_id']+'.json'))
paths.add(root/'probe/requests/HASH001-initial-inspect.json')
ledger=[dict(path=str(path.relative_to(root)),bytes=path.stat().st_size,sha256=sha(path)) for path in sorted(paths)]
save(bundle/'artifact-hashes.json',ledger)
manifest=dict(status='sealed',root='a3950x:'+str(root),artifacts=len(ledger),ledger=str((bundle/'artifact-hashes.json').relative_to(root)),ledger_sha256=sha(bundle/'artifact-hashes.json'),result='probe/hash-filter001/result.json',result_sha256=sha(probe/'result.json'),closure='probe/hash-filter001/automatic-closure.json',trace=dict(path=str(trace.relative_to(root)),sha256=sha(trace)))
save(bundle/'manifest.json',manifest)
print(json.dumps(manifest))
