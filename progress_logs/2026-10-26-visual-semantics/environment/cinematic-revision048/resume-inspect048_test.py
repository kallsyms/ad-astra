"""Fresh-process continuation controls with the retained actual inspect receipt."""
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent


def run(root, control):
    spec = importlib.util.spec_from_file_location('revision048_fixtures', HERE / 'reader048_test.py')
    fixtures = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(fixtures)
    spec = importlib.util.spec_from_file_location('revision048_cli', HERE / 'cli048_test.py')
    cli = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(cli)
    writer = json.loads((HERE / 'actual-writer048.json').read_text())
    writer['initial'] = dict(Movie=None, Filter=None)
    memory_files = {}
    for stage, key in [('baseline', 'initial'), ('prepared', 'prepare'), ('same', 'A'),
                       ('changed', 'B'), ('cleanup', 'cleanup')]:
        movie = writer[key]['Movie']
        memory, loaded, dependencies = fixtures.fixture(stage, 0 if movie is None else movie['Unknown00'])
        if control == 'native-drift' and stage == 'baseline':
            memory.put(0x4400010C, 1)
        path = root / (stage + '.memory.json')
        path.write_text(json.dumps(dict(offline_only=True, process=[123, 456], bytes=memory.bytes,
                                        loaded=loaded, dependencies=dependencies)))
        memory_files[stage] = str(path)
    manifest = root / 'fixture.json'
    manifest.write_text(json.dumps(dict(writer=writer, memory=memory_files,
                                        started_packet_hex=cli.started_packet())))
    environment = root / 'runtime.json'
    tools = os.environ.get('D1_TOOLS', str(Path.cwd() / 'tools'))
    environment.write_text(json.dumps(dict(RPCS3_RUNTIME_LOG='/run/client/rpcs3/RPCS3.log',
                                            PYTHONPATH=tools, D1_TOOLS=tools)))
    ctl = root / 'offline_ctl.py'
    ctl.write_text("import pathlib,sys\nassert sys.argv[1:3]==['screenshot','--full-screen']\npathlib.Path(sys.argv[3]).write_bytes(b'offline-only')\n")
    output = root / 'result'
    for directory in (output, output / 'requests', output / 'client', output / 'native', root / 'server'):
        directory.mkdir()
    retained = root / 'retained-inspect.jsonl'
    blob = (HERE / 'retained-inspect048.jsonl').read_bytes()
    if control != 'missing-receipt':
        retained.write_bytes(blob if control != 'wrong-hash' else blob + b' ')
    receipt = json.loads(blob)
    journal = root / 'journal.jsonl'
    journal.write_bytes(blob + (blob if control == 'duplicate-receipt' else b''))
    trace = root / 'trace.jsonl'
    trace.touch()
    request = root / 'server/request.json'
    sent = json.loads((HERE / 'retained-inspect-request048.json').read_text())
    request.write_text(json.dumps(sent, sort_keys=True) + '\n')
    if control == 'wrong-request':
        request.write_text('{}\n')
    command = [sys.executable, str(HERE / 'resume-inspect048.py'), '--retained-inspect', str(retained),
        '--root', str(output), '--runtime-env', str(environment), '--journal', str(journal),
        '--request', str(request), '--reader', str(HERE / 'reader048.py'), '--ctl', str(ctl),
        '--session-id', receipt['request']['expected_session_id'], '--pid', '123', '--start', '456',
        '--owner', hex(fixtures.OWNER), '--physics-component', hex(fixtures.PHYSICS), '--trace', str(trace),
        '--connection', '0', '--offline-fixture', str(manifest)]
    completed = subprocess.run(command, capture_output=True, text=True, timeout=25)
    outcome = json.loads((output / 'block-result048.json').read_text())
    if control == 'success':
        assert completed.returncode == 0, (completed.stderr, outcome)
        assert outcome['issued'] == ['inspect-reused-without-publication', 'prepare', 'same', 'changed', 'cleanup']
        assert outcome['acknowledged_writes'] == ['prepare', 'same', 'changed', 'cleanup']
        assert len(list((output / 'requests').glob('*.json'))) == 4
        assert not (output / 'requests/inspect.json').exists()
        assert len(journal.read_text().splitlines()) == 5
    else:
        assert completed.returncode == 2, (completed.stderr, outcome)
        assert outcome['acknowledged_writes'] == []
        assert not list((output / 'requests').glob('*'))
        assert journal.read_bytes() == blob + (blob if control == 'duplicate-receipt' else b'')
    return dict(control=control, status='pass', issued=outcome['issued'], error=outcome.get('error'))


def main():
    results = []
    for control in ('success', 'missing-receipt', 'wrong-hash', 'wrong-request', 'duplicate-receipt', 'native-drift'):
        with tempfile.TemporaryDirectory(prefix='revision048-resume-') as directory:
            results.append(run(Path(directory), control))
    print(json.dumps(dict(status='pass', fresh_process_controls=len(results), checks=results)))


if __name__ == '__main__':
    main()
