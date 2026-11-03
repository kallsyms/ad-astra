#!/usr/bin/env python3
"""One five-phase Council revision trial through the existing typed publisher."""
import argparse
import copy
import json
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
OUT = ROOT / 'probe/f4-council-revision001'
BINARY = '503f862fd7da3ac066a1bcf5acdd4693996753c25bec7782ea494eda28e9bc9d'
CLIENT = 'd1-visual-semantics-actors-20261026-client'
# name, received revision/target, applied revision/target
PHASES = [('A-baseline', 1, 1, 1, 1), ('B-equal-hide', 1, 0, 1, 1),
          ('C-newer-hide', 2, 0, 2, 0), ('D-equal-show', 2, 1, 2, 0),
          ('E-newer-show', 3, 1, 3, 1)]


def initial_state():
    values = [1, 0, 1, 0, 0, 0, 1, 0, 1]
    return dict(generation=1, enabled=True,
                arguments=[dict(fields={'field' + str(i): v for i, v in enumerate(values)})])


def execute(context, request, measure, settle):
    expected = initial_state()
    admission = None
    for phase, revision, target, applied_revision, applied_target in PHASES:
        captured = request(phase, 'capture', None)
        if captured['baseline'] != expected:
            raise RuntimeError('retained authority differs before ' + phase)
        identity = {key: captured[key] for key in ('session_id', 'activity', 'generation', 'occurrence', 'epoch', 'current', 'character_key')}
        if (identity['session_id'] != context['session'] or identity['current']['Index'] != 32
                or identity['generation'] != 1 or identity['occurrence'] != 1 or identity['epoch'] != 0):
            raise RuntimeError('wrong admission')
        if admission is None:
            admission = identity
        elif identity != admission:
            raise RuntimeError('admission changed')
        if phase != 'A-baseline':
            fields = copy.deepcopy(expected['arguments'][0]['fields'])
            fields.update(field6=revision, field8=target)
            changed = [key for key in fields if fields[key] != expected['arguments'][0]['fields'][key]]
            wanted_key = 'field8' if 'equal' in phase else 'field6'
            if changed != [wanted_key]:
                raise RuntimeError('publication must change exactly the planned one field')
            wanted = copy.deepcopy(expected)
            wanted['arguments'][0]['fields'] = fields
            written = request(phase, 'publish', fields)
            if written['before'] != expected or written['committed'] != wanted:
                raise RuntimeError('actual commit differs from exact one-field change')
            expected = wanted
            settle(2)
        # The observer takes APPLIED expectations, never the received target.
        measure(phase, applied_revision, applied_target)
    return expected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--context', type=Path, default=OUT / 'context.json')
    args = parser.parse_args()
    context = json.loads(args.context.read_text())

    def request(phase, action, fields):
        case = 'F4-REV-' + phase.upper() + '-' + action.upper() + '-001'
        item = dict(case_id=case, action=action, scope='activity', domain='object',
                    expected_session_id=context['session'], catalog='crotas-end',
                    registry=0xF8B8A075, family=4, sensor_name='barriers.o_side_barrier',
                    baseline_id='F4-REV-' + phase)
        if fields is not None:
            item.update(field='/arguments/0/fields', value=fields)
        with (OUT / (case + '.json')).open('x') as output:
            result = subprocess.run([sys.executable, str(ROOT / 'tools/probe_request.py')],
                input=json.dumps(item), text=True, stdout=output, stderr=subprocess.PIPE, timeout=28)
        if result.returncode:
            raise RuntimeError('request refused/uncertain; no retry: ' + result.stderr)
        receipt = json.loads((OUT / (case + '.json')).read_text())
        if receipt['status'] != ('observed' if action == 'capture' else 'written') or receipt['binary_sha256'] != BINARY:
            raise RuntimeError('terminal receipt or serving identity differs')
        return receipt['result']

    def measure(phase, revision, target):
        with (OUT / (phase + '-observer.log')).open('x') as output:
            subprocess.run(['docker', 'exec', CLIENT, 'python3',
                '/run/evidence/tools/council_revision_observer.py', 'measure',
                '--phase', phase, '--revision', str(revision), '--target', str(target)],
                check=True, stdout=output, stderr=subprocess.STDOUT, timeout=60)

    try:
        final = execute(context, request, measure, time.sleep)
        with (OUT / 'batch-success.json').open('x') as output:
            json.dump(dict(final_authority=final, time=time.time(), phases=PHASES), output, indent=2)
            output.write('\n')
        print('Five phases completed; inspect original wire and visuals before semantic acceptance.')
    except Exception as error:
        with (OUT / 'batch-failure.json').open('x') as output:
            json.dump(dict(time=time.time(), error=str(error), automatic_retry=False), output, indent=2)
            output.write('\n')
        raise


if __name__ == '__main__':
    main()
