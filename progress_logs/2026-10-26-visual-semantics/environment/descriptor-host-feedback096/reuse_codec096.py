"""Reuse executed descriptor parser/lease tests with exact relevant-source checks."""
import argparse
import hashlib
import json
from pathlib import Path
import shlex
import subprocess

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
FILES = ['v2/internal/bap/global_activity_state.go',
         'v2/internal/bap/service_select_request.go',
         'v2/internal/bap/service_select_request_test.go',
         'v2/internal/bap/activity_service_lease.go',
         'v2/internal/bap/schema_bits.go', 'v2/internal/bap/bubble.go',
         'v2/internal/bap/testdata/service_select_host_prefix.json']
TESTS = ['TestServiceSelectDecodesDirectorIntent',
         'TestServiceSelectHardwareCheckpoint',
         'TestServiceLeaseRetainsOnlyPrimaryLaunchIntent']
COMMENT = ('\t// AIAggression is a provisional label from the FNV1 preimage\n'
           '\t// "ai_aggression_tier" for key 0x65de5ea5; its decision consumer and\n'
           '\t// individual value meanings remain unqualified.\n')
REMOTE = r'''from pathlib import Path
import hashlib,json,sys
names,tests=json.loads(sys.argv[1]),json.loads(sys.argv[2])
root=Path('/tmp/d1-mission-local-lease071');digest=hashlib.sha256();events=[]
for line in (root/'evidence/full071.log').open('rb'):
 digest.update(line)
 try:value=json.loads(line)
 except json.JSONDecodeError:continue
 if value.get('Test') in tests and value.get('Action') in ('run','pass','fail','skip'):events.append(value)
sources={name:(root/'source071b'/name).read_text() for name in names}
print(json.dumps(dict(log_sha256=digest.hexdigest(),events=events,sources=sources,
 input_manifest_sha256=hashlib.sha256((root/'evidence/full-input071.json').read_bytes()).hexdigest())))
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    prior = BASE / 'infrastructure/boolean-player-interaction036/full-execution071.json'
    executed = json.loads(prior.read_text())
    raw = json.loads(subprocess.check_output(['ssh', 'epyc2', shlex.join([
        'python3', '-c', REMOTE, json.dumps(FILES), json.dumps(TESTS)])], text=True))
    assert raw['log_sha256'] == executed['log_sha256']
    assert raw['input_manifest_sha256'] == executed['input_manifest_sha256']
    for name in TESTS:
        assert [event['Action'] for event in raw['events'] if event['Test'] == name] == ['run', 'pass']
    sources = {}
    for name, old in raw.pop('sources').items():
        current = (REPO / name).read_text()
        if name == 'v2/internal/bap/global_activity_state.go':
            assert current.count(COMMENT) == 1
            assert current.replace(COMMENT, '', 1) == old
            relation = 'Exact source after reversing only the known three-line AIAggression provenance comment; all descriptor code/declarations unchanged.'
        else:
            assert current == old
            relation = 'byte-equal'
        sources[name] = dict(source071b_sha256=hashlib.sha256(old.encode()).hexdigest(),
                            current_sha256=hashlib.sha256(current.encode()).hexdigest(), relation=relation)
    raw.update(scope='Actual full071 parser/lease execution reused for exact shared ActivityDescriptor declarations. No new Go job.',
        prior_execution=str(prior.relative_to(REPO)),
        prior_execution_sha256=hashlib.sha256(prior.read_bytes()).hexdigest(),
        relevant_source=sources,
        limits=['No full current-tree suite or blanket historical binary equivalence is claimed.',
                'The tests check captured empty identifier/hash values, checkpoint choices, malformed extents and lease identity retention. They do not exercise nonempty identifier resolution or a native hash algorithm.',
                'The hardware test prefix is byte-matched against the complete original request by decode096, using pristine native descriptor decoding independently of the Go codec.'])
    args.output.write_text(json.dumps(raw, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), tests=len(TESTS))))


if __name__ == '__main__':
    main()
