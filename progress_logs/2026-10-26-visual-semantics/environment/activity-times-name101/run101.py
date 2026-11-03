"""Run the finite pre/post serialization and compile checks in one EPYC slot."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path('/tmp/d1-activity-times-name101')
EVIDENCE = ROOT / 'evidence'
ENVIRONMENT = dict(os.environ, GOMAXPROCS='2', GOFLAGS='-p=2')


def inputs(label):
    receipt = json.loads((EVIDENCE / ('source-' + label + '101.json')).read_text())
    source = Path(receipt['source'])
    for row in receipt['files']:
        assert hashlib.sha256((source / row['path']).read_bytes()).hexdigest() == row['sha256'], row['path']
    row = receipt['support_file']
    assert hashlib.sha256((source / row['path']).read_bytes()).hexdigest() == row['sha256']
    return source


def execute(name, source, command):
    output = EVIDENCE / (name + '101.log')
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
            ['go', 'run', '-p', '2', './.times101/serialize101.go']))
    old = (EVIDENCE / 'serialize-before101.log').read_bytes()
    new = (EVIDENCE / 'serialize-after101.log').read_bytes()
    assert old == new
    cases = [json.loads(line) for line in new.splitlines()]
    assert len(cases) == 3
    assert [row['bits'] for row in cases][0] == 8
    for row in cases:
        assert {'GlobalTicks', 'SelectedTicks', 'UnixTime'} <= row['legacy_json'].keys()
        assert not {'Unknown08', 'Unknown0C', 'Unknown10'} & row['legacy_json'].keys()
    comparison = dict(status='byte-exact pre/post wire and legacy JSON', cases=cases,
        before_and_after_sha256=hashlib.sha256(new).hexdigest(),
        scope='Actual old/current package methods with identical literal legacy JSON inputs; no mirrored-name tests.')
    (EVIDENCE / 'serialization101.json').write_text(json.dumps(comparison, indent=2) + '\n')
    results.append(execute('codec-tests', after,
        ['go', 'test', '-p', '2', './internal/bapwire', '-count=1', '-json']))
    results.append(execute('producer-compile', after,
        ['go', 'test', '-p', '2', './v2/internal/bap', '-run', '^$', '-count=1', '-json']))
    results.append(execute('staticcheck', after,
        ['go', 'run', '-p', '2', 'honnef.co/go/tools/cmd/staticcheck@v0.8.1',
         './internal/bapwire', './v2/internal/bap']))
    inputs('before')
    inputs('after')
    result = dict(status='PASS', checks=results,
        serialization_sha256=hashlib.sha256((EVIDENCE / 'serialization101.json').read_bytes()).hexdigest(),
        exact_source_manifests_unchanged=True,
        no_runtime_or_new_mirrored_name_tests=True,
        validation_limit='Qualified pure434b plus only the exact two-file name/comment delta. Other current owner drafts are excluded; no full current-tree suite claim.')
    output = EVIDENCE / 'validation101.json'
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(), status='PASS')), flush=True)


if __name__ == '__main__':
    main()
