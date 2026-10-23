"""Preserve compact non-secret evidence, retaining bulk source/media on NAS."""
from pathlib import Path
import gzip
import hashlib
import json
import shutil

ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
OUT = ROOT / 'durable'
OUT.mkdir(exist_ok=True)
plain = ['source-integrity.json','source-definition-integrity.json','mission-source-review.json',
         'direct-vo-paths.json','recording-sources.json','music-cue0-verified.json','music-cue1-bounded-verified.json',
         'before-runtime-final.json','after-runtime-final.json','audio-query-music.json',
         'audio/decode.json','audio/integrity.json','audio/receipt.json',
         'intake-focused.jsonl','before-runtime.jsonl','before-runtime-v2.jsonl','before-runtime-v3.jsonl',
         'before-runtime-v4.jsonl','after-runtime-v1.jsonl','after-runtime-v2.jsonl','after-runtime-v3.jsonl',
         'after-runtime-v4.jsonl','final-focused-v1.jsonl','final-focused-v2.jsonl']
plain += [f'audio-matches-{c}.json' for c in 'abd']
plain += [f'controls/{c}.jsonl' for c in ['hive-vo-removed','cohort-resume-removed','console-music-change-removed']]
for name in plain:
    path = ROOT / name
    target = OUT / (name.replace('audio/','audio-') + '.gz')
    target.parent.mkdir(exist_ok=True)
    target.write_bytes(gzip.compress(path.read_bytes(),mtime=0))
for name in ['audio-ledger-reviewed.json.gz','before-audio-feedback.json.gz','after-final-audio-feedback.json.gz',
             'group-inventory.json.gz','full-family-inventory.json.gz','whole-flow-ledger.json','audio-reviews.json',
             'trusted-audio-coverage.json','controls/receipt.json']:
    target = OUT / name
    target.parent.mkdir(exist_ok=True)
    shutil.copy2(ROOT / name,target)
bundle = json.loads((ROOT / 'audio-bundle-verified-v2.json').read_text())
def redact(value):
    if isinstance(value,dict):
        value.pop('text',None)
        for item in value.values():redact(item)
    elif isinstance(value,list):
        for item in value:redact(item)
redact(bundle)
(OUT / 'audio-bundle-verified.json.gz').write_bytes(gzip.compress((json.dumps(bundle,indent=2)+'\n').encode(),mtime=0))
rows = [json.loads(line) for line in (ROOT / 'final-focused-v2.jsonl').read_text().splitlines() if line.startswith('{')]
passes = [r for r in rows if r.get('Action') == 'pass' and r.get('Test')]
leaf = [r for r in passes if not any(p['Test'].startswith(r['Test']+'/') for p in passes)]
controls = json.loads((ROOT / 'controls/receipt.json').read_text())
validation = dict(format_version=1,activity=206,offline=True,source_base='/tmp/d1-story-av-20261022/integration-25/source',
    focused_command="GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build GOTMPDIR=/tmp/d1-story-av-20261022/siege-warmind/go-tmp go test -json ./v2/internal/bap ./v2/internal/game -run 'TestSiege|TestEarthMoonPresentationUsesInstalledSpeechAndColdStoppedAuthority/siege|TestEarthMoonOutroHasNoGuessedMusicChoice|TestEarthMoonRestrictionBoundariesHaveActualRecovery/siege' -count=1 -v -timeout=120s",
    test_and_subtest_pass_events=len(passes),leaf_pass_events=len(leaf),failed_events=sum(r.get('Action')=='fail' for r in rows),
    tests=[dict(package=r['Package'],test=r['Test']) for r in passes],
    controls=controls['controls'],
    baseline_failure='before-runtime-v4: full flow passes; actual observer restore recreates surviving cohort and fails invariant',
    setup_limits=['before-runtime throughv3 preserve completion-service/main-writer/observer fixture setup failures, superseded byv4',
                  'after-runtime-v1/v2 preserve missing command-capability setup; v3 exposed projection snapshot flag and landing admission boundary, corrected inv4'],
    audio_feedback=dict(ledger_sha256=hashlib.sha256((ROOT/'audio-ledger-reviewed.json.gz').read_bytes()).hexdigest(),
        before=json.loads(gzip.decompress((ROOT/'before-audio-feedback.json.gz').read_bytes()))['controller_output_counts'],
        after=json.loads(gzip.decompress((ROOT/'after-final-audio-feedback.json.gz').read_bytes()))['controller_output_counts']),
    acceptance_limit='Registered offline runtime/actual writer and source constraints; not a new retail206 replay, acoustic timing score, emulator or native gameplay acceptance')
(OUT / 'validation.json').write_text(json.dumps(validation,indent=2)+'\n')
print(json.dumps(dict(pass_events=len(passes),leaf_pass_events=len(leaf),semantic_controls=len(controls['controls']))))
