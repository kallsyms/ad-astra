"""Pin unchanged source; package the leased note correction separately."""
import difflib
import gzip
import hashlib
import json
import subprocess
import tarfile
from pathlib import Path

BASE=Path('/tmp/d1-strike-second-pass-20261022/integration-final/source')
SOURCE=Path('/tmp/d1-mission-second-pass-20261023/regicide/source')
ROOT=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/regicide')
OLD=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/regicide')

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def manifest(root):
    return {str(p.relative_to(root)):sha(p) for p in sorted(root.rglob('*')) if p.is_file()}

def pin(value):
    return hashlib.sha256(json.dumps(value,sort_keys=True,separators=(',',':')).encode()).hexdigest()

def write(name,value):
    (ROOT/name).write_text(json.dumps(value,indent=2)+'\n')

before,after=manifest(BASE),manifest(SOURCE)
assert pin(before)=='a2da1a49bb46fe77e835f50b15da9df4d187de39dffad659aad7880eafb3c86c'
changed=sorted(n for n in set(before)|set(after) if before.get(n)!=after.get(n))
assert changed==[],changed
(ROOT/'source.patch').write_text('')
with tarfile.open(ROOT/'changed-files.tar.gz','w:gz') as bundle:
    for n in changed:
        bundle.add(SOURCE/n,arcname=n)
overlay=before.copy()
with tarfile.open(ROOT/'changed-files.tar.gz','r:gz') as bundle:
    assert sorted(bundle.getnames())==changed
    for member in bundle.getmembers():
        assert member.isfile()
        overlay[member.name]=hashlib.sha256(bundle.extractfile(member).read()).hexdigest()
assert overlay==after
write('source-pins.json',{
    'baseline':str(BASE),'source':str(SOURCE),'baseline_file_count':len(before),'final_file_count':len(after),
    'baseline_manifest_sha256':pin(before),'final_manifest_sha256':pin(after),
    'files':[{'path':n,'intake_sha256':before[n],'final_sha256':after[n]} for n in changed],
    'production_files_identical_to_baseline':True,'all_non_documentation_files_identical_to_baseline':True,
    'bundle_sha256':sha(ROOT/'changed-files.tar.gz'),'patch_sha256':sha(ROOT/'source.patch'),
    'overlay_matches_source':True,'report_only_exporter_removed':'v2/internal/bap/regicide_second_pass_export_test.go',
    'exporter_preserved':'native-window-export.go.txt',
    'plain_build_binary_sha256':sha(SOURCE.parent/'d1-v2-server'),
    'build_boundary':'All final source files equal the built immutable seed; the source-only seed excludes notes, whose leased correction is packaged separately.'})
note_name='notes/regicide-mission.md'
intake_note=ROOT/'note-intake'/note_name
final_note=ROOT/'note-delta'/note_name
note_patch=''.join(difflib.unified_diff(intake_note.read_text().splitlines(True),
                  final_note.read_text().splitlines(True),fromfile='a/'+note_name,tofile='b/'+note_name))
(ROOT/'note.patch').write_text(note_patch)
with tarfile.open(ROOT/'note-files.tar.gz','w:gz') as bundle:
    bundle.add(final_note,arcname=note_name)
write('note-pins.json',{'files':[{'path':note_name,'intake_sha256':sha(intake_note),'final_sha256':sha(final_note)}],
      'patch_sha256':sha(ROOT/'note.patch'),'bundle_sha256':sha(ROOT/'note-files.tar.gz'),
      'lease':'Root exact sentence correction; applied locally under the lease. Notes are excluded from the immutable source-only seed.',
      'intake_provenance':'Exact prior text retained in initial current-note read; original two-line sentence restored in evidence copy to form the reviewable patch.'})
fmt=subprocess.run(['gofmt','-l',*[str(p) for p in sorted(SOURCE.glob('v2/internal/bap/regicide*go'))]],stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
(ROOT/'gofmt.stdout').write_bytes(fmt.stdout)
assert fmt.returncode==0 and not fmt.stdout
diff=subprocess.run(['git','diff','--no-index','--check',str(BASE),str(SOURCE)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
(ROOT/'diff-check.stdout').write_bytes(diff.stdout)
assert diff.returncode==0 and not diff.stdout
assert not (ROOT/'build.log').read_bytes()
test=json.loads((ROOT/'focused-summary.json').read_text())
names=['complete-family-census.json','population-spatial-inventory.json','performance-cinematic-audit.json',
       'source-integrity.json','f11-config.json','f11-policy-evidence.json','mission-bundle-f5-final.json',
       'audio-ledger.json','trusted-coverage.json','final-verified/runtime.json','final-controls-validation.json']
write('validation.json',{
    'kind':'regicide','node':270,'production_change':False,'persistent_test_change':False,
    'documentation_change':'One exact root-leased sentence correction in notes/regicide-mission.md; no historical report rewritten.',
    'focused_command':"go test -json ./v2/internal/bap ./v2/internal/game -run 'TestRegicide|TestEarthMoonOutroHasNoGuessedMusicChoice' -count=1 -v -timeout=120s",
    'focused_results':test,'focused_exit':0,
    'native_export_command':'go test -json ./v2/internal/bap -run TestRegicideSecondPassNativeWindow -count=1 -v -timeout=120s',
    'native_export_exit':0,'native_export_scope':'Existing accepted custom-server safe inners; source path and destination provided by D1_REGICIDE_SECOND_NATIVE_SOURCE/OUT. No retail input claim.',
    'native_export_setup_failure':'First report-only invocation found retained capture absent from immutable source. Preserved failed log; copied exact safe capture to own NAS, set explicit source path, then all packets decoded with0 errors. Production/focused assertions were not weakened.',
    'build_command':'go build -o /tmp/d1-mission-second-pass-20261023/regicide/d1-v2-server ./v2/cmd/d1-v2-server',
    'build_exit':0,'build_environment':{'GOMAXPROCS':'2','GOCACHE':'/home/nickgregory/.cache/go-build','GOTMPDIR':'/tmp/d1-mission-second-pass-20261023/regicide/go-tmp'},
    'build_lease':'Granted and released promptly after checks/plain build.',
    'final_build_boundary':'Complete final source equals built seed. Leased Markdown note delta is separate from the source-only seed.',
    'scoped_gofmt_clean':True,'diff_check_exit':0,'exact_overlay_matches':True,
    'source_oracle_pins':{str(OLD/n):sha(OLD/n) for n in names},
    'fixed_native_provenance':'native-presentation-correction.json',
    'frozen_comparison':'frozen-writer-audio-comparison.json',
    'controls':'Historical staging/VO omission, wrong-event and F11 omission controls remain pinned. New complete absent-F40/native presentation evidence falsifies a necessary omission inference. No production improvement or new mutation result claimed.',
    'not_run':['RPCS3','new Ghidra session','full Go/staticcheck/CI','commit/push']})
print(json.dumps({'changed':changed,'final_manifest':pin(after),'bundle':sha(ROOT/'changed-files.tar.gz'),
                  'patch':sha(ROOT/'source.patch'),'focused_cases':test['passed_cases']}))
