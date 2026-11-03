#!/usr/bin/env python3
"""Offline execution of the exact request/observer paths; no native access."""
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from unittest.mock import patch

import council_revision_observer as observer
import run_council_revision as runner


HERE = Path(__file__).resolve().parent
source = HERE / 'council-revision-preflight-input.json'
sample = json.loads(source.read_text())['sample']
context = dict(session='activity-preflight-only', guardian=sample['native']['guardian'],
               player=sample['player'], native=sample['native'])
observed = {'A-baseline': (1, 1), 'B-equal-hide': (1, 1),
            'C-newer-hide': (2, 0), 'D-equal-show': (2, 0), 'E-newer-show': (3, 1)}


def exercise(failure=None):
    state = runner.initial_state()
    calls = []
    measured = []
    with tempfile.TemporaryDirectory(prefix='council-revision-preflight-') as temporary:
        root = Path(temporary)
        (root / 'tools').mkdir()
        out = root / 'probe/f4-council-revision001'
        out.mkdir(parents=True)
        (out / 'context.json').write_text(json.dumps(context))

        def subprocess_stub(command, **kwargs):
            nonlocal state
            if command[0] == 'docker':
                phase = command[command.index('--phase') + 1]
                revision = int(command[command.index('--revision') + 1])
                target = int(command[command.index('--target') + 1])
                assert (revision, target) == observed[phase]
                native = copy.deepcopy(sample['native'])
                for bracket in native['observations']:
                    bracket['channels'][2].update(revision_raw=revision, target=target, current=target)
                if failure == 'wrong-equal-applied' and phase == 'B-equal-hide':
                    native['observations'][0]['channels'][2]['target'] = 0
                observer.check_observation(context, sample['player'], native, revision, target)
                measured.append(phase)
                kwargs['stdout'].write('offline observer exercised\n')
                return subprocess.CompletedProcess(command, 0)
            assert command == [sys.executable, str(root / 'tools/probe_request.py')]
            item = json.loads(kwargs['input'])
            assert item['domain'] == 'object' and item['family'] == 4
            assert item['sensor_name'] == 'barriers.o_side_barrier'
            assert item['expected_session_id'] == context['session']
            assert item['registry'] == 0xF8B8A075
            calls.append(copy.deepcopy(item))
            if failure == 'uncertain-publication' and item['action'] == 'publish':
                return subprocess.CompletedProcess(command, 2, stderr='stub refusal')
            result = dict(session_id=context['session'], activity='crotas-end-preflight',
                          generation=1, occurrence=1, epoch=0, current={'Index': 32},
                          character_key='200000000ef35ec8')
            if failure == 'wrong-admission' and len(calls) == 2:
                result['epoch'] = 1
            if item['action'] == 'capture':
                result['baseline'] = copy.deepcopy(state)
                status = 'observed'
            else:
                assert item['field'] == '/arguments/0/fields'
                result['before'] = copy.deepcopy(state)
                state['arguments'][0]['fields'] = copy.deepcopy(item['value'])
                if failure == 'unrelated-commit':
                    state['enabled'] = False
                result['committed'] = copy.deepcopy(state)
                status = 'written'
            json.dump(dict(status=status, binary_sha256=runner.BINARY, result=result), kwargs['stdout'])
            return subprocess.CompletedProcess(command, 0, stderr='')

        with patch.object(runner, 'ROOT', root), patch.object(runner, 'OUT', out), \
                patch.object(runner.subprocess, 'run', subprocess_stub), \
                patch.object(runner.time, 'sleep'), patch.object(sys, 'argv', ['runner']):
            try:
                runner.main()
            except RuntimeError:
                if failure is None:
                    raise
                assert (out / 'batch-failure.json').exists()
                assert not (out / 'batch-success.json').exists()
            else:
                assert failure is None
                assert (out / 'batch-success.json').exists()
                assert len(calls) == 9 and len(measured) == 5
                publications = [item['value'] for item in calls if item['action'] == 'publish']
                assert [(value['field6'], value['field8']) for value in publications] == [(1, 0), (2, 0), (2, 1), (3, 1)]
                assert state['arguments'][0]['fields']['field6'] == 3
                assert state['arguments'][0]['fields']['field8'] == 1
        if failure == 'wrong-equal-applied':
            assert len(calls) == 3 and measured == ['A-baseline']
        elif failure in ('wrong-admission', 'uncertain-publication'):
            assert len(calls) <= 3 and measured == ['A-baseline']
        elif failure == 'unrelated-commit':
            assert len(calls) == 3 and measured == ['A-baseline']
    return dict(case=failure or 'five-phase-success', request_calls=len(calls), measured=measured, passed=True)


results = [exercise(failure) for failure in (None, 'wrong-equal-applied', 'wrong-admission',
                                            'uncertain-publication', 'unrelated-commit')]
print(json.dumps(dict(native_access=False, writes=False, cases=results,
    input_sha256=hashlib.sha256(source.read_bytes()).hexdigest()), indent=2))
