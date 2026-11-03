"""The five explicit typed F33 states used by the finite Abyss experiment."""
import copy

VOLUME = dict(Registry=0x446CBBEE, Family=58, Index=7)
NULL = dict(Registry=0x811C9DC5, Family=-1, Index=-1)


def state(name):
    if name not in ('original', 'ready', 'order', 'include', 'null'):
        raise ValueError('unsupported filter062 state')
    player = dict(Operation=0)
    volume = dict(Operation=0 if name == 'include' else 1,
                  Inside=name != 'original',
                  Volume=copy.deepcopy(NULL if name == 'null' else VOLUME))
    return dict(Predicates=[volume, player] if name == 'order' else [player, volume])


BLOCKS = (
    ('order', '/Predicates', state('order')['Predicates']),
    ('operation', '/Predicates/1/Operation', 0),
    ('volume', '/Predicates/1/Volume', NULL),
)
