"""Run the finite pre/post membership serialization and compile checks in one EPYC slot."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path('/tmp/d1-membership-control-name105b')
EVIDENCE = ROOT / 'evidence'
ENVIRONMENT = dict(os.environ, GOMAXPROCS='2', GOFLAGS='-p=2')


def inputs(label):
    receipt = json.loads((EVIDENCE / ('source-' + label + '105b.json')).read_text())
    source = Path(receipt['source'])
    for row in receipt['files']:
        assert hashlib.sha256((source / row['path']).read_bytes()).hexdigest() == row['sha256'], row['path']
    row = receipt['support_file']
    assert hashlib.sha256((source / row['path']).read_bytes()).hexdigest() == row['sha256']
    return source


def execute(name, source, command):
    output = EVIDENCE / (name + '105b.log')
    start = time.monotonic()
    with output.open('xb') as stream:
        process = subprocess.run(command, cwd=source, env=ENVIRONMENT,
                                 stdout=stream, stderr=subprocess.STDOUT)
    row = dict(name=name, command=command, source=str(source), exit=process.returncode,
        seconds=time.monotonic() - start, log=str(output),
        log_sha256=hashlib.sha256(output.read_bytes()).hexdigest())
    print(json.dumps(row), flush=True)
    if process.returncode:
        raise RuntimeError(f'{name} failed; see {output}')
    return row


def main():
    before, after = inputs('before'), inputs('after')
    results = []
    for label, source in [('before', before), ('after', after)]:
        results.append(execute('serialize-' + label, source,
            ['go', 'run', '-p', '2', './v2/.counter105/serialize105.go']))
    old = (EVIDENCE / 'serialize-before105.log').read_bytes()
    new = (EVIDENCE / 'serialize-after105.log').read_bytes()
    assert old == new
    cases = [json.loads(line) for line in new.splitlines()]
    assert len(cases) == 4
    for row in cases:
        assert len(bytes.fromhex(row['wire_hex'])) == 12
        assert row['wire_hex'] == row['reencoded_hex']
        assert 'Counter' in row['legacy_json'] and 'Unknown04' not in row['legacy_json']
    comparison = dict(status='byte-exact pre/post wire and legacy JSON', cases=cases,
        before_and_after_sha256=hashlib.sha256(new).hexdigest(),
        scope='Actual old/current package methods with identical literal legacy JSON inputs; no mirrored-name tests.')
    (EVIDENCE / 'serialization105b.json').write_text(json.dumps(comparison, indent=2) + '\n')
    results.append(execute('reconnect-tests', after,
        ['go', 'test', '-p', '2', './v2/internal/bap', '-count=1', '-json', '-run',
         '^(TestActivityReconnectReusesOnlyClosedAdmission|TestMissionReconnectPublishesWithoutWorldHeartbeat|TestCheckpointQueenCapturedAcquisitionStates|TestLairGlobalRegistrationSurvivesAdmissionFailureAndLocalTravel)$']))
    results.append(execute('staticcheck', after,
        ['go', 'run', '-p', '2', 'honnef.co/go/tools/cmd/staticcheck@v0.8.1', './v2/internal/bap']))
    inputs('before')
    inputs('after')
    result = dict(status='PASS', checks=results,
        serialization_sha256=hashlib.sha256((EVIDENCE / 'serialization105b.json').read_bytes()).hexdigest(),
        exact_source_manifests_unchanged=True,
        no_runtime_or_new_mirrored_name_tests=True,
        validation_limit='Qualified pure101 plus only the exact five-file field/caller/test rename delta. Other current owner drafts are excluded; no full current-tree suite claim.')
    output = EVIDENCE / 'validation105b.json'
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(), status='PASS')), flush=True)


if __name__ == '__main__':
    main()
