import difflib,gzip,hashlib,json,subprocess,tarfile
from pathlib import Path
base=Path('/tmp/d1-strike-second-pass-20261022/integration-final/source');source=Path('/tmp/d1-mission-second-pass-20261023/last-array/source');r=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/last-array')
sha=lambda b:hashlib.sha256(b).hexdigest()
def manifest(root):return {str(p.relative_to(root)):sha(p.read_bytes()) for p in sorted(root.rglob('*')) if p.is_file()}
a,b=manifest(base),manifest(source);pin=lambda d:sha(json.dumps(d,sort_keys=True,separators=(',',':')).encode());assert pin(a)=='a2da1a49bb46fe77e835f50b15da9df4d187de39dffad659aad7880eafb3c86c'
changed=sorted(p for p in set(a)|set(b) if a.get(p)!=b.get(p));allowed={'v2/internal/bap/last_array.go','v2/internal/bap/last_array_presentation.go','v2/internal/bap/last_array_av_test.go','v2/internal/bap/last_array_music_end_test.go','v2/internal/game/scripts/last_array.js'};assert set(changed)==allowed,changed
patch=''
for name in changed:
 old=(base/name).read_text().splitlines(keepends=True) if name in a else [];new=(source/name).read_text().splitlines(keepends=True);patch+='diff --git a/'+name+' b/'+name+'\n'
 if name not in a:patch+='new file mode 100644\n'
 patch+=''.join(difflib.unified_diff(old,new,fromfile='a/'+name if name in a else '/dev/null',tofile='b/'+name))
(r/'source.patch').write_text(patch)
with tarfile.open(r/'changed-files.tar.gz','w:gz') as bundle:
 for name in changed:bundle.add(source/name,arcname=name)
overlay=dict(a)
for name in changed:
 if name in b:overlay[name]=b[name]
 else:overlay.pop(name,None)
assert overlay==b
pins={'baseline':str(base),'source':str(source),'baseline_file_count':len(a),'final_file_count':len(b),'baseline_manifest_sha256':pin(a),'final_manifest_sha256':pin(b),'files':[{'path':p,'before_sha256':a.get(p),'after_sha256':b.get(p)} for p in changed],'production_files_changed':[p for p in changed if not p.endswith('_test.go')],'bundle_sha256':sha((r/'changed-files.tar.gz').read_bytes()),'patch_sha256':sha((r/'source.patch').read_bytes()),'overlay_matches_source':overlay==b,'report_only_exporter_removed':'v2/internal/bap/last_array_second_pass_export_test.go','tested_exporter_preserved':'original-context-export.go.txt','final_plain_build_binary_sha256':sha((source.parent/'d1-v2-server').read_bytes())}
(r/'source-pins.json').write_text(json.dumps(pins,indent=2)+'\n')
files=[str(source/p) for p in changed if p.endswith('.go')];res=subprocess.run(['gofmt','-l',*files],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(r/'gofmt.stdout').write_bytes(res.stdout);assert res.returncode==0 and not res.stdout
res=subprocess.run(['git','diff','--no-index','--check',str(base),str(source)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(r/'diff-check.stdout').write_bytes(res.stdout);assert res.returncode==1 and not res.stdout
runtime=json.load(open(r/'runtime-comparison.json'));run=json.load(open(r/'final-run-receipt-v2.json'));controls=json.load(open(r/'control-receipt.json'));census=json.load(open(r/'full-authority-census.json'));old=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
oracles=['v2/internal/bap/testdata/retail-presentation/last-array-av-runtime.json','v2/internal/bap/testdata/last-array-av-source.json','v2/internal/bap/testdata/last-array-av-fixed-source.json','tools/encounter_audio_evidence.py']
validation={'scope':'The Last Array169 second combined content pass','source_pins':'source-pins.json','build_environment':{'GOMAXPROCS':'2','GOCACHE':'/home/nickgregory/.cache/go-build','GOTMPDIR':'/tmp/d1-mission-second-pass-20261023/last-array/go-tmp'},'run':run,'final_passed_cases':runtime['comparison']['after']['passed_cases'],'final_top_level':runtime['comparison']['after']['passed_top_level'],'intake_passed_cases_including_report_exporter':runtime['comparison']['before']['passed_cases'],'intake_behavior_cases':runtime['comparison']['before']['passed_cases']-1,'controls':controls,'frozen_audio_before_after':runtime['comparison']['after']['audio_controller_counts'],'source_manifest':pin(b),'gofmt_clean':True,'diff_check_expected_exit':1,'diff_check_no_diagnostics':True,'oracle_pins':{p:sha((source/p).read_bytes()) for p in oracles},'reused_oracle_pins':{str(old/p):sha((old/p).read_bytes()) for p in ['audio-ledger-reviewed.json.gz','trusted-audio-coverage.json','fixed-source-contract.json','music-cue1.xml']},'capture_sha256':census['capture_sha256'],'historical_correction':'Full capture positively supplies174 private field10 reports, including87 positive reports. Prior absence claim is false; canonical serving-generation probes remain distinct. No population policy changed.','not_run':['RPCS3','new Ghidra session','full Go/staticcheck/CI','commit/push']}
validation['historical_correction']=validation['historical_correction'].replace('87 positive',str(census['private_positive_consumed_template_reports'])+' positive')
receipt=json.load(open(r/'final-new-test-receipt.json'));assert receipt['exit_code']==0
validation['final_new_test_run']=receipt
validation['full_suite_predecessor_only_difference']='The new test informational limit string says captured11-tick delay instead of captured interval. Production and assertions are identical.'
testpath='v2/internal/bap/last_array_music_end_test.go';current=(source/testpath).read_bytes();assert current.count(b'captured interval')==1;predecessor=dict(b);predecessor[testpath]=sha(current.replace(b'captured interval',b'captured11-tick delay'))
validation['full_suite_predecessor_manifest_sha256']=pin(predecessor)
validation['final_new_test_manifest_sha256']=pin(b)
assert all(b[p]==value for p,value in controls['restored_source_hashes'].items())
validation['production_matches_full_suite_build_and_controls']=True
(r/'validation.json').write_text(json.dumps(validation,indent=2)+'\n');print(json.dumps({'changed':changed,'final_files':len(b),'final_manifest':pin(b),'bundle_sha256':pins['bundle_sha256'],'patch_sha256':pins['patch_sha256'],'cases':validation['final_passed_cases']}))
