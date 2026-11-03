"""Freeze actual post-hop011 originals, then invoke the reviewed once caller.

No alternate field request is implemented here. The sole write remains the
existing caller/typed queue. Root authorized the ordinary nearby view and its
actual supported standing pose as the final physical anchor.
"""
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-performance057')
OUT = ROOT / 'evidence/qual011-final'
SOURCE = '8d68e6e2562cba267e2c867a72700d73880e1f9321923fd58056bffbb7b5d388'
BINARY = 'f969b1376f77f2544b4d6b40e3f44595b2b0686b62f886e8dfcbd8d55b89f8fe'


def pin(path):
    return dict(path=str(path), digest=hashlib.sha256(path.read_bytes()).hexdigest())


def save(path, value):
    with path.open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')


def ctl(*args):
    return subprocess.check_output(['python3', str(ROOT / 'ctl057.py'), *args], text=True)


def main():
    identity = json.loads((ROOT / "evidence/setup057/native-identity011.json").read_text())
    pid, start = identity["pid"], identity["start_ticks"]
    OUT.mkdir(exist_ok=False)
    # Purposeful normal UI response at this bounded stage, then close NavMode.
    ctl('pad', 'press', 'select', '--duration', '0.12')
    time.sleep(.3)
    ctl('screenshot', '--full-screen', '/run/evidence/qual011-final/nav-open.png')
    ctl('pad', 'press', 'select', '--duration', '0.12')
    time.sleep(.3)
    ctl('screenshot', '--full-screen', '/run/evidence/qual011-final/nav-closed.png')
    physics = json.loads(ctl('memory', 'actor', '--physics-component', 'auto', '--ipc-port', '28012'))
    save(OUT / 'physics.json', physics)
    context_code = ('import sys,json;sys.path.insert(0,"/run/tools");'
                    'from rpcs3ctl import PineClient;from rpcs3_assist_probe import process_identity,player_snapshot;'
                    'from rpcs3_transition_state import verify_peer;c=PineClient(28012);'
                    f'assert process_identity()==({pid},{start});verify_peer(28012,{pid});'
                    'p,g=player_snapshot(c);o=c.read("read32",0x01abc8ac);'
                    'assert c.read("read32",o+0x90)==192;'
                    f'print(json.dumps(dict(pid={pid},start_ticks={start},guardian=g,current=192,player=p)))')
    context = json.loads(subprocess.check_output(['docker', 'exec', 'd1-env-performance057-client',
                                                  'python3', '-c', context_code], text=True))
    save(OUT / 'context.json', context)
    assert physics['physics']['owner'] == context['guardian']
    assert abs(physics['camera']['position'][2] - physics['position'][2] - 1.65) <= .05
    subprocess.run(['docker', 'exec', 'd1-env-performance057-client', 'python3',
                    '/run/evidence/tools/read_performance057.py', '--pid', str(pid), '--start-ticks', str(start),
                    '--guardian', str(context['guardian']), '--fixed-actor-reader', '/run/evidence/tools/fixed_actor_snapshot.py',
                    '--output', '/run/evidence/qual011-final/native.jsonl', '--baseline'], check=True, timeout=20)
    native_rows = [json.loads(line) for line in (OUT / 'native.jsonl').read_text().splitlines()]
    assert len(native_rows) == 1 and native_rows[0]['status'] == 'observed'
    logs = subprocess.check_output(['docker', 'logs', 'd1-env-performance057-server'], stderr=subprocess.STDOUT, text=True)
    sessions = re.findall(r'session_id=(activity-[0-9a-f-]+) role=activity remote=172\.30\.233\.20:', logs)
    assert sessions
    request = dict(case_id='ENV-PERFORMANCE057-idle-011', action='inspect', scope='activity', domain='performance',
                   expected_session_id=sessions[-1], catalog='queens-ransom', registry=0x8a595800, family=40,
                   sensor_name='boss_capture_performance', baseline_id='ENV-PERFORMANCE057-idle',
                   deadline_unix_milli=int(time.time() * 1000) + 5000)
    blob = (json.dumps(request, sort_keys=True) + '\n').encode()
    digest = hashlib.sha256(blob).hexdigest()
    (OUT / 'inspect-request.json').write_bytes(blob)
    temporary = ROOT / 'probe/inspect011.new'
    with temporary.open('xb') as stream:
        stream.write(blob); stream.flush(); os.fsync(stream.fileno())
    temporary.replace(ROOT / 'probe/request057.json')
    deadline = time.monotonic() + 8
    while time.monotonic() < deadline:
        records = [json.loads(line) for line in (ROOT / 'probe/receipts057.jsonl').read_text().splitlines()]
        matches = [r for r in records if r.get('request_sha256') == digest and r.get('status') != 'planned']
        if matches:
            assert len(matches) == 1
            inspect = matches[0]; save(OUT / 'inspect.json', inspect)
            assert inspect['status'] == 'observed' and inspect['source_digest'] == SOURCE and inspect['binary_sha256'] == BINARY
            break
        time.sleep(.05)
    else:
        raise RuntimeError('read-only reentry inspect refused/timed out; no field request')
    # Freeze the independently walked floor rather than forcing a return into
    # cover. This changes only the literal physical anchor, retaining0.5m and
    #0.05m displacement checks and every native/server ownership guard.
    caller = ROOT / 'evidence/tools/once057.py'
    source = caller.read_text()
    old = re.findall(r'^SUPPORT = .*$', source, re.MULTILINE)
    assert len(old) == 1
    save(OUT / 'anchor-repin.json', dict(before=old[0], after=physics['position'],
         caller_before=pin(caller), authority='root authorized ordinary nearby supported view; actual full physics after path',
         visible_effect_claim=False))
    (OUT / 'once-before-anchor.py.txt').write_text(source)
    source = source.replace(old[0], 'SUPPORT = ' + repr(physics['position']), 1)
    caller.write_text(source)
    spec = importlib.util.spec_from_file_location('once_final011', caller)
    module = importlib.util.module_from_spec(spec); spec.loader.exec_module(module)
    module.idle(inspect, native_rows[0], physics)
    proof = ROOT / 'evidence/native011/standing-response011.json'
    assert proof.exists()  # Supervisor retains actual controller/pose originals here.
    save(OUT / 'standing-proof.json', dict(status='actual supported ordinary view floor',
         physics=pin(OUT / 'physics.json'), context=pin(OUT / 'context.json'), ordinary_view=pin(proof),
         source70_start=[830.2057385898472, -38.472635189438265, 384.22929627395297],
         actual_anchor=physics['position'], visual_occlusion_limit=True))
    q = dict(status='standing-responsive-source70', vitality_assist011=True, session_id=inspect['result']['session_id'],
             idle_generation=inspect['result']['states']['8a595800:40:91']['Command']['Generation'],
             **{k: context[k] for k in ('pid', 'start_ticks', 'guardian')},
             files={name: pin(path) for name, path in dict(native=OUT / 'native.jsonl', physics=OUT / 'physics.json',
                    inspect=OUT / 'inspect.json', support=OUT / 'standing-proof.json', responsive=proof,
                    runtime_env=ROOT / 'runtime057.json', recording_preflight=ROOT / 'evidence/setup057/recording-preflight057.json',
                    vitality_applied=ROOT / 'evidence/native011/vitality-applied.json',
                    assist_process=ROOT / 'evidence/native011/assist-process.json').items()},
             tool_pins=[pin(p) for folder in ('tools', 'evidence/tools') for p in sorted((ROOT / folder).rglob('*.py'))])
    for role in ('client', 'server'):
        value = json.loads(subprocess.check_output(['docker', 'inspect', 'd1-env-performance057-' + role], text=True))[0]
        q[role] = dict(id=value['Id'], image=value['Image'], started_at=value['State']['StartedAt'])
    save(OUT / 'qualification.json', q)
    qualified = pin(OUT / 'qualification.json')
    save(OUT / 'caller-final-pin.json', pin(caller))
    subprocess.run(['python3', str(caller), '--qualification', qualified['path'], '--qualification-sha256', qualified['digest'],
                    '--output-dir', str(ROOT / 'evidence/once057-011-final')], check=True)


if __name__ == '__main__':
    main()
