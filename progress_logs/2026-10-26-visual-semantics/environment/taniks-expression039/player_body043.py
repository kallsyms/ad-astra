"""Exact userdata+644 object-handle to current main-entity owner, read-only."""

CODE = {3300432: 2156136004, 3300436: 738525183, 3300440: 1099039980, 3300444: 2089027508, 3300448: 811667720, 3300452: 1274910317, 3142376: 738525183, 3142380: 1099038792, 3142384: 1012924834, 3142388: 1417938174, 3142392: 818093232, 3142396: 2154168332, 3142400: 2089032150, 3142404: 2162556936, 3142408: 811663472, 3142412: 2160459812, 3142416: 2089230356, 3142420: 2426470512, 3142424: 2021982240, 3142428: 2158297096, 3142432: 2091200568, 3142436: 2089099280, 3142440: 2021916704, 3142444: 1274003613, 3142448: 2158035056, 2077640: 2156134428, 2077644: 2424504320, 2077648: 1317011488}
ABSENT = 0xFFFFFFFF


def owned_body(read, player, expected_owner):
    for address, value in CODE.items():
        if read.u(address) != value:
            raise RuntimeError("native avatar-to-body source changed")
    handle = player["avatar"]
    if handle in (0, ABSENT):
        raise RuntimeError("selected logical player has no spawned object")
    pool = 0x01A21CB0
    fields = {off: read.u(pool + off) for off in (8, 12, 16, 24, 28, 32, 36, 48)}
    if [fields[o] for o in (12, 16, 24, 28, 32, 36)] != [24, 8192, 4, 24, ABSENT, ABSENT]:
        raise RuntimeError("spawned object pool metadata differs")
    slot = fields[8] + (handle & 8191) * 24
    if not 0x60000000 <= slot < 0x68000000 - 24:
        raise RuntimeError("spawned object slot outside runtime arena")
    counter = read.u(slot + fields[24]) & fields[32]
    identity = fields[48]
    token = (0x80000000 | ((counter & 7) << 27) | ((identity & 0x3FFF) << 13)
             if identity & 0x40000000 else
             ((counter & 0xFF) << 23) | ((identity & 0x3FF) << 13)) | (handle & 8191)
    if token != handle:
        raise RuntimeError("spawned object full generation changed")
    root = (slot - (read.u(slot + 8) & fields[36])) & ABSENT
    if root % 4 or not 0x60000000 <= root < 0x68000000 - 32:
        raise RuntimeError("spawned object root outside runtime arena")
    owner = read.u(root + 0x1C)
    table, stride = read.words(0x01A1D9E8, 2)
    if owner != expected_owner or owner in (0, ABSENT) or stride != 0xC0:
        raise RuntimeError("selected spawned object has another body owner")
    entity = table + (owner & 8191) * stride
    if not 0x60000000 <= entity < 0x68000000 - stride or read.u(entity + 0xC) != owner:
        raise RuntimeError("selected main entity full generation changed")
    player["body_owner"] = owner
    player["spawned_object"] = dict(handle=handle, slot=slot, counter=counter, pool_fields=fields,
                                     root=root, owner=owner, entity=entity)
    return player
