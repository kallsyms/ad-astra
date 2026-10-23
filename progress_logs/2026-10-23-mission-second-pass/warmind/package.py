import difflib,gzip,hashlib,io,json,subprocess,tarfile
from pathlib import Path
base=Path('/tmp/d1-strike-second-pass-20261022/integration-final/source');source=Path('/tmp/d1-mission-second-pass-20261023/warmind/source');r=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/warmind')
def digest(b):return hashlib.sha256(b).hexdigest()
def manifest(p):return {str(x.relative_to(p)):digest(x.read_bytes()) for x in sorted(p.rglob('*')) if x.is_file()}
a,b=manifest(base),manifest(source)
def pin(x):return digest(json.dumps(x,sort_keys=True,separators=(',',':')).encode())
assert pin(a)=='a2da1a49bb46fe77e835f50b15da9df4d187de39dffad659aad7880eafb3c86c'
changed=sorted(x for x in set(a)|set(b) if a.get(x)!=b.get(x));assert not changed,changed
(r/'source.patch').write_text('')
with tarfile.open(r/'changed-files.tar.gz','w:gz') as bundle:
 for name in changed:bundle.add(source/name,arcname=name)
pins={'baseline':str(base),'source':str(source),'baseline_file_count':len(a),'final_file_count':len(b),'baseline_manifest_sha256':pin(a),'final_manifest_sha256':pin(b),'files':[],'production_files_identical_to_baseline':True,'all_final_source_files_identical_to_baseline':True,'bundle_sha256':digest((r/'changed-files.tar.gz').read_bytes()),'patch_sha256':digest((r/'source.patch').read_bytes()),'overlay_matches_source':a==b,'report_only_exporter_removed':'v2/internal/bap/warmind_second_pass_export_test.go','tested_exporter_preserved':'original-context-export.go.txt','final_plain_build_binary_sha256':digest((source.parent/'d1-v2-server').read_bytes())}
(r/'source-pins.json').write_text(json.dumps(pins,indent=2)+'\n')
fmtfiles=sorted(source.glob('v2/internal/bap/warmind*go'))
res=subprocess.run(['gofmt','-l',*[str(x) for x in fmtfiles]],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(r/'gofmt.stdout').write_bytes(res.stdout);assert res.returncode==0 and not res.stdout
res=subprocess.run(['git','diff','--no-index','--check',str(base),str(source)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(r/'diff-check.stdout').write_bytes(res.stdout);assert res.returncode==0 and not res.stdout
summary=json.load(open(r/'focused-summary.json'));run=json.load(open(r/'run-receipt.json'))
oracles=['captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl','v2/internal/bap/testdata/retail-presentation/warmind-av-private-flow.json','tools/encounter_audio_evidence.py']
old=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
p={'scope':'The Warmind167 ordinary fresh second content pass','production_change':False,'persistent_test_change':False,'source_pins':'source-pins.json','build_environment':{'GOMAXPROCS':'2','GOCACHE':'/home/nickgregory/.cache/go-build','GOTMPDIR':'/tmp/d1-mission-second-pass-20261023/warmind/go-tmp'},'focused_test_run':{**run,**summary},'behavior_cases_excluding_report_exporter':summary['passed_cases']-1,'top_level_behavior_tests_excluding_report_exporter':summary['passed_top_level']-1,'scoped_gofmt_clean':True,'diff_check_exit':0,'source_manifest_equal':True,'oracle_pins':{x:digest((source/x).read_bytes()) for x in oracles},'reused_audio_oracle_pins':{str(old/x):digest((old/x).read_bytes()) for x in ['audio-ledger-final.json.gz','trusted-audio-coverage.json','final-runtime.json','producer-controls-final.json']},'frozen_audio_before_after':{'compatible_controller_emitted':4,'possible_binding_emitted_unresolved_action_role':4,'unknown_runtime_coverage':6,'not_scored_identity_unresolved':361,'actual_f5_observations':19,'timing_score':'Not registered; no native timing or audible improvement claimed.'},'controls':'No new production/test improvement claimed. Existing independent prior actual-writer arming omission and wave02c omission controls are retained as provenance; the new complete census adds content evidence without re-running unchanged shared mutations. The partial nested quota and ordinary false actor45 constructor are captured negative controls.','not_run':['RPCS3','new Ghidra session','full Go/staticcheck/CI','commit/push']}
(r/'validation.json').write_text(json.dumps(p,indent=2)+'\n')
print(json.dumps({'changed':changed,'files':len(b),'manifest':pin(b),'behavior_cases':p['behavior_cases_excluding_report_exporter'],'top_level_behavior':p['top_level_behavior_tests_excluding_report_exporter'],'bundle_sha256':pins['bundle_sha256']}))
