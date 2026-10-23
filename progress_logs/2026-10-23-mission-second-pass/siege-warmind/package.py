"""Pin an unchanged tested source and its lightweight, empty overlay."""
import gzip
import hashlib
import json
import subprocess
import tarfile
from pathlib import Path

BASE = Path('/tmp/d1-strike-second-pass-20261022/integration-final/source')
SOURCE = Path('/tmp/d1-mission-second-pass-20261023/siege-warmind/source')
ROOT = Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/siege-warmind')
OLD = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')

def digest(data):
    return hashlib.sha256(data).hexdigest()

def manifest(root):
    return {str(p.relative_to(root)):digest(p.read_bytes())
            for p in sorted(root.rglob('*')) if p.is_file()}

def pin(value):
    return digest(json.dumps(value,sort_keys=True,separators=(',',':')).encode())

def write(name,value):
    (ROOT/name).write_text(json.dumps(value,indent=2)+'\n')

baseline, final = manifest(BASE), manifest(SOURCE)
assert pin(baseline)=='a2da1a49bb46fe77e835f50b15da9df4d187de39dffad659aad7880eafb3c86c'
assert baseline==final
(ROOT/'source.patch').write_text('')
with tarfile.open(ROOT/'changed-files.tar.gz','w:gz') as bundle:
    pass
with tarfile.open(ROOT/'changed-files.tar.gz','r:gz') as bundle:
    assert bundle.getnames()==[]
write('source-pins.json',{
    'baseline':str(BASE),'source':str(SOURCE),
    'baseline_file_count':len(baseline),'final_file_count':len(final),
    'baseline_manifest_sha256':pin(baseline),'final_manifest_sha256':pin(final),
    'files':[],'production_files_identical_to_baseline':True,
    'all_final_source_files_identical_to_baseline':True,
    'bundle_sha256':digest((ROOT/'changed-files.tar.gz').read_bytes()),
    'patch_sha256':digest((ROOT/'source.patch').read_bytes()),
    'overlay_matches_source':True,'no_temporary_source_exporter_created':True,
    'final_plain_build_binary_sha256':digest((SOURCE.parent/'d1-v2-server').read_bytes())})
gofiles = sorted(SOURCE.glob('v2/internal/bap/siege_of_the_warmind*go'))
fmt = subprocess.run(['gofmt','-l',*[str(p) for p in gofiles]],stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
(ROOT/'gofmt.stdout').write_bytes(fmt.stdout)
assert fmt.returncode==0 and not fmt.stdout
diff = subprocess.run(['git','diff','--no-index','--check',str(BASE),str(SOURCE)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
(ROOT/'diff-check.stdout').write_bytes(diff.stdout)
assert diff.returncode==0 and not diff.stdout
assert not (ROOT/'build.log').read_bytes()
tests = json.loads((ROOT/'focused-summary.json').read_text())
oracle_names = ['audio-ledger-reviewed.json.gz','trusted-audio-coverage.json','after-runtime-final.json',
                'after-final-audio-feedback.json.gz','controls/receipt.json','source-catalog.json',
                'full-family-inventory.json.gz','group-inventory.json.gz','audio-bundle-verified-v2.json']
write('validation.json',{
    'scope':'Siege of the Warmind206 ordinary fresh second content pass',
    'production_change':False,'persistent_test_change':False,'source_pins':'source-pins.json',
    'focused_command':"go test -json ./v2/internal/bap ./v2/internal/game -run 'TestSiege|TestEarthMoonPresentationUsesInstalledSpeechAndColdStoppedAuthority/siege|TestEarthMoonOutroHasNoGuessedMusicChoice|TestEarthMoonRestrictionBoundariesHaveActualRecovery/siege' -count=1 -v -timeout=120s",
    'focused_exit':0,'focused_results':tests,
    'build_command':'go build -o /tmp/d1-mission-second-pass-20261023/siege-warmind/d1-v2-server ./v2/cmd/d1-v2-server',
    'build_exit':0,'build_environment':{'GOMAXPROCS':'2','GOCACHE':'/home/nickgregory/.cache/go-build',
                                      'GOTMPDIR':'/tmp/d1-mission-second-pass-20261023/siege-warmind/go-tmp'},
    'root_build_lease':'Granted; released immediately after focused tests and plain build.',
    'scoped_gofmt_clean':True,'diff_check_exit':0,'source_manifest_equal':True,
    'reused_oracle_pins':{str(OLD/name):digest((OLD/name).read_bytes()) for name in oracle_names},
    'current_source_fixture':{'path':'v2/internal/bap/testdata/siege-warmind-av-source.json',
                              'sha256':digest((SOURCE/'v2/internal/bap/testdata/siege-warmind-av-source.json').read_bytes())},
    'audio_result':json.loads((ROOT/'frozen-audio-comparison.json').read_text()),
    'runtime_result':'frozen-runtime-comparison.json',
    'controls':'No improvement is claimed. Prior three meaningful scratch omission/old-policy controls remain pinned provenance; unchanged mutations were not repeated. New exact-volume namespace/mode negatives, light fingerprint shuffled-time null and variant-qualified video contexts discriminate the rejected content hypotheses.',
    'not_run':['RPCS3','new Ghidra session','full Go/staticcheck/CI','commit/push']})
write('reused-control-provenance.json',json.loads((OLD/'controls/receipt.json').read_text()))
print(json.dumps({'changed_files':[],'manifest':pin(final),'tests':tests['passed_cases'],
                  'bundle_sha256':digest((ROOT/'changed-files.tar.gz').read_bytes())}))
