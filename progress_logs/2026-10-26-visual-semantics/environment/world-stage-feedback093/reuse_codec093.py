"""Verify already executed world-stage codecs against current relevant bytes."""
import argparse
import hashlib
import json
from pathlib import Path
import shlex
import subprocess

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
FILES = ['v2/internal/bap/bubble.go', 'v2/internal/bap/world_authority.go',
         'v2/internal/bap/schema_bits.go', 'v2/internal/bap/bubble_test.go',
         'v2/internal/bap/world_authority_test.go']
TESTS = ['TestWorldAuthorityHardwareReferences', 'TestTowerBubbleMembershipCapture',
         'TestTowerBubbleRoundTripAndRepeat']
REMOTE = r'''from pathlib import Path
import hashlib,json,sys
names,tests=json.loads(sys.argv[1]),json.loads(sys.argv[2])
root=Path('/tmp/d1-mission-local-lease071');digest=hashlib.sha256();events=[]
for line in (root/'evidence/full071.log').open('rb'):
 digest.update(line)
 try:value=json.loads(line)
 except json.JSONDecodeError:continue
 if value.get('Test') in tests and value.get('Action') in ('run','pass','fail','skip'):events.append(value)
source={name:hashlib.sha256((root/'source071b'/name).read_bytes()).hexdigest() for name in names}
fixture=root/'source-full071/captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
print(json.dumps(dict(log_sha256=digest.hexdigest(),events=events,source071b=source,
 input_manifest_sha256=hashlib.sha256((root/'evidence/full-input071.json').read_bytes()).hexdigest(),
 fixture_sha256=hashlib.sha256(fixture.read_bytes()).hexdigest())))
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    prior = BASE / 'infrastructure/boolean-player-interaction036/full-execution071.json'
    executed = json.loads(prior.read_text())
    actual = json.loads(subprocess.check_output(['ssh', 'epyc2', shlex.join([
        'python3', '-c', REMOTE, json.dumps(FILES), json.dumps(TESTS)])], text=True))
    assert actual['log_sha256'] == executed['log_sha256']
    assert actual['input_manifest_sha256'] == executed['input_manifest_sha256']
    for name in TESTS:
        assert [event['Action'] for event in actual['events'] if event['Test'] == name] == ['run', 'pass']
    actual['current_source'] = {}
    for name in FILES:
        digest = hashlib.sha256((REPO / name).read_bytes()).hexdigest()
        assert actual['source071b'][name] == digest
        actual['current_source'][name] = digest
    fixture = REPO / 'captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
    assert actual['fixture_sha256'] == hashlib.sha256(fixture.read_bytes()).hexdigest()
    actual.update(scope='Exact existing full071 codec/adapter behavior execution reused; no new Go job.',
        prior_execution=str(prior.relative_to(REPO)),
        prior_execution_sha256=hashlib.sha256(prior.read_bytes()).hexdigest(),
        limits=['Relevant field/decoder/bit-reader/test/fixture equality only; no full current-tree suite or blanket historical binary equivalence.',
                'The existing tests cover real State decoding/roundtrip and server response policy. They do not establish native symbolic stage names or client-render effects.',
                'New public stage-only45250/45453 records are independently decoded by pristine native descriptors, not claimed as those old Go test selections.'])
    args.output.write_text(json.dumps(actual, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), tests=len(TESTS))))


if __name__ == '__main__':
    main()
