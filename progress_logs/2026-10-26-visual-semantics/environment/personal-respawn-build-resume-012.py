"""Preserve012 log-reader failure, reuse passing Go checks and unchanged source."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

SOURCE = Path('/tmp/d1-visual-semantics-20261026/environment-personal-respawn-cold-source')
INPUT = Path('/tmp/d1-visual-semantics-20261026/personal-respawn-review-012')
FIRST = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-build-012')
ROOT = FIRST.with_name('personal-respawn-build-012-002')
GO = '/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go'
BINARY = Path('/home/nickgregory/d1-visual-semantics-20261026/environment/bin/d1-v2-server-environment-personal-respawn012')
def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()
def manifest():
    rows = []
    for path in sorted(SOURCE.rglob('*')):
        assert not path.is_symlink()
        if path.is_file():
            rows.append({'path': str(path.relative_to(SOURCE)), 'bytes': path.stat().st_size, 'sha256': sha(path)})
    return rows
assert not ROOT.exists() and not BINARY.exists()
prior = json.loads((FIRST / 'receipt.json').read_text())
assert prior['status'].startswith('FAILED') and [s['exit'] for s in prior['steps']] == [0, 1]
before = manifest()
assert len(before) == 3504 and before == json.loads((FIRST / 'source-before.json').read_text())
ROOT.mkdir()
(ROOT / 'source-before.json').write_text(json.dumps(before, indent=2)+'\n')
receipt = {'status': 'running', 'source': str(SOURCE), 'gomaxprocs': 2, 'package_parallelism': 2,
           'prior_receipt': str(FIRST / 'receipt.json'), 'prior_receipt_sha256': sha(FIRST / 'receipt.json'),
           'reviewed_source_delta': prior['delta'], 'reused_passing_focused_step': prior['steps'][0],
           'log_reader_correction': 'Reassemble go-test JSON Output chunks before regex: original line was split at1024B. No source or tests changed.',
           'original_decoder_sha256': sha(INPUT/'personal-respawn-initial-pristine-012-first.py'),
           'corrected_decoder_sha256': sha(INPUT/'personal-respawn-initial-pristine-012.py'),
           'source_before_sha256': sha(ROOT / 'source-before.json'), 'steps': []}
environment = dict(os.environ, GOMAXPROCS='2', GOCACHE='/home/nickgregory/.cache/go-build',
                   TMPDIR='/tmp/d1-visual-semantics-20261026/personal-respawn-build-tmp-012',
                   GOTMPDIR='/tmp/d1-visual-semantics-20261026/personal-respawn-build-tmp-012', PYTHONDONTWRITEBYTECODE='1')
def save():
    (ROOT / 'receipt.json').write_text(json.dumps(receipt, indent=2)+'\n')
def run(name, argv):
    start = time.time()
    log = ROOT / (name+'.jsonl')
    with log.open('xb') as output:
        result = subprocess.run(argv, cwd=SOURCE, env=environment, stdout=output, stderr=subprocess.STDOUT)
    step = {'name': name, 'argv': argv, 'start_unix': start, 'end_unix': time.time(), 'exit': result.returncode, 'log': str(log), 'log_sha256': sha(log)}
    receipt['steps'].append(step)
    save()
    print(json.dumps(step), flush=True)
    if result.returncode:
        raise RuntimeError(name+' failed')
try:
    run('pristine-native', ['python3', str(INPUT/'personal-respawn-initial-pristine-012.py'), '--log', str(FIRST/'focused-checks.jsonl'), '--output', str(ROOT/'pristine-native-proof.json')])
    run('existing-checks', [GO, 'test', '-json', '-p', '2', './v2/internal/bap', '-run', '^(TestVisualProbe|TestEnvironmentTrialWorldTime|TestGeneratedTowerAdmissionOwnsIdentityAndLifetime$|TestRestorationDirectorAndReturnToTower$|TestGlobalActivityVariablesAndWorldRoleAreIndependent$|TestActivityGlobals|TestSelectedAccountPublication|TestRestorationLocalInitializationPreservesOwnershipAndGlobals$)', '-count=1'])
    run('build', [GO, 'build', '-p', '2', '-o', str(BINARY), './v2/cmd/d1-v2-server'])
    after = manifest()
    assert after == before
    (ROOT/'source-after.json').write_text(json.dumps(after, indent=2)+'\n')
    receipt.update(status='PASS', source_files=len(after), source_after_sha256=sha(ROOT/'source-after.json'), binary=str(BINARY), binary_bytes=BINARY.stat().st_size, binary_sha256=sha(BINARY), native_proof_sha256=sha(ROOT/'pristine-native-proof.json'))
except Exception as error:
    receipt.update(status='FAILED; no dependent step launched', error_type=type(error).__name__, error=str(error))
    save()
    raise
save()
print(json.dumps({'status':'PASS','receipt':str(ROOT/'receipt.json'),'receipt_sha256':sha(ROOT/'receipt.json'),'binary_sha256':receipt['binary_sha256']}),flush=True)
