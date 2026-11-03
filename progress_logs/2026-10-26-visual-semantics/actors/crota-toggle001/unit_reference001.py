"""Stable native unit identity, distinct from freshly resolved storage addresses."""


def unit_identity(unit):
    values = tuple(unit[key] for key in ('owner', 'unit_handle', 'definition'))
    if not all(isinstance(value, int) and 0 < value < 0xFFFFFFFF for value in values):
        raise RuntimeError('complete generational unit identity required')
    return values
