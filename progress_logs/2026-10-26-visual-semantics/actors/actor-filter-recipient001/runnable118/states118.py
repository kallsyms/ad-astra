"""Only two legal states for the exact Council Actor-reference leaf."""
ACTOR = dict(Registry=0x51D22AA9, Family=2, Index=37)
NULL = dict(Registry=0x811C9DC5, Family=-1, Index=-1)


def state(name):
    if name not in ('actor', 'null'):
        raise ValueError('unsupported Actor118 state')
    return dict(Predicates=[dict(Unknown00=0, Actor=dict(ACTOR if name == 'actor' else NULL))])
