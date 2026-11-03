"""Classify only the two source-qualified ordinary Ghost latch states."""


def released(native, held_reset, defense_reset, configured):
    if defense_reset != held_reset + 1:
        raise ValueError('ordinary release must advance exactly one reset revision')
    pair = (native['reset_revision'], native['hold_reset'])
    if pair == (held_reset, 1):
        if native['remaining_fixed'] != configured:
            raise ValueError('held pending state has already changed its countdown')
        return False
    if pair == (defense_reset, 0):
        return True
    raise ValueError('unexpected ordinary release reset/latch pair')


if __name__ == '__main__':
    import json

    # Literal source states: held baseline2/1, canonical actual frame5113/0.
    controls = [
        ('prior_held_pending', 2, 1, 108000, False),
        ('actual_published_release', 3, 0, 107980, True),
        ('foreign_reset', 4, 0, 108000, 'refuse'),
        ('prior_reset_released', 2, 0, 108000, 'refuse'),
        ('new_reset_held', 3, 1, 108000, 'refuse'),
        ('pending_countdown_changed', 2, 1, 107980, 'refuse'),
    ]
    results = []
    for label, revision, held, remaining, expected in controls:
        try:
            actual = released(dict(reset_revision=revision, hold_reset=held,
                                   remaining_fixed=remaining), 2, 3, 108000)
        except ValueError:
            actual = 'refuse'
        assert actual == expected, (label, actual, expected)
        results.append(dict(label=label, expected=expected, actual=actual))
    print(json.dumps(dict(status='pass', controls=results,
                          scope='Pure state classification; no PINE, controller, writes or live outcome.')))
