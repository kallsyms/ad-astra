"""Exercise the actual bounded settle helper against retained1383 outputs."""

import argparse
import copy
import importlib.util
import json
from pathlib import Path
import types


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--caller', type=Path, required=True)
parser.add_argument('--actual', type=Path, required=True)
parser.add_argument('--output', type=Path, required=True)
args = parser.parse_args()
if args.output.exists():
    parser.error('new output required')

spec = importlib.util.spec_from_file_location('window1393', args.caller)
caller = importlib.util.module_from_spec(spec)
spec.loader.exec_module(caller)
actual = json.loads(args.actual.read_text())
failed = actual['steps'][-1]
assert failed['stderr'].strip() == caller.READONLY_ACTOR_ERROR
valid = next(json.loads(step['stdout']) for step in actual['steps']
             if step['returncode'] == 0
             and step['argv'][-4:] == ['memory', 'actor', '--physics-component', 'auto'])
results = []


def run_case(name, failures, *, foreign_owner=False, unknown_error=False):
    clock = types.SimpleNamespace(now=0)
    caller.time = types.SimpleNamespace(
        monotonic=lambda: clock.now,
        sleep=lambda seconds: setattr(clock, 'now', clock.now + seconds))
    state = dict(reads=0, owner_checks=0, last=copy.deepcopy(failed))

    def requalify():
        state['owner_checks'] += 1
        if foreign_owner:
            raise ValueError('owned Guardian changed')

    def read_actor():
        state['reads'] += 1
        if state['reads'] <= failures:
            if unknown_error:
                state['last']['stderr'] = 'error: unknown discovery failure'
            raise RuntimeError('retained read-only acquisition refused')
        return valid

    def retryable():
        return state['last']['stderr'].strip() == caller.READONLY_ACTOR_ERROR

    try:
        value = caller.wait_readonly_actor(read_actor, requalify, retryable)
        assert name == 'actual_empty_body_then_valid'
        assert value['physics']['owner'] == 519798788
        status = 'qualified_after_readonly_settle'
    except (RuntimeError, ValueError, TimeoutError):
        assert name != 'actual_empty_body_then_valid'
        status = 'refused'
    if foreign_owner:
        assert state['reads'] == 0
    if unknown_error:
        assert state['reads'] == 1
    if name == 'bounded_discovery_exhausts':
        assert clock.now == 2 and state['reads'] == 20
    results.append(dict(name=name, status=status, read_attempts=state['reads'],
                        owner_checks=state['owner_checks'], retry_admission_seconds=clock.now))


run_case('actual_empty_body_then_valid', 2)
run_case('foreign_owner_refuses', 2, foreign_owner=True)
run_case('unknown_error_refuses', 1, unknown_error=True)
run_case('bounded_discovery_exhausts', 100)
args.output.write_text(json.dumps(dict(
    id='P39-quiet-return-controls1395', status='PASS', cases=results,
    scope='Actual helper function and retained1383 failed/successful read-only CLI outputs. '
          'No native access or full caller/write execution.'), indent=2) + '\n')
print('PASS4 actual read-only settle controls')
