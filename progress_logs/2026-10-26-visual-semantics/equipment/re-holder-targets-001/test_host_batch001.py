#!/usr/bin/env python3
"""Replay actual ordinary-writer API JSON through the complete host sequence."""
import copy
import importlib.util
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
sys.path.insert(0, str(HERE.parent.parent / 'actors'))
spec = importlib.util.spec_from_file_location('host', HERE / 'run_holder_targets001.py')
host = importlib.util.module_from_spec(spec)
spec.loader.exec_module(host)
rows = json.loads((HERE / 'actual-api-json001.json').read_text())


def run(failure=None):
    events = []
    cleanup = []
    mapped = dict(setup_null_filter=rows['filter'][1]['result'])

    def request(domain, label, action, value=None):
        events.append(label)
        if label == failure:
            raise RuntimeError('simulated uncertain whole-write outcome')
        if action == 'capture':
            result = copy.deepcopy(rows[domain][0]['result'])
            result['baseline'] = copy.deepcopy(result['captured_original'])
            return result
        source = {'setup-null-filter': rows['filter'][1],
                  'cleanup-authored-filter': rows['filter'][3],
                  'A-all-players': rows['targets'][0], 'B-absent': rows['targets'][1],
                  'A2-all-players': rows['targets'][2], 'cleanup-targets-absent': rows['targets'][3]}[label]
        return copy.deepcopy(source['result'])

    def positive(*args):
        events.append('positive-A')
        if failure == 'positive':
            raise RuntimeError('A UI did not qualify')

    try:
        host.execute(request, lambda *args: None, lambda *args: None,
                     lambda *args: ('original.png', {}), positive, cleanup.append)
    except RuntimeError:
        if failure is None:
            raise
    else:
        assert failure is None
    return events, cleanup


events, cleanup = run()
assert events == ['capture-original', 'setup-null-filter', 'capture-null-absent',
                  'A-all-players', 'positive-A', 'B-absent', 'A2-all-players',
                  'cleanup-targets-absent', 'cleanup-authored-filter']
assert cleanup[-1]['targets_restored'] and cleanup[-1]['filter_restored']
events, cleanup = run('positive')
assert 'B-absent' not in events and events[-2:] == ['cleanup-targets-absent', 'cleanup-authored-filter']
assert not cleanup[-1]['publication_uncertain']
events, cleanup = run('B-absent')
assert events[-1] == 'B-absent' and 'cleanup-targets-absent' not in events
assert cleanup[-1]['publication_uncertain'] and not cleanup[-1]['filter_restored']
print('passed: actual API JSON full sequence, positive-A refusal cleanup, uncertain-B no resend/cleanup')
