"""Finite filter062 sequence; the owned runtime wrapper supplies transport/media.

No controller input, implicit publication retry, emulator stop, or visual grade
is performed here. Each request callback must archive once and use TTL <=3s.
"""
import copy
from pathlib import Path
import sys
import time

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import read_crota_volume_source as volume
import states062


def require(value, message):
    if not value:
        raise RuntimeError(message)


def held_native(value):
    result = copy.deepcopy(value['after'])
    for name in ('player', 'camera', 'filter', 'other_authority_pending'):
        result.pop(name, None)
    result['volume'] = volume.stable_observation(result['volume'])
    return result


def check_native(value, state, now=None):
    now = time.time() if now is None else now
    require(value['qualified'] and value['ready'] and value['expected_filter_state'] == state,
            'fresh read-only native qualification refused or unsettled')
    require(value['completed_unix'] <= now <= value['completed_unix'] + 2,
            'native qualification is not immediate')
    for side in ('before', 'after'):
        sample = value[side]
        require(sample['filter']['model'] == states062.state(state), 'actual native filter differs')
        require(sample['volume']['membership_stable'] and all(
            sample['volume'][bracket]['membership']['qualified'] and
            sample['volume'][bracket]['membership']['member']
            for bracket in ('before', 'after')), 'owned member=true did not qualify')


def execute(request, observe, capture, cleanup_report):
    """Run separate order/operation/reference A/B/A2 blocks on one owned life.

    request(label, action, field='', value=None) returns validated terminal result.
    observe(label, state) returns the exact read_filter062 result immediately.
    capture(label, state) retains original frames with native/pose brackets.
    The wrapper owns continuous recording and ordinary positional keepalive in
    gaps; it must finish the recorder even if any callback raises.
    """
    initial = observe('initial-original', 'original')
    check_native(initial, 'original')
    capture('initial-readable-Shielded', 'original')
    baseline = request('capture-original', 'capture')['baseline']
    require(baseline['filter'] == states062.state('original'), 'authored original differs')
    held = held_native(initial)
    expected = 'original'
    known_write, uncertain = False, False

    def guard(label):
        value = observe(label, expected)
        check_native(value, expected)
        require(held_native(value) == held, 'owned source, volume, player or callback context changed')
        return value

    def publish(label, action, field, value, desired):
        nonlocal expected, known_write, uncertain
        guard(label + '-before')
        uncertain = True
        result = request(label, action, field, value)
        require(result['before']['filter'] == states062.state(expected), 'server before-filter drifted')
        require(result['captured_original'] == baseline, 'captured complete source changed')
        require(all(result['before'][name] == baseline[name]
                    for name in ('retained', 'effective', 'holder', 'lifetime')),
                'held complete server authority changed')
        require(result['requested_filter'] == states062.state(desired) and
                result['committed'] == states062.state(desired), 'whole committed authority differs')
        expected, known_write, uncertain = desired, True, False
        guard(label + '-applied')

    try:
        publish('setup-Inside-true', 'setup', '/Predicates/1/Inside', True, 'ready')
        capture('setup-qualified-absence', 'ready')
        for block, field, treatment in states062.BLOCKS:
            baseline_value = (states062.state('ready')['Predicates'] if block == 'order'
                              else 1 if block == 'operation' else states062.VOLUME)
            target = 'order' if block == 'order' else 'include' if block == 'operation' else 'null'
            publish(block + '-A', 'publish', field, baseline_value, 'ready')
            capture(block + '-A', 'ready')
            publish(block + '-B', 'publish', field, treatment, target)
            capture(block + '-B', target)
            publish(block + '-A2', 'publish', field, baseline_value, 'ready')
            capture(block + '-A2', 'ready')
        return dict(status='sequence completed; original native/wire/frames decide each result',
                    blocks=['order147', 'operation153', 'volume155'])
    finally:
        cleanup = dict(required=known_write or uncertain, publication_uncertain=uncertain,
                       last_known_state=expected, restored=False)
        try:
            if known_write and not uncertain:
                publish('cleanup-authored-original', 'restore', '', None, 'original')
                capture('cleanup-authored-original', 'original')
                cleanup['restored'] = True
        except BaseException as error:
            cleanup['error'] = repr(error)
            raise
        finally:
            cleanup['publication_uncertain'] = uncertain
            cleanup_report(cleanup)
