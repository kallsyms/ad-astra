"""Remove each earned producer independently; restore exact source bytes."""
from pathlib import Path
import hashlib
import json
import os
import subprocess

SOURCE = Path('/tmp/d1-story-av-20261022/last-array/source')
ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
script = SOURCE / 'v2/internal/game/scripts/last_array.js'
actors = SOURCE / 'v2/internal/bap/last_array_fixed_actors.go'
original = {path: path.read_bytes() for path in [script, actors]}
env = dict(os.environ, GOMAXPROCS='4', GOCACHE='/home/nickgregory/.cache/go-build',
           GOTMPDIR='/tmp/d1-story-av-20261022/last-array/go-tmp')
receipts = []


def run(label, expected):
    log = ROOT / (label + '.jsonl')
    assert not log.exists(), log
    command = ['go', 'test', '-json', './v2/internal/bap', '-run',
               '^TestLastArrayAVFiniteSourceCohortsAndEarnedOutdoorRelease$',
               '-count=1', '-v', '-timeout=90s']
    with log.open('w') as stream:
        result = subprocess.run(command, cwd=SOURCE, env=env, stdout=stream, stderr=subprocess.STDOUT)
    rows = [json.loads(line) for line in log.read_text().splitlines() if line.startswith('{')]
    output = ''.join(row.get('Output', '') for row in rows)
    receipt = dict(label=label, command=command, exit_code=result.returncode,
                   expected_failure=expected, expected_failure_observed=expected in output,
                   log_sha256=hashlib.sha256(log.read_bytes()).hexdigest())
    receipts.append(receipt)
    assert result.returncode != 0 and receipt['expected_failure_observed'], receipt


try:
    text = original[script].decode()
    needle = 'ctx.state.routeReleased.corridor = true;\n                effect("route");'
    assert text.count(needle) == 1
    script.write_text(text.replace(needle, 'ctx.state.routeReleased.corridor = true;'))
    run('constructor-route-removed-final', 'private admission omitted constructor corridor cohort')
    script.write_bytes(original[script])
    offset = text.index('// A new echoed authority asks for current occupancy')
    index = text.index('renewArrayMonitors();', offset)
    script.write_text(text[:index] + text[index:].replace('renewArrayMonitors();', '', 1))
    run('post-tap-rearm-removed-final', 'pre-tap monitor occurrence borrowed later eligibility')
    script.write_bytes(original[script])
    text = original[actors].decode()
    start = text.index('func lastArrayFixedActorCommands(')
    actors.write_text(text[:start] + '''func lastArrayFixedActorCommands(state map[string]any) ([]storySensorCommand, error) {
    return nil, nil
}
''')
    run('fixed-actor-producer-removed-final', 'actual writer omitted earned fixed actor')
finally:
    for path, data in original.items():
        path.write_bytes(data)
    restored = {str(path.relative_to(SOURCE)): hashlib.sha256(path.read_bytes()).hexdigest() for path in original}
    (ROOT / 'producer-controls-final.json').write_text(json.dumps(dict(
        runs=receipts, source_restored_exact=all(path.read_bytes() == data for path, data in original.items()),
        restored_hashes=restored), indent=2) + '\n')
print(json.dumps(dict(runs=len(receipts), source_restored_exact=True)))
