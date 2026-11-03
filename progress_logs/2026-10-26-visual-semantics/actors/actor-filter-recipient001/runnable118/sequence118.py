"""Finite native Actor-membership sequence; wrapper owns control and closure."""
import copy
import time

import states118


def require(value, message):
    if not value:
        raise RuntimeError(message)


def held_native(report):
    value = report['native']
    head = {key: value['indexed_head'][key] for key in
            ('root', 'group', 'ordinal', 'count', 'base', 'cell')}
    return dict(context=copy.deepcopy(value['context']), actor=copy.deepcopy(value['actor']),
                actor_source=copy.deepcopy(value['actor_source']),
                filter_source=copy.deepcopy(value['filter_source']),
                holder_source=copy.deepcopy(value['holder_source']),
                holder_words=copy.deepcopy(value['holder_words']), indexed=head,
                owner=copy.deepcopy(report['observations']))


def check_native(report, state, file_mtime, now=None):
    now = time.time() if now is None else now
    require(report.get('qualified') is True and report['phase'] == state,
            'read-only native qualification refused')
    # mtime is from the original exclusive observer output, never a rewritten
    # thin view. Its original start time also bounds the entire observation.
    require(report['time'] <= file_mtime <= now <= file_mtime + 2
            and file_mtime - report['time'] <= 10,
            'original native observation is stale or outside its bounded window')
    value = report['native']
    reference = [0x51D22AA9, 0x02000025] if state == 'actor' else [0x811C9DC5, 0xFF00FFFF]
    require([value['filter_reference'][0], value['filter_reference'][1] & 0xFF00FFFF] == reference,
            'actual cached Actor reference differs')
    targets = [row['target_entity'] for row in value['recipients']]
    expected = [value['actor']['entity']] if state == 'actor' else []
    require(targets == expected and value['target_member'] == (state == 'actor'),
            'actual holder recipient membership has not reached the requested state')


def execute(request, observe, retain, cleanup_report):
    """Callbacks are once-only publication, one bounded read and original proof.

    observe(label,state) returns (original_report, original_file_mtime). The
    owner may implement at most three seconds of read-only settling around it,
    preserving every refusal. No uncertain publication is retried here.
    """
    initial, stamp = observe('initial-actor', 'actor')
    check_native(initial, 'actor', stamp)
    held = held_native(initial)
    baseline = request('capture-original', 'capture')['baseline']
    require(baseline['filter'] == states118.state('actor'), 'captured original differs')
    expected, known_write, uncertain = 'actor', False, False

    def guard(label):
        sample, modified = observe(label, expected)
        check_native(sample, expected, modified)
        require(held_native(sample) == held, 'exact actor/source/holder/player lifetime changed')
        return sample

    def publish(label, action, desired):
        nonlocal expected, known_write, uncertain
        guard(label + '-before')
        uncertain = True
        field = '' if action == 'restore' else '/Predicates/0/Actor'
        value = None if action == 'restore' else (states118.ACTOR if desired == 'actor' else states118.NULL)
        result = request(label, action, field, value)
        require(result['captured_original'] == baseline
                and result['before']['filter'] == states118.state(expected)
                and all(result['before'][name] == baseline[name]
                        for name in ('retained', 'effective', 'actor', 'holder', 'lifetime'))
                and result['requested_filter'] == states118.state(desired)
                and result['committed'] == states118.state(desired),
                'complete before/requested/committed or held authority differs')
        expected, known_write, uncertain = desired, True, False
        sample = guard(label + '-applied')
        retain(label, sample)

    try:
        publish('A-same-actor', 'publish', 'actor')
        publish('B-null', 'publish', 'null')
        publish('A2-actor', 'publish', 'actor')
        return dict(status='finite native membership sequence completed; original wire/native proof decides result',
                    scope='ActorFilterPredicate.Actor reference role only; no attached-effect or pixel claim')
    finally:
        cleanup = dict(required=known_write or uncertain, publication_uncertain=uncertain,
                       last_known_state=expected, restored=False)
        try:
            if known_write and not uncertain:
                publish('cleanup-authored-original', 'restore', 'actor')
                cleanup['restored'] = True
        except BaseException as error:
            cleanup['error'] = repr(error)
            raise
        finally:
            cleanup['publication_uncertain'] = uncertain
            cleanup_report(cleanup)
