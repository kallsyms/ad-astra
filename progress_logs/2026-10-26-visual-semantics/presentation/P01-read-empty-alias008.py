"""Read only the exact initialized Restoration61:46 placement list.

This mirrors the bounded active-registry iteration in001e3dbc and entry
arithmetic in001e3d00/001e5604. It neither calls native functions nor searches
an arbitrary heap or entity pool. A missing alias is not an empty list.
"""

REGISTRY = 0x1200A031
ALIAS_INDEX = 46
REGISTRY_POOL = 0x01A21050
CONTEXT_POINTER = 0x01A20FC0


def pointer(value, length=4):
    if type(value) is not int or value & 3 or not 0x10000 <= value < 0xC0000000 - length:
        raise ValueError('invalid aligned native pointer/range')
    return value


def empty_alias(client):
    u = lambda address: client.read('read32', pointer(address))
    descriptor = pointer(u(REGISTRY_POOL))
    capacity = u(REGISTRY_POOL + 0x10)  # 00d99630: exact iterator extent.
    if not 0 < capacity <= 128:
        raise ValueError(f'active registry iterator extent={capacity}, allowed1..128')
    data = pointer(u(descriptor))
    stride = u(descriptor + 0x10)
    if not 8 <= stride <= 64 or stride & 3:
        raise ValueError(f'registry record stride={stride}, allowed aligned8..64')
    pointer(data + capacity * stride - 4)
    bitmap_header = pointer(u(descriptor + 8))
    bitmap = pointer(u(bitmap_header + 8))
    words = [u(bitmap + index * 4) for index in range((capacity + 31) // 32)]
    matches = []
    for index in range(capacity):
        if words[index // 32] & (1 << (index % 32)):
            record = data + index * stride
            if u(record) == REGISTRY:
                matches.append((index, record, u(record + 4)))
    if len(matches) != 1:
        raise ValueError(f'source-valid target registry matches={matches}, capacity={capacity}, active_words={words}')
    slot, record, group = matches[0]
    # The per-registry12-byte metadata occupies0x180 bytes before0x8188.
    # An index outside these32 source-defined slots is not speculatively read.
    if not 0 <= group < 32:
        raise ValueError(f'native placement registry group={group}, allowed0..31')
    context = pointer(u(CONTEXT_POINTER))
    metadata = pointer(context + group * 12)
    count, start = u(metadata + 0x8004), u(metadata + 0x8008)
    if not ALIAS_INDEX < count <= 8192 or start + count > 16384:
        raise ValueError(f'authored61:46 outside initialized span count={count}, start={start}, group={group}')
    entry = pointer(context + (start + ALIAS_INDEX) * 4 + 0x8188)
    head = u(entry)
    if head != 0xFFFFFFFF:
        raise ValueError(f'authored61:46 entity head={head:08x}, entry={entry:08x}; requiredffffffff for Position fallback')
    before = [descriptor, capacity, data, stride, bitmap_header, bitmap,
              record, group, context, count, start, head]
    after = [u(REGISTRY_POOL), u(REGISTRY_POOL + 0x10), u(descriptor),
             u(descriptor + 0x10), u(descriptor + 8), u(bitmap_header + 8),
             record, u(record + 4), u(CONTEXT_POINTER), u(metadata + 0x8004),
             u(metadata + 0x8008), u(entry)]
    if before != after or u(record) != REGISTRY or words != [u(bitmap + i * 4) for i in range(len(words))]:
        raise ValueError('native alias registry/span changed during read')
    return dict(registry_hex='1200a031', family=61, index=ALIAS_INDEX,
                pool=f'{REGISTRY_POOL:08x}', descriptor=f'{descriptor:08x}',
                iterator_capacity=capacity, data=f'{data:08x}', stride=stride,
                bitmap=f'{bitmap:08x}', active_words=words, slot=slot,
                record=f'{record:08x}', group=group, context=f'{context:08x}',
                initialized_count=count, initialized_start=start, entry=f'{entry:08x}',
                head_hex='ffffffff', transform_dispatch='family61 has no00211190 branch',
                no_entity_or_native_calls=True)
