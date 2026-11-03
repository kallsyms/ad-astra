"""Fresh-process exact Source042 CLI using real queued-writer exports and finite native fixtures."""
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent


def packed(fields):
    value = 0
    length = 0
    for number, width in fields:
        assert 0 <= number < 1 << width
        value = (value << width) | number
        length += width
    return (value << (-length % 8)).to_bytes((length+7)//8, 'big')


def started_packet():
    character = 0x2000000011F35EC8
    payload = packed([(1, 32), (2, 3), (character, 64), (character, 64), (3, 6),
        (0, 64), (0, 64), (0, 1), (1, 3), (1, 2), (0x368A1501, 32), (7, 7),
        (0x8034, 16), (0x80000000, 32), (0, 32)])
    body = packed([(1, 5), (2120, 12), (0, 1), (len(payload), 9)] + [(x, 8) for x in payload])
    return (bytes(9)+(0x12).to_bytes(4, 'big')+len(body).to_bytes(4, 'big')+bytes(4)+body).hex()


def run(root, uncertain=False):
    spec = importlib.util.spec_from_file_location('source042_fixtures', HERE/'reader042_test.py')
    fixtures = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(fixtures)
    writer = json.loads((HERE/'actual-writer042.json').read_text())
    writer['initial'] = dict(Movie=None, Filter=None)
    memory_files = {}
    for stage, key in [('baseline', 'initial'), ('filtered', 'filter'), ('nonmember', 'A'),
                       ('control', 'control'), ('bypass', 'B')]:
        movie = writer[key]['Movie']
        activation = 0 if movie is None else movie['Unknown00']
        memory, loaded, dependencies = fixtures.fixture(stage, activation)
        path = root/(stage+'.memory.json')
        path.write_text(json.dumps(dict(offline_only=True, process=[123, 456], bytes=memory.bytes,
            loaded=loaded, dependencies=dependencies)))
        memory_files[stage] = str(path)
    manifest = root/'fixture.json'
    manifest.write_text(json.dumps(dict(writer=writer, memory=memory_files,
        uncertain_release=uncertain, started_packet_hex=started_packet())))
    env = root/'runtime.json'
    tools = os.environ.get('D1_TOOLS', str(Path.cwd()/'tools'))
    env.write_text(json.dumps(dict(RPCS3_RUNTIME_LOG='/run/client/rpcs3/RPCS3.log', PYTHONPATH=tools, D1_TOOLS=tools)))
    ctl = root/'offline_ctl.py'
    ctl.write_text("import pathlib,sys\nassert sys.argv[1:3]==['screenshot','--full-screen']\npathlib.Path(sys.argv[3]).write_bytes(b'offline-only-screenshot-fixture')\n")
    output = root/'result'
    for directory in (output, output/'requests', output/'client', output/'native', root/'server'):
        directory.mkdir()
    journal = root/'journal.jsonl'
    journal.touch()
    trace = root/'trace.jsonl'
    trace.touch()
    command = [sys.executable, str(HERE/'block042.py'), '--root', str(output), '--runtime-env', str(env),
        '--journal', str(journal), '--request', str(root/'server/request.json'), '--reader', str(HERE/'reader042.py'),
        '--ctl', str(ctl), '--session-id', 'offline-source042-session', '--pid', '123', '--start', '456',
        '--owner', hex(fixtures.OWNER), '--physics-component', hex(fixtures.PHYSICS), '--trace', str(trace),
        '--connection', '0', '--offline-fixture', str(manifest)]
    completed = subprocess.run(command, capture_output=True, text=True, timeout=25)
    outcome = json.loads((output/'block-result042.json').read_text())
    if uncertain:
        assert completed.returncode == 2 and outcome['uncertain'] and outcome['issued'] == ['inspect', 'filter', 'setup', 'control', 'release'], (completed.stderr, outcome)
        assert outcome['acknowledged_writes'] == ['filter', 'setup', 'control']
        assert not (output/'original-started.json').exists()
    else:
        assert completed.returncode == 0 and outcome['semantic_Source_authored_null'], (completed.stderr, outcome)
        assert outcome['issued'] == ['inspect', 'filter', 'setup', 'control', 'release']
        assert len(list((output/'native').glob('*.json'))) == 6
        assert len(list((output/'client').glob('*.png'))) == 6
        actual = json.loads((output/'original-started.json').read_text())
        assert actual['offline_only'] and actual['events'][0]['Sensor'] == [0x368A1501, 6, 52]
    return dict(status='pass', uncertain_release=uncertain, issued=outcome['issued'])


def main():
    results = []
    for uncertain in (False, True):
        with tempfile.TemporaryDirectory(prefix='source042-cli-') as directory:
            results.append(run(Path(directory), uncertain))
    print(json.dumps(dict(status='pass', fresh_process_whole_entries=len(results), checks=results)))


if __name__ == '__main__':
    main()
