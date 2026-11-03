#!/usr/bin/env python3
"""Ordinary late approach/Ghost/empty capture, then the finite Count A leg."""
import hashlib
import importlib.util
import json
from pathlib import Path
import time

# Reuse the frozen transport/error journal; no controls run at import time.
base = Path(__file__).with_name('P09-count-chain002.py')
if hashlib.sha256(base.read_bytes()).hexdigest() != 'a46631a45d41b8e4459348fcd4e45e935b88d763a948c69f315598b15887a843':
    raise RuntimeError('frozen transport source changed')
spec = importlib.util.spec_from_file_location('count_transport002', base)
common = importlib.util.module_from_spec(spec)
spec.loader.exec_module(common)
common.LOG = Path('.d1/runlogs/P09-objective-count001/prearmed-count-run007.jsonl')
ROOT = common.ROOT
RUN = ROOT + '/evidence/count-run007'
CLIENT = 'd1-visual-semantics-objective-count001-client'
CONTROL = ROOT + '/control-count007.py'
CLIENT_ENV = json.loads(Path(__file__).with_name('P09-count-client-env007.json').read_text())
DOCKER = ['docker', 'exec']
for key, value in CLIENT_ENV.items():
    DOCKER += ['-e', key + '=' + value]
DOCKER += [CLIENT]


def decode_scope(label, script):
    source = ROOT + '/evidence/' + label
    virtual = '/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P09-count-' + label
    command = ['docker', 'run', '--rm', '--network', 'none', '--cpus', '2', '--memory', '1g',
               '--name', 'd1-objective-count-' + label, '--entrypoint', 'python3',
               '-e', 'PYTHONDONTWRITEBYTECODE=1']
    for origin, destination, readonly in [
        (common.DECODER + '/tools', '/tmp/d1-visual-semantics-20261026/source/tools', True),
        (common.DECODER + '/stage', common.VIRTUAL_STAGE, True),
        (common.DECODER + '/elf/EBOOT.1.24.ca.elf', common.VIRTUAL_ELF, True),
        (source, virtual, False),
    ]:
        command += ['--mount', f'type=bind,src={origin},dst={destination}' + (',readonly' if readonly else '')]
    command += [common.IMAGE, common.VIRTUAL_STAGE + '/' + script,
                '--input', virtual, '--output', virtual + '/context.json']
    common.ssh(*command, timeout=15)
    return json.loads(common.ssh('python3', '-c',
        'from pathlib import Path; print(Path(%r).read_text())' % (source + '/context.json')))


def validate_defend(state, context):
    event, parameters = state['event'], context['parameters']
    assert state['instance_id'] == parameters['activity_id']
    assert event['occurrence'] == parameters['occurrence'] and event['deadline'] == parameters['event_deadline']
    assert event['phase'] == 'defend' and event['wave'] >= 0
    assert 0 <= event['percent'] < 100 and event['progress_millis'] >= 0
    assert event['participated'] and not event['rewarded'] and event['completed_at'] == 0
    assert event['deadline'] - state['time'] * 1000 >= 30000, state


def main():
    common.LOG.parent.mkdir(parents=True, exist_ok=True)
    with common.LOG.open('x'):
        pass
    preflight = '''import json,pathlib
r=pathlib.Path(%r);run=pathlib.Path(%r)
record=json.loads((run/'recording.json').read_text())
assert record['status']=='recording' and record['container']=='d1-visual-semantics-objective-count001-client'
for path in [r/'evidence/scope012',r/'evidence/scope013',run/'entry',run/'held001',run/'admission.json',run/'client/count-batch001.jsonl']:
 assert not path.exists(),str(path)
for name in ['context.json','host-state.json','positive-A.json','request.json','receipts.jsonl']:
 assert not (r/'server/visual-probe-objective-count'/name).exists(),name
assert (run/'client').is_dir()
'''
    common.ssh('python3', '-c', preflight % (ROOT, RUN))
    until = time.monotonic() + 180
    while True:
        # This standard command is read-only. No early static entity position
        # is treated as proof of a safe landing; entry001 waits Deploy+33s.
        result = json.loads(common.ssh('python3', '-c',
            'import json,subprocess; p=subprocess.run(%r,capture_output=True,text=True); print(json.dumps(dict(exit=p.returncode,stdout=p.stdout,stderr=p.stderr)))' %
            (DOCKER + ['python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor', '--physics-component', 'auto'])))
        if result['exit'] == 0 and json.loads(result['stdout'])['camera']['camera_mode'] == 4:
            break
        if time.monotonic() >= until:
            raise RuntimeError('world readiness expired; preserve owned healthy session, no Count request')
        time.sleep(1)
    until = time.monotonic() + 60
    while True:
        state = json.loads(common.ssh('python3', ROOT + '/tools/P09-count-state001.py'))
        if state['event'] and state['event']['phase'] == 'deploy':
            break
        if time.monotonic() >= until:
            raise RuntimeError('ordinary Deploy not ready; no Count request or event patch')
        time.sleep(.3)
    common.validate_admission(state, minimum_millis=40000)
    common.ssh('python3', ROOT + '/tools/P09-count-state001.py', 'scope012')
    early = decode_scope('scope012', 'P09-count-scope002.py')
    process = json.loads(common.ssh(*(DOCKER + ['python3', '-c',
        'import json; from rpcs3_assist_probe import process_identity; print(json.dumps(process_identity()))'])))
    status = json.loads(common.ssh('python3', CONTROL, 'status'))
    assert len(status['processes']) == 1 and status['tracked_pid'] == process[0]
    assert status['pine']['uuid'] == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
    common.ssh('python3', ROOT + '/tools/P09-count-defend-entry007.py',
        '--character', '0x' + early['parameters']['character_key_hex'],
        '--pid', str(process[0]), '--start-ticks', str(process[1]),
        '--instance', early['parameters']['activity_id'], '--session', early['session_id'],
        '--output', RUN + '/entry', timeout=170)
    common.ssh('python3', ROOT + '/tools/P09-count-state001.py', 'scope013')
    context = decode_scope('scope013', 'P09-count-scope003.py')
    assert context['session_id'] == early['session_id']
    assert context['parameters']['activity_id'] == early['parameters']['activity_id']
    for key in ('occurrence', 'generation', 'epoch', 'group', 'current_hash_hex', 'character_key_hex', 'hardware_sha256'):
        assert context['parameters'][key] == early['parameters'][key], key
    state = json.loads(common.ssh('python3', ROOT + '/tools/P09-count-state001.py'))
    validate_defend(state, context)
    install = '''import pathlib
r=pathlib.Path(%r)
with (r/'server/visual-probe-objective-count/context.json').open('xb') as out:out.write(pathlib.Path(%r).read_bytes())
with pathlib.Path(%r).open('x') as out:out.write(%r);out.write(chr(10))
'''
    common.ssh('python3', '-c', install % (ROOT, ROOT + '/evidence/scope013/context.json', RUN + '/admission.json', json.dumps(state)))
    common.ssh('python3', ROOT + '/server/visual-probe-objective-count/P09-count-batch007.py', 'A', timeout=45)
    common.ssh('python3', ROOT + '/tools/P09-count-continue007.py', timeout=40)
    print(json.dumps(dict(status='finite_Block_closed_or_refused', limit='Prior root-qualified Count1 Bronze surface and fresh exact native A gate B; native/whole-write/cleanup review remains.')))


if __name__ == '__main__':
    main()
