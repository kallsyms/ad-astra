"""Exact Steppes terminal interface substage, not a whole live qualification.

The read facade is the existing typed-resource/interface reader used by061/050.
The enclosing caller must hold process, Current56, full F4/player identity and
record raw reads. This helper makes no PINE connection, native call or write.
"""

ABSENT = 0xFFFFFFFF
INTERFACE = 0xFFF7ADEC
RUNTIME_CLASS = 0x808028DB
HEADER = [0x80AA9F2D, 0x234, 0x8080298A]


class CoherenceRead(RuntimeError):
    def __init__(self, message, before, after):
        super().__init__(message)
        self.partial = dict(before=before, after=after)


def runtime(address, size=4):
    if address % 4 or not 0x60000000 <= address <= 0x68000000 - size:
        raise RuntimeError("Patrol component outside the qualified runtime arena")
    return address


def receiver(read, entity, owner):
    """Select the exact class among all five same-GUID exports, then recheck."""
    runtime(entity, 0xC0)
    if read.u(entity + 0xC) != owner or read.u(entity + 4) & 4:
        raise RuntimeError("full terminal entity owner changed or removal mask4 set")
    flags = read.u(entity + 4)
    globals_before = [read.u(address) for address in (0x01A21CB8, 0x01A21CBC, 0x01A21CD4)]
    groups, stride, mask = globals_before
    if not 0 < stride <= 1 << 20:
        raise RuntimeError("native component-group stride unsupported")
    head = read.u(entity + 0x3C)
    handle = head
    visited, links, found = set(), [], []
    while handle != ABSENT:
        if handle in visited or len(visited) == 64:
            raise RuntimeError("bounded component list is cyclic or exceeds64")
        visited.add(handle)
        slot = runtime(groups + (handle & 0x1FFF) * stride, 0x18)
        backing = read.u(slot + 8)
        group = runtime((slot - (backing & mask)) & ABSENT, 0x20)
        following = read.u(slot + 0x14)
        group_header = read.words(group, 3)
        links.append(dict(handle=handle, slot=slot, backing=backing, group=group,
                          following=following, header=group_header))
        if not group_header[0] & 2:
            definition = read.resource(group_header[1], installed=True) + group_header[2]
            for record in read.interface_records(definition, INTERFACE):
                # The real template has five exports for this GUID. Select by
                # the exact installed definition tuple, not by assuming its
                # serialized runtime schema is the materialized record type ID.
                record_type = read.u(record + 0xC)
                offset = read.u(record + 4)
                component = runtime(read.resource(handle) + offset, 0x1E0)
                header = read.words(component, 3)
                if header != HEADER:
                    continue
                if record_type in (0, ABSENT):
                    raise RuntimeError("selected terminal interface has no materialized type")
                own_handle = read.u(component + 0x14)
                if (own_handle in (0, ABSENT) or read.resource(own_handle) != component
                        or read.u(component + 0x1C) != owner):
                    raise RuntimeError("selected terminal component self-handle/owner changed")
                installed = read.resource(header[0], installed=True) + header[1]
                if read.byte(installed + 0x8D) != 0:
                    raise RuntimeError("terminal selected the unqualified special definition branch")
                found.append(dict(group_handle=handle, record=record, offset=offset,
                                  record_type=record_type, authored_runtime_schema=RUNTIME_CLASS,
                                  handle=own_handle, address=component, header=header,
                                  definition=installed, definition_branch=0, owner=owner))
        handle = following
    if len(found) != 1:
        raise RuntimeError("exact808028db/80aa9f2d terminal receiver missing or ambiguous")
    selected, = found
    component = selected["address"]
    reference = read.words(component + 0x38, 2)
    available_flags = read.byte(component + 0x21)
    if (read.words(component, 3) != selected["header"]
            or read.u(component + 0x14) != selected["handle"]
            or read.u(component + 0x1C) != owner
            or read.u(selected["record"] + 4) != selected["offset"]
            or read.u(selected["record"] + 0xC) != selected["record_type"]):
        raise RuntimeError("full selected terminal component identity changed")
    links_after = []
    for link in links:
        links_after.append(dict(link, backing=read.u(link["slot"] + 8),
                                following=read.u(link["slot"] + 0x14), header=read.words(link["group"], 3)))
    final = dict(globals=[read.u(address) for address in (0x01A21CB8, 0x01A21CBC, 0x01A21CD4)],
                 head=read.u(entity + 0x3C), flags=read.u(entity + 4), links=links_after,
                 reference=read.words(component + 0x38, 2), available_flags=read.byte(component + 0x21))
    initial = dict(globals=globals_before, head=head, flags=flags, links=links,
                   reference=reference, available_flags=available_flags)
    if read.u(entity + 0xC) != owner or final["flags"] & 4:
        raise RuntimeError("full terminal entity owner changed or removal mask4 acquired")
    if final != initial or read.resource(selected["handle"]) != component:
        raise CoherenceRead("terminal backing/links/argument changed; discard complete read", initial, final)
    if read.byte(selected["definition"] + 0x8D) != 0:
        raise RuntimeError("installed terminal definition branch changed")
    return dict(selected=selected, entity=entity, owner=owner, entity_flags=flags, links=links,
                source_words=reference, available=bool(available_flags & 2),
                available_flags=available_flags,
                limit="Exact native interface/cache substage only; no interaction eligibility evaluation, UI pixel, health or whole player/process qualification.")
