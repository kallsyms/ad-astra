#!/usr/bin/env python3
"""One prearmed Count A; fresh outputs, actual admission, no automatic retry."""
import json
from pathlib import Path
import shlex
import subprocess
import time

HOST = 'nickgregory@a7950x'
ROOT = '/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001'
RUN = ROOT + '/evidence/count-run002'
SCOPE = ROOT + '/evidence/scope003'
DECODER = '/home/nickgregory/d1-visual-semantics-20261026/presentation/count-offline-scope001'
VIRTUAL_STAGE = '/tmp/d1-visual-semantics-20261026/presentation-objective-count-stage001'
VIRTUAL_SCOPE = '/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P09-count-scope003'
VIRTUAL_ELF = '/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf'
IMAGE = 'sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a'
LOG = Path('.d1/runlogs/P09-objective-count001/prearmed-count-run002.jsonl')


def run(arguments, timeout=60):
    started = time.time()
    try:
        result = subprocess.run(arguments, capture_output=True, text=True, timeout=timeout)
        row = dict(command=arguments, start=started, end=time.time(),
                   exit=result.returncode, stdout=result.stdout, stderr=result.stderr)
    except subprocess.TimeoutExpired as error:
        def text(value):
            return value.decode(errors='replace') if isinstance(value, bytes) else value or ''
        row = dict(command=arguments, start=started, end=time.time(), exit=None,
                   timeout_seconds=timeout, stdout=text(error.stdout), stderr=text(error.stderr))
        with LOG.open('a') as stream:
            stream.write(json.dumps(row) + '\n')
        raise
    with LOG.open('a') as stream:
        stream.write(json.dumps(row) + '\n')
    if result.returncode:
        raise RuntimeError(row)
    return result.stdout


def ssh(*arguments, timeout=60):
    return run(['ssh', '-o', 'BatchMode=yes', HOST, shlex.join(arguments)], timeout)


def validate_admission(state, context=None, minimum_millis=30000):
    event = state['event']
    assert state['instance_id'] and event['phase'] == 'deploy' and event['wave'] == -1
    assert event['percent'] == 0 and event['progress_millis'] == 0
    assert not event['participated'] and not event['rewarded'] and event['completed_at'] == 0
    if context is not None:
        parameters = context['parameters']
        assert state['instance_id'] == parameters['activity_id']
        assert event['occurrence'] == parameters['occurrence']
        assert event['deadline'] == parameters['event_deadline']
    assert event['deadline'] - state['time'] * 1000 >= minimum_millis, state


def decoder_command():
    command = ['docker', 'run', '--rm', '--network', 'none', '--cpus', '2', '--memory', '1g',
               '--name', 'd1-objective-count-scope-run002', '--entrypoint', 'python3',
               '-e', 'PYTHONDONTWRITEBYTECODE=1']
    for source, destination, readonly in [
        (DECODER + '/tools', '/tmp/d1-visual-semantics-20261026/source/tools', True),
        (DECODER + '/stage', VIRTUAL_STAGE, True),
        (DECODER + '/elf/EBOOT.1.24.ca.elf', VIRTUAL_ELF, True),
        (SCOPE, VIRTUAL_SCOPE, False),
    ]:
        command += ['--mount', f'type=bind,src={source},dst={destination}' + (',readonly' if readonly else '')]
    return command + [IMAGE, VIRTUAL_STAGE + '/P09-count-scope002.py',
                      '--input', VIRTUAL_SCOPE, '--output', VIRTUAL_SCOPE + '/context.json']


def main():
    LOG.parent.mkdir(parents=True, exist_ok=True)
    with LOG.open('x'):
        pass
    # The new recorder is started before this chain. Old exported marker/files
    # stay untouched. All generated destinations must still be absent.
    preflight = '''import hashlib,json,pathlib
r=pathlib.Path(%r); d=pathlib.Path(%r); run=pathlib.Path(%r)
recording=json.loads((run/'recording.json').read_text())
assert recording['status']=='recording' and recording['container']=='d1-visual-semantics-objective-count001-client'
for p in [r/'evidence/client/grounding003',r/'evidence/client/count-route003',r/'evidence/scope003',run/'admission.json',run/'client/contact-arrival.png',run/'client/count-batch001.jsonl',run/'client/A-phase1.png',run/'client/A-phase3-first.png',run/'client/A-settled.png']:
 assert not p.exists(),str(p)
assert (run/'client').is_dir()
probe=r/'server/visual-probe-objective-count'
assert hashlib.sha256((probe/'P09-count-batch002.py').read_bytes()).hexdigest()=='13c537a0974dd9561a9ad369c4c162206395dc6f5fd4d46dafb12d85e3cee9ca'
for name in ['context.json','host-state.json','positive-A.json','request.json','receipts.jsonl']:
 assert not (probe/name).exists(),name
for name,expected in [('P09-count-scope002.py','7aaf360c1bd76669709f4c10e35915a1bd213e3a8c9cb4279138791cbc94dc75'),('P07-decode-membership.py','6e7b993753eeab343898f57c5d21d71ecb4aaa6fe6a48bb04e84b573bd226f09')]:
 assert hashlib.sha256((d/'stage'/name).read_bytes()).hexdigest()==expected,name
print(json.dumps({'status':'fresh_outputs_and_exact_decoder_ready'}))
''' % (ROOT, DECODER, RUN)
    ssh('python3', '-c', preflight)
    ssh('python3', ROOT + '/tools/P09-count-wait-ground001.py', '--label', 'grounding003', timeout=250)
    state = json.loads(ssh('python3', ROOT + '/tools/P09-count-state001.py'))
    validate_admission(state, minimum_millis=40000)
    ssh('python3', ROOT + '/tools/P09-count-local-route001.py', 'replay',
        ROOT + '/tools/moon_patrol_warsat_approach.json', '--host', 'owned-local-docker',
        '--container', 'd1-visual-semantics-objective-count001-client', '--control', '/run/tools/rpcs3ctl.py',
        '--trace', ROOT + '/evidence/server/traces/decrypted_bap.jsonl',
        '--output-dir', ROOT + '/evidence/client/count-route003')
    ssh('python3', ROOT + '/control-count001.py', 'screenshot',
        '/run/evidence/count-run002/client/contact-arrival.png', '--full-screen')
    ssh('python3', ROOT + '/tools/P09-count-state001.py', 'scope003')
    ssh(*decoder_command(), timeout=15)
    context = json.loads(ssh('python3', '-c', 'from pathlib import Path; print(Path(%r).read_text())' % (SCOPE + '/context.json')))
    state = json.loads(ssh('python3', ROOT + '/tools/P09-count-state001.py'))
    validate_admission(state, context)
    install = '''import json,pathlib
r=pathlib.Path(%r)
source=pathlib.Path(%r)
with (r/'server/visual-probe-objective-count/context.json').open('xb') as stream:stream.write(source.read_bytes())
with pathlib.Path(%r).open('x') as stream:stream.write(%r);stream.write(chr(10))
''' % (ROOT, SCOPE + '/context.json', RUN + '/admission.json', json.dumps(state))
    ssh('python3', '-c', install)
    # Batch002 repeats the actual instance/occurrence/deadline/30s check after
    # its initial native read, immediately before capture. Serving guard holds.
    ssh('python3', ROOT + '/server/visual-probe-objective-count/P09-count-batch002.py', 'A', timeout=45)
    print(json.dumps(dict(status='A_ready_for_actual_visual_review', time=time.time(),
                          source=RUN + '/client/A-settled.png',
                          policy='No automatic B, retry, restart or teardown. Readable A required.')))


if __name__ == '__main__':
    main()
