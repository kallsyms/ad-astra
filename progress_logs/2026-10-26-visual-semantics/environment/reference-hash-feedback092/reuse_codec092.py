"""Verify exact historical Go codec execution and current relevant-source equality."""
import hashlib
import json
from pathlib import Path
import shlex
import subprocess

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
FILES = ['v2/internal/bap/world_authority.go', 'v2/internal/bap/bubble.go',
         'v2/internal/bap/schema_bits.go', 'v2/internal/bap/world_authority_test.go',
         'v2/internal/bap/lair_capture_registry_test.go',
         'v2/internal/bap/capture_fixture_reader_test.go']
REMOTE = r'''from pathlib import Path
import hashlib,json
r=Path('/tmp/d1-mission-local-lease071/evidence')
hash=hashlib.sha256();events=[]
for line in (r/'full071.log').open('rb'):
 hash.update(line)
 try:value=json.loads(line)
 except json.JSONDecodeError:continue
 if value.get('Test')=='TestWorldAuthorityHardwareReferences' and value.get('Action') in ('run','pass','fail','skip'):events.append(value)
source={}
for name in json.loads(__import__('sys').argv[1]):
 source[name]={label:hashlib.sha256((Path(root)/name).read_bytes()).hexdigest() for label,root in [('071b','/tmp/d1-mission-local-lease071/source071b'),('434b','/tmp/d1-public-peer-profile434/source434b')]}
fixture=Path('/tmp/d1-mission-local-lease071/source-full071/captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl')
print(json.dumps(dict(log_sha256=hash.hexdigest(),events=events,
 input_manifest_sha256=hashlib.sha256((r/'full-input071.json').read_bytes()).hexdigest(),
 fixture_sha256=hashlib.sha256(fixture.read_bytes()).hexdigest(),source=source)))
'''


def main():
    prior = BASE / 'infrastructure/boolean-player-interaction036/full-execution071.json'
    executed = json.loads(prior.read_text())
    actual = json.loads(subprocess.check_output(['ssh', 'epyc2', shlex.join([
        'python3', '-c', REMOTE, json.dumps(FILES)])], text=True))
    assert actual['log_sha256'] == executed['log_sha256']
    assert actual['input_manifest_sha256'] == executed['input_manifest_sha256']
    assert [event['Action'] for event in actual['events']] == ['run', 'pass']
    fixture = REPO / 'captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
    assert hashlib.sha256(fixture.read_bytes()).hexdigest() == actual['fixture_sha256']
    for name in FILES:
        digest = hashlib.sha256((REPO / name).read_bytes()).hexdigest()
        assert actual['source'][name]['071b'] == actual['source'][name]['434b'] == digest
        actual['source'][name]['current'] = digest
    actual.update(scope='Reuse actual existing TestWorldAuthorityHardwareReferences execution, with exact relevant codec/field/test/fixture equality. No new Go job.',
        prior_execution=str(prior.relative_to(REPO)), prior_execution_sha256=hashlib.sha256(prior.read_bytes()).hexdigest(),
        limits=['Only relevant source equality is claimed; this is not a full current-tree Go/staticcheck execution or blanket071/434 equivalence.',
                'The existing test validates nonempty reference decoding/roundtrip and malformed extent refusal, not a renderer or incoming-control effect.',
                'Target public13-byte native anchor45012 has no private identity or peer subtrees.'])
    output = HERE / 'codec-validation-reuse092.json'
    assert not output.exists()
    output.write_text(json.dumps(actual, indent=2) + '\n')
    print(json.dumps(dict(path=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
                         exact_files=len(FILES), test='TestWorldAuthorityHardwareReferences', result='pass')))


if __name__ == '__main__':
    main()
