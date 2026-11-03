#!/usr/bin/env python3
"""Two fixed normal Council pane transitions through the existing v5 writer."""
import argparse
import copy
import importlib.util
import json
from pathlib import Path
import time


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
EVIDENCE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/council-normal-motion-004')
PREFIX = 'ENV-COUNCIL-NORMAL-004-'


def execute(send, check_sampler, wait):
    """No retry or compensating write follows an uncertain publication."""
    session = ''
    admission = None

    def request(label, action, **extra):
        item = dict(case_id=PREFIX + label, action=action, scope='activity',
                    domain='object', catalog='crotas-end', expected_session_id=session,
                    registry=0xF8B8A075, family=4, sensor_name='barriers.o_side_barrier',
                    baseline_id=PREFIX + 'BASE-' + label,
                    deadline_unix_milli=int(time.time() * 1000) + 5000)
        item.update(extra)
        return send(item)

    def capture(label):
        nonlocal admission
        result = request(label, 'capture')
        assert result['character_key'] == '200000000ef35ec8'
        assert result['current']['Index'] == 32 and result['catalog'] == 'crotas-end'
        actual = {key: result[key] for key in ('session_id', 'activity', 'generation',
                  'occurrence', 'epoch', 'current', 'character_key')}
        if admission is None:
            admission = actual
        assert actual == admission, 'admission changed'
        return PREFIX + 'BASE-' + label, result['baseline']

    scope = request('INSPECT', 'inspect')
    session = scope['session_id']
    assert scope['character_key'] == '200000000ef35ec8'
    baseline_id, baseline = capture('A')
    initial = [1, 0, 1, 0, 0, 0, 1, 0, 1]
    assert baseline['generation'] == 1 and baseline['enabled'] is True
    fields = baseline['arguments'][0]['fields']
    assert len(baseline['arguments']) == 1
    assert fields == {'field' + str(i): value for i, value in enumerate(initial)}
    check_sampler('baseline')

    def publish(label, captured_id, before, revision, target):
        check_sampler('before-' + label)
        desired = copy.deepcopy(before)
        changed = desired['arguments'][0]['fields']
        changed['field6'], changed['field8'] = revision, target
        delta = [key for key in changed if changed[key] != before['arguments'][0]['fields'][key]]
        assert delta == ['field6', 'field8']
        assert changed['field7'] == 0
        result = request(label, 'publish', baseline_id=captured_id,
                         field='/arguments/0/fields', value=changed)
        assert result['before'] == before and result['committed'] == desired
        return desired

    hidden = publish('HIDE', baseline_id, baseline, 2, 0)
    wait(3)
    check_sampler('hidden')
    restore_id, captured_hidden = capture('HIDDEN')
    assert captured_hidden == hidden
    restored = publish('SHOW', restore_id, captured_hidden, 3, 1)
    wait(3)
    check_sampler('restored')
    return dict(session=session, admission=admission, original=baseline,
                final=restored, ImmediateRevision_held=0, publications=2)


def offline():
    original = dict(generation=1, enabled=True, arguments=[dict(fields={
        'field' + str(i): value for i, value in enumerate([1, 0, 1, 0, 0, 0, 1, 0, 1])})])
    receipts = []
    for failure in (None, 'HIDE-refused', 'HIDE-uncertain', 'SHOW-refused', 'sampler-before-HIDE'):
        state, calls = copy.deepcopy(original), []
        baselines = {}
        context = dict(character_key='200000000ef35ec8', current=dict(Index=32),
                       catalog='crotas-end', session_id='offline-only', activity='offline-only',
                       generation=1, occurrence=1, epoch=0)

        def send(item):
            nonlocal state
            calls.append(copy.deepcopy(item))
            assert item['domain'] == 'object' and item['family'] == 4
            assert item['registry'] == 0xF8B8A075
            result = copy.deepcopy(context)
            if item['action'] == 'capture':
                baselines[item['baseline_id']] = copy.deepcopy(state)
                result['baseline'] = copy.deepcopy(state)
            elif item['action'] == 'publish':
                label = item['case_id'].removeprefix(PREFIX)
                if failure and failure.startswith(label + '-'):
                    raise RuntimeError(failure)
                assert item['field'] == '/arguments/0/fields'
                assert item['value']['field7'] == 0
                result['before'] = copy.deepcopy(state)
                state = copy.deepcopy(baselines[item['baseline_id']])
                state['arguments'][0]['fields'] = copy.deepcopy(item['value'])
                result['committed'] = copy.deepcopy(state)
            return result

        def check_sampler(stage):
            if failure == 'sampler-' + stage:
                raise RuntimeError(failure)

        try:
            result = execute(send, check_sampler, lambda _: None)
            assert failure is None and result['final']['arguments'][0]['fields']['field8'] == 1
        except RuntimeError:
            assert failure is not None
        publications = [x for x in calls if x['action'] == 'publish']
        expected = 2 if failure in (None, 'SHOW-refused') else 0 if failure == 'sampler-before-HIDE' else 1
        assert len(publications) == expected
        receipts.append(dict(failure=failure, attempted_publications=len(publications), passed=True))
    print(json.dumps(dict(passed=True, scenarios=receipts)))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--offline', action='store_true')
    args = parser.parse_args()
    if args.offline:
        offline()
        return
    # Reuse the already exercised transport without calling its F16 helpers.
    spec = importlib.util.spec_from_file_location('qualified_transport', EVIDENCE / 'setup/transport.py')
    transport = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(transport)
    transport.ROOT, transport.EVIDENCE = ROOT, EVIDENCE
    transport.JOURNAL = EVIDENCE.parent / 'environment-live-v3/server/probe-receipts.jsonl'
    sender = transport.Trial().transport
    ready = EVIDENCE / 'native/baseline-qualified.json'
    deadline = time.monotonic() + 5
    while not ready.exists() and time.monotonic() < deadline:
        if (EVIDENCE / 'native/sampler-failure.json').exists():
            raise RuntimeError('sampler refused before baseline')
        time.sleep(.02)
    assert ready.exists(), 'no qualified baseline; no publication'

    def check_sampler(stage):
        assert not (EVIDENCE / 'native/sampler-failure.json').exists(), stage
        assert not (EVIDENCE / 'native/sampler-finished.json').exists(), stage
        record = json.loads(ready.read_text())
        assert record['qualified'] and time.time() - record['time'] < 15

    try:
        result = execute(sender, check_sampler, time.sleep)
        with (EVIDENCE / 'server/batch-success.json').open('x') as output:
            json.dump(result, output, indent=2)
    except Exception as error:
        with (EVIDENCE / 'server/batch-refusal.json').open('x') as output:
            json.dump(dict(error=str(error), no_retry=True, time=time.time()), output, indent=2)
        raise


if __name__ == '__main__':
    main()
