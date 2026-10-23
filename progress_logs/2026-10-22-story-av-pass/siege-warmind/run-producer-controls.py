"""Remove one owned producer at a time, then restore exact final source bytes."""
from pathlib import Path
import hashlib
import json
import os
import subprocess

SOURCE = Path('/tmp/d1-story-av-20261022/siege-warmind/source')
ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind/controls')
ROOT.mkdir(exist_ok=False)
ENV = dict(os.environ, GOMAXPROCS='4', GOCACHE='/home/nickgregory/.cache/go-build',
           GOTMPDIR='/tmp/d1-story-av-20261022/siege-warmind/go-tmp')
CASES = [
    ('hive-vo-removed', 'v2/internal/game/scripts/siege_of_the_warmind.js',
     '            if (!ctx.state.hallCleared) common.presentation(ctx, "hive-entry");',
     '            // Deliberate removal control: omitted Hive-entry producer.',
     'TestSiegeAVFullRegisteredFlowActualWriter',
     'full earned writer flow omitted an independently sourced controller'),
    ('cohort-resume-removed', 'v2/internal/bap/siege_of_the_warmind_population.go',
     'batch[i].Restart, batch[i].ResumeAllocation = false, true',
     'batch[i].Restart, batch[i].ResumeAllocation = true, false',
     'TestSiegeAVObserverRetainsPublishedLivingCohort',
     'ordinary observer replacement recreated a surviving cohort'),
    ('console-music-change-removed', 'v2/internal/game/scripts/siege_of_the_warmind.js',
     '            ctx.state.consoleActivated = true;\n            effect("music-state");',
     '            ctx.state.consoleActivated = true;\n            // Deliberate removal control: omitted retained music change.',
     'TestSiegeAVConsoleMusicRetainsAgeAndFrozenFailedWrite',
     'actual writer has another retained score selection'),
]
receipt = []
for label, name, original, replacement, test, diagnostic in CASES:
    path = SOURCE / name
    baseline = path.read_bytes()
    text = baseline.decode()
    if text.count(original) != 1:
        raise ValueError(f'{label}: ambiguous mutation site')
    modified = text.replace(original, replacement).encode()
    output = ROOT / f'{label}.jsonl'
    try:
        path.write_bytes(modified)
        with output.open('w') as log:
            result = subprocess.run(['go','test','-json','./v2/internal/bap','-run',f'^{test}$',
                                     '-count=1','-v','-timeout=120s'],cwd=SOURCE,env=ENV,stdout=log,stderr=subprocess.STDOUT)
    finally:
        path.write_bytes(baseline)
    rows = [json.loads(line) for line in output.read_text().splitlines() if line.startswith('{')]
    valid = result.returncode == 1 and any(r.get('Test') == test and r.get('Action') == 'fail' for r in rows)
    valid = valid and any(diagnostic in r.get('Output','') for r in rows)
    restored = path.read_bytes() == baseline
    receipt.append(dict(id=label,path=name,test=test,returncode=result.returncode,expected_diagnostic=diagnostic,
                        semantic_failure_observed=valid,restored=restored,
                        source_sha256=hashlib.sha256(baseline).hexdigest(),
                        mutated_sha256=hashlib.sha256(modified).hexdigest(),
                        log_sha256=hashlib.sha256(output.read_bytes()).hexdigest()))
    if not valid or not restored:
        raise ValueError(f'{label}: removal did not produce the expected semantic failure')
(ROOT / 'receipt.json').write_text(json.dumps(dict(controls=receipt, limits=['Controls enforce the declared source-supported reconstruction; they do not recover the exact retail callback.']),indent=2)+'\n')
print(json.dumps(dict(semantic_controls=len(receipt),all_restored=all(r['restored'] for r in receipt))))
